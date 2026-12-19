# Installing `krnr`

## Pre-built Binaries
Download the latest release binary and `checksums.txt` from [GitHub Releases](https://github.com/VoxDroid/krnr/releases). Release artifacts are built automatically on version tags (`v*`) by `.github/workflows/release.yml` with `CGO_ENABLED=0 go build -trimpath` for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64`.

## Self-Install Command (`krnr install`)
Once you have a `krnr` binary, you can install it to a standard location:

```bash
krnr install --user --add-to-path   # default user location
krnr install --dry-run              # preview planned actions without modifying disk
krnr install --system               # install to system bin (requires elevated privileges)
krnr status                         # inspect current install status
krnr uninstall                      # remove installed binary and PATH entry
```

### Default Target Locations (`internal/install/install.go`)
- **Linux / macOS (`--user` / `-u`)**: `~/.local/bin/krnr`
- **Linux / macOS (`--system`)**: `/usr/local/bin/krnr`
- **Windows (`--user` / `-u`)**: `%USERPROFILE%\AppData\Local\Programs\krnr\krnr.exe`
- **Windows (`--system`)**: `%ProgramFiles%\krnr\krnr.exe`

### Metadata & PATH Notes
- Install metadata is recorded in `~/.krnr/install.json` (respecting `KRNR_HOME`).
- On Unix-like systems, `--add-to-path` appends a single `export PATH='<dir>':"$PATH" # krnr` line to `~/.profile` (rejecting control characters in `<dir>`). `krnr uninstall` removes only `krnr`-managed `export PATH=... # krnr` lines.
- On Windows, `--add-to-path` is currently skipped by `ExecuteInstall`; add `%USERPROFILE%\AppData\Local\Programs\krnr` to your User `PATH` manually or use the Windows packaging templates under `packaging/windows/`.
- Flags: `install` supports `-u/--user`, `--system`, `--path`, `--add-to-path`, `--force`, `-n/--dry-run`, `--check`, `--yes`; `uninstall` supports `-n/--dry-run`, `--yes`, `--verbose`.
