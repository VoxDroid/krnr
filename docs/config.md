# Configuration & Paths

`krnr` stores data in a dot-directory by default and exposes environment variables to customize behavior.

## Defaults
- Data directory: `~/.krnr` (Windows, Linux, macOS)
- Database file: `~/.krnr/krnr.db`

## Environment Overrides
- `KRNR_HOME` — set the data directory to an explicit path (trimmed and cleaned)
- `KRNR_DB` — set the full path to the SQLite DB file (overrides `KRNR_HOME`)

## Exported Functions (`internal/config`)
- `DataDir() (string, error)` — returns the resolved data directory
- `EnsureDataDir() (string, error)` — creates the data directory (`0700`) if it does not exist
- `DBPath() (string, error)` — returns the resolved SQLite DB path
- `DefaultShellHint() string` — returns the platform default shell hint (`cmd` on Windows, `bash` on Unix)
