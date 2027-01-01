package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
)

func retryDelay(state collection.RefreshContext, at time.Time) time.Duration {
	if !at.After(state.Now) {
		return 0
	}
	if state.LastRefreshedAt.IsZero() {
		return at.Sub(state.Now)
	}
	return at.Sub(state.LastRefreshedAt)
}

func (r PRRow) RefreshAfter(state collection.RefreshContext) time.Duration {
	if r.UpdatedAt.Before(state.Now.Add(-PRWatchWindow)) || !r.active() {
		return 0
	}
	if wait := retryDelay(state, r.RetryAt); wait > 0 {
		return wait
	}
	if prViewing(state) {
		return prDetailViewRefresh
	}
	return prDetailIdleRefresh
}

func (r PRRow) active() bool {
	if r.Provider != "" {
		return false
	}
	return r.Refresh || r.RefreshError != "" || len(r.ActiveRuns) > 0 || strings.EqualFold(r.State, "open") ||
		r.CheckStatus != nil && r.CheckStatus.Pending+r.CheckStatus.Running > 0
}

func prSourceMiddleware() []collection.SourceMiddleware {
	return []collection.SourceMiddleware{limit.Backoff(limit.DefaultBackoff)}
}

// openPRListing opens the "prs" listing: every organization's pull requests as
// its dashboard's poller last listed them.
func openPRListing(ctx context.Context, store *listcache.Store, l *Listings) (*listcache.Listing[PRRow], error) {
	return listcache.Open(ctx, store, listcache.Spec[PRRow]{
		Name: "prs",
		View: l.prView,
		ID:   func(row PRRow) string { return prKey(row.PRListItem) },
		Org:  func(row PRRow) uuid.UUID { return row.Org },
		Source: func(ctx context.Context, org uuid.UUID, id string) (PRRow, error) {
			return loadPRSummary(ctx, l, org, id)
		},
		Middleware: prSourceMiddleware(),
		Indexes:    prIndexes(),
		Prewarm:    collection.Prewarm{All: true, Batch: github.PRActivityBatch},
		Visibility: l.prVisibility,
		SourceMany: func(ctx context.Context, org uuid.UUID, ids []string) ([]PRRow, error) {
			s, err := l.server(org)
			if err != nil {
				return nil, err
			}
			if s.detailSyncer != nil {
				return s.detailSyncer.refreshSummaries(ctx, ids)
			}
			var rows []PRRow
			for _, id := range ids {
				row, err := readPRRow(l, org, id)
				if err == nil {
					rows = append(rows, row)
				} else if !errors.Is(err, collection.ErrNotFound) {
					return nil, err
				}
			}
			return rows, nil
		},
	})
}

// prVisibility leaves out the PRs the caller may not read and those of the repositories they hide.
func (l *Listings) prVisibility(ctx context.Context) (func(PRRow) bool, string, error) {
	readable, revision, err := listingPRVisibility(ctx, l, func(row PRRow) github.PRListItem { return row.PRListItem }, nil)
	if err != nil || readable == nil {
		return nil, "", err
	}
	scope := tenant.Current(ctx)
	s, err := l.server(scope.OrgID)
	if err != nil {
		return nil, "", err
	}
	hidden, err := s.repoVisibility(ctx, scope)
	if err != nil {
		return nil, "", err
	}
	return func(row PRRow) bool { return readable(row) && !hidden.hidesPR(row.PRListItem) }, revision + "/" + hidden.revision(), nil
}

