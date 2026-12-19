// Package importer imports full krnr SQLite databases or individual command sets
// with configurable conflict resolution (rename, skip, overwrite, merge).
package importer

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/VoxDroid/krnr/internal/config"
	dbpkg "github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/registry"
)

// ImportOptions controls conflict resolution and deduplication when importing.
type ImportOptions struct {
	OnConflict string // "rename" (default), "skip", "overwrite", "merge"
	Dedupe     bool   // deduplicate commands when merging
}

type srcRow struct {
	id          int64
	name        string
	desc        sql.NullString
	authorName  sql.NullString
	authorEmail sql.NullString
	created     string
	lastRun     sql.NullString
	commands    []string
	tags        []string
}

var (
	dbPathFunc = config.DBPath
	initDBFunc = dbpkg.InitDB
	openFile   = os.Open
	createFile = os.Create
	mkdirAll   = os.MkdirAll
	ioCopy     = io.Copy
	sqlOpen    = sql.Open
)

var sqliteHeaderMagic = []byte("SQLite format 3\x00")

// ImportDatabase replaces the active database with srcPath (when overwrite is true
// or no DB exists yet). If a DB already exists and overwrite is false, it falls
// back to ImportCommandSet using opts.
func ImportDatabase(srcPath string, overwrite bool, opts ImportOptions) error {
	dst, err := dbPathFunc()
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil && !overwrite {
		if opts.OnConflict == "" {
			return fmt.Errorf("destination database %s already exists (use --overwrite or --on-conflict)", dst)
		}
		return ImportCommandSet(srcPath, opts)
	}
	if err := validateSourceDB(srcPath, dst); err != nil {
		return err
	}
	return copySQLiteAtomic(srcPath, dst)
}

func validateSQLiteFile(srcPath string) (os.FileInfo, error) {
	srcInfo, err := os.Stat(srcPath)
	if err != nil || srcInfo.IsDir() || srcInfo.Size() < 100 {
		return nil, fmt.Errorf("invalid source database %s", srcPath)
	}
	f, err := openFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("open source db: %w", err)
	}
	var hdr [16]byte
	_, rerr := io.ReadFull(f, hdr[:])
	_ = f.Close()
	if rerr != nil || !bytes.Equal(hdr[:], sqliteHeaderMagic) {
		return nil, fmt.Errorf("invalid source database %s: not a SQLite 3 file", srcPath)
	}
	return srcInfo, nil
}

func validateSourceDB(srcPath, dst string) error {
	srcInfo, err := validateSQLiteFile(srcPath)
	if err != nil {
		return err
	}
	if dstInfo, err := os.Stat(dst); err == nil && os.SameFile(srcInfo, dstInfo) {
		return fmt.Errorf("source and destination database are the same file")
	}
	srcConn, err := sqlOpen("sqlite", srcPath)
	if err != nil {
		return fmt.Errorf("open source db: %w", err)
	}
	defer func() { _ = srcConn.Close() }()
	var count int
	if err := srcConn.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='command_sets'").Scan(&count); err != nil || count == 0 {
		return fmt.Errorf("invalid source database: missing command_sets table")
	}
	return nil
}

func copySQLiteAtomic(srcPath, dst string) error {
	in, err := openFile(srcPath)
	if err != nil {
		return fmt.Errorf("open source db: %w", err)
	}
	defer func() { _ = in.Close() }()

	if err := mkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return fmt.Errorf("create dst dir: %w", err)
	}
	tmpPath := dst + ".import.tmp"
	out, err := createFile(tmpPath)
	if err != nil {
		return fmt.Errorf("create dst db: %w", err)
	}
	if _, err := ioCopy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("copy db: %w", err)
	}
	_ = out.Sync()
	_ = out.Close()
	if err := os.Rename(tmpPath, dst); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	_ = os.Remove(dst + "-wal")
	_ = os.Remove(dst + "-shm")
	return nil
}

// ImportCommandSet imports all command sets from srcPath into the active krnr DB.
func ImportCommandSet(srcPath string, opts ImportOptions) error {
	policy := opts.OnConflict
	if policy == "" {
		policy = "rename"
	}
	switch policy {
	case "rename", "skip", "overwrite", "merge":
	default:
		return fmt.Errorf("unknown conflict policy %q (expected rename, skip, overwrite, or merge)", policy)
	}

	if _, err := validateSQLiteFile(srcPath); err != nil {
		return err
	}
	srcConn, err := sqlOpen("sqlite", srcPath)
	if err != nil {
		return fmt.Errorf("open source db: %w", err)
	}
	defer func() { _ = srcConn.Close() }()

	items, err := readSourceSets(srcConn)
	if err != nil {
		return err
	}

	dstConn, err := initDBFunc()
	if err != nil {
		return err
	}
	defer func() { _ = dstConn.Close() }()

	repo := registry.NewRepository(dstConn)
	for _, item := range items {
		if err := applyImportItem(dstConn, repo, item, policy, opts.Dedupe); err != nil {
			return err
		}
	}
	return nil
}

