// Package security provides command safety checks and secret parameter detection.
package security

import (
	"errors"
	"regexp"
	"strings"
)

var dangerousPatterns = []*regexp.Regexp{
	// Destructive filesystem operations targeting root, home, or wildcards
	regexp.MustCompile(`(?i)\brm\s+((-[a-z]*r[a-z]*f|-[a-z]*f[a-z]*r)|(-[a-z]*r\s+-[a-z]*f|-[a-z]*f\s+-[a-z]*r)|(--recursive\s+--force|--force\s+--recursive))\s+(/|~|\$HOME)`),
	regexp.MustCompile(`(?i)\bmkfs(\.[a-z0-9]+)?\b`),
	regexp.MustCompile(`(?i)\bdd\b[^;&|]*\b(if=|of=/dev/)`),
	// Fork bombs (e.g., :(){ :|:& };:)
	regexp.MustCompile(`:\(\)\s*\{`),
	// Package manager bulk removal
	regexp.MustCompile(`(?i)\bapt-get\s+remove\s+`),
	regexp.MustCompile(`(?i)\byum\s+remove\s+`),
	// Disk/partition wiping & unsafe global permission changes
	regexp.MustCompile(`(?i)\bwipefs\b`),
	regexp.MustCompile(`(?i)\bchmod\s+-R\s+0?777\s+/`),
	// Piped remote script execution (including multi-stage pipes and sudo/env flags)
	regexp.MustCompile(`(?i)\b(curl|wget)\b[^;&]*\|\s*(sudo\s+(-[a-zA-Z]+\s+)*)?((/[a-z0-9/_-]+/)?(env\s+(-[a-zA-Z]+\s+)*)?(sh|bash|zsh))\b`),
}

// CheckAllowed returns nil if the command is allowed to run, or an error
// describing why it is blocked. Checking is conservative and not exhaustive.
func CheckAllowed(command string) error {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return errors.New("empty command")
	}
	for _, re := range dangerousPatterns {
		if re.MatchString(cmd) {
			return errors.New("command appears destructive or unsafe")
		}
	}
	return nil
}

var secretParamNameRe = regexp.MustCompile(`(?i)(pass(word)?|pwd|token|secret|key|credential|api|auth)`)

// IsSecretParamName returns true if a parameter name looks like it holds a secret.
func IsSecretParamName(name string) bool {
	return secretParamNameRe.MatchString(name)
}
