package ui

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
)

// PRDetailSource associates an installation credential with its repositories.
type PRDetailSource struct {
	Repos   []string
	Options github.Options
}

// DetailSyncer reconciles discovery into the collection's refresh window.
// The collection owns timed refreshes and their scope lease.
type DetailSyncer struct {
	srv        *Server
	ghOpts     github.Options
	notify     chan struct{}
	warmed     bool
	discovered map[string]github.PRListItem
	sources    func(context.Context) ([]PRDetailSource, error)
}

func NewDetailSyncer(srv *Server, _ *DetailCache, ghOpts github.Options) *DetailSyncer {
	return &DetailSyncer{srv: srv, ghOpts: ghOpts, notify: make(chan struct{}, 1)}
}

// SetSources installs the hosted repository authorization and credential
// resolver. Call it before the server starts accepting requests.
func (ds *DetailSyncer) SetSources(sources func(context.Context) ([]PRDetailSource, error)) {
	ds.sources = sources
}

func (ds *DetailSyncer) Notify() {
	select {
	case ds.notify <- struct{}{}:
	default:
	}
}

func (ds *DetailSyncer) Start(ctx context.Context) {
	if ds.srv.listings != nil && ds.srv.listings.PRs != nil {
		stop := ds.srv.listings.PRs.Listen(func(change collection.Change[PRRow]) {
			if change.Key.Scope == ds.srv.orgID().String() {
				ds.srv.publishPRSummary(change.Value)
			}
		})
		context.AfterFunc(ctx, stop)
	}
	if ds.srv.listings != nil && ds.srv.listings.PRDetails != nil {
		stop := ds.srv.listings.PRDetails.Listen(func(change collection.Change[PRDetailRow]) {
			if change.Key.Scope == ds.srv.orgID().String() {
				row := change.Value
				if row.RefreshError != "" && ds.srv.detailCache != nil {
					status, _ := ds.srv.detailCache.GetStatus(change.Key.ID)
					status.State, status.Error = SyncError, row.RefreshError
					ds.srv.detailCache.SetStatus(change.Key.ID, status)
					ds.srv.notify()
				} else if row.Detail.PR != nil && !row.Refresh {
					if ds.srv.detailCache != nil && !row.Opened {
						ds.srv.detailCache.SetStatus(change.Key.ID, PRSyncStatus{State: SyncUpToDate, LastSynced: time.Now()})
					}
					ds.srv.setGavelSummary(row.Repo, row.Number, aggregateGavelSummaries(row.Detail.GavelResults))
				}
			}
		})
		context.AfterFunc(ctx, stop)
	}
	go ds.loop(ctx)
	ds.Notify()
}

func (ds *DetailSyncer) loop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ds.notify:
		}
		if err := ds.syncAll(ctx); err != nil && ctx.Err() == nil {
			logger.Warnf("reconcile the PR detail window: %v", err)
		}
	}
}

func (ds *DetailSyncer) syncAll(ctx context.Context) error {
	s := ds.srv
	if s.listings == nil || s.listings.PRDetails == nil {
		return nil
	}
	s.mu.RLock()
	prs, fetchedAt := s.prs, s.fetchedAt
	s.mu.RUnlock()
	org, listing := s.orgID(), s.listings.PRDetails
	if !ds.warmed {
		if err := listing.Prewarm(ctx, org.String()); err != nil {
			return err
		}
		ds.warmed = true
	}
	if fetchedAt.IsZero() {
		return nil
	}
	page, err := listing.Query(ctx, collection.Query[PRDetailRow]{Scopes: []string{org.String()}})
	if err != nil {
		return err
	}
	return ds.reconcile(ctx, prs, page.Items)
}

func (ds *DetailSyncer) reconcile(ctx context.Context, prs github.PRSearchResults, held []PRDetailRow) error {
	listing, org := ds.srv.listings.PRDetails, ds.srv.orgID()
	previous := make(map[string]PRDetailRow, len(held))
	for _, row := range held {
		previous[prKey(row.PRListItem)] = row
	}
	cutoff := time.Now().Add(-PRWatchWindow)
	createdSince := time.Now().Add(-prDetailResidency)
	discovered := make(map[string]github.PRListItem, len(prs))
	var added []PRDetailRow
	for _, item := range prs {
		if item.Provider != "" || item.UpdatedAt.Before(cutoff) {
			continue
		}
		id := prKey(item)
		discovered[id] = item
		row, found := previous[id]
		prior, seen := ds.discovered[id]
		if prHeadAdvanced(prior, item) {
			if err := ds.touchPushedPR(ctx, item); err != nil {
				return err
			}
			row, found = listing.PeekL0(listcache.Key(org, id))
		}
		if !found {
			if !item.CreatedAt.Before(createdSince) {
				added = append(added, PRDetailRow{Org: org, PRListItem: item, ResidentFrom: item.CreatedAt})
			}
			continue
		}
		if !discoveryChanged(row, item, prior, seen) {
			continue
		}
		key := listcache.Key(org, id)
		updated, err := listing.Update(ctx, key, func(current *PRDetailRow) error {
			if !current.Opened && !discoveryChanged(*current, item, prior, seen) {
				return errPRDetailUnchanged
			}
			current.Refresh = true
			current.Opened = false
			current.PRListItem = item
			return nil
		})
		if err != nil && err != errPRDetailUnchanged {
			return err
		}
		if err == nil && row.Opened {
			if err := ds.srv.storeActiveRuns(ctx, key, updated.Detail); err != nil {
				return err
			}
		}
	}
	for _, row := range added {
		if _, err := listing.Create(ctx, row); err != nil {
			return err
		}
	}
	for id, row := range previous {
		if _, keep := discovered[id]; !keep && !row.Opened {
			if _, err := listing.Update(ctx, listcache.Key(org, id), func(current *PRDetailRow) error {
				current.Opened = true
				return nil
			}); err != nil {
				return err
			}
		}
	}
	ds.discovered = discovered
	return nil
}