func readSourceSets(src *sql.DB) ([]srcRow, error) {
	// Support both legacy exports (without author_name/author_email) and v2 exports.
	hasAuthor := false
	if cols, err := src.Query("PRAGMA table_info(command_sets)"); err == nil {
		for cols.Next() {
			var cid, nn, pk int
			var name, ctype string
			var dflt any
			_ = cols.Scan(&cid, &name, &ctype, &nn, &dflt, &pk)
			if name == "author_name" {
				hasAuthor = true
			}
		}
		_ = cols.Close()
	}

	query := "SELECT id, name, description, created_at, last_run FROM command_sets ORDER BY id ASC"
	if hasAuthor {
		query = "SELECT id, name, description, author_name, author_email, created_at, last_run FROM command_sets ORDER BY id ASC"
	}
	rows, err := src.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query source command_sets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []srcRow
	for rows.Next() {
		var it srcRow
		if hasAuthor {
			_ = rows.Scan(&it.id, &it.name, &it.desc, &it.authorName, &it.authorEmail, &it.created, &it.lastRun)
		} else {
			_ = rows.Scan(&it.id, &it.name, &it.desc, &it.created, &it.lastRun)
		}
		out = append(out, it)
	}

	for i := range out {
		crows, err := src.Query("SELECT command FROM commands WHERE command_set_id = ? ORDER BY position ASC", out[i].id)
		if err != nil {
			return nil, fmt.Errorf("query source commands: %w", err)
		}
		for crows.Next() {
			var cmd string
			_ = crows.Scan(&cmd)
			out[i].commands = append(out[i].commands, cmd)
		}
		_ = crows.Close()

		if trows, err := src.Query(
			"SELECT t.name FROM tags t JOIN command_set_tags cst ON t.id = cst.tag_id WHERE cst.command_set_id = ? ORDER BY t.name ASC",
			out[i].id,
		); err == nil {
			for trows.Next() {
				var tag string
				_ = trows.Scan(&tag)
				out[i].tags = append(out[i].tags, tag)
			}
			_ = trows.Close()
		}
	}
	return out, nil
}

func applyImportItem(dst *sql.DB, repo *registry.Repository, it srcRow, policy string, dedupe bool) error {
	existing, _ := repo.GetCommandSetByName(it.name)
	if existing == nil {
		return insertSet(dst, repo, it.name, it)
	}

	switch policy {
	case "skip":
		return nil
	case "overwrite":
		if err := repo.DeleteCommandSet(it.name); err != nil {
			return err
		}
		return insertSet(dst, repo, it.name, it)
	case "merge":
		merged := mergeCommands(existing.Commands, it.commands, dedupe)
		if err := repo.ReplaceCommands(existing.ID, merged); err != nil {
			return err
		}
		for _, tag := range it.tags {
			_ = repo.AddTagToCommandSet(existing.ID, tag)
		}
		return nil
	default: // rename
		newName := ensureUniqueName(dst, it.name)
		return insertSet(dst, repo, newName, it)
	}
}

func ensureUniqueName(dst *sql.DB, orig string) string {
	for i := 1; ; i++ {
		cand := fmt.Sprintf("%s-import-%d", orig, i)
		var c int
		_ = dst.QueryRow("SELECT count(*) FROM command_sets WHERE trim(name) = trim(?)", cand).Scan(&c)
		if c == 0 {
			return cand
		}
	}
}

func insertSet(dst *sql.DB, repo *registry.Repository, name string, it srcRow) error {
	var desc, aname, aemail *string
	if it.desc.Valid {
		v := it.desc.String
		desc = &v
	}
	if it.authorName.Valid {
		v := it.authorName.String
		aname = &v
	}
	if it.authorEmail.Valid {
		v := it.authorEmail.String
		aemail = &v
	}
	id, err := repo.CreateCommandSet(name, desc, aname, aemail, it.commands)
	if err != nil {
		return err
	}
	if it.lastRun.Valid {
		_, _ = dst.Exec("UPDATE command_sets SET last_run = ? WHERE id = ?", it.lastRun.String, id)
	}
	for _, tag := range it.tags {
		_ = repo.AddTagToCommandSet(id, tag)
	}
	return nil
}

func mergeCommands(existing []registry.Command, incoming []string, dedupe bool) []string {
	out := make([]string, 0, len(existing)+len(incoming))
	seen := make(map[string]bool, len(existing))
	for _, c := range existing {
		out = append(out, c.Command)
		seen[c.Command] = true
	}
	for _, c := range incoming {
		if dedupe && seen[c] {
			continue
		}
		out = append(out, c)
		seen[c] = true
	}
	return out
}
