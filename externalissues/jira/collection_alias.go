package jira

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/flanksource/clicky/cache/collection"
)

// issueMoved is what a collection source returns for a key Jira answers with
// another issue key: the issue was moved or renamed. The collection stores a
// record under its own key only, so the issue is adopted under its current key
// and the old key becomes an alias of it.
type issueMoved struct {
	From  string
	Issue Issue
}

func (e *issueMoved) Error() string {
	return fmt.Sprintf("jira issue %s moved to %s", e.From, e.Issue.Key)
}

func movedOrIssue(k collection.Key, issue Issue, err error) (Issue, error) {
	if err != nil {
		return Issue{}, err
	}
	if current := strings.ToUpper(issue.Key); current != k.ID {
		return Issue{}, &issueMoved{From: k.ID, Issue: issue}
	}
	return issue, nil
}

func (c *IssueCollection) aliasKey(old string) string {
	return issueNamespace + ":alias:" + c.scope + ":" + old
}

func (c *IssueCollection) aliasesOfKey(current string) string {
	return issueNamespace + ":aliases-of:" + c.scope + ":" + current
}

// Aliases are the keys that have moved to or been renamed as current, for
// mapping a change heard on current back to the keys callers hold.
func (c *IssueCollection) Aliases(ctx context.Context, current string) ([]string, error) {
	ids, err := normalizeIssueKeys([]string{current})
	if err != nil {
		return nil, err
	}
	return c.store.ZRevRange(ctx, c.aliasesOfKey(ids[0]), 0, -1)
}

func (c *IssueCollection) recordAlias(ctx context.Context, old, current string) error {
	if old == current {
		return nil
	}
	if err := c.store.Set(ctx, c.aliasKey(old), []byte(current), issueRecordTTL); err != nil {
		return fmt.Errorf("record Jira alias %s: %w", old, err)
	}
	reverse := c.aliasesOfKey(current)
	if err := c.store.ZAdd(ctx, reverse, 0, old); err != nil {
		return fmt.Errorf("record Jira alias %s: %w", old, err)
	}
	return c.store.Expire(ctx, reverse, issueRecordTTL)
}

// resolve maps each id to the key it currently has: itself, or the key a
// recorded alias points at.
func (c *IssueCollection) resolve(ctx context.Context, ids []string) (map[string]string, error) {
	byStoreKey := make(map[string]string, len(ids))
	targets := make(map[string]string, len(ids))
	for _, id := range ids {
		byStoreKey[c.aliasKey(id)] = id
		targets[id] = id
	}
	keys := func(yield func(string) bool) {
		for key := range byStoreKey {
			if !yield(key) {
				return
			}
		}
	}
	for entry, err := range c.store.MGet(ctx, keys) {
		if err != nil {
			return nil, fmt.Errorf("read Jira aliases: %w", err)
		}
		if entry.Found {
			targets[byStoreKey[entry.Key]] = string(entry.Value)
		}
	}
	return targets, nil
}

// adopt stores a moved issue under its current key and aliases the old key.
func (c *IssueCollection) adopt(ctx context.Context, moved *issueMoved) error {
	current := strings.ToUpper(moved.Issue.Key)
	held, ok, err := c.Lookup(ctx, collection.Key{Scope: c.scope, ID: current})
	if err != nil {
		return err
	}
	if !ok || !sameIssue(held, moved.Issue) {
		if err := c.Put(ctx, moved.Issue); err != nil {
			return err
		}
	}
	return c.recordAlias(ctx, moved.From, current)
}

func sameIssue(a, b Issue) bool {
	x, errA := encodeSnapshot(a, a.cachedIgnoreFields)
	y, errB := encodeSnapshot(b, b.cachedIgnoreFields)
	return errA == nil && errB == nil && bytes.Equal(x, y)
}

// report hands a background failure to onError, except a moved issue, which is
// adopted.
func (c *IssueCollection) report(onError func(error), err error) {
	var moved *issueMoved
	if c == nil || !errors.As(err, &moved) {
		onError(err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), issueBatchBudget)
	defer cancel()
	if adoptErr := c.adopt(ctx, moved); adoptErr != nil {
		onError(adoptErr)
	}
}

// Issues returns the issues keys name, keyed by the requested (upper-cased)
// key. A held issue is served at once (and refreshed in the background once
// past RefreshAfter); a miss is loaded from Jira, all misses together. A key
// that moved maps to its current issue, whose Key is the new key; a key Jira
// does not have is absent from the result.
func (c *IssueCollection) Issues(ctx context.Context, keys []string) (map[string]Issue, error) {
	ids, err := normalizeIssueKeys(keys)
	if err != nil {
		return nil, err
	}
	targets, err := c.resolve(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make(map[string]Issue, len(ids))
	var mu sync.Mutex
	err = c.each(ids, func(id string) error {
		issue, found, err := c.read(ctx, id, targets[id])
		if err != nil || !found {
			return err
		}
		mu.Lock()
		result[id] = issue
		mu.Unlock()
		return nil
	})
	return result, err
}

// read is the issue requested as id, held under target.
func (c *IssueCollection) read(ctx context.Context, id, target string) (Issue, bool, error) {
	issue, err := c.Get(ctx, collection.Key{Scope: c.scope, ID: target})
	var moved *issueMoved
	switch {
	case errors.As(err, &moved):
		return moved.Issue, true, errors.Join(c.adopt(ctx, moved), c.recordAlias(ctx, id, strings.ToUpper(moved.Issue.Key)))
	case errors.Is(err, collection.ErrNotFound):
		return Issue{}, false, nil
	case err != nil:
		return Issue{}, false, err
	}
	return issue, true, nil
}

// RefreshIssues re-reads the issues from Jira: a changed issue is stored, one
// Jira no longer returns is deleted, a moved one is stored under its current
// key, and an unchanged one is left alone, so listeners hear only real changes.
func (c *IssueCollection) RefreshIssues(ctx context.Context, keys []string) error {
	ids, err := normalizeIssueKeys(keys)
	if err != nil {
		return err
	}
	targets, err := c.resolve(ctx, ids)
	if err != nil {
		return err
	}
	return c.each(ids, func(id string) error {
		err := c.Refresh(ctx, collection.Key{Scope: c.scope, ID: targets[id]})
		var moved *issueMoved
		if errors.As(err, &moved) {
			return errors.Join(c.adopt(ctx, moved), c.recordAlias(ctx, id, strings.ToUpper(moved.Issue.Key)))
		}
		return err
	})
}
