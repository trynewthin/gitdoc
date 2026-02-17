package git

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// MergeSpec defines the declarative merge specification.
type MergeSpec struct {
	Source  string `json:"source"`            // source branch to merge from
	Target  string `json:"target"`            // target branch to merge into
	Message string `json:"message,omitempty"` // custom merge commit message
	NoFF    bool   `json:"no_ff,omitempty"`   // force merge commit (no fast-forward)
}

// MergeResult holds the outcome of a merge operation.
type MergeResult struct {
	Success        bool     `json:"success"`
	DryRun         bool     `json:"dry_run"`
	Source         string   `json:"source"`
	Target         string   `json:"target"`
	OriginalBranch string   `json:"original_branch"`
	SwitchedBranch bool     `json:"switched_branch"`
	FastForward    bool     `json:"fast_forward"`
	CommitHash     string   `json:"commit_hash,omitempty"`
	ConflictFiles  []string `json:"conflict_files,omitempty"`
	MergeDiff      string   `json:"merge_diff,omitempty"` // diff stat preview
	Error          string   `json:"error,omitempty"`
}

// LoadMergeSpec reads and parses a merge spec JSON file.
func LoadMergeSpec(path string) (*MergeSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read spec file %s: %w", path, err)
	}

	var spec MergeSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("invalid JSON in spec file: %w", err)
	}

	if spec.Source == "" {
		return nil, fmt.Errorf("spec.source is required")
	}
	if spec.Target == "" {
		return nil, fmt.Errorf("spec.target is required")
	}

	return &spec, nil
}

// ExecuteMerge performs the full merge workflow based on the spec.
func ExecuteMerge(dir string, spec *MergeSpec, dryRun bool) *MergeResult {
	result := &MergeResult{
		DryRun: dryRun,
		Source: spec.Source,
		Target: spec.Target,
	}

	// 1. Get current branch
	currentBranch, err := getCurrentBranch(dir)
	if err != nil {
		result.Error = fmt.Sprintf("cannot determine current branch: %v", err)
		return result
	}
	result.OriginalBranch = currentBranch

	// 2. Verify source branch exists
	if !branchExists(dir, spec.Source) {
		result.Error = fmt.Sprintf("source branch '%s' does not exist", spec.Source)
		return result
	}

	// 3. Verify target branch exists
	if !branchExists(dir, spec.Target) {
		result.Error = fmt.Sprintf("target branch '%s' does not exist", spec.Target)
		return result
	}

	// 4. If dry-run, show what would be merged
	if dryRun {
		// Show diff stat between target and source
		diffStat, _ := Run(dir, "diff", "--stat=200", spec.Target+"..."+spec.Source)
		result.MergeDiff = diffStat

		// Check if merge would have conflicts using merge-tree (if available)
		// or just show the log of commits to be merged
		logOut, _ := Run(dir, "log", "--oneline", spec.Target+".."+spec.Source)
		if logOut != "" {
			result.MergeDiff += "\nCommits to merge:\n" + logOut
		}

		// Check for potential conflicts
		conflicts := checkMergeConflicts(dir, spec.Source, spec.Target)
		result.ConflictFiles = conflicts

		result.Success = true
		return result
	}

	// 5. Stash changes if needed
	needSwitch := currentBranch != spec.Target
	stashed := false

	if needSwitch {
		result.SwitchedBranch = true

		hasChanges, _ := hasWorkingChanges(dir)
		if hasChanges {
			_, err := Run(dir, "stash", "push", "-m", "gitdoc-merge-auto-stash")
			if err != nil {
				result.Error = fmt.Sprintf("git stash failed: %v", err)
				return result
			}
			stashed = true
		}

		// Checkout target branch
		_, err := Run(dir, "checkout", spec.Target)
		if err != nil {
			if stashed {
				Run(dir, "stash", "pop")
			}
			result.Error = fmt.Sprintf("cannot checkout target branch '%s': %v", spec.Target, err)
			return result
		}
	}

	// 6. Perform merge
	mergeArgs := []string{"merge"}
	if spec.NoFF {
		mergeArgs = append(mergeArgs, "--no-ff")
	}
	if spec.Message != "" {
		mergeArgs = append(mergeArgs, "-m", spec.Message)
	}
	mergeArgs = append(mergeArgs, spec.Source)

	_, mergeErr := Run(dir, mergeArgs...)

	if mergeErr != nil {
		// Check if it's a conflict
		conflictOut, _ := Run(dir, "diff", "--name-only", "--diff-filter=U")
		if conflictOut != "" {
			// Merge conflicted - abort and report
			Run(dir, "merge", "--abort")
			result.ConflictFiles = parseLines(conflictOut)
			result.Error = fmt.Sprintf("merge conflict detected in %d file(s) — merge aborted", len(result.ConflictFiles))
		} else {
			result.Error = fmt.Sprintf("merge failed: %v", mergeErr)
		}

		// Switch back
		if needSwitch {
			Run(dir, "checkout", currentBranch)
			if stashed {
				Run(dir, "stash", "pop")
			}
		}
		return result
	}

	// Merge succeeded
	result.CommitHash = extractCommitHash(dir)

	// Check if it was fast-forward
	// (fast-forward won't create a new merge commit)
	result.FastForward = !spec.NoFF // simplified check

	// 7. Switch back to original branch
	if needSwitch {
		_, err := Run(dir, "checkout", currentBranch)
		if err != nil {
			result.Error = fmt.Sprintf("merged successfully but failed to switch back to '%s': %v", currentBranch, err)
			result.Success = true
			return result
		}

		if stashed {
			_, err := Run(dir, "stash", "pop")
			if err != nil {
				result.Error = fmt.Sprintf("merged successfully but failed to restore stash: %v", err)
				result.Success = true
				return result
			}
		}
	}

	result.Success = true
	return result
}

// branchExists checks if a branch exists (local or remote-tracking).
func branchExists(dir, name string) bool {
	_, err := Run(dir, "rev-parse", "--verify", name)
	return err == nil
}

// checkMergeConflicts does a test merge without committing to detect conflicts.
func checkMergeConflicts(dir, source, target string) []string {
	// Use merge-tree to check for conflicts without touching working tree
	// This requires git 2.38+
	out, err := Run(dir, "merge-tree", "--write-tree", "--no-messages", target, source)
	if err != nil {
		// If merge-tree fails, it means there are conflicts
		// Try to extract conflict file names from the output
		lines := parseLines(out)
		var conflicts []string
		for _, l := range lines {
			if strings.Contains(l, "CONFLICT") {
				// Extract filename from "CONFLICT (content): Merge conflict in <file>"
				if idx := strings.Index(l, "Merge conflict in "); idx != -1 {
					conflicts = append(conflicts, strings.TrimSpace(l[idx+18:]))
				}
			}
		}
		return conflicts
	}
	return nil
}

// parseLines splits output into non-empty lines.
func parseLines(output string) []string {
	var lines []string
	for _, l := range strings.Split(output, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}
