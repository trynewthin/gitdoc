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

Convert git output into clean, parseable Markdown, bypassing terminal
truncation, encoding, and column-width issues.

Usage:
  gitdoc <command> [flags]

Commands:
  log       Show commit log as Markdown
  diff      Show diff as Markdown
  status    Show repository status as Markdown
  show      Show a specific commit as Markdown
  blame     Show file blame as Markdown
  version   Print version
  help      Show this help

Global Flags:
  --json    Output as JSON instead of Markdown
  --dir     Specify git repository directory (default: current directory)

Examples:
  gitdoc log
  gitdoc log -n 10 --since="2024-01-01"
  gitdoc diff --staged
  gitdoc status
  gitdoc show HEAD~1
  gitdoc blame main.go
  gitdoc log --json
`)
}
