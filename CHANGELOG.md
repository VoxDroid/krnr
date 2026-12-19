# Changelog

All notable changes to **krnr** are documented in this file.

## [2.0.0] - 2026-12-19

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
