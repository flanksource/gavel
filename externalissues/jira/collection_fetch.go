package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/task"
	commonsdbjira "github.com/flanksource/commons-db/jira"
)

const (
	// issueBatchSize is the most keys one JQL search carries.
	issueBatchSize = 100
	// issueBatchWindow is how long the first key of a batch waits for the
	// others that are read at the same moment.
	issueBatchWindow = 10 * time.Millisecond
	issueBatchBudget = time.Minute
)

// issueBatcher turns the collection's one-key source reads into batched
// searches: keys requested within a short window share one search.
type issueBatcher struct {
	fetch   func(context.Context, []string) (map[string]Issue, error)
	mu      sync.Mutex
	waiting map[string][]chan issueResult
	timer   *time.Timer
}

type issueResult struct {
	issue Issue
	err   error
}

func newIssueBatcher(fetch func(context.Context, []string) (map[string]Issue, error)) *issueBatcher {
	return &issueBatcher{fetch: fetch, waiting: map[string][]chan issueResult{}}
}

// get is the issue id; collection.ErrNotFound when Jira does not return it.
func (b *issueBatcher) get(ctx context.Context, id string) (Issue, error) {
	done := make(chan issueResult, 1)
	// The batch serves every waiter, so it runs on its first caller's values but not its cancellation.
	detached := context.WithoutCancel(ctx)
	b.mu.Lock()
	b.waiting[id] = append(b.waiting[id], done)
	var full map[string][]chan issueResult
	switch {
	case len(b.waiting) >= issueBatchSize:
		full = b.takeLocked()
	case b.timer == nil:
		b.timer = time.AfterFunc(issueBatchWindow, func() { b.flush(detached) })
	}
	b.mu.Unlock()
	if full != nil {
		go b.run(detached, full)
	}
	select {
	case result := <-done:
		return result.issue, result.err
	case <-ctx.Done():
		return Issue{}, ctx.Err()
	}
}

func (b *issueBatcher) takeLocked() map[string][]chan issueResult {
	if b.timer != nil {
		b.timer.Stop()
		b.timer = nil
	}
	batch := b.waiting
	b.waiting = map[string][]chan issueResult{}
	return batch
}

func (b *issueBatcher) flush(ctx context.Context) {
	b.mu.Lock()
	batch := b.takeLocked()
	b.mu.Unlock()
	if len(batch) > 0 {
		b.run(ctx, batch)
	}
}

func (b *issueBatcher) run(ctx context.Context, batch map[string][]chan issueResult) {
	ctx, cancel := context.WithTimeout(ctx, issueBatchBudget)
	defer cancel()
	ids := make([]string, 0, len(batch))
	for id := range batch {
		ids = append(ids, id)
	}
	issues, err := b.fetch(ctx, ids)
	for id, waiters := range batch {
		result := issueResult{err: err}
		if err == nil {
			var ok bool
			if result.issue, ok = issues[id]; !ok {
				result.err = collection.ErrNotFound
			}
		}
		for _, done := range waiters {
			done <- result
		}
	}
}

func keysJQL(ids []string) string { return "key in (" + strings.Join(ids, ",") + ")" }

// searchAll follows a JQL search to its last page.
func (c *Client) searchAll(ctx context.Context, jql string, fields []string) ([]json.RawMessage, error) {
	var issues []json.RawMessage
	token := ""
	for {
		page, err := c.searchPage(ctx, SearchOptions{JQL: jql, Fields: fields, Limit: issueBatchSize, After: token})
		if err != nil {
			return nil, err
		}
		issues = append(issues, page.Issues...)
		if page.NextPageToken == "" || page.NextPageToken == token || (page.IsLast != nil && *page.IsLast) {
			return issues, nil
		}
		token = page.NextPageToken
	}
}

