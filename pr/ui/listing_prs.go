package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
)

// openPRListing opens the "prs" listing: every organization's pull requests as
// its dashboard's poller last listed them.
func openPRListing(ctx context.Context, store *listcache.Store, l *Listings) (*listcache.Listing[PRRow], error) {
	return listcache.Open(ctx, store, listcache.Spec[PRRow]{
		Name:    "prs",
		ID:      func(row PRRow) string { return prKey(row.PRListItem) },
		Org:     func(row PRRow) uuid.UUID { return row.Org },
		Source:  func(_ context.Context, org uuid.UUID, id string) (PRRow, error) { return readPRRow(l, org, id) },
		Indexes: prIndexes(),
	})
}

func prIndexes() []collection.Index[PRRow] {
	field := func(name string, value func(PRRow) string) collection.Index[PRRow] {
		return collection.Index[PRRow]{Name: name, Version: "1", Values: func(row PRRow) []string { return []string{value(row)} }}
	}
	return []collection.Index[PRRow]{
		field("repo", func(row PRRow) string { return row.Repo }),
		field("state", func(row PRRow) string { return row.State }),
		field("author", func(row PRRow) string { return row.Author }),
		field("isDraft", func(row PRRow) string { return strconv.FormatBool(row.IsDraft) }),
		field("authorIsApp", func(row PRRow) string { return strconv.FormatBool(row.AuthorIsApp) }),
		{Name: "updatedAt", Version: "1", Sort: func(row PRRow) float64 { return float64(row.UpdatedAt.UnixMilli()) }},
	}
}

// readPRRow reads PR id ("repo#number") from org's dashboard. Its current
// results are the authority on which PRs are listed: a PR outside them is
// collection.ErrNotFound.
func readPRRow(l *Listings, org uuid.UUID, id string) (PRRow, error) {
	s, err := l.server(org)
	if err != nil {
		return PRRow{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, pr := range s.prs {
		if prKey(pr) == id {
			return PRRow{Org: org, PRListItem: pr}, nil
		}
	}
	return PRRow{}, fmt.Errorf("%w: pull request %s of organization %s", collection.ErrNotFound, id, org)
}

// syncPRListing makes the "prs" listing hold prs, the poller's authoritative
// set, for the Server's organization: changed and new PRs are written, and a
// full fetch removes the PRs it no longer returns. Unchanged PRs are not
// rewritten, so they produce no change event.
func (s *Server) syncPRListing(prs github.PRSearchResults, incremental bool) {
	if s.listings == nil {
		return
	}
	org := s.orgID()
	if err := s.writePRListing(context.Background(), org, prs, incremental); err != nil {
		logger.Errorf("pr listing: sync %d PRs of organization %s (incremental=%t): %v", len(prs), org, incremental, err)
	}
}

func (s *Server) writePRListing(ctx context.Context, org uuid.UUID, prs github.PRSearchResults, incremental bool) error {
	listing := s.listings.PRs
	page, err := listing.Query(ctx, collection.Query[PRRow]{Scopes: []string{org.String()}})
	if err != nil {
		return fmt.Errorf("read listed PRs: %w", err)
	}
	held := make(map[string][]byte, len(page.Items))
	for _, row := range page.Items {
		if held[prKey(row.PRListItem)], err = json.Marshal(row); err != nil {
			return fmt.Errorf("encode listed PR %s: %w", prKey(row.PRListItem), err)
		}
	}
	var errs []error
	listed := make(map[string]struct{}, len(prs))
	for _, pr := range prs {
		row := PRRow{Org: org, PRListItem: pr}
		listed[prKey(pr)] = struct{}{}
		next, err := json.Marshal(row)
		if err != nil {
			errs = append(errs, fmt.Errorf("encode PR %s: %w", prKey(pr), err))
			continue
		}
		if string(next) != string(held[prKey(pr)]) {
			errs = append(errs, listing.Put(ctx, row))
		}
	}
	if incremental {
		return errors.Join(errs...)
	}
	for id := range held {
		if _, ok := listed[id]; !ok {
			errs = append(errs, listing.Delete(ctx, listcache.Key(org, id)))
		}
	}
	return errors.Join(errs...)
}
