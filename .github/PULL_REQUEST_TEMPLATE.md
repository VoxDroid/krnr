## Summary

- Describe the change and why it is needed.

## Verification Checklist

- [ ] `go vet ./...` passes with zero warnings
- [ ] `go test -race -covermode=atomic -coverprofile=coverage.out ./...` passes with **100.0%** statement coverage
- [ ] `python3 scripts/cov2lcov.py coverage.out coverage.lcov --min-pct 100.0` passes at **100.00%** LCOV
- [ ] Commits are GPG-signed (`git commit -S`)
- [ ] Documentation and `docs/` updated if CLI/TUI behavior changed
