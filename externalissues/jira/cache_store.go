package jira

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	clickycache "github.com/flanksource/clicky/cache"
)

// readFromStore is Read over ReadOptions.Cache: a shared key-value store (a
// service's Redis/Valkey) instead of the sync directory, so every replica
// reads one copy of an issue and nothing is written to local disk. An entry
// lives for the read's TTL; a TTL of zero or NoCache always fetches and keeps
// nothing, and Refresh always fetches and keeps the result. A store failure
// other than a miss fails the read.
func readFromStore(ctx context.Context, options ReadOptions, site string) (Issue, error) {
	var client *Client
	if site == "" {
		var err error
		if client, err = NewClient(ctx, options.Client); err != nil {
			return Issue{}, err
		}
		site = client.Site
	}
	key, err := issueStoreKey(site, options.Key, options.Client.IgnoreFields)
	if err != nil {
		return Issue{}, err
	}
	cacheable := !options.NoCache && options.TTL > 0
	if cacheable && !options.Refresh {
		data, err := options.Cache.Get(ctx, key)
		switch {
		case err == nil:
			issue, err := decodeSnapshot(data)
			if err != nil {
				return Issue{}, fmt.Errorf("decode cached Jira issue %s: %w", key, err)
			}
			issue.Full = options.Full
			return *issue, nil
		case !errors.Is(err, clickycache.ErrKeyNotFound):
			return Issue{}, fmt.Errorf("read cached Jira issue %s: %w", key, err)
		}
	}
	if client == nil {
		if client, err = NewClient(ctx, options.Client); err != nil {
			return Issue{}, err
		}
	}
	issue, err := client.fetchIssue(ctx, GetOptions{Key: options.Key, Full: options.Full, NoCache: options.NoCache, Store: options.Store})
	if err != nil {
		return Issue{}, err
	}
	if cacheable {
		data, err := encodeSnapshot(issue, options.Client.IgnoreFields)
		if err != nil {
			return Issue{}, err
		}
		if err := options.Cache.Set(ctx, key, data, options.TTL); err != nil {
			return Issue{}, fmt.Errorf("cache Jira issue %s: %w", key, err)
		}
	}
	return issue, nil
}

// issueStoreKey scopes a cached issue to its site, its key and the fields the
// read ignores, which change what the snapshot holds.
func issueStoreKey(site, key string, ignoreFields []string) (string, error) {
	domain, err := siteDomain(site)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(strings.Join(ignoreFields, "\x00")))
	return "gavel:jira:issue:v1:" + domain + ":" + strings.ToUpper(strings.TrimSpace(key)) + ":" + hex.EncodeToString(sum[:8]), nil
}
