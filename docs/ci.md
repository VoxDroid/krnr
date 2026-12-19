# CI and Quality Gates

This document describes the automated CI checks and local quality tools for `krnr`.

## GitHub Actions CI (`.github/workflows/ci.yml`)

Every push and pull request targeting `main` runs two workflow jobs:

1. **Go 1.25.5 (Race + 100% LCOV + Report Card)** on `ubuntu-latest`:
   - `gofmt -s -l .` — enforces canonical formatting with `-s` simplifications.
   - `go vet ./...` — runs static analysis across all packages.
   - `gocyclo -over 15 .` — enforces cyclomatic complexity <= 15 on every function.
   - `go test -race -count=1 -covermode=atomic -coverprofile=coverage.out ./...` — runs the full test suite with the race detector enabled.
   - `go tool cover -func=coverage.out` — enforces **100.0%** statement coverage across all packages.
   - `python3 scripts/cov2lcov.py coverage.out coverage.lcov --min-pct 100.0` — enforces **100.00%** line, branch, region, and function LCOV coverage and uploads `coverage-lcov` as a build artifact.

2. **Build & Test Matrix** on `ubuntu-latest`, `macos-latest`, and `windows-latest`:
   - Runs `go vet ./...`.
   - Builds a zero-CGO binary (`CGO_ENABLED=0 go build -trimpath`).
   - Runs `go test -count=1 ./...`.

## Local Linting & Formatting

Use the `Makefile` targets to run the same checks locally:

```bash
make fmt        # gofmt -s -w .
make lint       # gofmt -s check, go vet, gocyclo -over 15
make test       # go test -race -count=1 ./...
make coverage   # race-enabled tests + 100.00% LCOV gate
```

For optional `golangci-lint` runs, `scripts/lint.sh` attempts a local `golangci-lint` binary first and falls back to Docker if a Go export-data mismatch is encountered.
