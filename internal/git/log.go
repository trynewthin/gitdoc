package git

import (
	"fmt"
	"strings"
)

// LogEntry represents a single git log entry.
type LogEntry struct {
	Hash      string
	ShortHash string
	Author    string
	Email     string
	Date      string
	Subject   string
	Body      string
	Files     []FileChange
}

// FileChange represents a file change in a commit.
type FileChange struct {
	Status  string // A=added, M=modified, D=deleted, R=renamed, C=copied
	Path    string
	OldPath string // for renames
}

// LogOptions configures the git log query.
type LogOptions struct {
	Limit   int
	Since   string
	Until   string
	Author  string
	Path    string
	Grep    string
	All     bool
	Reverse bool
}

// Log retrieves git log entries.
func Log(dir string, opts LogOptions) ([]LogEntry, error) {
	// Use a delimiter that won't appear in commit messages
	const sep = "§§§"
	const recordSep = "§§§END§§§"

	// Format: hash, short hash, author, email, date, subject, body
	format := strings.Join([]string{
		"%H", "%h", "%an", "%ae", "%ai", "%s", "%b",
	}, sep) + recordSep

	args := []string{
		"log",
		"--format=" + format,
		"--name-status", // include file change list
		"-z",            // use NUL for path separation (handles special chars)
	}

	if opts.Limit > 0 {
		args = append(args, fmt.Sprintf("-n%d", opts.Limit))
	}
	if opts.Since != "" {
		args = append(args, "--since="+opts.Since)
	}
	if opts.Until != "" {
		args = append(args, "--until="+opts.Until)
	}
	if opts.Author != "" {
		args = append(args, "--author="+opts.Author)
	}
	if opts.Grep != "" {
		args = append(args, "--grep="+opts.Grep)
	}
	if opts.All {
		args = append(args, "--all")
	}
	if opts.Reverse {
		args = append(args, "--reverse")
	}
	if opts.Path != "" {
		args = append(args, "--", opts.Path)
	}

	output, err := Run(dir, args...)
	if err != nil {
		return nil, err
	}

	return parseLogOutput(output, sep, recordSep)
}

func parseLogOutput(output, sep, recordSep string) ([]LogEntry, error) {
	if strings.TrimSpace(output) == "" {
		return nil, nil
	}

	// Split by record separator
	records := strings.Split(output, recordSep)
	var entries []LogEntry

	for _, record := range records {
		record = strings.TrimSpace(record)
		// Remove NUL characters used by -z flag
		record = strings.ReplaceAll(record, "\x00", "\n")
		if record == "" {
			continue
		}

		// Find the metadata line (contains our separator)
		idx := strings.Index(record, sep)
		if idx == -1 {
			continue
		}

		// The metadata is everything up to the first newline after recordSep removal
		// We need to find the end of the formatted line
		metaEnd := strings.Index(record, "\n")
		var metaLine, rest string
		if metaEnd == -1 {
			metaLine = record
			rest = ""
		} else {
			metaLine = record[:metaEnd]
			rest = record[metaEnd+1:]
		}

		parts := strings.Split(metaLine, sep)
		if len(parts) < 6 {
			continue
		}

		entry := LogEntry{
			Hash:      parts[0],
			ShortHash: parts[1],
			Author:    parts[2],
			Email:     parts[3],
			Date:      parts[4],
			Subject:   parts[5],
		}
		if len(parts) >= 7 {
			entry.Body = strings.TrimSpace(parts[6])
		}

		// Parse file changes from the rest
		entry.Files = parseFileChanges(rest)

		entries = append(entries, entry)
	}

	return entries, nil
}

func parseFileChanges(text string) []FileChange {
	if strings.TrimSpace(text) == "" {
		return nil
	}

	var changes []FileChange
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 {
			continue
		}

		fc := FileChange{
			Status: parts[0][:1], // first char: A, M, D, R, C
			Path:   parts[1],
		}
		if len(parts) == 3 && (fc.Status == "R" || fc.Status == "C") {
			fc.OldPath = parts[1]
			fc.Path = parts[2]
		}
		changes = append(changes, fc)
	}
	return changes
}
