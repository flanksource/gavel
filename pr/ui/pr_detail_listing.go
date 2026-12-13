package ui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

// PRWatchWindow is the recent discovery and refresh window.
const PRWatchWindow = 10 * 24 * time.Hour

const (
	prDetailIdleRefresh = 30 * time.Second
	prDetailViewRefresh = 5 * time.Second
	prDetailViewExpiry  = 30 * time.Second
	prDetailResidency   = 30 * time.Minute
)

// PRDetailRow holds the current detail for one organization's discovered PR.
type PRDetailRow struct {
	Org uuid.UUID `json:"orgId"`
	github.PRListItem
	ResidentFrom   time.Time `json:"residentFrom,omitzero"`
	Detail         prDetail  `json:"detail"`
	Complete       bool      `json:"complete,omitempty"`
	Refresh        bool      `json:"refresh,omitempty"`
	Opened         bool      `json:"opened,omitempty"`
	RefreshError   string    `json:"refreshError,omitempty"`
	InstallationID int64     `json:"installationId,omitempty"`
}

func (r PRDetailRow) RefreshAfter(state collection.RefreshContext) time.Duration {
	if (r.Opened || r.UpdatedAt.Before(state.Now.Add(-PRWatchWindow))) && r.active() && prViewing(state) {
		return prDetailViewRefresh
	}
	return 0
}

func prViewing(state collection.RefreshContext) bool {
	return !state.LastAccessedAt.IsZero() && state.Now.Sub(state.LastAccessedAt) < prDetailViewExpiry
}

func (r PRDetailRow) active() bool {
	if r.Refresh || r.RefreshError != "" || strings.EqualFold(r.State, "open") {
		return true
	}
	if r.Detail.PR == nil {
		return r.CheckStatus != nil && r.CheckStatus.Pending+r.CheckStatus.Running > 0
	}
	for _, check := range r.Detail.PR.StatusCheckRollup {
		if !strings.EqualFold(check.Status, "completed") {
			return true
		}
	}
	for _, run := range r.Detail.Runs {
		if !workflowComplete(run) {
			return true
		}
	}
	return r.Detail.RunsError != ""
}

func openPRDetails(ctx context.Context, store *listcache.Store, l *Listings) (*listcache.Listing[PRDetailRow], error) {
	return listcache.Open(ctx, store, listcache.Spec[PRDetailRow]{
		Name:    "pr-details",
		ID:      func(row PRDetailRow) string { return prKey(row.PRListItem) },
		Org:     func(row PRDetailRow) uuid.UUID { return row.Org },
		TTL:     PRWatchWindow,
		Ref:     collection.Ref(func(row PRDetailRow) time.Time { return row.ResidentFrom }),
		Prewarm: collection.Prewarm{Since: prDetailResidency, ExplicitTouches: true, Batch: github.PRActivityBatch},
		Visibility: func(ctx context.Context) (func(PRDetailRow) bool, string, error) {
			return listingPRVisibility(ctx, l, func(row PRDetailRow) github.PRListItem { return row.PRListItem }, func(row PRDetailRow) int64 { return row.InstallationID })
		},
		Source: func(ctx context.Context, org uuid.UUID, id string) (PRDetailRow, error) {
			s, err := l.server(org)
			if err != nil {
				return PRDetailRow{}, err
			}
			return s.loadPRDetailRow(ctx, listcache.Key(org, id))
		},
		View: func(context.Context) (func(PRDetailRow) PRDetailRow, error) {
			return func(row PRDetailRow) PRDetailRow {
				row.Detail = prDetail{}
				row.InstallationID = 0
				return row
			}, nil
		},
		SourceMany: func(ctx context.Context, org uuid.UUID, ids []string) ([]PRDetailRow, error) {
			s, err := l.server(org)
			if err != nil {
				return nil, err
			}
			if s.detailSyncer == nil {
				return nil, fmt.Errorf("PR detail refresh is unavailable for organization %s", org)
			}
			return s.detailSyncer.refreshHistorical(ctx, ids)
		},
	})
}