func loadPRSummary(ctx context.Context, l *Listings, org uuid.UUID, id string) (PRRow, error) {
	row, err := readPRRow(l, org, id)
	if err != nil {
		return PRRow{}, err
	}
	s, err := l.server(org)
	if err != nil {
		return PRRow{}, err
	}
	if row.Provider != "" || s.detailSyncer == nil {
		return row, nil
	}
	opts, err := s.prDetailOptions(ctx, row.Repo)
	if err != nil {
		return PRRow{}, err
	}
	key := listcache.Key(org, id)
	previous, found, err := l.PRs.Lookup(ctx, key)
	if err != nil {
		return PRRow{}, err
	}
	if found {
		row = previous
	}
	detail, err := s.detailSyncer.hotPRDetail(ctx, key)
	if err != nil {
		return PRRow{}, err
	}
	activities, limit, err := github.FetchPRActivities(opts, []github.PRListItem{row.PRListItem})
	defer s.NoteRateLimits(opts, limit)
	if errors.Is(err, github.ErrPRUnavailable) {
		return PRRow{}, collection.ErrNotFound
	}
	if err != nil {
		return PRRow{}, err
	}
	if len(activities) != 1 || activities[0] == nil {
		return PRRow{}, collection.ErrNotFound
	}
	activity := activities[0]
	if errors.Is(activity.Error, github.ErrPRUnavailable) {
		return PRRow{}, collection.ErrNotFound
	}
	if activity.Error != nil {
		return PRRow{}, activity.Error
	}
	if err := s.detailSyncer.refreshSummary(opts, &row, detail, activity); err != nil {
		return PRRow{}, err
	}
	return row, nil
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

// publishPRSummary retains fresh summary fields on the poller's in-memory copy.
// Discovery continues to own membership.
func (s *Server) publishPRSummary(row PRRow) {
	if row.Repo == "" {
		return
	}
	s.mu.Lock()
	id := prKey(row.PRListItem)
	index := slices.IndexFunc(s.prs, func(pr github.PRListItem) bool { return prKey(pr) == id })
	changed, pushed := false, false
	if index >= 0 && !row.UpdatedAt.Before(s.prs[index].UpdatedAt) {
		item := s.prs[index]
		pushed = prHeadAdvanced(item, row.PRListItem)
		item.CheckStatus, item.State, item.IsDraft = row.CheckStatus, row.State, row.IsDraft
		item.Title, item.HeadSHA, item.UpdatedAt = row.Title, row.HeadSHA, row.UpdatedAt
		item.Mergeable, item.ReviewDecision = row.Mergeable, row.ReviewDecision
		if !reflect.DeepEqual(s.prs[index], item) {
			s.prs = slices.Clone(s.prs)
			s.prs[index] = item
			changed = true
		}
	}
	s.mu.Unlock()
	if pushed {
		s.notifyDetailSyncer()
	}
	if changed {
		s.notify()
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
			row := PRRow{Org: org, PRListItem: pr}
			s.cachePRTodos(&row)
			return row, nil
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
	if s.workspaceData != nil {
		s.workspaceData.prMu.Lock()
		defer s.workspaceData.prMu.Unlock()
	}
	listing := s.listings.PRs
	if err := listing.Prewarm(ctx, org.String()); err != nil {
		return fmt.Errorf("warm PR catalog: %w", err)
	}
	page, err := listing.Query(ctx, collection.Query[PRRow]{Scopes: []string{org.String()}})
	if err != nil {
		return fmt.Errorf("read listed PRs: %w", err)
	}
	held := make(map[string]PRRow, len(page.Items))
	for _, row := range page.Items {
		held[prKey(row.PRListItem)] = row
	}
	var errs []error
	listed := make(map[string]struct{}, len(prs))
	for _, pr := range prs {
		id := prKey(pr)
		listed[id] = struct{}{}
		previous, exists := held[id]
		row := applyPRDiscovery(org, previous, pr)
		s.cachePRTodos(&row)
		before, err := json.Marshal(previous)
		if err != nil {
			errs = append(errs, fmt.Errorf("encode listed PR %s: %w", id, err))
			continue
		}
		next, err := json.Marshal(row)
		if err != nil {
			errs = append(errs, fmt.Errorf("encode PR %s: %w", prKey(pr), err))
			continue
		}
		if !exists || string(next) != string(before) {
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

func applyPRDiscovery(org uuid.UUID, previous PRRow, pr github.PRListItem) PRRow {
	row := PRRow{Org: org, PRListItem: pr}
	if previous.Repo == "" {
		return row
	}
	if previous.UpdatedAt.After(pr.UpdatedAt) {
		return previous
	}
	if pr.HeadSHA == "" || pr.HeadSHA == previous.HeadSHA {
		row.ActiveRuns, row.RefreshError, row.RetryAt = previous.ActiveRuns, previous.RefreshError, previous.RetryAt
	}
	row.Refresh = previous.Refresh || pr.HeadSHA != previous.HeadSHA || pr.State != previous.State ||
		pr.UpdatedAt.After(previous.UpdatedAt) || !reflect.DeepEqual(pr.CheckStatus, previous.CheckStatus)
	return row
}
