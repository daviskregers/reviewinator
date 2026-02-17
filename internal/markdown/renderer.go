package markdown

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/daviskregers/reviewinator/internal/github"
)

// RenderOptions controls what is included in the markdown output.
type RenderOptions struct {
	IncludeDescription bool
	IncludeDiffHunks   bool
}

// Render generates a markdown string from the given pull request data.
func Render(pr *github.PullRequest, opts RenderOptions) string {
	var b strings.Builder

	if opts.IncludeDescription {
		b.WriteString(fmt.Sprintf("# PR #%d: %s\n\n", pr.Number, pr.Title))
		b.WriteString(fmt.Sprintf("**URL:** %s\n\n", pr.URL))
		if strings.TrimSpace(pr.Body) != "" {
			b.WriteString("**Description:**\n")
			// Indent each line of the description as a blockquote.
			for _, line := range strings.Split(pr.Body, "\n") {
				b.WriteString(fmt.Sprintf("> %s\n", line))
			}
			b.WriteString("\n")
		}
		b.WriteString("---\n\n")
	}

	if len(pr.ReviewThreads) == 0 {
		b.WriteString("No unresolved review threads.\n")
		return b.String()
	}

	b.WriteString("## Unresolved Review Threads\n\n")

	for i, thread := range pr.ReviewThreads {
		// Thread header with file path and line info.
		location := formatLocation(thread)
		b.WriteString(fmt.Sprintf("### Thread %d — `%s`", i+1, thread.Path))
		if location != "" {
			b.WriteString(fmt.Sprintf(" (%s)", location))
		}
		b.WriteString("\n\n")

		// Diff hunk (from the first comment, if requested).
		if opts.IncludeDiffHunks && len(thread.Comments.Nodes) > 0 {
			hunk := thread.Comments.Nodes[0].DiffHunk
			if strings.TrimSpace(hunk) != "" {
				b.WriteString("**Diff context:**\n")
				b.WriteString("```diff\n")
				b.WriteString(hunk)
				if !strings.HasSuffix(hunk, "\n") {
					b.WriteString("\n")
				}
				b.WriteString("```\n\n")
			}
		}

		// Comments.
		for _, comment := range thread.Comments.Nodes {
			author := comment.Author.Login
			if author == "" {
				author = "unknown"
			}
			date := formatDate(comment.CreatedAt)
			b.WriteString(fmt.Sprintf("**@%s** (%s):\n", author, date))
			b.WriteString(comment.Body)
			if !strings.HasSuffix(comment.Body, "\n") {
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}

		b.WriteString("---\n\n")
	}

	return b.String()
}

// GenerateFilename creates the output filename from PR data.
// Format: {YYYYMMDDHHmmss}-{pr_number}-{sanitized_title}.md
func GenerateFilename(pr *github.PullRequest) string {
	timestamp := time.Now().Format("20060102150405")
	title := sanitizeTitle(pr.Title)
	return fmt.Sprintf("%s-%d-%s.md", timestamp, pr.Number, title)
}

func formatLocation(thread github.ReviewThread) string {
	if thread.SubjectType == "FILE" || thread.Line == nil {
		return ""
	}
	if thread.StartLine != nil && *thread.StartLine != *thread.Line {
		return fmt.Sprintf("lines %d-%d", *thread.StartLine, *thread.Line)
	}
	return fmt.Sprintf("line %d", *thread.Line)
}

func formatDate(iso string) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		// Fall back to the raw string if parsing fails.
		return iso
	}
	return t.Format("2006-01-02")
}

var nonAlphanumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func sanitizeTitle(title string) string {
	s := strings.ToLower(title)
	s = nonAlphanumRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 50 {
		s = s[:50]
		s = strings.TrimRight(s, "-")
	}
	if s == "" {
		s = "untitled"
	}
	return s
}
