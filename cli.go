package approvedeps

import (
	"fmt"
	"os"
	"strings"
)

// CLI represents the command-line interface structure for Kong
type CLI struct {
	Merge  bool   `help:"Merge PRs after approving"`
	Minor  bool   `help:"Include minor version updates"`
	Repo   string `short:"R" help:"Target repository (owner/repo)"`
	DryRun bool   `short:"n" help:"Preview actions without executing"`
}

// Run executes the main logic of the CLI
func (c *CLI) Run() error {
	// Initialize GitHub client
	client, err := NewClient()
	if err != nil {
		return fmt.Errorf("failed to create GitHub client: %w", err)
	}

	// Determine target repository
	repo := c.Repo
	if repo == "" {
		repo, err = client.CurrentRepo()
		if err != nil {
			return fmt.Errorf("failed to determine repository: %w", err)
		}
	}

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid repository format: %s (expected owner/repo)", repo)
	}
	owner, repoName := parts[0], parts[1]

	// Get open PRs from dependency bots
	prs, err := client.ListDependencyPRs(owner, repoName)
	if err != nil {
		return fmt.Errorf("failed to list PRs: %w", err)
	}

	// Determine merge method if --merge is set
	var mergeMethod PullRequestMergeMethod
	if c.Merge {
		mergeMethod, err = client.GetMergeMethod(owner, repoName)
		if err != nil {
			return fmt.Errorf("failed to determine merge method: %w", err)
		}
	}

	if len(prs) == 0 {
		fmt.Println("No dependency update PRs found")
		return nil
	}

	// Determine allowed update level
	allowedLevel := PatchOnly
	if c.Minor {
		allowedLevel = MinorOrPatch
	}

	// Process each PR
	var approved, merged, skipped int
	for _, pr := range prs {
		// Parse PR title (with body fallback for version info)
		info, err := ParsePRTitleWithBody(pr.Title, pr.Body)
		if err != nil {
			fmt.Printf("  [SKIP] #%d: %s (unable to parse title)\n", pr.Number, pr.Title)
			skipped++
			continue
		}

		// Check version update type
		updateType := CompareUpdateType(info.FromVersion, info.ToVersion)
		if !IsAllowed(updateType, allowedLevel) {
			fmt.Printf("  [SKIP] #%d: %s (%s update not allowed)\n", pr.Number, pr.Title, updateType)
			skipped++
			continue
		}

		// Check CI status
		if !pr.ChecksPassing {
			fmt.Printf("  [SKIP] #%d: %s (CI checks not passing)\n", pr.Number, pr.Title)
			skipped++
			continue
		}

		// Check merge conflicts
		if pr.HasConflicts {
			fmt.Printf("  [SKIP] #%d: %s (merge conflicts)\n", pr.Number, pr.Title)
			skipped++
			continue
		}

		// Check if already approved by current user
		if pr.AlreadyApproved {
			// Still try to merge if --merge is set
			if c.Merge {
				if c.DryRun {
					fmt.Printf("  [MERGE] #%d: %s (already approved)\n", pr.Number, pr.Title)
					merged++
				} else {
					if err := client.MergePR(pr.ID, mergeMethod); err != nil {
						fmt.Fprintf(os.Stderr, "  [ERROR] Failed to merge #%d: %v\n", pr.Number, err)
					} else {
						fmt.Printf("  [MERGED] #%d: %s\n", pr.Number, pr.Title)
						merged++
					}
				}
			} else {
				fmt.Printf("  [SKIP] #%d: %s (already approved)\n", pr.Number, pr.Title)
				skipped++
			}
			continue
		}

		// Approve PR
		if c.DryRun {
			action := "APPROVE"
			if c.Merge {
				action = "APPROVE+MERGE"
			}
			fmt.Printf("  [%s] #%d: %s (%s: %s -> %s)\n",
				action, pr.Number, pr.Title, updateType, info.FromVersion, info.ToVersion)
			approved++
			continue
		}

		if err := client.ApprovePR(pr.ID); err != nil {
			fmt.Fprintf(os.Stderr, "  [ERROR] Failed to approve #%d: %v\n", pr.Number, err)
			continue
		}
		fmt.Printf("  [APPROVED] #%d: %s\n", pr.Number, pr.Title)
		approved++

		// Merge if requested
		if c.Merge {
			if err := client.MergePR(pr.ID, mergeMethod); err != nil {
				fmt.Fprintf(os.Stderr, "  [ERROR] Failed to merge #%d: %v\n", pr.Number, err)
			} else {
				fmt.Printf("  [MERGED] #%d: %s\n", pr.Number, pr.Title)
				merged++
			}
		}
	}

	// Print summary
	if c.DryRun {
		fmt.Printf("\nDry run summary: %d would be approved", approved)
		if c.Merge {
			fmt.Printf(" and merged")
			if merged > 0 {
				fmt.Printf(", %d already approved would be merged", merged)
			}
		}
		fmt.Printf(", %d skipped\n", skipped)
	} else {
		fmt.Printf("\nSummary: %d approved, %d merged, %d skipped\n", approved, merged, skipped)
	}

	return nil
}
