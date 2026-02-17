package github

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// PRInfo holds the parsed components of a GitHub pull request URL.
type PRInfo struct {
	Owner  string
	Repo   string
	Number int
}

// ParsePRURL parses a GitHub pull request URL and returns its components.
// It accepts URLs in the format:
//
//	https://github.com/owner/repo/pull/123
//	http://github.com/owner/repo/pull/123
//	github.com/owner/repo/pull/123
func ParsePRURL(rawURL string) (PRInfo, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return PRInfo{}, fmt.Errorf("empty URL provided")
	}

	// Add scheme if missing so url.Parse works correctly.
	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return PRInfo{}, fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Hostname() != "github.com" {
		return PRInfo{}, fmt.Errorf("expected github.com host, got %q", parsed.Hostname())
	}

	// Path should be /owner/repo/pull/number
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) != 4 || parts[2] != "pull" {
		return PRInfo{}, fmt.Errorf("invalid PR URL path: expected /owner/repo/pull/number, got %q", parsed.Path)
	}

	owner := parts[0]
	repo := parts[1]
	number, err := strconv.Atoi(parts[3])
	if err != nil || number <= 0 {
		return PRInfo{}, fmt.Errorf("invalid PR number: %q", parts[3])
	}

	return PRInfo{
		Owner:  owner,
		Repo:   repo,
		Number: number,
	}, nil
}
