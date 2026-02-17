package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// ReviewComment represents a single comment within a review thread.
type ReviewComment struct {
	Body   string `json:"body"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	CreatedAt string `json:"createdAt"`
	DiffHunk  string `json:"diffHunk"`
	URL       string `json:"url"`
}

// ReviewThread represents a pull request review thread.
type ReviewThread struct {
	IsResolved  bool   `json:"isResolved"`
	IsOutdated  bool   `json:"isOutdated"`
	Path        string `json:"path"`
	Line        *int   `json:"line"`
	StartLine   *int   `json:"startLine"`
	DiffSide    string `json:"diffSide"`
	SubjectType string `json:"subjectType"`
	Comments    struct {
		Nodes []ReviewComment `json:"nodes"`
	} `json:"comments"`
}

// PullRequest holds the fetched PR data.
type PullRequest struct {
	Title         string
	Number        int
	URL           string
	Body          string
	ReviewThreads []ReviewThread
}

// graphqlResponse represents the JSON response from the gh api graphql call.
type graphqlResponse struct {
	Data struct {
		Repository struct {
			PullRequest struct {
				Title         string `json:"title"`
				Number        int    `json:"number"`
				URL           string `json:"url"`
				Body          string `json:"body"`
				ReviewThreads struct {
					PageInfo struct {
						HasNextPage bool   `json:"hasNextPage"`
						EndCursor   string `json:"endCursor"`
					} `json:"pageInfo"`
					Nodes []ReviewThread `json:"nodes"`
				} `json:"reviewThreads"`
			} `json:"pullRequest"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

const graphqlQuery = `
query($owner: String!, $repo: String!, $pr_number: Int!, $endCursor: String) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $pr_number) {
      title
      number
      url
      body
      reviewThreads(first: 100, after: $endCursor) {
        pageInfo {
          hasNextPage
          endCursor
        }
        nodes {
          isResolved
          isOutdated
          path
          line
          startLine
          diffSide
          subjectType
          comments(first: 100) {
            nodes {
              body
              author { login }
              createdAt
              diffHunk
              url
            }
          }
        }
      }
    }
  }
}
`

// CheckGHInstalled verifies that the gh CLI is installed and accessible.
func CheckGHInstalled() error {
	cmd := exec.Command("gh", "--version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gh CLI not found. Please install it: https://cli.github.com")
	}
	return nil
}

// CheckGHAuth verifies that the gh CLI is authenticated.
func CheckGHAuth() error {
	cmd := exec.Command("gh", "auth", "status")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gh CLI not authenticated. Please run: gh auth login\n%s", string(output))
	}
	return nil
}

// FetchPullRequest fetches a pull request's data including all unresolved review threads.
func FetchPullRequest(info PRInfo) (*PullRequest, error) {
	var allThreads []ReviewThread
	var pr PullRequest
	var endCursor string
	firstPage := true

	for {
		args := []string{
			"api", "graphql",
			"-F", fmt.Sprintf("owner=%s", info.Owner),
			"-F", fmt.Sprintf("repo=%s", info.Repo),
			"-F", fmt.Sprintf("pr_number=%d", info.Number),
			"-f", fmt.Sprintf("query=%s", graphqlQuery),
		}

		if endCursor != "" {
			args = append(args, "-F", fmt.Sprintf("endCursor=%s", endCursor))
		}

		cmd := exec.Command("gh", args...)
		output, err := cmd.CombinedOutput()
		if err != nil {
			outputStr := strings.TrimSpace(string(output))
			if outputStr != "" {
				return nil, fmt.Errorf("gh api error: %s", outputStr)
			}
			return nil, fmt.Errorf("gh api error: %w", err)
		}

		var resp graphqlResponse
		if err := json.Unmarshal(output, &resp); err != nil {
			return nil, fmt.Errorf("failed to parse GitHub API response: %w", err)
		}

		if len(resp.Errors) > 0 {
			msgs := make([]string, len(resp.Errors))
			for i, e := range resp.Errors {
				msgs[i] = e.Message
			}
			return nil, fmt.Errorf("GitHub API errors: %s", strings.Join(msgs, "; "))
		}

		prData := resp.Data.Repository.PullRequest

		if firstPage {
			pr.Title = prData.Title
			pr.Number = prData.Number
			pr.URL = prData.URL
			pr.Body = prData.Body
			firstPage = false
		}

		// Filter for unresolved threads only.
		for _, thread := range prData.ReviewThreads.Nodes {
			if !thread.IsResolved {
				allThreads = append(allThreads, thread)
			}
		}

		if !prData.ReviewThreads.PageInfo.HasNextPage {
			break
		}
		endCursor = prData.ReviewThreads.PageInfo.EndCursor
	}

	pr.ReviewThreads = allThreads
	return &pr, nil
}
