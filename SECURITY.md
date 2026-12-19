# Security Policy

## Supported Versions

| Version | Supported |
| :--- | :--- |
| 2.x | Yes |
| < 2.0 | No (upgrade to v2.0.0+) |

## Security Design

krnr executes local shell commands stored in your personal SQLite registry. Built-in defenses include:

- Static blocking of high-risk shell patterns (`rm -rf /`, `rm -fr /`, `rm -rf ~`, `chmod -R 777 /`, `mkfs`, `dd` (`if=`/`of=/dev/`), `apt-get remove`, `yum remove`, `wipefs`, `curl|bash`, `wget|sh`, fork bombs) unless explicitly bypassed with `--force`.
- Strict `0700` permissions on the data directory and atomic `0600` writes for `whoami.json`.
- SQLite header verification before full database overwrite imports.
- Streaming ANSI/CSI/OSC/DCS escape sanitization with bounded memory caps in the TUI runner.

## Reporting a Vulnerability

Please report security issues privately via [GitHub Security Advisories](https://github.com/VoxDroid/krnr/security/advisories/new) rather than opening a public issue. Include reproduction steps, OS/shell details, and krnr version output (`krnr version`).
