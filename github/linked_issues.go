package github

import (
	"encoding/json"
	"fmt"

	"github.com/flanksource/gavel/github/activity"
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
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	var issues []model.PRComment
	vars := map[string]any{"id": nodeID}
	for {
		data, _, err := postGraphQL(opts.context(), token, graphqlEndpoint(), activity.KindGraphQL, closingIssuesQuery, vars)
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
		if cursor == "" || cursor == vars["after"] {
			return nil, fmt.Errorf("linked issue pagination did not advance")
		}
		vars["after"] = cursor
	}
}
