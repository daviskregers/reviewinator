package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/daviskregers/reviewinator/internal/config"
	gh "github.com/daviskregers/reviewinator/internal/github"
	"github.com/daviskregers/reviewinator/internal/markdown"
	"github.com/daviskregers/reviewinator/internal/tui"
)

const usage = `Usage: reviewinator <pr-url> [flags]

Fetch unresolved GitHub PR review threads and save them as markdown.

Arguments:
  <pr-url>    GitHub pull request URL (e.g. https://github.com/owner/repo/pull/123)

Flags:
  -o, --output <dir>    Output directory (skip interactive picker)
  -v, --verbose         Include diff hunks in output
  -d, --description     Include PR title and description in output
  -h, --help            Show this help message
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse flags.
	var (
		outputDir   string
		verbose     bool
		description bool
		showHelp    bool
	)

	fs := flag.NewFlagSet("reviewinator", flag.ContinueOnError)
	fs.StringVar(&outputDir, "output", "", "Output directory (skip interactive picker)")
	fs.StringVar(&outputDir, "o", "", "Output directory (shorthand)")
	fs.BoolVar(&verbose, "verbose", false, "Include diff hunks in output")
	fs.BoolVar(&verbose, "v", false, "Include diff hunks (shorthand)")
	fs.BoolVar(&description, "description", false, "Include PR title and description")
	fs.BoolVar(&description, "d", false, "Include PR description (shorthand)")
	fs.BoolVar(&showHelp, "help", false, "Show help message")
	fs.BoolVar(&showHelp, "h", false, "Show help (shorthand)")

	fs.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}

	if showHelp || fs.NArg() == 0 {
		fmt.Print(usage)
		if showHelp {
			return nil
		}
		return fmt.Errorf("missing PR URL argument")
	}

	prURL := fs.Arg(0)

	// Parse PR URL.
	prInfo, err := gh.ParsePRURL(prURL)
	if err != nil {
		return fmt.Errorf("invalid PR URL: %w\nExpected format: https://github.com/owner/repo/pull/number", err)
	}

	// Check gh CLI.
	if err := gh.CheckGHInstalled(); err != nil {
		return err
	}
	if err := gh.CheckGHAuth(); err != nil {
		return err
	}

	// Load config.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Determine output directory and options.
	var (
		dir           string
		inclDesc      = cfg.Options.IncludeDescription
		inclDiffHunks = cfg.Options.IncludeDiffHunks
	)

	// Track whether CLI flags were explicitly set.
	verboseSet := false
	descSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "verbose" || f.Name == "v" {
			verboseSet = true
		}
		if f.Name == "description" || f.Name == "d" {
			descSet = true
		}
	})

	if outputDir != "" {
		// Non-interactive mode.
		dir = expandPath(outputDir)
		if verboseSet {
			inclDiffHunks = verbose
		}
		if descSet {
			inclDesc = description
		}
	} else {
		// Interactive TUI mode.
		result, err := tui.Run(cfg)
		if err != nil {
			return fmt.Errorf("TUI error: %w", err)
		}
		if result.Cancelled {
			fmt.Println("Cancelled.")
			return nil
		}
		dir = result.Directory
		inclDiffHunks = result.IncludeDiffHunks
		inclDesc = result.IncludeDescription

		// CLI flags override TUI selections if explicitly provided.
		if verboseSet {
			inclDiffHunks = verbose
		}
		if descSet {
			inclDesc = description
		}
	}

	// Fetch PR data.
	fmt.Printf("Fetching PR #%d from %s/%s...\n", prInfo.Number, prInfo.Owner, prInfo.Repo)
	pr, err := gh.FetchPullRequest(prInfo)
	if err != nil {
		return fmt.Errorf("failed to fetch PR: %w", err)
	}

	fmt.Printf("Found %d unresolved review thread(s).\n", len(pr.ReviewThreads))

	// Render markdown.
	content := markdown.Render(pr, markdown.RenderOptions{
		IncludeDescription: inclDesc,
		IncludeDiffHunks:   inclDiffHunks,
	})

	// Ensure output directory exists.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write file.
	filename := markdown.GenerateFilename(pr)
	outPath := filepath.Join(dir, filename)
	if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Update config.
	cfg.AddRecentDirectory(dir)
	cfg.Options.IncludeDescription = inclDesc
	cfg.Options.IncludeDiffHunks = inclDiffHunks
	if err := cfg.Save(); err != nil {
		// Non-fatal: just warn.
		fmt.Fprintf(os.Stderr, "Warning: failed to save config: %v\n", err)
	}

	fmt.Printf("Saved to: %s\n", outPath)
	return nil
}

// expandPath expands ~ to the user's home directory.
func expandPath(path string) string {
	if len(path) > 0 && path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[1:])
	}
	return path
}
