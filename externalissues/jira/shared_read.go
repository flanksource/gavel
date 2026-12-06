package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/swr"
	"github.com/flanksource/gavel/internal/statecache"
)

type issueAccess struct {
	ID     string       `json:"id"`
	Key    string       `json:"key"`
	Fields issuePayload `json:"fields"`
}

func (i issueAccess) revision() (string, error) {
	updated, err := parseTime(i.Fields.Updated, "updated")
	if i.ID == "" || i.Key == "" || err != nil || updated == nil {
		return "", fmt.Errorf("jira issue payload is missing a valid identity or revision")
	}
	return updated.UTC().Format(time.RFC3339Nano), nil
}

func (c *Client) readSharedList(ctx context.Context, options SearchOptions) ([]Issue, error) {
	permission := options
	permission.Fields = []string{"updated"}
	filter := ParseOptions{IgnoreFields: c.ignoreFields}
	for _, field := range []string{"comment", "attachment"} {
		if selectedField(options.Fields, field) && !filter.ignores(field) {
			permission.Fields = append(permission.Fields, field)
		}
	}
	page, err := c.searchPage(ctx, permission)
	if err != nil {
		return nil, err
	}
	return c.readSharedPage(ctx, options, page, false)
}

func selectedField(fields []string, name string) bool {
	return len(fields) == 0 || slices.ContainsFunc(fields, func(field string) bool {
		return field == "*all" || strings.EqualFold(field, name)
	})
}

func (c *Client) readSharedPage(ctx context.Context, options SearchOptions, page searchPage, refresh bool) ([]Issue, error) {
	items := make([]issueAccess, 0, len(*page.Issues))
	keys := make([]string, 0, cap(items))
	revisions := make(map[string]string, len(*page.Issues))
	for _, raw := range *page.Issues {
		var item issueAccess
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, err
		}
		revision, err := item.revision()
		if err != nil {
			return nil, err
		}
		keys = append(keys, item.ID)
		items = append(items, item)
		revisions[item.ID] = revision
	}
	fields := slices.Clone(options.Fields)
	if len(fields) == 0 {
		fields = []string{"*all"}
	} else {
		fields = append(fields, "summary", "project", "issuetype", "updated")
	}
	group := c.cacheGroup()
	if len(options.Fields) > 0 {
		group += ":list:" + statecache.Identity(fields)
	}
	loaded, err := statecache.Read(ctx, statecache.Request[issueSnapshot]{Domain: statecache.Jira,
		Group: group, Keys: keys, Revisions: revisions, RefreshStale: refresh, Load: c.bulkSnapshots(fields, options.Store)})
	if err != nil {
		return nil, err
	}
	issues := make([]Issue, 0, len(loaded))
	for _, item := range items {
		if snapshot, ok := loaded[item.ID]; ok {
			issue := snapshot.issue()
			issue.Key, issue.URL = item.Key, c.Site+"/browse/"+url.PathEscape(item.Key)
			if err := applyListExtras(&issue, item.Fields); err != nil {
				return nil, err
			}
			if !selectedField(options.Fields, "updated") {
				issue.Updated = nil
			}
			issues = append(issues, issue)
		}
	}
	return issues, nil
}

func applyListExtras(issue *Issue, payload issuePayload) error {
	if payload.Comment != nil {
		issue.CommentCount = payload.Comment.Total
	}
	if payload.Attachments != nil {
		count := len(payload.Attachments)
		issue.AttachmentCount = &count
	}
	for _, raw := range payload.Attachments {
		attachment, err := parseAttachment(raw)
		if err != nil {
			return err
		}
		issue.Attachments = append(issue.Attachments, attachment)
	}
	return nil
}

// WarmCacheScope hydrates the selected changed issues in bounded pages.
func (c *Client) WarmCacheScope(ctx context.Context, options SearchOptions, since time.Time) error {
	options.JQL = "(" + options.JQL + ")"
	if !since.IsZero() {
		options.JQL += fmt.Sprintf(" AND updated >= %d", since.UnixMilli())
	}
	query := options
	query.Fields, query.Limit = []string{"updated"}, swr.BatchSize
	seen := map[string]bool{}
	for {
		page, err := c.searchPage(ctx, query)
		if err != nil {
			return err
		}
		if _, err := c.readSharedPage(ctx, options, page, true); err != nil {
			return err
		}
		if page.Last != nil && *page.Last {
			return nil
		}
		if page.Next == "" || seen[page.Next] {
			return fmt.Errorf("jira cache scope pagination did not advance")
		}
		seen[page.Next], query.After = true, page.Next
	}
}

