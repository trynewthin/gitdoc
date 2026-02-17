package git

import (
	"fmt"
	"strings"
)

// BranchInfo represents a single branch's details.
type BranchInfo struct {
	Name      string `json:"name"`
	IsCurrent bool   `json:"is_current"`
	IsRemote  bool   `json:"is_remote"`
	Hash      string `json:"hash"`
	ShortHash string `json:"short_hash"`
	Subject   string `json:"subject"`
	Date      string `json:"date"`
	Upstream  string `json:"upstream,omitempty"`
	Ahead     int    `json:"ahead"`
	Behind    int    `json:"behind"`
}

// BranchResult holds all branch information.
type BranchResult struct {
	Current string       `json:"current"`
	Local   []BranchInfo `json:"local"`
	Remote  []BranchInfo `json:"remote,omitempty"`
}

// BranchOptions configures the branch listing.
type BranchOptions struct {
	All     bool // include remote branches
	Verbose bool // include upstream tracking info
}

// Branch retrieves structured branch information.
func Branch(dir string, opts BranchOptions) (*BranchResult, error) {
	result := &BranchResult{}

	// Get current branch
	current, err := getCurrentBranch(dir)
	if err != nil {
		return nil, err
	}
	result.Current = current

	// Get local branches with details
	// Format: refname, objectname, objectname:short, subject, authordate, upstream, upstream:track
	format := "%(refname:short)\t%(objectname)\t%(objectname:short)\t%(subject)\t%(authordate:short)\t%(upstream:short)\t%(upstream:track)"
	out, err := Run(dir, "for-each-ref", "--format="+format, "--sort=-authordate", "refs/heads/")
	if err != nil {
		return nil, err
	}

	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		bi := parseBranchLine(line, current)
		result.Local = append(result.Local, bi)
	}

	// Get remote branches if requested
	if opts.All {
		remoteOut, err := Run(dir, "for-each-ref", "--format="+format, "--sort=-authordate", "refs/remotes/")
		if err == nil {
			for _, line := range strings.Split(strings.TrimSpace(remoteOut), "\n") {
				if line == "" {
					continue
				}
				// Skip HEAD pointer
				if strings.Contains(line, "/HEAD") {
					continue
				}
				bi := parseBranchLine(line, "")
				bi.IsRemote = true
				result.Remote = append(result.Remote, bi)
			}
		}
	}

	return result, nil
}

func parseBranchLine(line, currentBranch string) BranchInfo {
	parts := strings.SplitN(line, "\t", 7)
	bi := BranchInfo{}

	if len(parts) >= 1 {
		bi.Name = parts[0]
		bi.IsCurrent = parts[0] == currentBranch
	}
	if len(parts) >= 2 {
		bi.Hash = parts[1]
	}
	if len(parts) >= 3 {
		bi.ShortHash = parts[2]
	}
	if len(parts) >= 4 {
		bi.Subject = parts[3]
	}
	if len(parts) >= 5 {
		bi.Date = parts[4]
	}
	if len(parts) >= 6 {
		bi.Upstream = parts[5]
	}
	if len(parts) >= 7 {
		// Parse [ahead N, behind M] or [ahead N] or [behind M] or [gone]
		track := parts[6]
		if track != "" {
			fmt.Sscanf(track, "[ahead %d", &bi.Ahead)
			fmt.Sscanf(track, "[behind %d", &bi.Behind)
			// Handle "ahead X, behind Y"
			if strings.Contains(track, "ahead") && strings.Contains(track, "behind") {
				fmt.Sscanf(track, "[ahead %d, behind %d]", &bi.Ahead, &bi.Behind)
			}
		}
	}

	return bi
}
