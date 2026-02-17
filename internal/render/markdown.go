// Package render provides Markdown and JSON rendering for git data.
package render

import (
	"fmt"
	"strings"

	"github.com/trynewthin/gitdoc/internal/git"
)

// LogToMarkdown renders git log entries as Markdown.
func LogToMarkdown(entries []git.LogEntry) string {
	if len(entries) == 0 {
		return "No commits found.\n"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Git Log (%d commits)\n\n", len(entries)))

	for _, e := range entries {
		sb.WriteString(fmt.Sprintf("## %s\n\n", e.Subject))
		sb.WriteString(fmt.Sprintf("- **Commit**: `%s`\n", e.Hash))
		sb.WriteString(fmt.Sprintf("- **Author**: %s <%s>\n", e.Author, e.Email))
		sb.WriteString(fmt.Sprintf("- **Date**: %s\n", e.Date))

		if e.Body != "" {
			sb.WriteString(fmt.Sprintf("\n%s\n", e.Body))
		}

		if len(e.Files) > 0 {
			sb.WriteString("\n**Changed files:**\n\n")
			for _, f := range e.Files {
				icon := statusIcon(f.Status)
				if f.OldPath != "" {
					sb.WriteString(fmt.Sprintf("- %s `%s` → `%s`\n", icon, f.OldPath, f.Path))
				} else {
					sb.WriteString(fmt.Sprintf("- %s `%s`\n", icon, f.Path))
				}
			}
		}

		sb.WriteString("\n---\n\n")
	}

	return sb.String()
}

// DiffToMarkdown renders git diff as Markdown.
func DiffToMarkdown(result *git.DiffResult) string {
	if result == nil || (result.Raw == "" && result.Summary == "") {
		return "No changes.\n"
	}

	var sb strings.Builder
	sb.WriteString("# Git Diff\n\n")

	if result.Summary != "" {
		sb.WriteString("## Summary\n\n")
		sb.WriteString("```\n")
		sb.WriteString(result.Summary)
		sb.WriteString("```\n\n")
	}

	if len(result.Files) > 0 {
		for _, f := range result.Files {
			icon := statusIcon(strings.ToUpper(f.Status[:1]))
			sb.WriteString(fmt.Sprintf("## %s %s\n\n", icon, f.Path))
			sb.WriteString("```diff\n")
			sb.WriteString(f.Chunks)
			sb.WriteString("\n```\n\n")
		}
	} else if result.Raw != "" {
		sb.WriteString("## Changes\n\n")
		sb.WriteString("```diff\n")
		sb.WriteString(result.Raw)
		sb.WriteString("\n```\n\n")
	}

	return sb.String()
}

// StatusToMarkdown renders git status as Markdown.
func StatusToMarkdown(result *git.StatusResult) string {
	if result == nil {
		return "Not a git repository.\n"
	}

	var sb strings.Builder
	sb.WriteString("# Git Status\n\n")

	sb.WriteString(fmt.Sprintf("**Branch**: `%s`\n", result.Branch))
	if result.Upstream != "" {
		sb.WriteString(fmt.Sprintf("**Upstream**: `%s`\n", result.Upstream))
		if result.Ahead > 0 || result.Behind > 0 {
			sb.WriteString(fmt.Sprintf("**Ahead**: %d | **Behind**: %d\n", result.Ahead, result.Behind))
		}
	}
	sb.WriteString("\n")

	if len(result.Entries) == 0 {
		sb.WriteString("Working tree clean.\n")
		return sb.String()
	}

	// Group by staging area
	var staged, unstaged, untracked []git.StatusEntry
	for _, e := range result.Entries {
		if e.Staging == "?" {
			untracked = append(untracked, e)
		} else {
			if e.Staging != "." && e.Staging != " " {
				staged = append(staged, e)
			}
			if e.Working != "." && e.Working != " " {
				unstaged = append(unstaged, e)
			}
		}
	}

	if len(staged) > 0 {
		sb.WriteString("## Staged Changes\n\n")
		for _, e := range staged {
			icon := statusIcon(e.Staging)
			if e.OldPath != "" {
				sb.WriteString(fmt.Sprintf("- %s `%s` → `%s`\n", icon, e.OldPath, e.Path))
			} else {
				sb.WriteString(fmt.Sprintf("- %s `%s`\n", icon, e.Path))
			}
		}
		sb.WriteString("\n")
	}

	if len(unstaged) > 0 {
		sb.WriteString("## Unstaged Changes\n\n")
		for _, e := range unstaged {
			icon := statusIcon(e.Working)
			sb.WriteString(fmt.Sprintf("- %s `%s`\n", icon, e.Path))
		}
		sb.WriteString("\n")
	}

	if len(untracked) > 0 {
		sb.WriteString("## Untracked Files\n\n")
		for _, e := range untracked {
			sb.WriteString(fmt.Sprintf("- ❓ `%s`\n", e.Path))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// ShowToMarkdown renders git show output as Markdown.
func ShowToMarkdown(result *git.ShowResult) string {
	if result == nil {
		return "No commit data.\n"
	}

	var sb strings.Builder
	e := result.Entry

	sb.WriteString(fmt.Sprintf("# %s\n\n", e.Subject))
	sb.WriteString(fmt.Sprintf("- **Commit**: `%s`\n", e.Hash))
	sb.WriteString(fmt.Sprintf("- **Author**: %s <%s>\n", e.Author, e.Email))
	sb.WriteString(fmt.Sprintf("- **Date**: %s\n", e.Date))

	if e.Body != "" {
		sb.WriteString(fmt.Sprintf("\n%s\n", e.Body))
	}

	if result.Stat != "" {
		sb.WriteString("\n## File Stats\n\n")
		sb.WriteString("```\n")
		sb.WriteString(result.Stat)
		sb.WriteString("```\n\n")
	}

	if result.Diff != "" {
		sb.WriteString("## Diff\n\n")
		sb.WriteString("```diff\n")
		sb.WriteString(result.Diff)
		sb.WriteString("\n```\n\n")
	}

	return sb.String()
}

// BlameToMarkdown renders git blame output as Markdown.
func BlameToMarkdown(result *git.BlameResult) string {
	if result == nil || len(result.Lines) == 0 {
		return "No blame data.\n"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Git Blame: `%s`\n\n", result.Path))

	sb.WriteString("| Line | Author | Commit | Content |\n")
	sb.WriteString("|------|--------|--------|---------|\n")

	for _, l := range result.Lines {
		// Escape pipe chars in content for Markdown table
		content := strings.ReplaceAll(l.Content, "|", "\\|")
		// Truncate long lines for table readability
		if len(content) > 80 {
			content = content[:77] + "..."
		}
		sb.WriteString(fmt.Sprintf("| %d | %s | `%s` | `%s` |\n",
			l.LineNo, l.Author, l.ShortHash, content))
	}
	sb.WriteString("\n")

	return sb.String()
}

// statusIcon returns a visual icon for file change status codes.
func statusIcon(code string) string {
	switch strings.ToUpper(code) {
	case "A", "ADDED":
		return "➕"
	case "M", "MODIFIED":
		return "✏️"
	case "D", "DELETED":
		return "🗑️"
	case "R", "RENAMED":
		return "📝"
	case "C", "COPIED":
		return "📋"
	case "?":
		return "❓"
	default:
		return "·"
	}
}