func listingPRVisibility[T any](ctx context.Context, l *Listings, item func(T) github.PRListItem, installation func(T) int64) (func(T) bool, string, error) {
	org := tenant.FromContext(ctx).OrgID
	if org == tenant.LocalOrgID {
		return nil, "", nil
	}
	s, err := l.server(org)
	if err != nil {
		return nil, "", err
	}
	if !s.hosted {
		return nil, "", nil
	}
	repos := map[string]int64{}
	if s.detailSyncer != nil {
		sources, err := s.detailSyncer.detailSources(ctx)
		if err != nil {
			return nil, "", err
		}
		for _, source := range sources {
			for _, name := range source.Repos {
				canonical := strings.ToLower(name)
				if _, defined := repos[canonical]; !defined {
					repos[canonical] = source.Options.InstallationID()
				}
			}
		}
	}
	var names []string
	connections := map[string]struct{}{}
	if installation == nil {
		s.mu.RLock()
		for _, pr := range s.prs {
			if pr.Provider != "" {
				key := pr.Provider + "\x00" + pr.URL + "\x00" + prKey(pr)
				connections[key] = struct{}{}
				names = append(names, key)
			}
		}
		s.mu.RUnlock()
	}
	for name, id := range repos {
		names = append(names, fmt.Sprintf("%s:%d", name, id))
	}
	slices.Sort(names)
	revision := sha256.Sum256([]byte(strings.Join(names, "\x00")))
	return func(row T) bool {
		pr := item(row)
		if pr.Provider != "" {
			_, listed := connections[pr.Provider+"\x00"+pr.URL+"\x00"+prKey(pr)]
			return listed
		}
		id, allowed := repos[strings.ToLower(pr.Repo)]
		return allowed && (installation == nil || id > 0 && installation(row) == id)
	}, fmt.Sprintf("%x", revision), nil
}

func splitPRKey(id string) (string, int, error) {
	repo, sequence, ok := strings.Cut(id, "#")
	owner, name, validRepo := strings.Cut(repo, "/")
	number, err := strconv.Atoi(sequence)
	if !ok || !validRepo || owner == "" || name == "" || strings.Contains(name, "/") || err != nil || number <= 0 {
		return "", 0, fmt.Errorf("pull request %q: %w", id, collection.ErrNotFound)
	}
	return repo, number, nil
}

type prDetailProgressKey struct{}

type prDetailProgress struct {
	emit       detailEmitter
	detail     prDetail
	revalidate bool
}

func (s *Server) loadPRDetailRow(ctx context.Context, key collection.Key) (PRDetailRow, error) {
	repo, number, err := splitPRKey(key.ID)
	if err != nil {
		return PRDetailRow{}, err
	}
	opts, err := s.prDetailOptions(ctx, repo)
	if err != nil {
		return PRDetailRow{}, err
	}
	if s.hosted && opts.InstallationID() <= 0 {
		return PRDetailRow{}, collection.ErrNotFound
	}
	previous, found, err := s.listings.PRDetails.Lookup(ctx, key)
	if err != nil {
		return PRDetailRow{}, err
	}
	if !found {
		item, known := s.discoveredPR(repo, number)
		if !known {
			item = github.PRListItem{Repo: repo, Number: number}
		}
		previous = PRDetailRow{Org: s.orgID(), PRListItem: item, ResidentFrom: time.Now().UTC(), Opened: !known || item.UpdatedAt.Before(time.Now().Add(-PRWatchWindow))}
	}
	fetch := prDetailFetch{Revalidate: collection.SourceReason(ctx) == collection.LoadRefresh}
	progress, _ := ctx.Value(prDetailProgressKey{}).(*prDetailProgress)
	if progress != nil {
		fetch.Emit = progress.emit
		fetch.Revalidate = progress.revalidate
	}
	detail := s.fetchPRDetailWithOptions(opts, number, fetch)
	if detail.Error != "" {
		if errors.Is(detail.sourceError, github.ErrPRUnavailable) {
			return PRDetailRow{}, fmt.Errorf("%w: %w", collection.ErrNotFound, detail.sourceError)
		}
		return PRDetailRow{}, errors.New(detail.Error)
	}
	if progress != nil {
		progress.detail = detail
	}
	if err := invalidateChangedPRPatches(opts, number, previous.HeadSHA, previous.Detail.PR, detail.PR); err != nil {
		return PRDetailRow{}, err
	}
	previous.Detail, previous.Refresh, previous.Complete, previous.RefreshError = detail, false, true, ""
	previous.InstallationID = opts.InstallationID()
	projectActivity(&previous.PRListItem, detail.PR, previous.CheckStatus)
	return previous, nil
}

