package approvedeps

import "testing"

func TestParsePRTitle(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		wantPkg     string
		wantFrom    string
		wantTo      string
		wantErr     bool
	}{
		// Dependabot patterns
		{
			name:     "Dependabot simple bump",
			title:    "Bump lodash from 4.17.20 to 4.17.21",
			wantPkg:  "lodash",
			wantFrom: "4.17.20",
			wantTo:   "4.17.21",
		},
		{
			name:     "Dependabot scoped package",
			title:    "Bump @types/node from 18.0.0 to 18.0.1",
			wantPkg:  "@types/node",
			wantFrom: "18.0.0",
			wantTo:   "18.0.1",
		},
		{
			name:     "Dependabot with path",
			title:    "Bump @types/node from 18.0.0 to 18.0.1 in /frontend",
			wantPkg:  "@types/node",
			wantFrom: "18.0.0",
			wantTo:   "18.0.1",
		},
		{
			name:     "Dependabot Go module",
			title:    "Bump golang.org/x/text from 0.3.7 to 0.3.8",
			wantPkg:  "golang.org/x/text",
			wantFrom: "0.3.7",
			wantTo:   "0.3.8",
		},

		// Dependabot with conventional commit prefix (configured via dependabot.yml)
		{
			name:     "Dependabot with chore(deps) prefix",
			title:    "chore(deps): bump active_hash from 3.3.1 to 4.0.0",
			wantPkg:  "active_hash",
			wantFrom: "3.3.1",
			wantTo:   "4.0.0",
		},
		{
			name:     "Dependabot with chore(deps-dev) prefix",
			title:    "chore(deps-dev): bump test-prof from 1.4.4 to 1.5.0",
			wantPkg:  "test-prof",
			wantFrom: "1.4.4",
			wantTo:   "1.5.0",
		},
		{
			name:     "Dependabot with auto merged prefix",
			title:    "(auto merged) chore(deps-dev): bump rspec from 3.12.0 to 3.13.0",
			wantPkg:  "rspec",
			wantFrom: "3.12.0",
			wantTo:   "3.13.0",
		},
		{
			name:     "Dependabot with prefix and path",
			title:    "chore(deps): bump lodash from 4.17.20 to 4.17.21 in /frontend",
			wantPkg:  "lodash",
			wantFrom: "4.17.20",
			wantTo:   "4.17.21",
		},

		// Renovate patterns
		{
			name:     "Renovate update dependency",
			title:    "Update dependency lodash to v4.17.21",
			wantPkg:  "lodash",
			wantFrom: "",
			wantTo:   "4.17.21",
		},
		{
			name:     "Renovate chore with arrow",
			title:    "chore(deps): update go 1.21.0 -> 1.22.0",
			wantPkg:  "go",
			wantFrom: "1.21.0",
			wantTo:   "1.22.0",
		},
		{
			name:     "Renovate update module",
			title:    "Update module golang.org/x/text to v0.14.0",
			wantPkg:  "golang.org/x/text",
			wantFrom: "",
			wantTo:   "0.14.0",
		},
		{
			name:     "Renovate chore update module",
			title:    "chore(deps): update module golang.org/x/text to v0.14.0",
			wantPkg:  "golang.org/x/text",
			wantFrom: "",
			wantTo:   "0.14.0",
		},
		{
			name:     "Renovate fix with arrow",
			title:    "fix(deps): update module github.com/foo/bar 1.0.0 -> 1.0.1",
			wantPkg:  "github.com/foo/bar",
			wantFrom: "1.0.0",
			wantTo:   "1.0.1",
		},

		// Error cases
		{
			name:    "Unrecognized pattern",
			title:   "Add new feature",
			wantErr: true,
		},
		{
			name:    "Empty title",
			title:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := ParsePRTitle(tt.title)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParsePRTitle() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("ParsePRTitle() unexpected error: %v", err)
				return
			}
			if info.PackageName != tt.wantPkg {
				t.Errorf("PackageName = %q, want %q", info.PackageName, tt.wantPkg)
			}
			if info.FromVersion != tt.wantFrom {
				t.Errorf("FromVersion = %q, want %q", info.FromVersion, tt.wantFrom)
			}
			if info.ToVersion != tt.wantTo {
				t.Errorf("ToVersion = %q, want %q", info.ToVersion, tt.wantTo)
			}
		})
	}
}

