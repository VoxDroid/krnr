package registry

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/VoxDroid/krnr/internal/nameutil"
)

// Repository encapsulates database operations for command sets, commands, tags, and versions.
type Repository struct {
	db *sql.DB
}

// NewRepository constructs a new Repository backed by db.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateCommandSet creates a new command set with optional metadata and initial commands.
func (r *Repository) CreateCommandSet(name string, description *string, authorName *string, authorEmail *string, initialCommands []string) (int64, error) {
	if err := r.validateCreateName(&name); err != nil {
		return 0, err
	}
	return r.createCommandSetTx(name, description, authorName, authorEmail, initialCommands)
}

func (r *Repository) validateCreateName(name *string) error {
	*name = strings.TrimSpace(*name)
	if err := nameutil.ValidateName(*name); err != nil {
		return err
	}
	return nil
}

func (r *Repository) createCommandSetTx(name string, description *string, authorName *string, authorEmail *string, initialCommands []string) (int64, error) {
	trx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = trx.Rollback() }()

	var exists int
	if err := trx.QueryRow("SELECT count(*) FROM command_sets WHERE trim(name) = trim(?)", name).Scan(&exists); err != nil {
		return 0, err
	}
	if exists > 0 {
		return 0, fmt.Errorf("name %q already in use", name)
	}

	res, err := trx.Exec(
		"INSERT INTO command_sets (name, description, author_name, author_email, created_at) VALUES (?, ?, ?, ?, datetime('now'))",
		name, description, authorName, authorEmail,
	)
	if err != nil {
		return 0, fmt.Errorf("insert command_set: %w", err)
	}
	id, _ := res.LastInsertId()

	if err := r.insertInitialCommandsTx(trx, id, initialCommands); err != nil {
		return 0, err
	}
	if err := r.recordVersionTx(trx, id, authorName, authorEmail, description, initialCommands, "create"); err != nil {
		return 0, err
	}
	return id, trx.Commit()
}

func (r *Repository) insertInitialCommandsTx(trx *sql.Tx, id int64, initialCommands []string) error {
	for i, c := range initialCommands {
		if _, err := trx.Exec("INSERT INTO commands (command_set_id, position, command) VALUES (?, ?, ?)", id, i+1, c); err != nil {
			return fmt.Errorf("insert command: %w", err)
		}
	}
	return nil
}

// AddCommand appends a single command to an existing command set.
func (r *Repository) AddCommand(commandSetID int64, position int, cmd string) (int64, error) {
	res, err := r.db.Exec("INSERT INTO commands (command_set_id, position, command) VALUES (?, ?, ?)", commandSetID, position, cmd)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return id, nil
}

// GetCommandSetByName loads a command set along with its commands and tags.
func (r *Repository) GetCommandSetByName(name string) (*CommandSet, error) {
	var cs CommandSet
	err := r.db.QueryRow(
		"SELECT id, name, description, author_name, author_email, created_at, last_run FROM command_sets WHERE name = ?",
		name,
	).Scan(&cs.ID, &cs.Name, &cs.Description, &cs.AuthorName, &cs.AuthorEmail, &cs.CreatedAt, &cs.LastRun)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	rows, err := r.db.Query("SELECT id, command_set_id, position, command FROM commands WHERE command_set_id = ? ORDER BY position ASC", cs.ID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c Command
		_ = rows.Scan(&c.ID, &c.CommandSetID, &c.Position, &c.Command)
		cs.Commands = append(cs.Commands, c)
	}
	if err := r.attachTags(&cs); err != nil {
		return nil, err
	}
	return &cs, nil
}

// ListCommandSets returns all command sets sorted alphabetically by name.
func (r *Repository) ListCommandSets() ([]CommandSet, error) {
	rows, err := r.db.Query("SELECT id, name, description, author_name, author_email, created_at, last_run FROM command_sets ORDER BY name ASC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CommandSet
	for rows.Next() {
		var cs CommandSet
		_ = rows.Scan(&cs.ID, &cs.Name, &cs.Description, &cs.AuthorName, &cs.AuthorEmail, &cs.CreatedAt, &cs.LastRun)
		out = append(out, cs)
	}
	_ = rows.Close()
	for i := range out {
		_ = r.attachTags(&out[i])
	}
	return out, nil
}

// UpdateCommandSet updates metadata and tags for a command set and records an update snapshot.
func (r *Repository) UpdateCommandSet(commandSetID int64, newName string, description *string, authorName *string, authorEmail *string, tags []string) error {
	newName = strings.TrimSpace(newName)
	if err := nameutil.ValidateName(newName); err != nil {
		return err
	}
	trx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = trx.Rollback() }()

	if err := r.ensureNameNotTakenTx(trx, newName, commandSetID); err != nil {
		return err
	}
	cmds, err := r.readCommandsTx(trx, commandSetID)
	if err != nil {
		return err
	}
	if err := r.updateMetadataAndFinalizeTx(trx, commandSetID, newName, description, authorName, authorEmail, tags, cmds); err != nil {
		return err
	}
	return trx.Commit()
}

