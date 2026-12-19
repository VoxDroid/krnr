# Roadmap

This roadmap summarizes shipped milestones and future directions for `krnr`.

## Shipped (v1.x – v2.0.0)
- **Core CLI & SQLite Registry**: 18 top-level (23 runnable) Cobra commands (`save`, `record`, `run`, `list`, `describe`, `edit`, `delete`, `tag`, `history`, `rollback`, `whoami`, `export`, `import`, `install`, `uninstall`, `status`, `tui`, `version`) backed by zero-CGO SQLite (`modernc.org/sqlite`) in WAL mode.
- **Safety & Parameters**: `{{param}}` substitution (including `env:VAR`), pre-flight dangerous-command detection (`--force` to override), and `--dry-run` / `--confirm` / `--show-stderr` controls.
- **Versioning**: `command_set_versions` snapshots with `history` and `rollback`.
- **Interactive TUI (`v2.0.0`)**: 10-mode Bubble Tea + Lip Gloss terminal UI (`krnr tui`) reusing CLI internals via `internal/tui/adapters`, full-viewport centered modals with bottom-pinned footer, amber and high-contrast themes, and strict ANSI/C1 output sanitization.
- **Quality Gates**: 100.0% Go statement-block and function coverage (100.00% LCOV gate), `-race` testing, `gofmt -s`, `go vet`, and `gocyclo <= 15` in CI.

## Future Ideas
- Sensitive parameter value redaction in CLI/TUI execution logs (leveraging `internal/security.IsSecretParamName`).
- Remote registries and shareable command-set bundles.
- Editor integrations and opt-in local run timing insights.

Contributions are welcome — see [CONTRIBUTING.md](../CONTRIBUTING.md) for guidelines.
