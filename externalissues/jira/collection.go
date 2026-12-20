package jira

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	clickycache "github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/codec"
	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/commons-db/connection"
)

const (
	issueNamespace  = "gavel:jira:issue:v3"
	issueRecordTTL  = 7 * 24 * time.Hour
	defaultRefresh  = 5 * time.Minute
	maxIssueDecoded = 64 << 20
)

// issueKeyPattern is the only shape of key interpolated into JQL.
var issueKeyPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*-[0-9]+$`)

type IssueCollectionOptions struct {
	// Store is the shared L2 (valkey.NewStore(...) in a service, a memory store
	// in tests).
	Store clickycache.ChangeStore
	// Client selects how Jira is reached, as ReadOptions.Client.
	Client ClientOptions
	// Connection is an already hydrated Jira connection, as ReadOptions.Connection.
	Connection   *connection.JiraConnection
	CatalogStore CatalogStore
	// RefreshAfter is how long an issue read from Jira is served before a read
	// serves it and refreshes it in the background; zero means five minutes.
	RefreshAfter time.Duration
	// OnError receives background refresh and changelog failures. Required.
	OnError func(error)
}

// IssueCollection is a clicky collection of Jira issues in one Jira scope. The
// embedded collection reads through to Jira one key at a time, which is
// coalesced into batched searches; Issues and RefreshIssues are its many-key
// forms, since Collection.GetMany does not read through to a source. Close
// stops its goroutines.
type IssueCollection struct {
	*collection.Collection[Issue]
	scope string
	store clickycache.ChangeStore
}

// Scope is the collection scope of every issue read through this Jira
// connection; Key addresses an issue in the embedded collection.
func (c *IssueCollection) Scope() string { return c.scope }

// Key is the collection key of an issue, from its (case-insensitive) Jira key.
func (c *IssueCollection) Key(issueKey string) (collection.Key, error) {
	ids, err := normalizeIssueKeys([]string{issueKey})
	if err != nil {
		return collection.Key{}, err
	}
	return collection.Key{Scope: c.scope, ID: ids[0]}, nil
}

// NewIssueCollection is the collection of list-level issues (fields only, no
// comments or remote links), indexed by status, statusCategory and project.
// A miss is loaded with one `*all` search per 100 keys.
func NewIssueCollection(ctx context.Context, opts IssueCollectionOptions) (*IssueCollection, error) {
	return newIssueCollection(ctx, opts, "", func(c *Client, store CatalogStore) collection.Source[Issue] {
		batcher := newIssueBatcher(func(ctx context.Context, ids []string) (map[string]Issue, error) {
			return fetchListIssues(ctx, c, store, ids)
		})
		return func(ctx context.Context, k collection.Key) (Issue, error) {
			issue, err := batcher.get(ctx, k.ID)
			return movedOrIssue(k, issue, err)
		}
	}, listIndexes())
}

// NewIssueDetailCollection is the collection of full issues, with comments and
// remote links, loaded one issue at a time.
func NewIssueDetailCollection(ctx context.Context, opts IssueCollectionOptions) (*IssueCollection, error) {
	return newIssueCollection(ctx, opts, ":detail", func(c *Client, store CatalogStore) collection.Source[Issue] {
		return func(ctx context.Context, k collection.Key) (Issue, error) {
			issues, err := fetchDetailIssues(ctx, c, store, []string{k.ID})
			if err != nil {
				return Issue{}, err
			}
			issue, found := issues[k.ID]
			if !found {
				return Issue{}, collection.ErrNotFound
			}
			return movedOrIssue(k, issue, nil)
		}
	}, nil)
}

func newIssueCollection(ctx context.Context, opts IssueCollectionOptions, suffix string, source func(*Client, CatalogStore) collection.Source[Issue], indexes []collection.Index[Issue]) (*IssueCollection, error) {
	if opts.Store == nil {
		return nil, fmt.Errorf("jira issue collection requires a change store")
	}
	if opts.OnError == nil {
		return nil, fmt.Errorf("jira issue collection requires an OnError handler")
	}
	if opts.RefreshAfter < 0 {
		return nil, fmt.Errorf("jira issue collection requires a nonnegative RefreshAfter")
	}
	if opts.RefreshAfter == 0 {
		opts.RefreshAfter = defaultRefresh
	}
	if opts.Connection != nil {
		if opts.Client.Connection != nil {
			return nil, fmt.Errorf("jira issue collection takes one connection: set IssueCollectionOptions.Connection or Client.Connection, not both")
		}
		opts.Client.Connection = opts.Connection
	}
	client, err := NewClient(ctx, opts.Client)
	if err != nil {
		return nil, err
	}
	scope := hex.EncodeToString(clientIdentity(client))
	cache, err := newIssueCodec()
	if err != nil {
		return nil, err
	}
	var issues *IssueCollection
	inner, err := collection.New(ctx, collection.Options[Issue]{
		Namespace: issueNamespace + suffix, Store: opts.Store, TTL: issueRecordTTL, Codec: cache,
		ID:    func(i Issue) string { return strings.ToUpper(i.Key) },
		Scope: func(Issue) string { return scope }, Indexes: indexes,
		Source: source(client, opts.CatalogStore), RefreshAfter: opts.RefreshAfter, OnError: func(err error) { issues.report(opts.OnError, err) },
	})
	if err != nil {
		return nil, err
	}
	issues = &IssueCollection{Collection: inner, scope: scope, store: opts.Store}
	return issues, nil
}

// clientIdentity names the Jira connection a scope belongs to: its site, cloud
// and the fields its reads ignore, which change what a snapshot holds.
func clientIdentity(c *Client) []byte {
	sum := sha256.Sum256([]byte(c.Site + "\x00" + c.CloudID() + "\x00" + strings.Join(c.ignoreFields, "\x00")))
	return sum[:]
}

func listIndexes() []collection.Index[Issue] {
	one := func(value string) []string {
		if value == "" {
			return nil
		}
		return []string{value}
	}
	return []collection.Index[Issue]{
		{Name: "status", Version: "1", Values: func(i Issue) []string {
			if i.Status == nil {
				return nil
			}
			return one(i.Status.Name)
		}},
		{Name: "statusCategory", Version: "1", Values: func(i Issue) []string {
			if i.Status == nil {
				return nil
			}
			return one(string(i.Status.Category))
		}},
		{Name: "project", Version: "1", Values: func(i Issue) []string {
			if i.Project == nil {
				return nil
			}
			return one(i.Project.Key)
		}},
	}
}

// issueCodec stores an Issue through its snapshot encoding, which keeps what
// the plain JSON of an Issue drops (field schemas, the ignored fields), then
// compresses it.
type issueCodec struct{ zstd *codec.Zstd }

func newIssueCodec() (issueCodec, error) {
	zstd, err := codec.NewZstd(maxIssueDecoded)
	return issueCodec{zstd: zstd}, err
}

func (c issueCodec) Encode(issue Issue) ([]byte, error) {
	raw, err := encodeSnapshot(issue, issue.cachedIgnoreFields)
	if err != nil {
		return nil, err
	}
	return c.zstd.Encode(raw)
}

func (c issueCodec) Decode(stored []byte) (Issue, error) {
	raw, err := c.zstd.Decode(stored)
	if err != nil {
		return Issue{}, err
	}
	issue, err := decodeSnapshot(raw)
	if err != nil {
		return Issue{}, err
	}
	return *issue, nil
}

// each runs fn for every id at once, so the reads' source calls coalesce into
// batches, and joins their errors.
func (c *IssueCollection) each(ids []string, fn func(id string) error) error {
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() { errs[i] = fn(id) })
	}
	wg.Wait()
	return errors.Join(errs...)
}

func normalizeIssueKeys(keys []string) ([]string, error) {
	ids := make([]string, 0, len(keys))
	for _, key := range keys {
		id := strings.ToUpper(strings.TrimSpace(key))
		if !issueKeyPattern.MatchString(id) {
			return nil, fmt.Errorf("invalid Jira issue key %q", key)
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
