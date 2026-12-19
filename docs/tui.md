# Interactive Terminal UI (`krnr tui`)

`krnr tui` provides a 10-mode interactive Bubble Tea + Lip Gloss terminal workbench (`cmd/tui.go`, `cmd/tui/ui/`) that reuses CLI internals through thin adapters in `internal/tui/adapters/`.

## Modes & Keybindings
- **Browse / Filter**: `j`/`k` or `↑`/`↓` navigate, `/` filter, `Enter` run selected set (prompts for `{{param}}` values if present), `n` new set, `e` open in-TUI modal editor, `d` delete (with confirmation), `v` version history & rollback, `m` actions palette (export, import, install/uninstall/status, reload), `t` toggle `amber` / `high-contrast` theme, `R` reload registry, `?` help, `q` quit.
- **Flags**: `krnr tui --theme amber|high-contrast`.
- **Layout**: Full-viewport responsive split-pane browse view (`COMMAND SETS` + `INSPECTOR`) and centered modals with a bottom-pinned status/keybinding footer.

## Adapter Interfaces (`internal/tui/adapters/adapters.go`)
- `RegistryAdapter`: `ListCommandSets`, `GetCommandSet`, `GetCommands`, `SaveCommandSet`, `DeleteCommandSet`, `ReplaceCommands`, `UpdateCommandSet`, `UpdateCommandSetAndReplaceCommands`, `ListVersionsByName`, `ApplyVersionByName`, `DeleteVersionByName` (all take `ctx context.Context` and `CommandSetSummary`).
- `ExecutorAdapter`: `Run(ctx context.Context, name string, commands []string) (RunHandle, error)`.
- `ImportExportAdapter`: `Export(ctx, name, dest) error`, `ImportSet(ctx, src, policy, dedupe) error`, `ImportDB(ctx, src, overwrite) error`.
- `InstallerAdapter`: `Install(ctx, opts install.Options) ([]string, error)`, `Uninstall(ctx) ([]string, error)`.

## Output Sanitization (`internal/tui/sanitize`)
All streamed run output and announced command headers pass through `sanitize.RunOutput`:
- Strips invalid UTF-8 / raw 8-bit C1 bytes, OSC/DCS/APC/PM/SOS sequences (terminated and unterminated), non-SGR CSI sequences, lone ESC, and raw C0/C1/DEL control bytes.
- Preserves strict 7-bit SGR color codes (`\x1b\[[0-9;:]*m`) and caps cursor-forward expansion at 256 spaces.

## Testing & CI
Headless Bubble Tea layout matrix tests (`cmd/tui/ui/layout_matrix_test.go`) and unit tests run on every PR in `.github/workflows/ci.yml` with `-race` and 100.0% coverage enforcement.
