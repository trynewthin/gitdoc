package git

import (
	"fmt"
	"strings"
)

// StatusEntry represents a single file status.
type StatusEntry struct {
	Staging string // status in staging area
	Working string // status in working tree
	Path    string
	OldPath string // for renames
}

// StatusResult holds the full status output.
type StatusResult struct {
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Entries  []StatusEntry
}

// Status retrieves git status in a structured format.
func Status(dir string) (*StatusResult, error) {
	// Use porcelain v2 for machine-readable output
	output, err := Run(dir, "status", "--porcelain=v2", "--branch", "-z")
	if err != nil {
		return nil, err
	}

	return parseStatusOutput(output)
}

func parseStatusOutput(output string) (*StatusResult, error) {
	result := &StatusResult{}
	if output == "" {
		return result, nil
	}

	// porcelain v2 with -z uses NUL as separator
	entries := strings.Split(output, "\x00")

	for i := 0; i < len(entries); i++ {
		entry := entries[i]
		if entry == "" {
			continue
		}

		if strings.HasPrefix(entry, "# branch.oid") {
			// skip oid
			continue
		}
		if strings.HasPrefix(entry, "# branch.head") {
			parts := strings.SplitN(entry, " ", 3)
			if len(parts) >= 3 {
				result.Branch = parts[2]
			}
			continue
		}
		if strings.HasPrefix(entry, "# branch.upstream") {
			parts := strings.SplitN(entry, " ", 3)
			if len(parts) >= 3 {
				result.Upstream = parts[2]
			}
			continue
		}
		if strings.HasPrefix(entry, "# branch.ab") {
			parts := strings.SplitN(entry, " ", 4)
			if len(parts) >= 4 {
				fmt.Sscanf(parts[2], "+%d", &result.Ahead)
				fmt.Sscanf(parts[3], "-%d", &result.Behind)
			}
			continue
		}
		if strings.HasPrefix(entry, "#") {
			continue // skip other header lines
		}

		// Regular entries
		if strings.HasPrefix(entry, "1 ") || strings.HasPrefix(entry, "2 ") {
			se := parseStatusEntry(entry)
			// For rename entries (type 2), the next NUL-segment is the original path
			if strings.HasPrefix(entry, "2 ") && i+1 < len(entries) {
				i++
				se.OldPath = entries[i]
			}
			result.Entries = append(result.Entries, se)
		} else if strings.HasPrefix(entry, "? ") {
			// Untracked
			result.Entries = append(result.Entries, StatusEntry{
				Staging: "?",
				Working: "?",
				Path:    entry[2:],
			})
		} else if strings.HasPrefix(entry, "! ") {
			// Ignored
			result.Entries = append(result.Entries, StatusEntry{
				Staging: "!",
				Working: "!",
				Path:    entry[2:],
			})
		}
	}

	return result, nil
}

func parseStatusEntry(line string) StatusEntry {
	// Format: "1 XY sub mH mI mW hH hI path"
	// or:     "2 XY sub mH mI mW hH hI X### path"
	parts := strings.SplitN(line, " ", 9)
	se := StatusEntry{}

	if len(parts) >= 2 {
		xy := parts[1]
		if len(xy) >= 2 {
			se.Staging = string(xy[0])
			se.Working = string(xy[1])
		}
	}

	// Path is the last field
	if strings.HasPrefix(line, "1 ") && len(parts) >= 9 {
		se.Path = parts[8]
	} else if strings.HasPrefix(line, "2 ") && len(parts) >= 9 {
		// For type 2 (rename/copy), field 9 has the score+path
		// Actually with SplitN(..., 9) the last part contains path
		se.Path = parts[8]
	}

	return se
}