func invalidateChangedPRPatches(opts github.Options, number int, head string, previous, next *model.PRInfo) error {
	if head != "" && head != next.HeadRefOID || prBaseChanged(previous, next) {
		return github.InvalidatePRFilePatches(opts, number)
	}
	return nil
}

func prBaseChanged(previous, next *model.PRInfo) bool {
	return previous != nil && previous.BaseRefOID != "" && next.BaseRefOID != "" && previous.BaseRefOID != next.BaseRefOID
}

func (s *Server) handlePRDetailTouch(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Repo   string `json:"repo"`
		Number int    `json:"number"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil || request.Repo == "" || request.Number <= 0 {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("repo and a positive number are required"))
		return
	}
	if s.listings == nil || s.listings.PRDetails == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if _, err := s.authorizedPRDetailOptions(r.Context(), request.Repo); err != nil {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("pull request not found"))
		return
	}
	key := s.prDetailKey(request.Repo, request.Number)
	ctx := r.Context()
	if tenantScopes, err := listcache.OrgScopes(ctx); err != nil || len(tenantScopes) != 1 || tenantScopes[0] != key.Scope {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("pull request not found"))
		return
	}
	if !s.touchPRDetail(ctx, key) {
		writeJSONError(w, http.StatusServiceUnavailable, fmt.Errorf("could not renew pull request detail"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) touchPRDetail(ctx context.Context, key collection.Key) bool {
	if err := s.listings.PRDetails.Prewarm(ctx, key.Scope); err != nil {
		logger.Warnf("warm pull request details for %s: %v", key.Scope, err)
		return false
	}
	if s.listings.PRs != nil {
		if summary, known := s.listings.PRs.PeekL0(key); known && !summary.UpdatedAt.Before(time.Now().Add(-PRWatchWindow)) {
			if err := s.listings.PRs.Touch(ctx, key); err != nil && !errors.Is(err, collection.ErrNotFound) {
				logger.Warnf("renew pull request summary %s: %v", key.ID, err)
				return false
			}
		}
	}
	if _, hot := s.listings.PRDetails.PeekL0(key); !hot {
		if err := s.markSharedPRDetailStale(ctx, key); err != nil {
			logger.Warnf("invalidate cold PR detail %s: %v", key.ID, err)
			return false
		}
	}
	access := s.listings.PRDetails.Access(collection.ResourceOptions[PRDetailRow]{Scopes: listcache.OrgScopes})
	if err := access.Touch(ctx, key); err != nil && !errors.Is(err, collection.ErrNotFound) {
		logger.Warnf("renew pull request detail %s: %v", key.ID, err)
		return false
	}
	return true
}

func (s *Server) renewPRDetailView(ctx context.Context, repo string, number int) {
	if s.listings == nil || s.listings.PRDetails == nil {
		return
	}
	key := s.prDetailKey(repo, number)
	if scopes, err := listcache.OrgScopes(ctx); err == nil && len(scopes) == 1 && scopes[0] == key.Scope {
		s.touchPRDetail(ctx, key)
	}
}

func (s *Server) prDetailKey(repo string, number int) collection.Key {
	if item, known := s.discoveredPR(repo, number); known {
		repo = item.Repo
	}
	return listcache.Key(s.orgID(), SyncStatusKey(repo, number))
}

func (s *Server) sharedPRDetail(ctx context.Context, repo string, number int) (PRDetailRow, bool) {
	if s.listings == nil || s.listings.PRDetails == nil {
		return PRDetailRow{}, false
	}
	key := s.prDetailKey(repo, number)
	opts, err := s.authorizedPRDetailOptions(ctx, repo)
	if err != nil {
		return PRDetailRow{}, false
	}
	if err := s.listings.PRDetails.Prewarm(ctx, key.Scope); err != nil {
		logger.Warnf("warm pull request details for %s: %v", key.Scope, err)
		return PRDetailRow{}, false
	}
	_, hot := s.listings.PRDetails.PeekL0(key)
	row, _, err := s.listings.PRDetails.Lookup(ctx, key)
	row.Refresh = row.Refresh || row.RefreshError != "" || !hot
	if err != nil && !errors.Is(err, collection.ErrNotFound) {
		logger.Warnf("read cached PR detail for %s#%d: %v", repo, number, err)
	}
	return row, err == nil && s.prDetailScopeMatches(row, opts) && row.Complete && row.Detail.PR != nil && (row.HeadSHA == "" || row.Detail.PR.HeadRefOID == row.HeadSHA)
}

func (s *Server) prDetailScopeMatches(row PRDetailRow, opts github.Options) bool {
	return !s.hosted || row.InstallationID > 0 && row.InstallationID == opts.InstallationID()
}

func (s *Server) authorizedPRDetailOptions(ctx context.Context, repo string) (github.Options, error) {
	if err := ctx.Err(); err != nil {
		return github.Options{}, err
	}
	if tenant.FromContext(ctx).OrgID != s.orgID() {
		return github.Options{}, collection.ErrNotFound
	}
	if err := tenant.CheckMembership(ctx); err != nil {
		return github.Options{}, err
	}
	return s.prDetailOptions(ctx, repo)
}

var errPRDetailUnchanged = errors.New("PR detail unchanged")

func (s *Server) storeActiveRuns(ctx context.Context, key collection.Key, detail prDetail) error {
	if detail.PR == nil || s.listings.PRs == nil {
		return nil
	}
	runs := activeWorkflowIDs(detail.Runs)
	return s.updatePRSummary(ctx, key, func(row *PRRow) error {
		if (row.HeadSHA != "" && row.HeadSHA != detail.PR.HeadRefOID) || slices.Equal(row.ActiveRuns, runs) {
			return errPRDetailUnchanged
		}
		row.ActiveRuns = runs
		return nil
	})
}

func (s *Server) projectPRDetailSummary(ctx context.Context, key collection.Key, detail prDetail) error {
	runs := activeWorkflowIDs(detail.Runs)
	return s.updatePRSummary(ctx, key, func(row *PRRow) error {
		if row.UpdatedAt.After(detail.PR.UpdatedAt) {
			return errPRDetailUnchanged
		}
		before := *row
		projectActivity(&row.PRListItem, detail.PR, row.CheckStatus)
		row.ActiveRuns, row.Refresh, row.RefreshError = runs, false, ""
		if reflect.DeepEqual(*row, before) {
			return errPRDetailUnchanged
		}
		return nil
	})
}

func (s *Server) updatePRSummary(ctx context.Context, key collection.Key, change func(*PRRow) error) error {
	if s.listings.PRs == nil {
		return nil
	}
	_, err := s.listings.PRs.Update(ctx, key, change)
	if errors.Is(err, collection.ErrNotFound) || errors.Is(err, errPRDetailUnchanged) {
		return nil
	}
	return err
}

func (s *Server) invalidateSharedPRDetail(repo string, number int) {
	if s.listings == nil || s.listings.PRDetails == nil {
		return
	}
	key := s.prDetailKey(repo, number)
	if err := s.markSharedPRDetailStale(s.context(), key); err != nil {
		logger.Warnf("invalidate PR detail for %s#%d: %v", repo, number, err)
	}
	if err := s.updatePRSummary(s.context(), key, func(row *PRRow) error {
		if row.Refresh {
			return errPRDetailUnchanged
		}
		row.Refresh = true
		return nil
	}); err != nil {
		logger.Warnf("invalidate PR summary for %s#%d: %v", repo, number, err)
	}
}

func (s *Server) markSharedPRDetailStale(ctx context.Context, key collection.Key) error {
	_, err := s.listings.PRDetails.Update(ctx, key, func(row *PRDetailRow) error {
		if row.Refresh {
			return errPRDetailUnchanged
		}
		row.Refresh = true
		return nil
	})
	if errors.Is(err, collection.ErrNotFound) || errors.Is(err, errPRDetailUnchanged) {
		return nil
	}
	return err
}

func (s *Server) discoveredPR(repo string, number int) (github.PRListItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.prs {
		if item.Number == number && strings.EqualFold(item.Repo, repo) {
			return item, true
		}
	}
	return github.PRListItem{}, false
}