func (r *Repository) ensureNameNotTakenTx(trx *sql.Tx, newName string, commandSetID int64) error {
	var cnt int
	_ = trx.QueryRow("SELECT count(*) FROM command_sets WHERE trim(name) = trim(?) AND id != ?", newName, commandSetID).Scan(&cnt)
	if cnt > 0 {
		return fmt.Errorf("name %q already in use", newName)
	}
	return nil
}

func (r *Repository) replaceTagsTx(trx *sql.Tx, commandSetID int64, tags []string) error {
	if _, err := trx.Exec("DELETE FROM command_set_tags WHERE command_set_id = ?", commandSetID); err != nil {
		return err
	}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		_, _ = trx.Exec("INSERT OR IGNORE INTO tags (name) VALUES (?)", t)
		var tagID int64
		_ = trx.QueryRow("SELECT id FROM tags WHERE name = ?", t).Scan(&tagID)
		_, _ = trx.Exec("INSERT OR IGNORE INTO command_set_tags (command_set_id, tag_id) VALUES (?, ?)", commandSetID, tagID)
	}
	return nil
}

func (r *Repository) readCommandsTx(trx *sql.Tx, commandSetID int64) ([]string, error) {
	rows, err := trx.Query("SELECT command FROM commands WHERE command_set_id = ? ORDER BY position ASC", commandSetID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var cmds []string
	for rows.Next() {
		var c string
		_ = rows.Scan(&c)
		cmds = append(cmds, c)
	}
	return cmds, nil
}

// UpdateCommandSetAndReplaceCommands atomically updates metadata, tags, and commands.
func (r *Repository) UpdateCommandSetAndReplaceCommands(commandSetID int64, newName string, description *string, authorName *string, authorEmail *string, tags []string, commands []string) error {
	newName = strings.TrimSpace(newName)
	if err := nameutil.ValidateName(newName); err != nil {
		return err
	}
	trx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = trx.Rollback() }()

	if err := r.ensureNameNotTakenTx(trx, newName, commandSetID); err != nil {
		return err
	}
	filtered, err := r.replaceCommandsTx(trx, commandSetID, commands)
	if err != nil {
		return err
	}
	if err := r.updateMetadataAndFinalizeTx(trx, commandSetID, newName, description, authorName, authorEmail, tags, filtered); err != nil {
		return err
	}
	return trx.Commit()
}

func (r *Repository) replaceCommandsTx(trx *sql.Tx, commandSetID int64, commands []string) ([]string, error) {
	if _, err := trx.Exec("DELETE FROM commands WHERE command_set_id = ?", commandSetID); err != nil {
		return nil, err
	}
	var filtered []string
	for _, c := range commands {
		if strings.TrimSpace(c) == "" {
			continue
		}
		filtered = append(filtered, c)
		if _, err := trx.Exec("INSERT INTO commands (command_set_id, position, command) VALUES (?, ?, ?)", commandSetID, len(filtered), c); err != nil {
			return nil, err
		}
	}
	return filtered, nil
}

func (r *Repository) updateMetadataAndFinalizeTx(trx *sql.Tx, commandSetID int64, newName string, description *string, authorName *string, authorEmail *string, tags []string, commands []string) error {
	if _, err := trx.Exec(
		"UPDATE command_sets SET name = ?, description = ?, author_name = ?, author_email = ? WHERE id = ?",
		newName, description, authorName, authorEmail, commandSetID,
	); err != nil {
		return err
	}
	if err := r.replaceTagsTx(trx, commandSetID, tags); err != nil {
		return err
	}
	return r.recordVersionTx(trx, commandSetID, authorName, authorEmail, description, commands, "update")
}

// DeleteCommandSet removes a command set and its related commands, tags, and versions.
func (r *Repository) DeleteCommandSet(name string) error {
	trx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = trx.Rollback() }()

	var id int64
	if err := trx.QueryRow("SELECT id FROM command_sets WHERE name = ?", name).Scan(&id); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	for _, q := range []string{
		"DELETE FROM command_set_tags WHERE command_set_id = ?",
		"DELETE FROM command_set_versions WHERE command_set_id = ?",
		"DELETE FROM commands WHERE command_set_id = ?",
		"DELETE FROM command_sets WHERE id = ?",
	} {
		if _, err := trx.Exec(q, id); err != nil {
			return err
		}
	}
	return trx.Commit()
}

