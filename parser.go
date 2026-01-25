package approvedeps

import (
	"fmt"
	"regexp"
	"strings"
)

// DependencyUpdate contains parsed information about a dependency update
type DependencyUpdate struct {
	PackageName string
	FromVersion string
	ToVersion   string
	Ecosystem   string
}

// Patterns for parsing PR titles
var (
	// Dependabot patterns
	// By default, Dependabot uses "Bump X from Y to Z" without any prefix.
	// However, when commit-message is configured in dependabot.yml with prefix and include: scope,
	// it produces "chore(deps): bump X from Y to Z" format.
	// We support both patterns for compatibility with different repository configurations.
	//
	// Default format (no dependabot.yml commit-message config):
	// "Bump lodash from 4.17.20 to 4.17.21"
	// "Bump @types/node from 18.0.0 to 18.0.1 in /path"
	dependabotBumpPattern = regexp.MustCompile(`^Bump\s+(.+?)\s+from\s+([\d.]+(?:-[\w.]+)?)\s+to\s+([\d.]+(?:-[\w.]+)?)(?:\s+in\s+.+)?$`)

	// With commit-message prefix configured in dependabot.yml:
	// "chore(deps): bump active_hash from 3.3.1 to 4.0.0"
	// "chore(deps-dev): bump test-prof from 1.4.4 to 1.5.0"
	// "(auto merged) chore(deps): bump X from Y to Z"
	dependabotPrefixBumpPattern = regexp.MustCompile(`^(?:\(auto merged\)\s*)?(?:chore|fix|build)\(deps(?:-dev)?\):\s*[Bb]ump\s+(.+?)\s+from\s+([\d.]+(?:-[\w.]+)?)\s+to\s+([\d.]+(?:-[\w.]+)?)(?:\s+in\s+.+)?$`)

	// Renovate patterns
	// "Update dependency lodash to v4.17.21"
	// "Update dependency lodash to 4.17.21"
	renovateUpdatePattern = regexp.MustCompile(`^(?:chore\(deps\):\s*)?[Uu]pdate\s+(?:dependency\s+)?(.+?)\s+to\s+v?([\d.]+(?:-[\w.]+)?)$`)

	// "chore(deps): update go 1.21.0 -> 1.22.0"
	// "fix(deps): update module golang.org/x/text to v0.14.0"
	renovateArrowPattern = regexp.MustCompile(`^(?:chore|fix|build)\(deps\):\s*[Uu]pdate\s+(?:module\s+)?(.+?)\s+([\d.]+(?:-[\w.]+)?)\s*(?:->|→)\s*([\d.]+(?:-[\w.]+)?)$`)

	// "Update module golang.org/x/text to v0.14.0"
	renovateModulePattern = regexp.MustCompile(`^(?:chore\(deps\):\s*)?[Uu]pdate\s+module\s+(.+?)\s+to\s+v?([\d.]+(?:-[\w.]+)?)$`)

	// "chore(deps): update dependency @types/node to v18.0.1"
	renovatePrefixPattern = regexp.MustCompile(`^(?:chore|fix|build)\(deps(?:-dev)?\):\s*[Uu]pdate\s+(?:dependency\s+)?(.+?)\s+to\s+v?([\d.]+(?:-[\w.]+)?)$`)

	// Pattern for extracting version from PR body
	// Matches: "1.2.3 -> 1.2.4", "v1.2.3 → v1.2.4", "`v1.2.3` → `v1.2.4`" (Renovate format)
	// "1.2.3-beta.1 -> 1.2.3", "1.0.0-alpha+001 -> 1.0.0"
	bodyVersionPattern = regexp.MustCompile("[`]?v?(\\d+\\.[\\d.]+(?:-[\\w.]+)?(?:\\+[\\w.]+)?)[`]?\\s*(?:->|→)\\s*[`]?v?(\\d+\\.[\\d.]+(?:-[\\w.]+)?(?:\\+[\\w.]+)?)[`]?")
)

// ParsePRTitle extracts package and version information from a PR title
func ParsePRTitle(title string) (*DependencyUpdate, error) {
	title = strings.TrimSpace(title)

	// Try Dependabot bump pattern (default, no prefix)
	if matches := dependabotBumpPattern.FindStringSubmatch(title); matches != nil {
		return &DependencyUpdate{
			PackageName: matches[1],
			FromVersion: normalizeVersion(matches[2]),
			ToVersion:   normalizeVersion(matches[3]),
		}, nil
	}

	// Try Dependabot bump pattern with conventional commit prefix
	if matches := dependabotPrefixBumpPattern.FindStringSubmatch(title); matches != nil {
		return &DependencyUpdate{
			PackageName: matches[1],
			FromVersion: normalizeVersion(matches[2]),
			ToVersion:   normalizeVersion(matches[3]),
		}, nil
	}

	// Try Renovate arrow pattern (has from and to versions)
	if matches := renovateArrowPattern.FindStringSubmatch(title); matches != nil {
		return &DependencyUpdate{
			PackageName: matches[1],
			FromVersion: normalizeVersion(matches[2]),
			ToVersion:   normalizeVersion(matches[3]),
		}, nil
	}

	// Try Renovate module pattern (must be before update pattern to avoid capturing "module" as part of package name)
	if matches := renovateModulePattern.FindStringSubmatch(title); matches != nil {
		return &DependencyUpdate{
			PackageName: matches[1],
			FromVersion: "",
			ToVersion:   normalizeVersion(matches[2]),
		}, nil
	}

	// Try Renovate prefix pattern (must be before generic update pattern)
	if matches := renovatePrefixPattern.FindStringSubmatch(title); matches != nil {
		return &DependencyUpdate{
			PackageName: matches[1],
			FromVersion: "",
			ToVersion:   normalizeVersion(matches[2]),
		}, nil
	}

	// Try Renovate update pattern (only has target version)
	if matches := renovateUpdatePattern.FindStringSubmatch(title); matches != nil {
		return &DependencyUpdate{
			PackageName: matches[1],
			FromVersion: "", // Unknown, will need to compare differently
			ToVersion:   normalizeVersion(matches[2]),
		}, nil
	}

	return nil, fmt.Errorf("unable to parse PR title: %s", title)
}

// normalizeVersion removes 'v' prefix and normalizes the version string
func normalizeVersion(version string) string {
	version = strings.TrimPrefix(version, "v")
	return version
}

// ExtractVersionFromBody extracts version information from PR body
// Returns from and to versions if found
func ExtractVersionFromBody(body string) (from, to string) {
	matches := bodyVersionPattern.FindStringSubmatch(body)
	if matches != nil {
		return matches[1], matches[2]
	}
	return "", ""
}

// ParsePRTitleWithBody extracts package and version information from a PR title,
// falling back to PR body for version information if needed
func ParsePRTitleWithBody(title, body string) (*DependencyUpdate, error) {
	info, err := ParsePRTitle(title)
	if err != nil {
		return nil, err
	}

	// If FromVersion is empty, try to extract from body
	if info.FromVersion == "" && body != "" {
		from, to := ExtractVersionFromBody(body)
		if from != "" {
			info.FromVersion = from
			// Update ToVersion if body provides it and it's more accurate
			if to != "" {
				info.ToVersion = to
			}
		}
	}

	return info, nil
}
