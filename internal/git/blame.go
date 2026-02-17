package git

import (
	"regexp"
	"strings"
)

// BlameLine represents a single annotated line from git blame.
type BlameLine struct {
	Hash      string
	ShortHash string
	Author    string
	Date      string
	LineNo    int
	Content   string
}

// BlameResult holds the blame output for a file.
type BlameResult struct {
	Path  string
	Lines []BlameLine
}

// Blame retrieves git blame output for a file.
func Blame(dir string, path string) (*BlameResult, error) {
	// Use porcelain format for reliable parsing
	output, err := Run(dir, "blame", "--porcelain", path)
	if err != nil {
		return nil, err
	}

	return parseBlameOutput(path, output)
}

func parseBlameOutput(path, output string) (*BlameResult, error) {
	result := &BlameResult{Path: path}
	if output == "" {
		return result, nil
	}

	lines := strings.Split(output, "\n")
	var current BlameLine
	lineNo := 0
	hashRe := regexp.MustCompile(`^([0-9a-f]{40})`)

	for _, line := range lines {
		if hashRe.MatchString(line) {
			// New blame entry header: "<hash> <orig-line> <final-line> [<group-lines>]"
			if current.Hash != "" && current.Content != "" {
				result.Lines = append(result.Lines, current)
			}
			lineNo++
			parts := strings.Fields(line)
			current = BlameLine{
				Hash:      parts[0],
				ShortHash: parts[0][:8],
				LineNo:    lineNo,
			}
		} else if strings.HasPrefix(line, "author ") {
			current.Author = strings.TrimPrefix(line, "author ")
		} else if strings.HasPrefix(line, "author-time ") {
			// We'll use committer-time or author-time
		} else if strings.HasPrefix(line, "committer-time ") {
			// skip, we use author-time from summary format
		} else if strings.HasPrefix(line, "summary ") {
			current.Date = "" // from porcelain we don't get easy date
		} else if strings.HasPrefix(line, "\t") {
			// Content line (starts with tab)
			current.Content = line[1:]
		}
	}

	// Don't forget last entry
	if current.Hash != "" {
		result.Lines = append(result.Lines, current)
	}

	return result, nil
}
