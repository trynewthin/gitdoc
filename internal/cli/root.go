// Package cli defines the command-line interface for gitdoc.
package cli

import (
	"fmt"
	"os"

	"github.com/trynewthin/gitdoc/internal/git"
)

const version = "0.1.0"

// Execute is the main entry point for the CLI.
func Execute() error {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		return nil
	}

	// Get working directory
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot get working directory: %w", err)
	}

	// Check if we're in a git repo
	if args[0] != "version" && args[0] != "help" && args[0] != "--help" && args[0] != "-h" {
		if !git.IsGitRepo(dir) {
			return fmt.Errorf("not a git repository (or any parent up to mount point)")
		}
	}

	switch args[0] {
	case "log":
		return cmdLog(dir, args[1:])
	case "diff":
		return cmdDiff(dir, args[1:])
	case "status":
		return cmdStatus(dir, args[1:])
	case "show":
		return cmdShow(dir, args[1:])
	case "blame":
		return cmdBlame(dir, args[1:])
	case "commit":
		return cmdCommit(dir, args[1:])
	case "branch":
		return cmdBranch(dir, args[1:])
	case "merge":
		return cmdMerge(dir, args[1:])
	case "version", "--version", "-v":
		fmt.Printf("gitdoc %s\n", version)
		return nil
	case "help", "--help", "-h":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command: %s\nRun 'gitdoc help' for usage", args[0])
	}
}

func printUsage() {
	fmt.Print(`gitdoc - Git records to structured Markdown documents

Convert git output into clean, parseable Markdown files, bypassing terminal
truncation, encoding, and column-width issues.

Output:
  By default, writes Markdown files to .gitdoc/ directory and prints the
  file path to stdout. Agents can then read the file directly using
  view_file, completely avoiding shell pipe issues.

Usage:
  gitdoc <command> [flags]

Commands:
  log       Export commit log to Markdown file
  diff      Export diff to Markdown file
  status    Export repository status to Markdown file
  show      Export a specific commit to Markdown file
  blame     Export file blame to Markdown file
  branch    Export branch listing to Markdown file
  commit    Execute a commit from a JSON spec file
  merge     Execute a merge from a JSON spec file
  version   Print version
  help      Show this help

Global Flags:
  --json      Output as JSON instead of Markdown
  --stdout    Print to stdout instead of writing file
  --out FILE  Write to a custom file path
  --dir DIR   Specify git repository directory (default: current directory)

Branch Flags:
  --all, -a   Include remote branches

Commit Flags:
  --spec FILE   Path to commit spec JSON (default: .gitdoc/commit.json)
  --dry-run     Preview without executing
  --review      Same as --dry-run

Merge Flags:
  --spec FILE   Path to merge spec JSON (default: .gitdoc/merge.json)
  --dry-run     Preview without executing
  --review      Same as --dry-run

Commit Spec JSON:
  { "branch": "dev", "message": "feat: ...", "files": ["*"] }

Merge Spec JSON:
  { "source": "feature", "target": "dev", "no_ff": true }

Examples:
  gitdoc log -n 10                    # → .gitdoc/log.md
  gitdoc diff --staged                # → .gitdoc/diff.md
  gitdoc status                       # → .gitdoc/status.md
  gitdoc branch --all                 # → .gitdoc/branch.md
  gitdoc commit --spec commit.json    # execute commit
  gitdoc commit --dry-run             # preview commit
  gitdoc merge --spec merge.json      # execute merge
  gitdoc merge --dry-run              # preview merge
`)
}