func (c *Client) bulkSnapshots(fields []string, catalogStore CatalogStore) func(context.Context, []string) (map[string]swr.Loaded[issueSnapshot], error) {
	return func(ctx context.Context, ids []string) (map[string]swr.Loaded[issueSnapshot], error) {
		var result struct {
			Issues []json.RawMessage `json:"issues"`
			Errors []json.RawMessage `json:"issueErrors"`
		}
		if err := c.json(ctx, requestOptions{Method: "POST", Path: "/issue/bulkfetch", Body: map[string]any{
			"issueIdsOrKeys": ids, "fields": fields,
		}}, &result); err != nil {
			return nil, err
		}
		if len(result.Errors) != 0 {
			return nil, fmt.Errorf("jira bulk issue fetch returned %d issue errors", len(result.Errors))
		}
		catalog, err := c.Catalog(ctx, CatalogOptions{Store: catalogStore})
		if err != nil {
			return nil, err
		}
		metadata := *c
		metadata.ignoreFields = append(slices.Clone(c.ignoreFields), "comment", "remoteLinks", "attachment")
		out := make(map[string]swr.Loaded[issueSnapshot], len(result.Issues))
		for _, raw := range result.Issues {
			var item issueAccess
			if err := json.Unmarshal(raw, &item); err != nil {
				return nil, err
			}
			revision, err := item.revision()
			if err != nil {
				return nil, err
			}
			issue, err := metadata.parseIssue(raw, catalog)
			if err != nil {
				return nil, err
			}
			out[item.ID] = swr.Loaded[issueSnapshot]{Data: issueSnapshotFrom(issue, c.ignoreFields), Revision: revision}
		}
		return out, nil
	}
}

func (c *Client) checkedIssue(ctx context.Context, key string) (issueAccess, error) {
	var access issueAccess
	err := c.json(ctx, requestOptions{Path: "/issue/" + url.PathEscape(key), Query: url.Values{
		"fields": {"updated"}, "updateHistory": {"false"},
	}}, &access)
	return access, err
}

func readSharedIssue(ctx context.Context, options ReadOptions) (Issue, error) {
	client, err := NewClient(ctx, options.Client)
	if err != nil {
		return Issue{}, err
	}
	access, err := client.checkedIssue(ctx, options.Key)
	if err != nil {
		return Issue{}, err
	}
	metadata := *client
	metadata.ignoreFields = append(slices.Clone(client.ignoreFields), "comment", "remoteLinks", "attachment")
	revision, err := access.revision()
	if err != nil {
		return Issue{}, err
	}
	snapshot, err := statecache.ReadOne(ctx, statecache.SingleRequest[issueSnapshot]{
		Domain: statecache.Jira, Group: client.cacheGroup(), Key: access.ID,
		MaxAge: options.TTL, Revision: revision,
		Load: func(ctx context.Context) (issueSnapshot, string, error) {
			var loadedRevision string
			issue, err := metadata.fetchIssue(ctx, GetOptions{Key: access.ID, Store: options.Store,
				accept: func(raw json.RawMessage, _ map[string]FieldDefinition) (bool, error) {
					var loaded issueAccess
					if err := json.Unmarshal(raw, &loaded); err != nil {
						return false, err
					}
					if loaded.ID != access.ID {
						return false, fmt.Errorf("jira returned an unexpected issue ID")
					}
					var err error
					loadedRevision, err = loaded.revision()
					return err == nil, err
				}})
			if err != nil {
				return issueSnapshot{}, "", err
			}
			return issueSnapshotFrom(issue, client.ignoreFields), loadedRevision, nil
		},
	})
	if err != nil {
		return Issue{}, err
	}
	issue := snapshot.issue()
	issue.Key, issue.Full = access.Key, options.Full
	issue.URL = client.Site + "/browse/" + url.PathEscape(access.Key)
	if err := client.hydrateIssueExtras(ctx, &issue); err != nil {
		return Issue{}, err
	}
	return issue, nil
}

func (c *Client) cacheGroup() string {
	return statecache.Identity([]any{c.Site, c.credentials.CloudID, c.credentials.Username,
		c.credentials.APIToken, c.credentials.AccessToken, c.ignoreFields})
}

func (c *Client) hydrateIssueExtras(ctx context.Context, issue *Issue) error {
	filter := ParseOptions{IgnoreFields: c.ignoreFields}
	if !filter.ignores("comment") {
		comments, err := c.Comments(ctx, issue.Key)
		if err != nil {
			return err
		}
		issue.Comments = comments
		count := len(comments)
		issue.CommentCount = &count
	}
	if !filter.ignores("attachment") {
		attachments, err := c.Attachments(ctx, issue.Key)
		if err != nil {
			return err
		}
		for _, attachment := range attachments {
			issue.Attachments = append(issue.Attachments, attachment.Attachment)
		}
		count := len(attachments)
		issue.AttachmentCount = &count
	}
	if !filter.ignores("remoteLinks") {
		return c.loadRemoteLinks(ctx, issue)
	}
	return nil
}
