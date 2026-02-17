package git

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CommitSpec defines the declarative commit specification.
type CommitSpec struct {
	Branch       string   `json:"branch"`                  // target branch
	Message      string   `json:"message"`                 // commit message (subject)
	Body         string   `json:"body,omitempty"`          // commit message (body)
	Files        []string `json:"files"`                   // files to add: paths, globs, "staged", or "*"
	CreateBranch bool     `json:"create_branch,omitempty"` // create branch if not exists
}

// CommitResult holds the outcome of a commit operation.
type CommitResult struct {
	Success        bool     `json:"success"`
	DryRun         bool     `json:"dry_run"`
	CommitHash     string   `json:"commit_hash,omitempty"`
	Branch         string   `json:"branch"`
	OriginalBranch string   `json:"original_branch"`
	SwitchedBranch bool     `json:"switched_branch"`
	Message        string   `json:"message"`
	FilesAdded     []string `json:"files_added"`
	Error          string   `json:"error,omitempty"`
	ReviewDiff     string   `json:"review_diff,omitempty"`
}

// LoadCommitSpec reads and parses a commit spec JSON file.
func LoadCommitSpec(path string) (*CommitSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read spec file %s: %w", path, err)
	}

	var spec CommitSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("invalid JSON in spec file: %w", err)
	}

	if spec.Message == "" {
		return nil, fmt.Errorf("spec.message is required")
	}
	if len(spec.Files) == 0 {
		return nil, fmt.Errorf("spec.files is required (use [\"*\"] for all or [\"staged\"] for staged)")
	}

	return &spec, nil
}

// ExecuteCommit performs the full commit workflow based on the spec.
func ExecuteCommit(dir string, spec *CommitSpec, dryRun bool) *CommitResult {
	result := &CommitResult{
		DryRun:  dryRun,
		Branch:  spec.Branch,
		Message: spec.Message,
	}

	// 1. Get current branch
	currentBranch, err := getCurrentBranch(dir)
	if err != nil {
		result.Error = fmt.Sprintf("cannot determine current branch: %v", err)
		return result
	}
	result.OriginalBranch = currentBranch

	// 2. Resolve files (expand globs)
	resolvedFiles, err := resolveFiles(dir, spec.Files)
	if err != nil {
		result.Error = fmt.Sprintf("file resolution failed: %v", err)
		return result
	}
	result.FilesAdded = resolvedFiles

	// 3. If dry-run, generate review info and return
	if dryRun {
		result.Success = true
		// Generate preview diff for the files that would be committed
		reviewDiff, _ := generateReviewDiff(dir, spec, resolvedFiles)
		result.ReviewDiff = reviewDiff
		return result
	}

	// 4. Switch branch if needed
	needSwitch := spec.Branch != "" && spec.Branch != currentBranch
	stashed := false

	if needSwitch {
		result.SwitchedBranch = true

		// Stash current changes
		hasChanges, _ := hasWorkingChanges(dir)
		if hasChanges {
			_, err := Run(dir, "stash", "push", "-m", "gitdoc-commit-auto-stash")
			if err != nil {
				result.Error = fmt.Sprintf("git stash failed: %v", err)
				return result
			}
			stashed = true
		}

		// Checkout target branch
		if spec.CreateBranch {
			// Try checkout, if fails create branch
			_, err := Run(dir, "checkout", spec.Branch)
			if err != nil {
				_, err = Run(dir, "checkout", "-b", spec.Branch)
				if err != nil {
					// Restore stash before returning error
					if stashed {
						Run(dir, "stash", "pop")
					}
					result.Error = fmt.Sprintf("cannot create/checkout branch %s: %v", spec.Branch, err)
					return result
				}
			}
		} else {
			_, err := Run(dir, "checkout", spec.Branch)
			if err != nil {
				if stashed {
					Run(dir, "stash", "pop")
				}
				result.Error = fmt.Sprintf("cannot checkout branch %s: %v", spec.Branch, err)
				return result
			}
		}
	}

	// 5. Add files
	addErr := addFiles(dir, spec.Files, resolvedFiles)
	if addErr != nil {
		// Rollback: switch back if needed
		if needSwitch {
			Run(dir, "checkout", currentBranch)
			if stashed {
				Run(dir, "stash", "pop")
			}
		}
		result.Error = fmt.Sprintf("git add failed: %v", addErr)
		return result
	}

	// 6. Commit
	commitArgs := []string{"commit", "-m", spec.Message}
	if spec.Body != "" {
		commitArgs = append(commitArgs, "-m", spec.Body)
	}

	commitOut, err := Run(dir, commitArgs...)
	if err != nil {
		// Rollback: unstage and switch back
		Run(dir, "reset", "HEAD")
		if needSwitch {
			Run(dir, "checkout", currentBranch)
			if stashed {
				Run(dir, "stash", "pop")
			}
		}
		result.Error = fmt.Sprintf("git commit failed: %v", err)
		return result
	}

	// Extract commit hash
	result.CommitHash = extractCommitHash(dir)
	_ = commitOut

	// 7. Switch back to original branch
	if needSwitch {
		_, err := Run(dir, "checkout", currentBranch)
		if err != nil {
			result.Error = fmt.Sprintf("committed successfully but failed to switch back to %s: %v", currentBranch, err)
			result.Success = true // commit itself succeeded
			return result
		}

		if stashed {
			_, err := Run(dir, "stash", "pop")
			if err != nil {
				result.Error = fmt.Sprintf("committed successfully but failed to restore stash: %v", err)
				result.Success = true
				return result
			}
		}
	}

	result.Success = true
	return result
}

