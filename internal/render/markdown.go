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

// CommitToMarkdown renders a commit result as Markdown.
func CommitToMarkdown(result *git.CommitResult) string {
	var sb strings.Builder

	if result.DryRun {
		sb.WriteString("# Commit Preview (dry-run)\n\n")
	} else if result.Success {
		sb.WriteString("# ✅ Commit Successful\n\n")
	} else {
		sb.WriteString("# ❌ Commit Failed\n\n")
	}

	sb.WriteString(fmt.Sprintf("- **Message**: %s\n", result.Message))
	sb.WriteString(fmt.Sprintf("- **Branch**: `%s`\n", result.Branch))

	if result.CommitHash != "" {
		sb.WriteString(fmt.Sprintf("- **Commit**: `%s`\n", result.CommitHash))
	}

	if result.SwitchedBranch {
		sb.WriteString(fmt.Sprintf("- **Original Branch**: `%s` (auto switched back)\n", result.OriginalBranch))
	}

	if len(result.FilesAdded) > 0 {
		sb.WriteString("\n## Files\n\n")
		for _, f := range result.FilesAdded {
			sb.WriteString(fmt.Sprintf("- `%s`\n", f))
		}
	}

	if result.Error != "" {
		sb.WriteString(fmt.Sprintf("\n## Error\n\n```\n%s\n```\n", result.Error))
	}

	if result.ReviewDiff != "" {
		sb.WriteString(fmt.Sprintf("\n## Review\n\n```\n%s\n```\n", result.ReviewDiff))
	}

	sb.WriteString("\n")
	return sb.String()
}

// BranchToMarkdown renders branch listing as Markdown.
func BranchToMarkdown(result *git.BranchResult) string {
	if result == nil {
		return "No branch data.\n"
	}

	var sb strings.Builder
	sb.WriteString("# Git Branches\n\n")
	sb.WriteString(fmt.Sprintf("**Current**: `%s`\n\n", result.Current))

	if len(result.Local) > 0 {
		sb.WriteString("## Local Branches\n\n")
		sb.WriteString("| Branch | Commit | Date | Subject | Upstream | Ahead | Behind |\n")
		sb.WriteString("|--------|--------|------|---------|----------|-------|--------|\n")
		for _, b := range result.Local {
			marker := ""
			if b.IsCurrent {
				marker = "* "
			}
			upstream := b.Upstream
			if upstream == "" {
				upstream = "-"
			}
			sb.WriteString(fmt.Sprintf("| %s`%s` | `%s` | %s | %s | %s | %d | %d |\n",
				marker, b.Name, b.ShortHash, b.Date, truncate(b.Subject, 50), upstream, b.Ahead, b.Behind))
		}
		sb.WriteString("\n")
	}

	if len(result.Remote) > 0 {
		sb.WriteString("## Remote Branches\n\n")
		sb.WriteString("| Branch | Commit | Date | Subject |\n")
		sb.WriteString("|--------|--------|------|---------|\n")
		for _, b := range result.Remote {
			sb.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | %s |\n",
				b.Name, b.ShortHash, b.Date, truncate(b.Subject, 50)))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// MergeToMarkdown renders a merge result as Markdown.
func MergeToMarkdown(result *git.MergeResult) string {
	var sb strings.Builder

	if result.DryRun {
		sb.WriteString("# Merge Preview (dry-run)\n\n")
	} else if result.Success {
		sb.WriteString("# ✅ Merge Successful\n\n")
	} else {
		sb.WriteString("# ❌ Merge Failed\n\n")
	}

	sb.WriteString(fmt.Sprintf("- **Source**: `%s`\n", result.Source))
	sb.WriteString(fmt.Sprintf("- **Target**: `%s`\n", result.Target))

	if result.CommitHash != "" {
		sb.WriteString(fmt.Sprintf("- **Commit**: `%s`\n", result.CommitHash))
	}

	if result.FastForward && result.Success && !result.DryRun {
		sb.WriteString("- **Type**: fast-forward\n")
	}

	if result.SwitchedBranch {
		sb.WriteString(fmt.Sprintf("- **Original Branch**: `%s` (auto switched back)\n", result.OriginalBranch))
	}

	if len(result.ConflictFiles) > 0 {
		sb.WriteString("\n## ⚠️ Conflict Files\n\n")
		for _, f := range result.ConflictFiles {
			sb.WriteString(fmt.Sprintf("- `%s`\n", f))
		}
	}

	if result.MergeDiff != "" {
		sb.WriteString("\n## Changes\n\n```\n")
		sb.WriteString(result.MergeDiff)
		sb.WriteString("\n```\n")
	}

	if result.Error != "" {
		sb.WriteString(fmt.Sprintf("\n## Error\n\n```\n%s\n```\n", result.Error))
	}

	sb.WriteString("\n")
	return sb.String()
}

// truncate cuts a string to maxLen runes and adds "..." if needed.
// Uses rune-based length to avoid splitting multi-byte UTF-8 characters.
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-3]) + "..."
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
