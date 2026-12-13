package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

const closingIssuesQuery = `query($id: ID!, $after: String) {
  node(id: $id) { ... on PullRequest {
    closingIssuesReferences(first: 100, after: $after) {
      pageInfo { hasNextPage endCursor }
      nodes { url body }
    }
  } }
}`

func ClosingIssues(opts Options, nodeID string) ([]model.PRComment, error) {
	if nodeID == "" {
		return nil, errors.New("closing issues require a pull request node ID")
	}
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	// Auto-merge verification must use the current set of linked issues.
	request := resource.Request{Name: "pull-request-closing-issues", Scope: opts.readScope(token), ID: strings.ToLower(opts.Repo) + ":" + nodeID, TTL: 30 * time.Second, Force: true}
	return resource.Read(opts.context(), request, func(ctx context.Context) ([]model.PRComment, error) {
		return loadClosingIssues(ctx, token, nodeID)
	})
}

func loadClosingIssues(ctx context.Context, token, nodeID string) ([]model.PRComment, error) {
	var issues []model.PRComment
	vars := map[string]any{"id": nodeID}
	seen := make(map[string]bool)
	for {
		data, _, err := postGraphQL(ctx, token, graphqlEndpoint(), activity.KindGraphQL, closingIssuesQuery, vars)
		if err != nil {
			return nil, err
		}
		var result struct {
			Data struct {
				Node struct {
					ClosingIssuesReferences struct {
						PageInfo *graphQLPageInfo
						Nodes    []model.PRComment
					}
				}
			}
		}
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, fmt.Errorf("decode linked issues: %w", err)
		}
		page := result.Data.Node.ClosingIssuesReferences
		if page.PageInfo == nil || page.Nodes == nil {
			return nil, fmt.Errorf("missing linked issues for PR %s", nodeID)
		}
		issues = append(issues, page.Nodes...)
		if !page.PageInfo.HasNextPage {
			return issues, nil
		}
		cursor := page.PageInfo.EndCursor
		if cursor == "" || seen[cursor] {
			return nil, fmt.Errorf("linked issue pagination did not advance")
		}
		seen[cursor] = true
		vars["after"] = cursor
	}
}
