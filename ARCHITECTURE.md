# krnr v2.0.0 Technical Architecture

This document describes the internal architecture, data model, finite-state TUI design, execution pipeline, and security invariants of **krnr v2.0.0**.

## 1. Layered Package Layout

krnr preserves a zero-CGO Go 1.25.5 stack (`cobra`, `bubbletea`, `bubbles`, `lipgloss`, `modernc.org/sqlite`) organized into four strict layers:

| Layer | Packages | Responsibilities |
| :--- | :--- | :--- |
| **Entrypoint & CLI** | `.` (`main.go`), `cmd/` | Cobra command routing (18 commands), flag parsing, confirmation prompts, `withRepo` DB lifecycle wrapper. |
| **Terminal UI** | `cmd/tui/ui/` | 10-mode finite-state Bubble Tea workbench (`theme.go`, `state.go`, `app.go`, `views.go`), Lip Gloss Carbon Amber & High Contrast themes, keyboard routing. |
| **Application Model & Adapters** | `internal/tui/model`, `internal/tui/adapters` | Framework-agnostic `UIModel` (mutex-serialized writes), adapter interfaces decoupling presentation from SQLite, streaming command runner with mutex-protected stdin piping. |
| **Core Domain & Storage** | `internal/db`, `internal/registry`, `internal/executor`, `internal/security`, `internal/exporter`, `internal/importer`, `internal/install`, `internal/recorder`, `internal/tui/sanitize`, `internal/user`, `internal/config`, `internal/nameutil`, `internal/utils`, `internal/release`, `internal/version` | SQLite WAL initialization (`PRAGMA foreign_keys = ON`), versioned CRUD + tags, safe shell execution, ANSI/OSC stream sanitizer, atomic JSON profile persistence, portable export/import, binary self-installer. |

## 2. SQLite Data Model & Invariants

Persistent state resides in `${KRNR_HOME}` (default `~/.krnr`, created with `0700` permissions) across `krnr.db` (overridable via `KRNR_DB`) and optional `whoami.json`:

- **`command_sets`**: Primary table (`id`, unique `name`, `description`, `author_name`, `author_email`, `created_at`, `last_run`).
- **`commands`**: Ordered command lines (`id`, `command_set_id` FK, `position`, `command`).
- **`tags`** and **`command_set_tags`**: Normalized many-to-many tagging (`ListCommandSets` eagerly attaches tags after closing the primary cursor to avoid nested reader locks).
- **`command_set_versions`**: Immutable snapshot log (`version`, `operation` in `create|update|rollback`, `commands` JSON array, `author_name`, `author_email`, `description`, `created_at`).

### Integrity Guarantees

1. `PRAGMA foreign_keys = ON` and `PRAGMA journal_mode = WAL` are enforced on every connection opened by `internal/db.InitDB()`.
2. `DeleteCommandSet` removes dependent `commands`, `command_set_tags`, and `command_set_versions` inside a single transaction before deleting the parent `command_sets` row.
3. `UpdateCommandSetAndReplaceCommands` updates metadata, tags, and commands atomically and records exactly one `update` version snapshot.
4. `exporter.ExportDatabase` runs a WAL checkpoint before copying and fsyncs the target file; `importer.ImportDatabase` validates the 16-byte SQLite header (`SQLite format 3\0`) before replacing the active database.

## 3. Finite-State TUI Machine (`cmd/tui/ui`)

The v2.0.0 TUI eliminates overlapping boolean modal flags in favor of a single `ScreenMode` enum:

```text
ModeBrowse <---> ModeFilter (live fuzzy + #tag search)
    |
    +---> ModeEditor (create / atomic edit with inline validation)
    +---> ModeParams (auto-triggered when {{param}} tokens exist) ---> ModeRun (live streaming + stdin)
    +---> ModeVersions (version history drawer) ---> ModeConfirm (rollback / delete version)
    +---> ModeMenu (Actions palette) ---> ModeMenuInput ---> ModeConfirm (DB overwrite / uninstall)
    +---> ModeConfirm (delete command set)
    +---> ModeHelp (keyboard shortcut reference)
```

Every destructive or high-impact operation (`DeleteSet`, `RollbackVersion`, `DeleteVersion`, `ImportDBOverwrite`, `Uninstall`) routes through `ModeConfirm` and requires explicit `y`/`Enter` confirmation.

## 4. Security & Sanitization Pipeline

1. **Name & Command Validation**: Rejects invalid UTF-8 and NUL bytes; `nameutil.SanitizeName` strips invisible zero-width copy/paste characters (`U+200B..U+200D`, `U+FEFF`).
2. **Destructive Pattern Guard (`internal/security`)**: Blocks `rm -rf /`, `rm -fr /`, `rm -rf ~`, `chmod -R 777 /`, `mkfs.*`, `dd ... if=... / of=/dev/*, apt-get remove, yum remove, wipefs`, `curl ... | bash`, `wget ... | sh`, and fork bombs unless explicitly bypassed via CLI `--force`.
3. **Terminal Escape Sanitizer (`internal/tui/sanitize` + `executor_adapter.go`)**: Buffers split CSI, OSC (both BEL `\x07` and ST `\x1b\\`), and DCS sequences across read chunks with a 1024-byte carry cap and 256-space cursor expansion cap to prevent OOM or terminal hijacking.
4. **Atomic Profile Storage (`internal/user`)**: Writes `whoami.json` via temporary file, `0600` mode, and atomic rename.

## 5. Verification & Coverage Architecture

- Every statement-bearing package (20/20) is tested with `go test -race -covermode=atomic -coverprofile=coverage.out ./...` at **100.0% statement coverage**.
- `scripts/cov2lcov.py` converts Go's atomic coverprofile into standard `coverage.lcov` and enforces `--min-pct 100.0` in CI.
