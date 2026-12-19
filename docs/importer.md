# Importer

The importer (`internal/importer`) imports full SQLite databases or individual command sets exported by `krnr export`.

## CLI Usage
- Import a single exported set:
  `krnr import set <file.db> [--on-conflict=rename|skip|overwrite|merge] [--dedupe]`
  - `rename` (default): append a `-import-N` suffix on name collision.
  - `skip`: keep the existing set unchanged on collision.
  - `overwrite`: replace the existing set with the imported set.
  - `merge`: append incoming commands to the existing set (use `--dedupe` to skip exact duplicate commands).
- Import an entire DB:
  `krnr import db <file.db> --overwrite` (replaces the active database file atomically) or `krnr import db <file.db> --on-conflict=merge --dedupe` (imports sets using the chosen conflict policy).

## Exported API (`internal/importer`)
- `type ImportOptions struct { OnConflict string; Dedupe bool }`
- `ImportDatabase(srcPath string, overwrite bool, opts ImportOptions) error`
- `ImportCommandSet(srcPath string, opts ImportOptions) error`