func TestExtractVersionFromBody(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantFrom string
		wantTo   string
	}{
		{
			name:     "Arrow with spaces",
			body:     "Update lodash from 4.17.20 -> 4.17.21",
			wantFrom: "4.17.20",
			wantTo:   "4.17.21",
		},
		{
			name:     "Unicode arrow",
			body:     "4.17.20 → 4.17.21",
			wantFrom: "4.17.20",
			wantTo:   "4.17.21",
		},
		{
			name:     "Version with v prefix",
			body:     "v0.13.0 -> v0.14.0",
			wantFrom: "0.13.0",
			wantTo:   "0.14.0",
		},
		{
			name:     "Pre-release version",
			body:     "1.2.3-beta.1 -> 1.2.3",
			wantFrom: "1.2.3-beta.1",
			wantTo:   "1.2.3",
		},
		{
			name:     "Build metadata version",
			body:     "1.0.0-alpha+001 -> 1.0.0",
			wantFrom: "1.0.0-alpha+001",
			wantTo:   "1.0.0",
		},
		{
			name:     "Markdown link format",
			body:     "[1.2.3 -> 1.2.4](https://example.com)",
			wantFrom: "1.2.3",
			wantTo:   "1.2.4",
		},
		{
			name:     "Version in table",
			body:     "| package | 1.0.0 -> 1.0.1 |",
			wantFrom: "1.0.0",
			wantTo:   "1.0.1",
		},
		{
			name:     "Renovate table format with backticks",
			body:     "| [actions/checkout](https://github.com/actions/checkout) | action | patch | `v6.0.1` → `v6.0.2` |",
			wantFrom: "6.0.1",
			wantTo:   "6.0.2",
		},
		{
			name:     "Renovate backticks with arrow",
			body:     "`v1.0.30` → `v1.0.34`",
			wantFrom: "1.0.30",
			wantTo:   "1.0.34",
		},
		{
			name:     "Multi-line body with version",
			body:     "This PR updates the dependency.\n\nChanges: 2.0.0 -> 2.1.0\n\nSee release notes.",
			wantFrom: "2.0.0",
			wantTo:   "2.1.0",
		},
		{
			name:     "No version info",
			body:     "This is a regular PR body without version info.",
			wantFrom: "",
			wantTo:   "",
		},
		{
			name:     "Empty body",
			body:     "",
			wantFrom: "",
			wantTo:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := ExtractVersionFromBody(tt.body)
			if from != tt.wantFrom {
				t.Errorf("ExtractVersionFromBody() from = %q, want %q", from, tt.wantFrom)
			}
			if to != tt.wantTo {
				t.Errorf("ExtractVersionFromBody() to = %q, want %q", to, tt.wantTo)
			}
		})
	}
}

func TestParsePRTitleWithBody(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		body     string
		wantPkg  string
		wantFrom string
		wantTo   string
		wantErr  bool
	}{
		{
			name:     "Title has from version - body ignored",
			title:    "Bump lodash from 4.17.20 to 4.17.21",
			body:     "1.0.0 -> 1.0.1",
			wantPkg:  "lodash",
			wantFrom: "4.17.20",
			wantTo:   "4.17.21",
		},
		{
			name:     "Renovate title without from - extract from body",
			title:    "Update dependency lodash to v4.17.21",
			body:     "4.17.20 -> 4.17.21",
			wantPkg:  "lodash",
			wantFrom: "4.17.20",
			wantTo:   "4.17.21",
		},
		{
			name:     "Renovate title without from - body also empty",
			title:    "Update dependency lodash to v4.17.21",
			body:     "",
			wantPkg:  "lodash",
			wantFrom: "",
			wantTo:   "4.17.21",
		},
		{
			name:     "Renovate title without from - body has no version",
			title:    "Update dependency lodash to v4.17.21",
			body:     "This updates the dependency",
			wantPkg:  "lodash",
			wantFrom: "",
			wantTo:   "4.17.21",
		},
		{
			name:     "Renovate module pattern with body fallback",
			title:    "Update module golang.org/x/text to v0.14.0",
			body:     "0.13.0 → 0.14.0",
			wantPkg:  "golang.org/x/text",
			wantFrom: "0.13.0",
			wantTo:   "0.14.0",
		},
		{
			name:     "Renovate action update with backtick body",
			title:    "chore(deps): update actions/checkout action to v6.0.2",
			body:     "| [actions/checkout](https://github.com/actions/checkout) | action | patch | `v6.0.1` → `v6.0.2` |",
			wantPkg:  "actions/checkout action",
			wantFrom: "6.0.1",
			wantTo:   "6.0.2",
		},
		{
			name:    "Unrecognized title - error",
			title:   "Add new feature",
			body:    "1.0.0 -> 1.0.1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := ParsePRTitleWithBody(tt.title, tt.body)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParsePRTitleWithBody() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("ParsePRTitleWithBody() unexpected error: %v", err)
				return
			}
			if info.PackageName != tt.wantPkg {
				t.Errorf("PackageName = %q, want %q", info.PackageName, tt.wantPkg)
			}
			if info.FromVersion != tt.wantFrom {
				t.Errorf("FromVersion = %q, want %q", info.FromVersion, tt.wantFrom)
			}
			if info.ToVersion != tt.wantTo {
				t.Errorf("ToVersion = %q, want %q", info.ToVersion, tt.wantTo)
			}
		})
	}
}
