package native

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/flanksource/clicky/cache/swr"
	"github.com/flanksource/gavel/internal/statecache"
	"github.com/google/uuid"
)

type issueContent struct {
	Body         string
	Verification string
}

func readColumns(ctx context.Context) string {
	if statecache.IsReader(ctx) {
		return strings.Replace(issueColumns, "issue.body, issue.verification", "'' AS body, '' AS verification", 1)
	}
	return issueColumns
}

func (r *Repository) readIssue(ctx context.Context, condition string, args ...any) (*Issue, error) {
	issue, err := getIssueColumns(r.db.WithContext(ctx), r.org, readColumns(ctx), condition, args...)
	if err != nil || !statecache.IsReader(ctx) {
		return issue, err
	}
	rows := []Issue{*issue}
	if err := r.readIssueContents(ctx, rows); err != nil {
		return nil, err
	}
	return &rows[0], nil
}

func (r *Repository) readIssueContents(ctx context.Context, issues []Issue) error {
	if !statecache.IsReader(ctx) || len(issues) == 0 {
		return nil
	}
	keys := make([]string, len(issues))
	revisions := make(map[string]string, len(issues))
	for i, issue := range issues {
		keys[i] = issue.WorkspaceID.String() + "/" + issue.ID.String()
		revisions[keys[i]] = strconv.FormatInt(issue.Version, 10)
	}
	loaded, err := statecache.Read(ctx, statecache.Request[issueContent]{Domain: statecache.Todo,
		Group: "issue-content", Keys: keys, Revisions: revisions, Load: r.loadIssueContents})
	if err != nil {
		return err
	}
	for i, key := range keys {
		content, exists := loaded[key]
		if !exists {
			return fmt.Errorf("read issue content: %w", ErrNotFound)
		}
		issues[i].Body, issues[i].Verification = content.Body, content.Verification
	}
	return nil
}

func (r *Repository) loadIssueContents(ctx context.Context, keys []string) (map[string]swr.Loaded[issueContent], error) {
	ids := make([]uuid.UUID, 0, len(keys))
	loaded := make(map[string]swr.Loaded[issueContent], len(keys))
	for _, key := range keys {
		_, id, _ := strings.Cut(key, "/")
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("invalid issue content identity: %w", err)
		}
		ids = append(ids, parsed)
		loaded[key] = swr.Loaded[issueContent]{Deleted: true}
	}
	var rows []struct {
		ID           uuid.UUID
		WorkspaceID  uuid.UUID
		Version      int64
		Body         string
		Verification string
	}
	visible, args := visibleIssue(ctx, "issue")
	query := `SELECT id, workspace_id, version, body, verification FROM todo_issues AS issue WHERE id IN ? AND ` +
		inOrgWorkspace("workspace_id") + ` AND ` + visible
	if err := r.db.WithContext(ctx).Raw(query, append([]any{ids, r.org}, args...)...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		key := row.WorkspaceID.String() + "/" + row.ID.String()
		if _, requested := loaded[key]; requested {
			loaded[key] = swr.Loaded[issueContent]{Revision: strconv.FormatInt(row.Version, 10),
				Data: issueContent{Body: row.Body, Verification: row.Verification}}
		}
	}
	return loaded, nil
}