// ReplaceCommands replaces all commands for a command set and records an update version.
func (r *Repository) ReplaceCommands(commandSetID int64, commands []string) error {
	trx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = trx.Rollback() }()

	filtered, err := r.replaceCommandsTx(trx, commandSetID, commands)
	if err != nil {
		return err
	}
	if err := r.recordVersionTx(trx, commandSetID, nil, nil, nil, filtered, "update"); err != nil {
		return err
	}
	return trx.Commit()
}

func (r *Repository) attachTags(cs *CommandSet) error {
	tags, err := r.ListTagsForCommandSet(cs.ID)
	if err != nil {
		return err
	}
	cs.Tags = tags
	return nil
}

// AddTagToCommandSet attaches a tag to a command set (creating the tag if needed).
func (r *Repository) AddTagToCommandSet(commandSetID int64, tag string) error {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return fmt.Errorf("empty tag")
	}
	if _, err := r.db.Exec("INSERT OR IGNORE INTO tags (name) VALUES (?)", tag); err != nil {
		return err
	}
	var tagID int64
	_ = r.db.QueryRow("SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID)
	_, err := r.db.Exec("INSERT OR IGNORE INTO command_set_tags (command_set_id, tag_id) VALUES (?, ?)", commandSetID, tagID)
	return err
}

// RemoveTagFromCommandSet detaches a tag from a command set.
func (r *Repository) RemoveTagFromCommandSet(commandSetID int64, tag string) error {
	var tagID int64
	if err := r.db.QueryRow("SELECT id FROM tags WHERE name = ?", tag).Scan(&tagID); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	_, err := r.db.Exec("DELETE FROM command_set_tags WHERE command_set_id = ? AND tag_id = ?", commandSetID, tagID)
	return err
}

// ListTagsForCommandSet returns sorted tag names attached to a command set.
func (r *Repository) ListTagsForCommandSet(commandSetID int64) ([]string, error) {
	rows, err := r.db.Query(`SELECT t.name FROM tags t
		JOIN command_set_tags cst ON t.id = cst.tag_id
		WHERE cst.command_set_id = ? ORDER BY t.name ASC`, commandSetID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var tags []string
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		tags = append(tags, name)
	}
	return tags, nil
}

// ListCommandSetsByTag returns command sets that have the given tag.
func (r *Repository) ListCommandSetsByTag(tag string) ([]CommandSet, error) {
	rows, err := r.db.Query(`SELECT cs.id, cs.name, cs.description, cs.author_name, cs.author_email, cs.created_at, cs.last_run
		FROM command_sets cs
		JOIN command_set_tags cst ON cs.id = cst.command_set_id
		JOIN tags t ON t.id = cst.tag_id
		WHERE t.name = ? ORDER BY cs.name ASC`, tag)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CommandSet
	for rows.Next() {
		var cs CommandSet
		_ = rows.Scan(&cs.ID, &cs.Name, &cs.Description, &cs.AuthorName, &cs.AuthorEmail, &cs.CreatedAt, &cs.LastRun)
		out = append(out, cs)
	}
	return out, nil
}

// SearchCommandSets performs case-insensitive substring search across names,
// descriptions, commands, and tags.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *Repository) SearchCommandSets(query string) ([]CommandSet, error) {
	q := "%" + likeEscaper.Replace(query) + "%"
	rows, err := r.db.Query(`SELECT DISTINCT cs.id, cs.name, cs.description, cs.author_name, cs.author_email, cs.created_at, cs.last_run
		FROM command_sets cs
		LEFT JOIN commands c ON cs.id = c.command_set_id
		LEFT JOIN command_set_tags cst ON cs.id = cst.command_set_id
		LEFT JOIN tags t ON t.id = cst.tag_id
		WHERE cs.name LIKE ? ESCAPE '\' OR cs.description LIKE ? ESCAPE '\' OR c.command LIKE ? ESCAPE '\' OR t.name LIKE ? ESCAPE '\'
		ORDER BY cs.name ASC`, q, q, q, q)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CommandSet
	for rows.Next() {
		var cs CommandSet
		_ = rows.Scan(&cs.ID, &cs.Name, &cs.Description, &cs.AuthorName, &cs.AuthorEmail, &cs.CreatedAt, &cs.LastRun)
		out = append(out, cs)
	}
	return out, nil
}
