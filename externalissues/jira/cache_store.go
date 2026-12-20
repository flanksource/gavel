package jira

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"sync"

	clickycache "github.com/flanksource/clicky/cache"
	"github.com/flanksource/commons/logger"
)

// heldCollections are the detail collections Read has opened, one per store and
// Jira connection: opening a collection starts its changelog follower, so
// repeated reads must share it.
var (
	heldMu          sync.Mutex
	heldCollections = map[string]*IssueCollection{}
)

// readFromStore is Read over ReadOptions.Cache: the detail IssueCollection in a
// shared change store (a service's Redis/Valkey) instead of the sync directory,
// so every replica reads one copy of an issue and nothing is written to local
// disk. An issue is served for the read's TTL and then refreshed in the
// background; Refresh re-reads it from Jira now. A TTL of zero or NoCache
// fetches and keeps nothing. A store failure fails the read.
func readFromStore(ctx context.Context, options ReadOptions) (Issue, error) {
	if options.NoCache || options.TTL == 0 {
		client, err := NewClient(ctx, options.Client)
		if err != nil {
			return Issue{}, err
		}
		return client.fetchIssue(ctx, GetOptions{Key: options.Key, Full: options.Full, NoCache: options.NoCache, Store: options.Store})
	}
	issues, err := heldDetailCollection(ctx, options)
	if err != nil {
		return Issue{}, err
	}
	key, err := issues.Key(options.Key)
	if err != nil {
		return Issue{}, err
	}
	if options.Refresh {
		if err := issues.RefreshIssues(ctx, []string{key.ID}); err != nil {
			return Issue{}, err
		}
	}
	found, err := issues.Issues(ctx, []string{key.ID})
	if err != nil {
		return Issue{}, err
	}
	issue, ok := found[key.ID]
	if !ok {
		return Issue{}, fmt.Errorf("jira issue %s was not found", key.ID)
	}
	issue.Full = options.Full
	return issue, nil
}

func heldDetailCollection(ctx context.Context, options ReadOptions) (*IssueCollection, error) {
	store, ok := options.Cache.(clickycache.ChangeStore)
	if !ok {
		return nil, fmt.Errorf("jira read needs a cache store that keeps a changelog (clickycache.ChangeStore), got %T", options.Cache)
	}
	if reflect.ValueOf(options.Cache).Kind() != reflect.Pointer {
		return nil, fmt.Errorf("jira read needs a pointer cache store to share its collection, got %T", options.Cache)
	}
	identity := fmt.Sprintf("%p|%+v|%+v|%q|%q|%q|%v|%s", options.Cache, options.Client.Connection, options.Client.Credentials,
		options.Client.Site, options.Client.Profile, options.Client.IgnoreFields, options.Client.HTTP, options.TTL)
	sum := sha256.Sum256([]byte(identity))
	key := hex.EncodeToString(sum[:])
	heldMu.Lock()
	defer heldMu.Unlock()
	if held, ok := heldCollections[key]; ok {
		return held, nil
	}
	issues, err := NewIssueDetailCollection(ctx, IssueCollectionOptions{
		Store: store, Client: options.Client, CatalogStore: options.Store, RefreshAfter: options.TTL,
		OnError: func(err error) { logger.Warnf("jira issue cache: %v", err) },
	})
	if err != nil {
		return nil, err
	}
	heldCollections[key] = issues
	return issues, nil
}