// getCurrentBranch returns the current branch name.
func getCurrentBranch(dir string) (string, error) {
	out, err := Run(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// hasWorkingChanges checks if there are uncommitted changes.
func hasWorkingChanges(dir string) (bool, error) {
	out, err := Run(dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// resolveFiles expands file spec entries into actual file paths.
func resolveFiles(dir string, files []string) ([]string, error) {
	var resolved []string

	for _, f := range files {
		switch {
		case f == "*":
			resolved = append(resolved, "(all files)")
			return resolved, nil
		case f == "staged":
			// List currently staged files
			out, err := Run(dir, "diff", "--cached", "--name-only")
			if err != nil {
				return nil, err
			}
			lines := strings.Split(strings.TrimSpace(out), "\n")
			for _, l := range lines {
				l = strings.TrimSpace(l)
				if l != "" {
					resolved = append(resolved, l)
				}
			}
		case strings.ContainsAny(f, "*?["):
			// Glob pattern
			matches, err := filepath.Glob(filepath.Join(dir, f))
			if err != nil {
				return nil, fmt.Errorf("invalid glob pattern %q: %w", f, err)
			}
			for _, m := range matches {
				rel, _ := filepath.Rel(dir, m)
				if rel != "" {
					resolved = append(resolved, rel)
				}
			}
		default:
			// Direct file path - verify it exists
			fullPath := filepath.Join(dir, f)
			if _, err := os.Stat(fullPath); err != nil {
				return nil, fmt.Errorf("file not found: %s", f)
			}
			resolved = append(resolved, f)
		}
	}

	return resolved, nil
}

// addFiles adds files to staging area based on spec.
func addFiles(dir string, specFiles, resolvedFiles []string) error {
	// Check for special "all" mode
	for _, f := range specFiles {
		if f == "*" {
			_, err := Run(dir, "add", "-A")
			return err
		}
		if f == "staged" {
			// Files are already staged, nothing to add
			return nil
		}
	}

	// Add individual files
	if len(resolvedFiles) == 0 {
		return fmt.Errorf("no files to add")
	}

	args := append([]string{"add"}, resolvedFiles...)
	_, err := Run(dir, args...)
	return err
}

// extractCommitHash gets the hash of the latest commit.
func extractCommitHash(dir string) string {
	out, err := Run(dir, "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// generateReviewDiff creates a preview of what would be committed.
func generateReviewDiff(dir string, spec *CommitSpec, resolvedFiles []string) (string, error) {
	var sb strings.Builder

	sb.WriteString("Files to be committed:\n")
	for _, f := range resolvedFiles {
		sb.WriteString(fmt.Sprintf("  - %s\n", f))
	}
	sb.WriteString("\n")

	// Show current diffs for these files
	for _, f := range spec.Files {
		if f == "*" {
			out, _ := Run(dir, "diff", "--stat=200")
			sb.WriteString("Working tree changes:\n")
			sb.WriteString(out)
			untracked, _ := Run(dir, "ls-files", "--others", "--exclude-standard")
			if untracked != "" {
				sb.WriteString("\nUntracked files:\n")
				sb.WriteString(untracked)
			}
			break
		}
		if f == "staged" {
			out, _ := Run(dir, "diff", "--cached", "--stat=200")
			sb.WriteString("Staged changes:\n")
			sb.WriteString(out)
			break
		}
	}

	return sb.String(), nil
}
