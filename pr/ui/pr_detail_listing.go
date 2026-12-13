package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/listcache"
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
	ResidentFrom time.Time `json:"residentFrom,omitzero"`
	Detail       prDetail  `json:"detail"`
	Complete     bool      `json:"complete,omitempty"`
	Refresh      bool      `json:"refresh,omitempty"`
	Opened       bool      `json:"opened,omitempty"`
	RefreshError string    `json:"refreshError,omitempty"`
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
		View: func(context.Context) (func(PRDetailRow) PRDetailRow, error) {
			return func(row PRDetailRow) PRDetailRow {
				row.Detail = prDetail{}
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
	if _, err := s.prDetailOptions(r.Context(), request.Repo); err != nil {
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
	access := s.listings.PRDetails.Access(collection.ResourceOptions[PRDetailRow]{Scopes: listcache.OrgScopes})
	key := s.prDetailKey(repo, number)
	if err := s.listings.PRDetails.Prewarm(ctx, key.Scope); err != nil {
		logger.Warnf("warm pull request details for %s: %v", key.Scope, err)
		return PRDetailRow{}, false
	}
	_, hot := s.listings.PRDetails.PeekL0(key)
	row, err := access.Get(ctx, key)
	row.Refresh = row.Refresh || !hot
	if err != nil && !errors.Is(err, collection.ErrNotFound) {
		logger.Warnf("read cached PR detail for %s#%d: %v", repo, number, err)
	}
	return row, err == nil && row.Complete && row.Detail.PR != nil && (row.HeadSHA == "" || row.Detail.PR.HeadRefOID == row.HeadSHA)
}

var errPRDetailUnchanged = errors.New("PR detail unchanged")

func (s *Server) storeSharedPRDetail(ctx context.Context, repo string, number int, detail prDetail) {
	if s.listings == nil || s.listings.PRDetails == nil || detail.PR == nil {
		return
	}
	listing := s.listings.PRDetails
	item, known := s.discoveredPR(repo, number)
	if !known {
		item = github.PRListItem{Repo: repo, Number: number}
	}
	key := listcache.Key(s.orgID(), prKey(item))
	update := func(row *PRDetailRow) error {
		if row.UpdatedAt.After(detail.PR.UpdatedAt) || row.Complete && !row.Refresh && reflect.DeepEqual(row.Detail, detail) {
			return errPRDetailUnchanged
		}
		row.Detail, row.Refresh, row.Complete, row.RefreshError = detail, false, true, ""
		row.HeadSHA, row.State, row.UpdatedAt = detail.PR.HeadRefOID, detail.PR.State, detail.PR.UpdatedAt
		return nil
	}
	_, err := listing.Update(ctx, key, update)
	if errors.Is(err, collection.ErrNotFound) {
		item.HeadSHA, item.State, item.UpdatedAt = detail.PR.HeadRefOID, detail.PR.State, detail.PR.UpdatedAt
		item.Title, item.IsDraft = detail.PR.Title, detail.PR.IsDraft
		opened := !known || item.UpdatedAt.Before(time.Now().Add(-PRWatchWindow))
		created, createErr := listing.Create(ctx, PRDetailRow{Org: s.orgID(), PRListItem: item, ResidentFrom: time.Now().UTC(), Detail: detail, Complete: true, Opened: opened})
		err = createErr
		if err == nil && !created {
			_, err = listing.Update(ctx, key, update)
		}
	}
	if err != nil && !errors.Is(err, errPRDetailUnchanged) {
		logger.Warnf("publish PR detail for %s: %v", key.ID, err)
		return
	}
	if known && s.listings.PRs != nil {
		if err := s.storeActiveRuns(ctx, key, detail); err != nil {
			logger.Warnf("publish active PR workflow runs for %s: %v", key.ID, err)
		}
	}
}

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
