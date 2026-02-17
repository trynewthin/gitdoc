package git

// DiffOptions configures the git diff query.
type DiffOptions struct {
	Staged  bool   // --cached/--staged
	Commit  string // specific commit
	Commit2 string // compare two commits
	Path    string // specific file path
	Stat    bool   // show stat summary only
}

// DiffResult holds the diff output.
type DiffResult struct {
	Raw     string     // full diff text
	Summary string     // diffstat summary
	Files   []DiffFile // parsed file diffs
}

// DiffFile represents a single file's diff.
type DiffFile struct {
	Path    string
	OldPath string // for renames
	Status  string // modified, added, deleted, renamed
	Chunks  string // the actual diff content
}

// Diff retrieves git diff output.
func Diff(dir string, opts DiffOptions) (*DiffResult, error) {
	result := &DiffResult{}

	// Get stat summary
	statArgs := buildDiffArgs(opts)
	statArgs = append(statArgs, "--stat=200") // wide stat to avoid truncation
	statOut, err := Run(dir, statArgs...)
	if err != nil {
		return nil, err
	}
	result.Summary = statOut

	// Get full diff
	fullArgs := buildDiffArgs(opts)
	fullOut, err := Run(dir, fullArgs...)
	if err != nil {
		return nil, err
	}
	result.Raw = fullOut

	// Parse individual file diffs
	result.Files = parseDiffOutput(fullOut)

	return result, nil
}

func buildDiffArgs(opts DiffOptions) []string {
	args := []string{"diff", "--no-color"}

	if opts.Staged {
		args = append(args, "--cached")
	}

	if opts.Commit != "" && opts.Commit2 != "" {
		args = append(args, opts.Commit, opts.Commit2)
	} else if opts.Commit != "" {
		args = append(args, opts.Commit)
	}

	if opts.Path != "" {
		args = append(args, "--", opts.Path)
	}

	return args
}

func parseDiffOutput(raw string) []DiffFile {
	if raw == "" {
		return nil
	}

	var files []DiffFile
	// Split by "diff --git" marker
	parts := splitByPrefix(raw, "diff --git ")
	for _, part := range parts {
		if part == "" {
			continue
		}
		f := DiffFile{
			Chunks: part,
		}

		// Extract file path from first line
		lines := splitFirstN(part, "\n", 2)
		if len(lines) > 0 {
			f.Path = extractDiffPath(lines[0])
		}

		// Detect status from diff headers
		if containsLine(part, "new file mode") {
			f.Status = "added"
		} else if containsLine(part, "deleted file mode") {
			f.Status = "deleted"
		} else if containsLine(part, "rename from") {
			f.Status = "renamed"
		} else {
			f.Status = "modified"
		}

		files = append(files, f)
	}

	return files
}
