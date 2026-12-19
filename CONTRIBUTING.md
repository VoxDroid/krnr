# Contributing to krnr

Contributions to **krnr** are welcome. All changes must preserve the zero-CGO Go tech stack and meet the repository's 100% coverage and signing standards.

## Development Prerequisites

- Go **1.25.5** or newer
- Python 3 (for LCOV conversion via `scripts/cov2lcov.py`)
- Optional: Blender 3.4+ (only when modifying `scripts/render_icon_blender.py`)
- GPG signing configured for commits (`git commit -S`)

## Workflow

1. Fork the repository and create a descriptive feature branch from `main`.
2. Make focused changes with clear, idiomatic Go code.
3. Run the full verification suite locally before opening a pull request:

```bash
go vet ./...
go test -race -covermode=atomic -coverprofile=coverage.out ./...
python3 scripts/cov2lcov.py coverage.out coverage.lcov --min-pct 100.0
```

4. If you modify `docs/`, verify JavaScript syntax with `node --check docs/app.js`.
5. Commit with a GPG signature (`git commit -S -m "feat: ..."`), push your branch, and open a pull request against `main`.

## Standards

- **100.0% Go statement coverage** and **100.00% LCOV line coverage** are mandatory in CI.
- **No CGO dependencies**: Keep SQLite pure-Go via `modernc.org/sqlite`.
- **Confirmed destructive actions**: Any new destructive CLI or TUI action must require confirmation unless an explicit `--yes`/`--force` flag is passed.
