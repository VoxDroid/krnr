# Exporter

The exporter (`internal/exporter`) exports the active SQLite database or individual command sets to a portable SQLite file.

## Exported API
- `ExportDatabase(dstPath string) error` — runs a WAL checkpoint and atomically writes a copy of the active database file to `dstPath`.
- `ExportCommandSet(srcDB *sql.DB, name string, dstPath string) error` — writes a standalone SQLite database containing the named command set, its ordered commands, author metadata (`author_name`, `author_email`), and tags.

## CLI Usage
- Export whole DB: `krnr export db [--dst path/to/file.db]` (when `--dst` is omitted, writes `./krnr-YYYY-MM-DD.db`).
- Export a single set: `krnr export set <name> [--dst path/to/file.db]` (when `--dst` is omitted, writes `./<basename>.db`, falling back to `export.db` for `.`, `..`, or `/`).
