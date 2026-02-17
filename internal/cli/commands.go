package cli

import (
	"fmt"
	"path/filepath"

	"github.com/trynewthin/gitdoc/internal/git"
	"github.com/trynewthin/gitdoc/internal/render"
)

func cmdLog(dir string, args []string) error {
	fs, gf := newFlagSet("log")

	var limit int
	var since, until, author, grep, path string
	var all, reverse bool

	fs.IntVar(&limit, "n", 0, "Limit number of commits")
	fs.IntVar(&limit, "limit", 0, "Limit number of commits")
	fs.StringVar(&since, "since", "", "Show commits after date (e.g. 2024-01-01)")
	fs.StringVar(&until, "until", "", "Show commits before date")
	fs.StringVar(&author, "author", "", "Filter by author name or email")
	fs.StringVar(&grep, "grep", "", "Filter by commit message")
	fs.StringVar(&path, "path", "", "Filter by file path")
	fs.BoolVar(&all, "all", false, "Show commits from all branches")
	fs.BoolVar(&reverse, "reverse", false, "Show commits in reverse order")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Check for positional path argument
	if path == "" {
		path = extractPathArg(fs.Args())
	}

	dir = resolveDir(gf, dir)

	opts := git.LogOptions{
		Limit:   limit,
		Since:   since,
		Until:   until,
		Author:  author,
		Grep:    grep,
		Path:    path,
		All:     all,
		Reverse: reverse,
	}

	entries, err := git.Log(dir, opts)
	if err != nil {
		return err
	}

	var content string
	if gf.JSON {
		content, err = render.LogToJSON(entries)
		if err != nil {
			return err
		}
	} else {
		content = render.LogToMarkdown(entries)
	}

	return writeOutput(gf, dir, "log", content)
}

func cmdDiff(dir string, args []string) error {
	fs, gf := newFlagSet("diff")

	var staged, stat bool
	var commit, commit2, path string

	fs.BoolVar(&staged, "staged", false, "Show staged changes")
	fs.BoolVar(&staged, "cached", false, "Show staged changes (alias)")
	fs.BoolVar(&stat, "stat", false, "Show stat summary only")
	fs.StringVar(&commit, "commit", "", "Diff against specific commit")
	fs.StringVar(&commit2, "commit2", "", "Second commit for comparison")
	fs.StringVar(&path, "path", "", "Limit diff to specific file")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if path == "" {
		path = extractPathArg(fs.Args())
	}

	dir = resolveDir(gf, dir)

	opts := git.DiffOptions{
		Staged:  staged,
		Commit:  commit,
		Commit2: commit2,
		Path:    path,
		Stat:    stat,
	}

	result, err := git.Diff(dir, opts)
	if err != nil {
		return err
	}

	var content string
	if gf.JSON {
		content, err = render.DiffToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.DiffToMarkdown(result)
	}

	return writeOutput(gf, dir, "diff", content)
}

func cmdStatus(dir string, args []string) error {
	fs, gf := newFlagSet("status")

	if err := fs.Parse(args); err != nil {
		return err
	}

	dir = resolveDir(gf, dir)

	result, err := git.Status(dir)
	if err != nil {
		return err
	}

	var content string
	if gf.JSON {
		content, err = render.StatusToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.StatusToMarkdown(result)
	}

	return writeOutput(gf, dir, "status", content)
}

func cmdShow(dir string, args []string) error {
	fs, gf := newFlagSet("show")

	var stat bool
	var path string

	fs.BoolVar(&stat, "stat", false, "Show stat summary only (no diff)")
	fs.StringVar(&path, "path", "", "Limit to specific file")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// First positional arg is the ref
	ref := "HEAD"
	remaining := fs.Args()
	if len(remaining) > 0 {
		ref = remaining[0]
		remaining = remaining[1:]
	}

	if path == "" && len(remaining) > 0 {
		path = remaining[0]
	}

	dir = resolveDir(gf, dir)

	opts := git.ShowOptions{
		Ref:  ref,
		Stat: stat,
		Path: path,
	}

	result, err := git.Show(dir, opts)
	if err != nil {
		return err
	}

	var content string
	if gf.JSON {
		content, err = render.ShowToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.ShowToMarkdown(result)
	}

	return writeOutput(gf, dir, "show", content)
}

