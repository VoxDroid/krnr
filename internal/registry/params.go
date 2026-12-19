package registry

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var paramRe = regexp.MustCompile(`{{\s*([a-zA-Z0-9_.-]+)\s*}}`)

// FindParams returns a unique list of parameter names referenced in s in order of appearance.
func FindParams(s string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range paramRe.FindAllStringSubmatch(s, -1) {
		name := m[1]
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// ApplyParams replaces parameter placeholders in s using values from params.
// If any parameters are missing, an error listing them in sorted order is returned.
func ApplyParams(s string, params map[string]string) (string, error) {
	missingSet := map[string]bool{}
	result := paramRe.ReplaceAllStringFunc(s, func(match string) string {
		name := paramRe.FindStringSubmatch(match)[1]
		if v, ok := params[name]; ok {
			return v
		}
		missingSet[name] = true
		return match
	})
	if len(missingSet) > 0 {
		keys := make([]string, 0, len(missingSet))
		for k := range missingSet {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return result, fmt.Errorf("missing parameters: %s", strings.Join(keys, ", "))
	}
	return result, nil
}
