# Changelog

All notable changes to **krnr** are documented in this file.

## [2.0.0]

### Hardening & Quality Audit
- **Responsive TUI Layout (`cmd/tui/ui`)**: Fixed right-edge footer overflow and truncation across all 10 screen modes and terminal widths (`60x20` to `160x45`) with dynamic width/height budgeting and viewport scrolling.
- **Go Report Card A+ (100%)**: Refactored cyclomatic complexity so every function across production and test code is `gocyclo <= 15`, added missing doc comments, and enforced `gofmt -s` and `gocyclo` in CI.
- **100.00% Line, Branch, Region & Function Coverage**: Upgraded `scripts/cov2lcov.py` to emit and enforce 100.00% across `LF/LH`, `BRF/BRH`, basic-block regions, and `FNF/FNH`.
- **CLI, Persistence & Sanitizer Hardening**: Fixed `--system` flag precedence, SQLite 16-byte header validation before open, C1/C0 ANSI sanitization, non-blocking `Cancel()` stream shutdown, and POSIX-safe PATH quoting.
- **2D Outlined Icon & Anti-AI-Slop Visuals**: Replaced the 3D Blender icon with a crisp 2D outlined vector icon, redesigned the 1280x640 social preview, regenerated all screenshots/GIFs, and upgraded GitHub Pages with real `CheckAllowed` validation, 23 commands, mobile nav, and ARIA tablist accessibility.
 - 2026-12-19

### Added
- **Rebuilt 10-Mode Finite-State Bubble Tea TUI (`cmd/tui/ui`)**: Two-pane Carbon Amber and High Contrast workbench with live fuzzy/`#tag` filtering, atomic create/edit modal, automatic `{{param}}` prompting, live streaming console with stdin piping, version history drawer, Actions palette, and universal confirmation modals.
- **Headless Blender 3D Project Icon**: Reproducible Cycles 3D machined icon (`scripts/render_icon_blender.py` -> `assets/logo/logo.png`, `assets/logo/logo.svg`).
- **Comprehensive GitHub Pages Documentation (`docs/`)**: Interactive Command & Parameter Lab, searchable 18-command CLI reference, TUI screenshot & GIF gallery, setup matrix, SVG technical architecture, and light/dark theme switcher.
- **100.00% Go & LCOV Coverage Gate**: `scripts/cov2lcov.py` and `.github/workflows/ci.yml` enforcing 100.0% Go statement coverage and 100.00% LCOV line coverage with `-race` and `go vet`.
- **1280x640 Social Preview & Updated Media**: Borderless high-readability social preview (`assets/social_preview.png`), four v2.0.0 TUI screenshots, and updated TUI/CLI animated GIFs.
- **Repository Hygiene & Governance**: `ARCHITECTURE.md`, `CONTRIBUTING.md`, `SECURITY.md`, `SUPPORT.md`, `CODE_OF_CONDUCT.md`, `.editorconfig`, `.github/dependabot.yml`, issue/PR templates, and cross-platform release workflow.

### Changed
- Streamlined all 18 Cobra CLI commands in `cmd/` behind a unified `withRepo` lifecycle helper and added `krnr tui --theme amber|high-contrast`.
- Hardened `internal/config` and `internal/db` directory creation to `0700` and enabled `PRAGMA foreign_keys = ON`.
- Upgraded `internal/user.SetProfile` to atomic temp-file + `0600` + rename persistence.
- Upgraded `internal/utils.OpenEditor` to parse multi-token `$EDITOR` commands (e.g. `code --wait`) via `shellquote.Split`.
- Upgraded `internal/exporter` and `internal/importer` for full authorship/tag parity, WAL checkpointing, and SQLite header verification before overwrite.
- Rebuilt `internal/install` cleanly without dead platform stubs and fixed `internal/release` SHA-256 checksum utilities.
- Bumped `internal/version` to `v2.0.0` with `Commit`, `BuildDate`, and `Info()`.

### Fixed
- Fixed orphaned `command_set_tags` and `command_set_versions` foreign-key violation in `registry.DeleteCommandSet`.
- Fixed missing tag attachment in `registry.ListCommandSets`.
- Fixed `model.Save` UTF-8 validation order before sanitization.
- Fixed race condition on `runHandleImpl.stdin` in `internal/tui/adapters/executor_adapter.go` using a `sync.Mutex`.
- Fixed `--force` override propagation into `executor.Executor`.
- Fixed unconfirmed destructive actions in the TUI (delete set, rollback version, delete version, overwrite DB, uninstall).
- Fixed ST-terminated OSC escape sequences and bounded cursor-space expansion in `internal/tui/sanitize`.

## [1.2.9] - Prior Release
- Legacy CLI and initial Bubble Tea TUI implementation.
