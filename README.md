# Reviewinator

A CLI tool that fetches unresolved GitHub pull request review threads and saves them as a markdown file, intended for AI agents to read and act on.
100% vibe coded.

The idea behind it is that the last time I fed a PR to a agent, it took way too many tokens.
In this case this provides a tool that provides lean interface for fetching the comments - a single markdown file containing locations and the comments themselves.

## Prerequisites

- **Go 1.21+** - [Install Go](https://go.dev/dl/)
- **GitHub CLI (`gh`)** - [Install gh](https://cli.github.com/)
  - Must be authenticated: `gh auth login`

## Installation

### From source

```sh
git clone https://github.com/daviskregers/reviewinator.git
cd reviewinator
go build -o reviewinator .
```

Move the binary somewhere in your `$PATH`:

```sh
# macOS / Linux
sudo mv reviewinator /usr/local/bin/
```

### Using `go install`

```sh
go install github.com/daviskregers/reviewinator@latest
```

## Usage

```
reviewinator <pr-url> [flags]
```

### Arguments

| Argument   | Description |
|------------|-------------|
| `<pr-url>` | GitHub pull request URL (required) |

### Flags

| Flag | Description |
|------|-------------|
| `-o, --output <dir>` | Output directory (skips interactive picker) |
| `-v, --verbose` | Include diff hunk context in output |
| `-d, --description` | Include PR title and description in output |
| `-h, --help` | Show help message |

### Examples

**Interactive mode** - opens a TUI to select the output directory:

```sh
reviewinator https://github.com/owner/repo/pull/123
```

**Non-interactive mode** - write directly to a directory:

```sh
reviewinator https://github.com/owner/repo/pull/123 -o ./reviews
```

**With all options enabled:**

```sh
reviewinator https://github.com/owner/repo/pull/123 -o ./reviews -v -d
```

### Interactive TUI

When no `-o` flag is provided, an interactive directory picker opens:

- **Arrow keys / j/k** - navigate the directory list
- **/** - start fuzzy filtering
- **Tab** - switch between directory list and option toggles
- **Space / Enter** (on options) - toggle an option on/off
- **Enter** (on directory) - confirm selection
- **Esc** - cancel

The TUI remembers your last-used directories and option states between runs.

## Output

The tool generates a markdown file named `{timestamp}-{pr_number}-{sanitized_title}.md` in the chosen directory.

### Default output (minimal)

```markdown
## Unresolved Review Threads

### Thread 1 — `src/auth/handler.go` (line 42)

**@reviewer** (2026-02-15):
This logic should handle the edge case where the token is expired.

**@author** (2026-02-15):
Good point, I'll fix this.

---
```

### With `-d` (description)

Adds a header block with the PR title, URL, and description.

### With `-v` (verbose)

Adds diff hunk context to each thread showing the surrounding code changes.

## Configuration

Settings are stored at `~/.config/reviewinator/config.json`:

```json
{
  "recent_directories": [
    "/home/user/project/.reviews"
  ],
  "options": {
    "include_description": false,
    "include_diff_hunks": false
  }
}
```

- **recent_directories** - last 20 used output directories (most recent first)
- **options** - last-used toggle states, applied as defaults on next run

## Testing

Run all tests:

```sh
go test ./...
```

Run with verbose output:

```sh
go test ./... -v
```

Run tests for a specific package:

```sh
go test ./internal/github/ -v    # URL parser tests
go test ./internal/markdown/ -v  # Renderer tests
go test ./internal/config/ -v    # Config persistence tests
```

## Project Structure

```
├── main.go                    # Entry point, CLI flag parsing
├── internal/
│   ├── github/
│   │   ├── parser.go          # PR URL parsing and validation
│   │   ├── parser_test.go
│   │   └── client.go          # gh CLI GraphQL client with pagination
│   ├── markdown/
│   │   ├── renderer.go        # Markdown generation with configurable options
│   │   └── renderer_test.go
│   ├── config/
│   │   ├── config.go          # XDG config persistence
│   │   └── config_test.go
│   └── tui/
│       └── picker.go          # Bubbletea interactive directory picker
```

## Platform Support

Works on **macOS** and **Linux**.
