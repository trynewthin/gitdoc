package git

// ShowOptions configures the git show query.
type ShowOptions struct {
	Ref  string // commit hash, tag, or ref
	Stat bool   // show stat only
	Path string // limit to specific file
}

// ShowResult holds the git show output.
type ShowResult struct {
	Entry LogEntry // commit metadata
	Diff  string   // full diff
	Stat  string   // stat summary
}

// Show retrieves git show output for a specific ref.
func Show(dir string, opts ShowOptions) (*ShowResult, error) {
	result := &ShowResult{}
	ref := opts.Ref
	if ref == "" {
		ref = "HEAD"
	}

	// Get commit metadata
	const sep = "§§§"
	format := "%H" + sep + "%h" + sep + "%an" + sep + "%ae" + sep + "%ai" + sep + "%s" + sep + "%b"

	metaArgs := []string{"show", "--format=" + format, "--no-patch", ref}
	metaOut, err := Run(dir, metaArgs...)
	if err != nil {
		return nil, err
	}

	entry := parseShowMeta(metaOut, sep)
	result.Entry = entry

	// Get stat
	statArgs := []string{"show", "--stat=200", "--format=", ref}
	if opts.Path != "" {
		statArgs = append(statArgs, "--", opts.Path)
	}
	statOut, err := Run(dir, statArgs...)
	if err != nil {
		return nil, err
	}
	result.Stat = statOut

	// Get full diff (unless stat only)
	if !opts.Stat {
		diffArgs := []string{"show", "--format=", "--no-color", ref}
		if opts.Path != "" {
			diffArgs = append(diffArgs, "--", opts.Path)
		}
		diffOut, err := Run(dir, diffArgs...)
		if err != nil {
			return nil, err
		}
		result.Diff = diffOut
	}

	return result, nil
}

func parseShowMeta(output, sep string) LogEntry {
	lines := splitFirstN(output, "\n", 2)
	if len(lines) == 0 {
		return LogEntry{}
	}

	parts := splitByString(lines[0], sep)
	entry := LogEntry{}
	if len(parts) >= 1 {
		entry.Hash = parts[0]
	}
	if len(parts) >= 2 {
		entry.ShortHash = parts[1]
	}
	if len(parts) >= 3 {
		entry.Author = parts[2]
	}
	if len(parts) >= 4 {
		entry.Email = parts[3]
	}
	if len(parts) >= 5 {
		entry.Date = parts[4]
	}
	if len(parts) >= 6 {
		entry.Subject = parts[5]
	}
	if len(parts) >= 7 {
		entry.Body = trimSpace(parts[6])
	}
	return entry
}
