// Package git provides a wrapper around the git CLI to execute commands
// and capture output without shell pipe truncation or encoding issues.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Run executes a git command with the given arguments in the specified directory.
// It captures the full stdout output, bypassing any terminal truncation or pager.
// Returns the raw output as a string.
func Run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir

	// Disable pager and force UTF-8
	cmd.Env = append(cmd.Environ(),
		"GIT_PAGER=cat",
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C.UTF-8",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), errMsg)
	}

	return stdout.String(), nil
}

// RunLines executes a git command and returns output split into lines.
// Empty trailing lines are removed.
func RunLines(dir string, args ...string) ([]string, error) {
	output, err := Run(dir, args...)
	if err != nil {
		return nil, err
	}

	output = strings.TrimRight(output, "\n")
	if output == "" {
		return nil, nil
	}
	return strings.Split(output, "\n"), nil
}

// IsGitRepo checks if the given directory is inside a git repository.
func IsGitRepo(dir string) bool {
	_, err := Run(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil
}

// GetRepoRoot returns the root directory of the git repository.
func GetRepoRoot(dir string) (string, error) {
	out, err := Run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
