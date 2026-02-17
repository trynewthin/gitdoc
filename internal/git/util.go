package git

import (
	"fmt"
	"strings"
)

// Helper functions used across git package

func splitByPrefix(s, prefix string) []string {
	var result []string
	for len(s) > 0 {
		idx := strings.Index(s[1:], prefix)
		if idx == -1 {
			result = append(result, s)
			break
		}
		result = append(result, s[:idx+1])
		s = s[idx+1:]
	}
	return result
}

func splitFirstN(s, sep string, n int) []string {
	return strings.SplitN(s, sep, n)
}

func splitByString(s, sep string) []string {
	return strings.Split(s, sep)
}

func containsLine(text, substr string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, substr) {
			return true
		}
	}
	return false
}

func extractDiffPath(header string) string {
	// "diff --git a/path b/path" -> "path"
	// or "a/some/file.go b/some/file.go"
	header = strings.TrimPrefix(header, "diff --git ")
	parts := strings.SplitN(header, " ", 2)
	if len(parts) == 2 {
		path := parts[1]
		path = strings.TrimPrefix(path, "b/")
		return path
	}
	return header
}

func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

// Ensure fmt is used (required by log.go)
var _ = fmt.Sprintf
