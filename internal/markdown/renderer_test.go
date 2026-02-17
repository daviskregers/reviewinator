package markdown

import (
	"strings"
	"testing"

	"github.com/daviskregers/reviewinator/internal/github"
)

func intPtr(i int) *int {
	return &i
}

func samplePR() *github.PullRequest {
	return &github.PullRequest{
		Title:  "Fix authentication flow",
		Number: 1234,
		URL:    "https://github.com/owner/repo/pull/1234",
		Body:   "This PR fixes the authentication flow\nby handling expired tokens.",
		ReviewThreads: []github.ReviewThread{
			{
				Path:        "src/auth/handler.go",
				Line:        intPtr(42),
				SubjectType: "LINE",
				Comments: struct {
					Nodes []github.ReviewComment `json:"nodes"`
				}{
					Nodes: []github.ReviewComment{
						{
							Body: "This logic should handle the edge case where the token is expired.",
							Author: struct {
								Login string `json:"login"`
							}{Login: "reviewer"},
							CreatedAt: "2026-02-15T10:30:00Z",
							DiffHunk:  "@@ -38,7 +38,9 @@ func handler()\n existing line\n+new line",
							URL:       "https://github.com/owner/repo/pull/1234#discussion_r1",
						},
						{
							Body: "Good point, I'll fix this.",
							Author: struct {
								Login string `json:"login"`
							}{Login: "author"},
							CreatedAt: "2026-02-15T11:00:00Z",
							DiffHunk:  "@@ -38,7 +38,9 @@ func handler()\n existing line\n+new line",
							URL:       "https://github.com/owner/repo/pull/1234#discussion_r2",
						},
					},
				},
			},
			{
				Path:        "src/auth/handler.go",
				Line:        intPtr(85),
				StartLine:   intPtr(80),
				SubjectType: "LINE",
				Comments: struct {
					Nodes []github.ReviewComment `json:"nodes"`
				}{
					Nodes: []github.ReviewComment{
						{
							Body: "Consider extracting this into a separate function.",
							Author: struct {
								Login string `json:"login"`
							}{Login: "reviewer"},
							CreatedAt: "2026-02-15T10:35:00Z",
							DiffHunk:  "@@ -78,10 +78,12 @@ func validate()\n some code",
							URL:       "https://github.com/owner/repo/pull/1234#discussion_r3",
						},
					},
				},
			},
		},
	}
}

func TestRender_MinimalOutput(t *testing.T) {
	pr := samplePR()
	result := Render(pr, RenderOptions{
		IncludeDescription: false,
		IncludeDiffHunks:   false,
	})

	// Should NOT contain PR header.
	if strings.Contains(result, "# PR #1234") {
		t.Error("minimal output should not contain PR header")
	}
	if strings.Contains(result, "**URL:**") {
		t.Error("minimal output should not contain URL")
	}
	if strings.Contains(result, "**Description:**") {
		t.Error("minimal output should not contain description")
	}

	// Should contain thread info.
	if !strings.Contains(result, "## Unresolved Review Threads") {
		t.Error("should contain section header")
	}
	if !strings.Contains(result, "`src/auth/handler.go` (line 42)") {
		t.Error("should contain file path with line number")
	}
	if !strings.Contains(result, "`src/auth/handler.go` (lines 80-85)") {
		t.Error("should contain multi-line range")
	}
	if !strings.Contains(result, "**@reviewer** (2026-02-15):") {
		t.Error("should contain comment author and date")
	}
	if !strings.Contains(result, "Good point, I'll fix this.") {
		t.Error("should contain reply comment")
	}

	// Should NOT contain diff hunks.
	if strings.Contains(result, "```diff") {
		t.Error("minimal output should not contain diff hunks")
	}
}

func TestRender_WithDescription(t *testing.T) {
	pr := samplePR()
	result := Render(pr, RenderOptions{
		IncludeDescription: true,
		IncludeDiffHunks:   false,
	})

	if !strings.Contains(result, "# PR #1234: Fix authentication flow") {
		t.Error("should contain PR title")
	}
	if !strings.Contains(result, "**URL:** https://github.com/owner/repo/pull/1234") {
		t.Error("should contain URL")
	}
	if !strings.Contains(result, "> This PR fixes the authentication flow") {
		t.Error("should contain description as blockquote")
	}
}

func TestRender_WithDiffHunks(t *testing.T) {
	pr := samplePR()
	result := Render(pr, RenderOptions{
		IncludeDescription: false,
		IncludeDiffHunks:   true,
	})

	if !strings.Contains(result, "```diff") {
		t.Error("should contain diff code block")
	}
	if !strings.Contains(result, "@@ -38,7 +38,9 @@ func handler()") {
		t.Error("should contain diff hunk content")
	}
}

func TestRender_AllOptions(t *testing.T) {
	pr := samplePR()
	result := Render(pr, RenderOptions{
		IncludeDescription: true,
		IncludeDiffHunks:   true,
	})

	if !strings.Contains(result, "# PR #1234") {
		t.Error("should contain PR header")
	}
	if !strings.Contains(result, "```diff") {
		t.Error("should contain diff hunks")
	}
	if !strings.Contains(result, "## Unresolved Review Threads") {
		t.Error("should contain threads section")
	}
}

func TestRender_NoThreads(t *testing.T) {
	pr := &github.PullRequest{
		Title:         "Empty PR",
		Number:        1,
		URL:           "https://github.com/owner/repo/pull/1",
		ReviewThreads: nil,
	}
	result := Render(pr, RenderOptions{})
	if !strings.Contains(result, "No unresolved review threads.") {
		t.Error("should indicate no threads")
	}
}

func TestRender_FileLevel(t *testing.T) {
	pr := &github.PullRequest{
		Title:  "Test",
		Number: 1,
		URL:    "https://github.com/owner/repo/pull/1",
		ReviewThreads: []github.ReviewThread{
			{
				Path:        "README.md",
				Line:        nil,
				SubjectType: "FILE",
				Comments: struct {
					Nodes []github.ReviewComment `json:"nodes"`
				}{
					Nodes: []github.ReviewComment{
						{
							Body: "Update the README.",
							Author: struct {
								Login string `json:"login"`
							}{Login: "reviewer"},
							CreatedAt: "2026-02-15T10:30:00Z",
						},
					},
				},
			},
		},
	}
	result := Render(pr, RenderOptions{})
	// File-level comment should not have line number.
	if strings.Contains(result, "(line") {
		t.Error("file-level thread should not show line number")
	}
	if !strings.Contains(result, "`README.md`") {
		t.Error("should contain file path")
	}
}

func TestGenerateFilename(t *testing.T) {
	pr := &github.PullRequest{
		Title:  "Fix authentication flow!",
		Number: 1234,
	}
	filename := GenerateFilename(pr)

	if !strings.HasSuffix(filename, ".md") {
		t.Errorf("filename should end with .md, got %q", filename)
	}
	if !strings.Contains(filename, "-1234-") {
		t.Errorf("filename should contain PR number, got %q", filename)
	}
	if !strings.Contains(filename, "fix-authentication-flow") {
		t.Errorf("filename should contain sanitized title, got %q", filename)
	}
}

func TestSanitizeTitle(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Fix authentication flow", "fix-authentication-flow"},
		{"Add feature #123", "add-feature-123"},
		{"UPPER CASE", "upper-case"},
		{"special!@#chars", "special-chars"},
		{"", "untitled"},
		{strings.Repeat("a", 100), strings.Repeat("a", 50)},
	}

	for _, tt := range tests {
		got := sanitizeTitle(tt.input)
		if got != tt.want {
			t.Errorf("sanitizeTitle(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
