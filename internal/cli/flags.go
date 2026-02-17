package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// parseFlags is a helper that creates a flagset with common global flags.
// It returns the flagset, output format, and directory.
type globalFlags struct {
	JSON bool
	Dir  string
}

func newFlagSet(name string) (*flag.FlagSet, *globalFlags) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	gf := &globalFlags{}
	fs.BoolVar(&gf.JSON, "json", false, "Output as JSON instead of Markdown")
	fs.StringVar(&gf.Dir, "dir", "", "Git repository directory (default: current directory)")
	return fs, gf
}

func resolveDir(gf *globalFlags, fallback string) string {
	if gf.Dir != "" {
		return gf.Dir
	}
	return fallback
}

// output prints the content to stdout.
func output(content string) {
	fmt.Print(content)
}

// outputOrErr renders and prints, or returns an error for JSON marshal failures.
func outputOrErr(content string, err error) error {
	if err != nil {
		return err
	}
	fmt.Print(content)
	return nil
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

// errExit prints an error to stderr.
func errExit(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
}
