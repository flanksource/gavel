// Serves an organization's usage over a window bucket by bucket, for the usage chart: to its
// members at /api/usage/series, and to platform admins at /api/platform/orgs/{id}/usage/series.
package ui

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/flanksource/captain/pkg/budgets"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
)

// maxSeriesSpan is the longest window a series covers: as long as storage days are kept.
const maxSeriesSpan = 400 * 24 * time.Hour

// UsageSeriesResponse is an organization's usage bucket by bucket over Window, datemath relative
// to now, or over the from and to the request named, when Window is empty.
type UsageSeriesResponse struct {
	Window string               `json:"window,omitempty"`
	Series platform.UsageSeries `json:"series"`
}

// seriesWindow is the window a request names: ?window=, datemath relative to now and this month
// when none is named, ending now; or ?from= and ?to=, RFC 3339 times.
func seriesWindow(r *http.Request, now time.Time) (window string, from, to time.Time, err error) {
	query := r.URL.Query()
	window, rawFrom, rawTo := query.Get("window"), query.Get("from"), query.Get("to")
	switch {
	case window != "" && (rawFrom != "" || rawTo != ""):
		return "", from, to, errors.New("name a window or from and to, not both")
	case rawFrom != "" || rawTo != "":
		if rawFrom == "" || rawTo == "" {
			return "", from, to, errors.New("from needs a to, and to a from")
		}
		if from, err = time.Parse(time.RFC3339, rawFrom); err != nil {
			return "", from, to, fmt.Errorf("from %q is not an RFC 3339 time such as 2026-11-01T00:00:00Z", rawFrom)
		}
		if to, err = time.Parse(time.RFC3339, rawTo); err != nil {
			return "", from, to, fmt.Errorf("to %q is not an RFC 3339 time such as 2026-12-01T00:00:00Z", rawTo)
		}
	default:
		if window == "" {
			window = defaultUsageWindow
		}
		if from, err = budgets.WindowStart(window, now); err != nil {
			return "", from, to, err
		}
		to = now
	}
	if !from.Before(to) {
		return "", from, to, fmt.Errorf("from must be before to, got from %s and to %s", from.Format(time.RFC3339), to.Format(time.RFC3339))
	}
	if to.Sub(from) > maxSeriesSpan {
		return "", from, to, fmt.Errorf("a window spans at most 400 days, as long as storage is kept; from %s to %s is longer",
			from.Format(time.RFC3339), to.Format(time.RFC3339))
	}
	return window, from, to, nil
}

// serveUsageSeries answers with org's usage over the window r names, bucket by bucket.
func serveUsageSeries(w http.ResponseWriter, r *http.Request, store platform.Store, org uuid.UUID, runLifetime time.Duration) {
	window, from, to, err := seriesWindow(r, time.Now())
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	series, err := store.OrgUsageSeries(r.Context(), org, from, to, runLifetime)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("read the organization's usage bucket by bucket: %w", err))
		return
	}
	// ?model= keeps the calls of the models a budget naming that pattern counts.
	if pattern := (budget.Budget{Model: r.URL.Query().Get("model")}); pattern.Model != "" {
		for i, bucket := range series.Buckets {
			series.Buckets[i].Models = slices.DeleteFunc(bucket.Models, func(spend platform.ModelSpend) bool { return !pattern.Matches(spend.Model) })
		}
	}
	writeJSON(w, UsageSeriesResponse{Window: window, Series: series})
}

func (s *Server) handleUsageSeries(w http.ResponseWriter, r *http.Request) {
	if !s.sandboxRunsAvailable(w, r) {
		return
	}
	dispatcher := s.agentRuns.Dispatcher
	serveUsageSeries(w, r, platform.Store{DB: dispatcher.DB}, s.orgID(), dispatcher.RunLifetime())
}

func (p *PlatformAPI) orgUsageSeries(w http.ResponseWriter, r *http.Request) {
	org, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("organization ID %q is not a UUID", r.PathValue("id")))
		return
	}
	if p.RunLifetime == 0 {
		writeJSONError(w, http.StatusNotFound, errors.New("an organization's usage counts its sandbox runs, and serve runs without a sandbox"))
		return
	}
	serveUsageSeries(w, r, p.Store, org, p.RunLifetime)
}
