package approvedeps

import (
	"fmt"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
	graphql "github.com/cli/shurcooL-graphql"
)

// GraphQL input types for mutations
type AddPullRequestReviewInput struct {
	PullRequestID graphql.ID                `json:"pullRequestId"`
	Event         PullRequestReviewEvent    `json:"event"`
}

type PullRequestReviewEvent string

type MergePullRequestInput struct {
	PullRequestID graphql.ID             `json:"pullRequestId"`
	MergeMethod   PullRequestMergeMethod `json:"mergeMethod"`
}

type PullRequestMergeMethod string

// PR represents a pull request with relevant information
type PR struct {
	ID              string
	Number          int
	Title           string
	Body            string
	Author          string
	ChecksPassing   bool
	HasConflicts    bool
	AlreadyApproved bool
}

// Client wraps the GitHub API clients
type Client struct {
	graphql *api.GraphQLClient
}

// NewClient creates a new GitHub API client
func NewClient() (*Client, error) {
	graphql, err := api.DefaultGraphQLClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create GraphQL client: %w", err)
	}

	return &Client{
		graphql: graphql,
	}, nil
}

// CurrentRepo returns the current repository in owner/repo format
func (c *Client) CurrentRepo() (string, error) {
	repo, err := repository.Current()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s", repo.Owner, repo.Name), nil
}

// ListDependencyPRs returns open PRs created by dependency bots
func (c *Client) ListDependencyPRs(owner, repo string) ([]PR, error) {
	var query struct {
		Repository struct {
			PullRequests struct {
				Nodes []struct {
					ID     string
					Number int
					Title  string
					Body   string
					Author struct {
						Login string
					}
					Mergeable      string
					ReviewDecision string
					StatusCheckRollup struct {
						State string
					}
				}
				PageInfo struct {
					HasNextPage bool
					EndCursor   string
				}
			} `graphql:"pullRequests(first: 100, states: OPEN, after: $cursor)"`
		} `graphql:"repository(owner: $owner, name: $repo)"`
	}

	variables := map[string]interface{}{
		"owner":  graphql.String(owner),
		"repo":   graphql.String(repo),
		"cursor": (*graphql.String)(nil),
	}

	var prs []PR

	for {
		if err := c.graphql.Query("ListPRs", &query, variables); err != nil {
			return nil, fmt.Errorf("failed to query PRs: %w", err)
		}

		for _, node := range query.Repository.PullRequests.Nodes {
			// Filter for dependency bot authors
			// Note: GitHub's GraphQL API returns bot usernames without the "[bot]" suffix
			// (e.g., "dependabot", "renovate"), while the REST API includes it
			// (e.g., "dependabot[bot]", "app/renovate"). We use the GraphQL format here.
			author := node.Author.Login
			if author != "dependabot" && author != "renovate" {
				continue
			}

			pr := PR{
				ID:              node.ID,
				Number:          node.Number,
				Title:           node.Title,
				Body:            node.Body,
				Author:          author,
				ChecksPassing:   node.StatusCheckRollup.State == "SUCCESS",
				HasConflicts:    node.Mergeable == "CONFLICTING",
				AlreadyApproved: node.ReviewDecision == "APPROVED",
			}
			prs = append(prs, pr)
		}

		if !query.Repository.PullRequests.PageInfo.HasNextPage {
			break
		}
		endCursor := graphql.String(query.Repository.PullRequests.PageInfo.EndCursor)
		variables["cursor"] = &endCursor
	}

	return prs, nil
}

// ApprovePR approves a pull request
func (c *Client) ApprovePR(prID string) error {
	var mutation struct {
		AddPullRequestReview struct {
			PullRequestReview struct {
				ID string
			}
		} `graphql:"addPullRequestReview(input: $input)"`
	}

	input := AddPullRequestReviewInput{
		PullRequestID: graphql.ID(prID),
		Event:         PullRequestReviewEvent("APPROVE"),
	}

	if err := c.graphql.Mutate("ApprovePR", &mutation, map[string]interface{}{"input": input}); err != nil {
		return fmt.Errorf("failed to approve PR: %w", err)
	}

	return nil
}

// MergePR merges a pull request using squash merge
func (c *Client) MergePR(prID string) error {
	var mutation struct {
		MergePullRequest struct {
			PullRequest struct {
				ID string
			}
		} `graphql:"mergePullRequest(input: $input)"`
	}

	input := MergePullRequestInput{
		PullRequestID: graphql.ID(prID),
		MergeMethod:   PullRequestMergeMethod("SQUASH"),
	}

	if err := c.graphql.Mutate("MergePR", &mutation, map[string]interface{}{"input": input}); err != nil {
		return fmt.Errorf("failed to merge PR: %w", err)
	}

	return nil
}
