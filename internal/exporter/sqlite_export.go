// Package exporter exports full krnr databases or individual command sets to
// portable standalone SQLite files with metadata, authorship, and tags.
package exporter

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/VoxDroid/krnr/internal/config"
	dbpkg "github.com/VoxDroid/krnr/internal/db"
)

type exportedSet struct {
	Name        string
	Description sql.NullString
	AuthorName  sql.NullString
	AuthorEmail sql.NullString
	CreatedAt   string
	LastRun     sql.NullString
	Commands    []string
	Tags        []string
}

var (
	dbPathFunc = config.DBPath
	mkdirAll   = os.MkdirAll
	openFile   = os.Open
	createFile = os.Create
	ioCopy     = io.Copy
	sqlOpen    = sql.Open
)

func fetchExportedSet(srcDB *sql.DB, name string) (exportedSet, error) {
	var id int64
	var es exportedSet
	err := srcDB.QueryRow(
		"SELECT id, name, description, author_name, author_email, created_at, last_run FROM command_sets WHERE name = ?",
		name,
	).Scan(&id, &es.Name, &es.Description, &es.AuthorName, &es.AuthorEmail, &es.CreatedAt, &es.LastRun)
	if err != nil {
		return exportedSet{}, fmt.Errorf("select command_set: %w", err)
	}

	rows, err := srcDB.Query("SELECT command FROM commands WHERE command_set_id = ? ORDER BY position ASC", id)
	if err != nil {
		return exportedSet{}, fmt.Errorf("select commands: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var cmd string
		_ = rows.Scan(&cmd)
		es.Commands = append(es.Commands, cmd)
	}

	trows, err := srcDB.Query(
		"SELECT t.name FROM tags t JOIN command_set_tags cst ON t.id = cst.tag_id WHERE cst.command_set_id = ? ORDER BY t.name ASC",
		id,
	)
	if err == nil {
		defer func() { _ = trows.Close() }()
		for trows.Next() {
			var tag string
			_ = trows.Scan(&tag)
			es.Tags = append(es.Tags, tag)
		}
	}
	return es, nil
}

func populateDestination(dstDB *sql.DB, es exportedSet) error {
	res, err := dstDB.Exec(
		"INSERT INTO command_sets (name, description, author_name, author_email, created_at, last_run) VALUES (?, ?, ?, ?, ?, ?)",
		es.Name, es.Description, es.AuthorName, es.AuthorEmail, es.CreatedAt, es.LastRun,
	)
	if err != nil {
		return fmt.Errorf("insert command_set: %w", err)
	}
	newID, _ := res.LastInsertId()
	for i, c := range es.Commands {
		if _, err := dstDB.Exec("INSERT INTO commands (command_set_id, position, command) VALUES (?, ?, ?)", newID, i+1, c); err != nil {
			return fmt.Errorf("insert command: %w", err)
		}
	}
	for _, tag := range es.Tags {
		_, _ = dstDB.Exec("INSERT OR IGNORE INTO tags (name) VALUES (?)", tag)
		var tagID int64
		if err := dstDB.QueryRow("SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID); err == nil {
			_, _ = dstDB.Exec("INSERT OR IGNORE INTO command_set_tags (command_set_id, tag_id) VALUES (?, ?)", newID, tagID)
		}
	}
	return nil
}

// ExportDatabase checkpoints WAL and copies the active krnr SQLite database to dstPath.
func ExportDatabase(dstPath string) error {
	src, err := dbPathFunc()
	if err != nil {
		return err
	}
	if dbConn, err := sqlOpen("sqlite", src); err == nil {
		_, _ = dbConn.Exec("PRAGMA wal_checkpoint(FULL)")
		_ = dbConn.Close()
	}

	if srcInfo, err := os.Stat(src); err == nil {
		if dstInfo, err := os.Stat(dstPath); err == nil && os.SameFile(srcInfo, dstInfo) {
			return fmt.Errorf("source and destination database are the same file")
		}
	}

	in, err := openFile(src)
	if err != nil {
		return fmt.Errorf("open source db: %w", err)
	}
	defer func() { _ = in.Close() }()

	if err := mkdirAll(filepath.Dir(dstPath), 0o700); err != nil {
		return fmt.Errorf("create dst dir: %w", err)
	}
	tmpPath := dstPath + ".export.tmp"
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
	return os.Rename(tmpPath, dstPath)
}

// ExportCommandSet exports a single named command set (including commands,
// authorship, and tags) into a standalone SQLite database at dstPath.
func ExportCommandSet(srcDB *sql.DB, name string, dstPath string) error {
	es, err := fetchExportedSet(srcDB, name)
	if err != nil {
		return err
	}
	if err := mkdirAll(filepath.Dir(dstPath), 0o700); err != nil {
		return fmt.Errorf("create dst dir: %w", err)
	}
	dstDB, err := sqlOpen("sqlite", dstPath)
	if err != nil {
		return fmt.Errorf("open dst db: %w", err)
	}
	defer func() { _ = dstDB.Close() }()

	if err := dbpkg.ApplyMigrations(dstDB); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	return populateDestination(dstDB, es)
}
