# Execution Engine

The execution engine (`internal/executor`) provides an OS-aware `Executor` implementing the `Runner` interface to run shell commands safely and stream output live.

## Key Behavior
- Uses `cmd /C <cmd>` on Windows by default and `bash -c <cmd>` on Unix-like systems.
- Setting `Shell` to `pwsh` or `powershell` invokes `<shell> -NoProfile -NonInteractive -Command <cmd>`.
- Supports `DryRun` (logs `[dry-run]` without executing), `Verbose` (logs `[exec]` command invocation), and `Force` (bypasses `security.CheckAllowed`).
- Streams `stdout` and `stderr` directly to the caller-provided `io.Writer`s and passes `stdin` directly to the child process.

## Exported API (`internal/executor`)
- `type Runner interface { Execute(ctx context.Context, command, cwd string, stdin io.Reader, stdout, stderr io.Writer) error }`
- `type Executor struct { DryRun bool; Verbose bool; Shell string; Force bool }`
- `New(dry, verbose bool) Runner` — creates a configured `Executor`
- `Sanitize(s string) string` — strips invisible Unicode format (`Cf`) and control characters (preserving `	`, `
`, ``) and trims whitespace
- `ValidateCommand(s string) error` — rejects empty commands, NUL bytes, and invalid UTF-8