func cmdBlame(dir string, args []string) error {
	fs, gf := newFlagSet("blame")

	if err := fs.Parse(args); err != nil {
		return err
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		return fmt.Errorf("blame requires a file path argument\nUsage: gitdoc blame <file>")
	}

	filePath := remaining[0]
	dir = resolveDir(gf, dir)

	result, err := git.Blame(dir, filePath)
	if err != nil {
		return err
	}

	var content string
	if gf.JSON {
		content, err = render.BlameToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.BlameToMarkdown(result)
	}

	return writeOutput(gf, dir, "blame", content)
}

func cmdCommit(dir string, args []string) error {
	fs, gf := newFlagSet("commit")

	var specPath string
	var dryRun bool

	fs.StringVar(&specPath, "spec", "", "Path to commit spec JSON file")
	fs.BoolVar(&dryRun, "dry-run", false, "Preview commit without executing")
	fs.BoolVar(&dryRun, "review", false, "Same as --dry-run: preview only")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Spec path: flag or first positional arg
	if specPath == "" {
		remaining := fs.Args()
		if len(remaining) > 0 {
			specPath = remaining[0]
		} else {
			// Default spec location
			specPath = filepath.Join(dir, ".gitdoc", "commit.json")
		}
	}

	dir = resolveDir(gf, dir)

	// Load and validate spec
	spec, err := git.LoadCommitSpec(specPath)
	if err != nil {
		return fmt.Errorf("invalid commit spec: %w", err)
	}

	// Execute commit
	result := git.ExecuteCommit(dir, spec, dryRun)

	// Render output
	var content string
	if gf.JSON {
		content, err = render.CommitToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.CommitToMarkdown(result)
	}

	outName := "commit"
	if dryRun {
		outName = "commit-review"
	}

	return writeOutput(gf, dir, outName, content)
}

func cmdBranch(dir string, args []string) error {
	fs, gf := newFlagSet("branch")

	var all bool
	fs.BoolVar(&all, "all", false, "Include remote branches")
	fs.BoolVar(&all, "a", false, "Include remote branches (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	dir = resolveDir(gf, dir)

	opts := git.BranchOptions{
		All: all,
	}

	result, err := git.Branch(dir, opts)
	if err != nil {
		return err
	}

	var content string
	if gf.JSON {
		content, err = render.BranchToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.BranchToMarkdown(result)
	}

	return writeOutput(gf, dir, "branch", content)
}

func cmdMerge(dir string, args []string) error {
	fs, gf := newFlagSet("merge")

	var specPath string
	var dryRun bool

	fs.StringVar(&specPath, "spec", "", "Path to merge spec JSON file")
	fs.BoolVar(&dryRun, "dry-run", false, "Preview merge without executing")
	fs.BoolVar(&dryRun, "review", false, "Same as --dry-run: preview only")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Spec path: flag or first positional arg
	if specPath == "" {
		remaining := fs.Args()
		if len(remaining) > 0 {
			specPath = remaining[0]
		} else {
			specPath = filepath.Join(dir, ".gitdoc", "merge.json")
		}
	}

	dir = resolveDir(gf, dir)

	// Load and validate spec
	spec, err := git.LoadMergeSpec(specPath)
	if err != nil {
		return fmt.Errorf("invalid merge spec: %w", err)
	}

	// Execute merge
	result := git.ExecuteMerge(dir, spec, dryRun)

	// Render output
	var content string
	if gf.JSON {
		content, err = render.MergeToJSON(result)
		if err != nil {
			return err
		}
	} else {
		content = render.MergeToMarkdown(result)
	}

	outName := "merge"
	if dryRun {
		outName = "merge-review"
	}

	return writeOutput(gf, dir, outName, content)
}
