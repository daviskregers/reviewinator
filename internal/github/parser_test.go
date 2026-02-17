package github

import (
	"testing"
)

func TestParsePRURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    PRInfo
		wantErr bool
	}{
		{
			name:  "standard https URL",
			input: "https://github.com/daviskregers/some-repository/pull/1234",
			want:  PRInfo{Owner: "daviskregers", Repo: "some-repository", Number: 1234},
		},
		{
			name:  "http URL",
			input: "http://github.com/daviskregers/some-repository/pull/1234",
			want:  PRInfo{Owner: "daviskregers", Repo: "some-repository", Number: 1234},
		},
		{
			name:  "without scheme",
			input: "github.com/daviskregers/some-repository/pull/1234",
			want:  PRInfo{Owner: "daviskregers", Repo: "some-repository", Number: 1234},
		},
		{
			name:  "with trailing slash",
			input: "https://github.com/daviskregers/some-repository/pull/1234/",
			want:  PRInfo{Owner: "daviskregers", Repo: "some-repository", Number: 1234},
		},
		{
			name:  "PR number 1",
			input: "https://github.com/owner/repo/pull/1",
			want:  PRInfo{Owner: "owner", Repo: "repo", Number: 1},
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "not github.com",
			input:   "https://gitlab.com/owner/repo/pull/1",
			wantErr: true,
		},
		{
			name:    "missing pull segment",
			input:   "https://github.com/owner/repo/issues/1",
			wantErr: true,
		},
		{
			name:    "missing PR number",
			input:   "https://github.com/owner/repo/pull",
			wantErr: true,
		},
		{
			name:    "non-numeric PR number",
			input:   "https://github.com/owner/repo/pull/abc",
			wantErr: true,
		},
		{
			name:    "zero PR number",
			input:   "https://github.com/owner/repo/pull/0",
			wantErr: true,
		},
		{
			name:    "negative PR number",
			input:   "https://github.com/owner/repo/pull/-1",
			wantErr: true,
		},
		{
			name:    "too many path segments",
			input:   "https://github.com/owner/repo/pull/1/files",
			wantErr: true,
		},
		{
			name:  "whitespace around URL",
			input: "  https://github.com/owner/repo/pull/42  ",
			want:  PRInfo{Owner: "owner", Repo: "repo", Number: 42},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePRURL(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParsePRURL(%q) expected error, got %+v", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Errorf("ParsePRURL(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("ParsePRURL(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}
