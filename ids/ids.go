// Package ids normalizes identifiers supplied by batch-import callers.
package ids

import "strings"

// Normalize returns nonempty distinct identifiers in first-seen order.
func Normalize(input []string) []string {
	out := make([]string, 0, len(input))
	seen := make(map[string]bool)
	for _, id := range input {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}
