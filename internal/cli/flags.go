package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// globalFlags holds flags shared across all subcommands.
type globalFlags struct {
	JSON   bool
	Stdout bool   // print to stdout instead of file
	Dir    string // git repo directory
	Out    string // custom output file path
}

func newFlagSet(name string) (*flag.FlagSet, *globalFlags) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	gf := &globalFlags{}
	fs.BoolVar(&gf.JSON, "json", false, "Output as JSON instead of Markdown")
	fs.BoolVar(&gf.Stdout, "stdout", false, "Print to stdout instead of writing file")
	fs.StringVar(&gf.Dir, "dir", "", "Git repository directory (default: current directory)")
	fs.StringVar(&gf.Out, "out", "", "Custom output file path")
	return fs, gf
}

func resolveDir(gf *globalFlags, fallback string) string {
	if gf.Dir != "" {
		return gf.Dir
	}
	return fallback
}

// writeOutput writes content to a file in .gitdoc/ directory, or to stdout if --stdout is set.
// Returns the file path written to (empty if stdout).
func writeOutput(gf *globalFlags, dir, command, content string) error {
	if gf.Stdout {
		fmt.Print(content)
		return nil
	}

	// Determine output path
	var outPath string
	if gf.Out != "" {
		outPath = gf.Out
	} else {
		outPath = defaultOutputPath(dir, command, gf.JSON)
	}

	// Ensure directory exists
	outDir := filepath.Dir(outPath)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("cannot create output directory %s: %w", outDir, err)
	}

	// Write file
	if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("cannot write to %s: %w", outPath, err)
	}

	// Print the absolute path so the agent knows where to read
	absPath, err := filepath.Abs(outPath)
	if err != nil {
		absPath = outPath
	}
	fmt.Println(absPath)

	return nil
}

// defaultOutputPath generates the output file path under .gitdoc/ directory.
// Format: .gitdoc/<command>.<ext>
func defaultOutputPath(dir, command string, isJSON bool) string {
	ext := ".md"
	if isJSON {
		ext = ".json"
	}
	return filepath.Join(dir, ".gitdoc", command+ext)
}

// timestampedOutputPath generates a timestamped output path for archival use.
func timestampedOutputPath(dir, command string, isJSON bool) string {
	ext := ".md"
	if isJSON {
		ext = ".json"
	}
	ts := time.Now().Format("20060102-150405")
	return filepath.Join(dir, ".gitdoc", "archive", command+"-"+ts+ext)
}

// extractPathArg extracts a path or positional argument from remaining args.
// It skips any flags (starting with -).
func extractPathArg(args []string) string {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a
		}
	}
	return ""
}
