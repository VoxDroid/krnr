# Database (SQLite)

`krnr` uses a single embedded SQLite database (`modernc.org/sqlite`, zero CGO) in WAL mode to store global command sets, commands, tags, and version history.

## Location

- Windows: `%USERPROFILE%\.krnr\krnr.db`
- Linux/macOS: `~/.krnr/krnr.db`

The path is resolved by `internal/config/paths.go` and can be overridden with `KRNR_HOME` or `KRNR_DB`.

## Schema

See `internal/db/schema.sql` for the canonical schema. Key tables:

- `command_sets` — metadata about named workflows (name, description, author, timestamps)
- `commands` — ordered commands within a command set
- `tags` and `command_set_tags` — tagging support
- `command_set_versions` — version history snapshots (`create`, `update`, `rollback`, `delete`)

## Migrations

Migrations are applied at startup by `internal/db.ApplyMigrations(conn *sql.DB) error` (the base schema is embedded via `go:embed`, and `ApplyMigrations` dynamically adds `author_name`/`author_email` columns and enforces trimmed-name uniqueness triggers and indexes).

To run tests that exercise DB creation and migrations:

```bash
go test ./internal/db -v
```
