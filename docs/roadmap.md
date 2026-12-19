# Roadmap

This roadmap summarizes completed milestones and future directions for `krnr`.

## Shipped (v1.x – v2.0.0)
- **Core CLI & SQLite Registry**: `save`, `run`, `list`, `describe`, `edit`, `delete`, `record`, `search`, `tag`, `whoami`, `export`, `import`, `history`, `rollback`, `install`, `uninstall`, and `status` backed by zero-CGO SQLite (`modernc.org/sqlite`) in WAL mode.
- **Safety & Parameters**: `{{param}}` substitution (including `env:VAR`), dangerous-command detection and confirmation (`--force`, `--suppress-danger-warning`), sensitive-value redaction, and hybrid PTY support.
- **Versioning**: `command_set_versions` snapshots with `history` and `rollback`.
- **Interactive TUI (`v2.0.0`)**: 10-mode Bubble Tea + Lip Gloss terminal UI (`krnr tui`) reusing CLI internals via `internal/tui/adapters`, full-viewport responsive layout, themes, and ANSI output sanitization.
- **Quality Gates**: 100.00% line/branch/region/function LCOV coverage across all packages, `-race` testing, `gofmt -s`, `go vet`, and `gocyclo <= 15` in CI.

## Future Ideas
- Remote registries and shareable command-set bundles.
- Editor integrations (VS Code extension or companion tooling).
- Opt-in local run statistics and timing insights.

Contributions are welcome — see [CONTRIBUTING.md](../CONTRIBUTING.md) for guidelines.
