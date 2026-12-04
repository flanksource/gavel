package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	commonsdbjira "github.com/flanksource/commons-db/jira"
)

func (c *Client) searchPage(ctx context.Context, options SearchOptions) (commonsdbjira.SearchPage, error) {
	return c.api.SearchPage(ctx, commonsdbjira.SearchOptions{JQL: options.JQL, Fields: options.Fields, Limit: options.Limit, After: options.After})
}

func (c *Client) syncKeys(ctx context.Context, options SyncOptions, selection *syncSelection) ([]string, error) {
	keys := []string{}
	for _, target := range options.Keys {
		query, err := syncTargetQuery(target)
		if err != nil {
			return nil, err
		}
		if query == "" {
			keys = append(keys, strings.ToUpper(strings.TrimSpace(target)))
			continue
		}
		if !selection.since.IsZero() {
			query += fmt.Sprintf(" AND updated >= %d", selection.since.UnixMilli())
		}
		query += " ORDER BY key ASC"
		seen := map[string]bool{}
		cursor := ""
		for {
			page, err := c.searchPage(ctx, SearchOptions{JQL: query, Fields: []string{"key"}, Limit: 100, After: cursor})
			if err != nil {
				return nil, fmt.Errorf("discover Jira target %s: %w", target, err)
			}
			for _, raw := range page.Issues {
				var issue struct {
					Key string `json:"key"`
				}
				if err := json.Unmarshal(raw, &issue); err != nil {
					return nil, err
				}
				if !issueTarget.MatchString(issue.Key) {
					return nil, fmt.Errorf("jira discovery returned invalid key %q", issue.Key)
				}
				keys = append(keys, issue.Key)
			}
			if page.IsLast != nil && *page.IsLast {
				if page.NextPageToken != "" {
					return nil, fmt.Errorf("jira search final page has a continuation token")
				}
				break
			}
			if page.NextPageToken == "" || seen[page.NextPageToken] || len(page.Issues) == 0 {
				return nil, fmt.Errorf("jira search pagination stalled for %s", target)
			}
			seen[page.NextPageToken] = true
			cursor = page.NextPageToken
		}
	}
	return keys, nil
}
