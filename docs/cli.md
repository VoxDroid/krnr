# CLI Reference

`krnr` exposes 18 top-level (23 runnable) Cobra commands backed by `~/.krnr/krnr.db` (override with `KRNR_HOME` or `KRNR_DB`).

## Creating & Recording Command Sets
- `krnr save <name> -c "<cmd>" [-c "<cmd2>"] [-d "<desc>"] [-a "<author>"] [-e "<email>"] [-t "<tag1,tag2>"]`
  Saves a new named command set. Duplicate names return an error.
- `krnr record <name> [-d "<desc>"]`
  Interactively records commands from stdin until EOF, `:end`, `:save`, `:quit`, or `^Z`. Duplicate names return an error.

## Browsing & Managing Sets
- `krnr list [--tag <tag>] [--filter <text>] [--fuzzy]`
  Lists saved command sets. `--filter` matches across set names, descriptions, and tags.
- `krnr describe <name>`
  Prints metadata, tags, and numbered commands for `<name>`.
- `krnr edit <name> [-c "<cmd>"] [-d "<desc>"] [--rename <new-name>]`
  Replaces commands via `-c` flags or opens `$EDITOR` when `-c` is omitted (`#` comment lines are skipped in interactive editor mode).
- `krnr delete <name> [--yes]`
  Deletes `<name>` and its commands/version history.
- `krnr tag add <name> <tag>` / `krnr tag remove <name> <tag>`
  Adds or removes a tag on `<name>`.

## Running Command Sets
- `krnr run <name> [--param key=value]... [--dry-run] [--confirm] [--verbose] [--shell <shell>] [--force] [--suppress-command] [--show-stderr]`
  - `--param key=value` (repeatable, no `-p` short flag): substitutes `{{key}}` placeholders. Use `--param token=env:MY_TOKEN` to read from environment variable `MY_TOKEN`.
  - Pre-flight safety checks validate all resolved commands via `internal/security.CheckAllowed` before confirmation or execution unless `--force` is passed.
  - `--shell`: defaults to `bash` on Unix (`bash -c`) and `cmd` on Windows (`cmd /C`). Passing `pwsh` or `powershell` invokes `<shell> -NoProfile -NonInteractive -Command <cmd>`.
  - `--show-stderr`: forwards child `stderr` (otherwise discarded by default). `--suppress-command` hides `-> <cmd>` headers.

## Version History & Rollback
- `krnr history <name>` — prints saved versions (`v<N>  [<op>]  <timestamp>  (<M> commands)`).
- `krnr rollback <name> --version <N>` — restores commands from version `N` and records a new `rollback` snapshot.

## Export & Import
- `krnr export db [--dst <path>]` — exports the full SQLite database (default: `./krnr-YYYY-MM-DD.db`).
- `krnr export set <name> [--dst <path>]` — exports a single command set with tags and author metadata (default: `./<basename>.db`).
- `krnr import set <file.db> [--on-conflict=rename|skip|overwrite|merge] [--dedupe]` — imports command sets from a SQLite file.
- `krnr import db <file.db> [--overwrite] [--on-conflict=rename|skip|overwrite|merge] [--dedupe]` — replaces or merges into the active database.

## Identity, Installation, TUI & Version
- `krnr whoami` / `krnr whoami set --name "<name>" [--email "<email>"]` / `krnr whoami clear`
- `krnr install [-u|--user] [--system] [--path <dir>] [--add-to-path] [--force] [-n|--dry-run] [--check]`
- `krnr uninstall [-n|--dry-run] [--yes] [--verbose]`
- `krnr status` — prints resolved DB path and installation status.
- `krnr tui [--theme amber|high-contrast]` — launches the interactive 10-mode TUI (`j`/`k` move, `Enter` run, `/` filter, `n` new, `e` edit, `d` delete, `v` versions, `m` menu, `t` theme, `R` reload, `?` help, `q` quit).
- `krnr version` — prints version, commit hash, and build timestamp.