// searchKeys searches the issues ids name. Jira rejects the whole query with
// HTTP 400 when it names a key that does not exist; the keys the error names
// are gone, so they are dropped and the search is repeated without them.
func (c *Client) searchKeys(ctx context.Context, ids []string, fields []string) ([]json.RawMessage, error) {
	for len(ids) > 0 {
		raws, err := c.searchAll(ctx, keysJQL(ids), fields)
		if err == nil {
			return raws, nil
		}
		gone := keysNamedByRejection(err, ids)
		if len(gone) == 0 {
			return nil, err
		}
		ids = withoutKeys(ids, gone)
	}
	return nil, nil
}

// keysNamedByRejection is the requested ids a Jira HTTP 400 error names.
func keysNamedByRejection(err error, ids []string) []string {
	message := strings.ToUpper(err.Error())
	if !strings.Contains(message, "HTTP 400") {
		return nil
	}
	var named []string
	for _, id := range ids {
		if strings.Contains(message, id) {
			named = append(named, id)
		}
	}
	return named
}

func withoutKeys(ids, gone []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(gone, id) })
}

// fetchListIssues loads every field of ids with one batched search. A key the
// search did not return is looked up on its own, which follows a move: the
// result is keyed by the requested key and its Key is the issue's current one.
// A key Jira does not have is absent from the result.
func fetchListIssues(ctx context.Context, c *Client, store CatalogStore, ids []string) (map[string]Issue, error) {
	return runJiraTask(ctx, "Search Jira issues", func(ctx context.Context, _ *task.Task) (map[string]Issue, error) {
		raws, err := c.searchKeys(ctx, ids, []string{"*all"})
		if err != nil {
			return nil, err
		}
		catalog, err := c.Catalog(ctx, CatalogOptions{Store: store})
		if err != nil {
			return nil, err
		}
		issues := make(map[string]Issue, len(raws))
		for _, raw := range raws {
			issue, err := c.parseIssue(raw, catalog)
			if err != nil {
				return nil, err
			}
			if id := strings.ToUpper(issue.Key); slices.Contains(ids, id) {
				issue.cachedIgnoreFields = c.ignoreFields
				issues[id] = issue
			}
		}
		for _, id := range ids {
			if _, found := issues[id]; found {
				continue
			}
			if issue, found, err := c.followMove(ctx, id, catalog); err != nil {
				return nil, err
			} else if found {
				issues[id] = issue
			}
		}
		return issues, nil
	})
}

// followMove reads one issue by a key the search did not return: Jira answers
// a moved or renamed key with the issue under its current key, and a deleted
// one with HTTP 404.
func (c *Client) followMove(ctx context.Context, id string, catalog map[string]FieldDefinition) (Issue, bool, error) {
	raw, err := c.api.GetIssue(ctx, commonsdbjira.GetIssueOptions{Key: id})
	if err != nil {
		if isNotFound(err) {
			return Issue{}, false, nil
		}
		return Issue{}, false, fmt.Errorf("resolve Jira issue %s: %w", id, err)
	}
	issue, err := c.parseIssue(raw, catalog)
	if err != nil {
		return Issue{}, false, err
	}
	issue.cachedIgnoreFields = c.ignoreFields
	return issue, true, nil
}

func isNotFound(err error) bool { return strings.Contains(err.Error(), "HTTP 404") }

// fetchDetailIssues loads each issue with its comments and remote links;
// fetchIssue follows a move, so the result is keyed by the requested key and a
// key Jira does not have is absent.
func fetchDetailIssues(ctx context.Context, c *Client, store CatalogStore, ids []string) (map[string]Issue, error) {
	issues := make(map[string]Issue, len(ids))
	for _, id := range ids {
		issue, err := c.fetchIssue(ctx, GetOptions{Key: id, Store: store})
		switch {
		case err != nil && isNotFound(err):
			continue
		case err != nil:
			return nil, fmt.Errorf("fetch Jira issue %s: %w", id, err)
		}
		issue.cachedIgnoreFields = c.ignoreFields
		issues[id] = issue
	}
	return issues, nil
}