func prHeadAdvanced(previous, next github.PRListItem) bool {
	return previous.HeadSHA != "" && next.HeadSHA != "" && previous.HeadSHA != next.HeadSHA &&
		strings.EqualFold(next.State, "open") && !next.UpdatedAt.Before(previous.UpdatedAt)
}

func (ds *DetailSyncer) touchPushedPR(ctx context.Context, item github.PRListItem) error {
	s := ds.srv
	key := listcache.Key(s.orgID(), prKey(item))
	// Seed a cold PR before Touch so a push doesn't block reconciliation on a full GitHub read.
	if _, err := s.listings.PRDetails.Create(ctx, PRDetailRow{
		Org: s.orgID(), PRListItem: item, ResidentFrom: time.Now().UTC(), Refresh: true,
	}); err != nil {
		return fmt.Errorf("seed pushed PR %s: %w", key.ID, err)
	}
	if err := s.touchPRDetail(ctx, key); err != nil {
		return fmt.Errorf("promote pushed PR %s: %w", key.ID, err)
	}
	if projects := s.listings.Projects; projects != nil {
		if err := projects.TouchWhere(ctx, key.Scope, map[string][]string{"repos": {item.Repo}}); err != nil {
			return fmt.Errorf("touch projects for %s: %w", item.Repo, err)
		}
	}
	return nil
}

func discoveryChanged(row PRDetailRow, item, prior github.PRListItem, seen bool) bool {
	if row.Opened {
		return true
	}
	if item.UpdatedAt.Before(row.UpdatedAt) {
		return false
	}
	if item.UpdatedAt.After(row.UpdatedAt) || item.State != row.State || (item.HeadSHA != "" && item.HeadSHA != row.HeadSHA) {
		return true
	}
	return seen && !reflect.DeepEqual(prior.CheckStatus, item.CheckStatus) && !reflect.DeepEqual(row.CheckStatus, item.CheckStatus)
}

func (ds *DetailSyncer) deferredFor() time.Duration {
	if ds.srv.IsPaused() {
		return prDetailIdleRefresh
	}
	ds.srv.mu.RLock()
	rl := ds.srv.rateLimit
	ds.srv.mu.RUnlock()
	if rl == nil || rl.Remaining >= 1500 || rl.Reset > 0 && time.Now().Unix() >= rl.Reset {
		return 0
	}
	return max(prDetailIdleRefresh, time.Until(time.Unix(rl.Reset, 0)))
}

func (ds *DetailSyncer) detailSources(ctx context.Context) ([]PRDetailSource, error) {
	if ds.sources != nil {
		return ds.sources(ctx)
	}
	if ds.srv.hosted {
		return nil, fmt.Errorf("the hosted dashboard has no pull request repositories configured")
	}
	return []PRDetailSource{{Options: ds.ghOpts}}, nil
}

func (s PRDetailSource) allows(repo string) bool {
	if s.Repos == nil {
		return true
	}
	for _, allowed := range s.Repos {
		if strings.EqualFold(repo, allowed) {
			return true
		}
	}
	return false
}

func (s *Server) prDetailOptions(ctx context.Context, repo string) (github.Options, error) {
	if !s.hosted {
		options := s.ghOpts
		options.Repo, options.Context = repo, ctx
		return options, nil
	}
	if s.detailSyncer != nil {
		sources, err := s.detailSyncer.detailSources(ctx)
		if err != nil {
			return github.Options{}, err
		}
		for _, source := range sources {
			if source.Repos != nil && source.allows(repo) {
				options := source.Options
				options.Repo, options.Context = repo, ctx
				return options, nil
			}
		}
	}
	return github.Options{}, fmt.Errorf("pull request repository %q is not available", repo)
}

// SyncStatusKey returns the cache key for a PR — exported for handleDetail.
func SyncStatusKey(repo string, number int) string {
	return fmt.Sprintf("%s#%d", repo, number)
}
