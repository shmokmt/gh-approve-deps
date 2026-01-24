# gh-approve-deps

A GitHub CLI extension to automatically approve and merge dependency update PRs from Dependabot and Renovate.

## Features

- 🔍 Detects PRs from Dependabot and Renovate
- 🔒 Approves only patch version updates by default (safe updates)
- ✅ Verifies all CI checks pass before approving
- 🚀 Optionally auto-merges approved PRs

## Installation

```bash
gh extension install shmokmt/gh-approve-deps
```

## Usage

```bash
# Approve patch-only updates with passing CI
gh approve-deps

# Approve and merge
gh approve-deps --merge

# Include minor version updates
gh approve-deps --minor

# Target a specific repository
gh approve-deps --repo owner/repo

# Dry run (preview without taking action)
gh approve-deps --dry-run

```

## Options

| Flag | Short | Description |
|------|-------|-------------|
| `--merge` | | Merge PRs after approving |
| `--minor` | | Include minor version updates |
| `--repo` | `-R` | Target repository (owner/repo) |
| `--dry-run` | `-n` | Preview actions without executing |

## How It Works

### Version Detection

The extension parses PR titles to detect version changes:

```
Bump lodash from 4.17.20 to 4.17.21  → patch ✅
Update axios to 1.5.1                 → detected
chore(deps): update go 1.21.0 -> 1.22.0 → minor ⚠️
```

### Safety Levels

| Level | Updates Approved | Flag |
|-------|------------------|------|
| Default | Patch only (x.y.Z) | - |
| Minor | Patch + Minor (x.Y.z) | `--minor` |

### Approval Criteria

A PR is approved only when:

1. Author is `dependabot[bot]` or `renovate[bot]`
2. Version change matches the selected safety level
3. All CI checks have passed
4. No merge conflicts

## Examples

### Daily Maintenance

```bash
# Review what would be approved
gh approve-deps --dry-run

# Approve and merge all safe updates
gh approve-deps --merge
```

## Requirements

- [GitHub CLI](https://cli.github.com/) v2.0+
- Authenticated via `gh auth login`
- Write access to target repository

## Limitations

Grouped dependency updates (e.g., "Bump the aws group with 3 updates") are not
automatically approved. These PRs contain multiple packages and should be reviewed manually.

Renovate PRs that do not include a source version in the title (e.g., "Update dependency X to 1.2.3")
are only auto-approved when the PR body contains a version range like "1.2.2 -> 1.2.3".
If the source version cannot be determined, the PR is skipped for safety.

## FAQ

### Why only patch updates by default?

Patch updates (e.g., 1.2.3 → 1.2.4) are typically bug fixes and security patches with minimal breaking change risk. Minor and major updates may include breaking changes that require manual review.

### Does this work with GitHub Enterprise?

Yes. The extension uses `gh` CLI which supports GitHub Enterprise:

```bash
gh auth login --hostname github.example.com
gh approve-deps --repo owner/repo
```

### How do I handle monorepos with grouped updates?

Grouped dependency update PRs (e.g., "Bump the aws group with 3 updates") are not automatically approved and will be skipped. These PRs should be reviewed manually.

## Contributing

```bash
# Clone
gh repo clone shmokmt/gh-approve-deps
cd gh-approve-deps

# Build
go build -o gh-approve-deps

# Test locally
./gh-approve-deps --dry-run

# Install local build
gh extension install .
```

## License

MIT
