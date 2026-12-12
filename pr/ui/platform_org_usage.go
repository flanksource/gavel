// Serves platform admins one organization's usage in a window and its budgets with how much of each
// is used, as its members see them at /api/usage and /api/budgets; platform admins only read them.
package ui

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/flanksource/captain/pkg/budgets"
	"github.com/flanksource/gavel/budget"
	"github.com/google/uuid"
)

// platformOrg is the organization the request's path names, answering why when it names none.
func platformOrg(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	org, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("organization ID %q is not a UUID", r.PathValue("id")))
		return uuid.Nil, false
	}
	return org, true
}

// orgWithRuns is the organization the request's path names, answering why when it names none or
// serve runs without a sandbox, whose runs an organization's usage counts.
func (p *PlatformAPI) orgWithRuns(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	org, ok := platformOrg(w, r)
	if !ok {
		return uuid.Nil, false
	}
	if p.RunLifetime == 0 {
		writeJSONError(w, http.StatusNotFound, errors.New("an organization's usage counts its sandbox runs, and serve runs without a sandbox"))
		return uuid.Nil, false
	}
	return org, true
}

func (p *PlatformAPI) orgUsage(w http.ResponseWriter, r *http.Request) {
	org, ok := p.orgWithRuns(w, r)
	if !ok {
		return
	}
	window := r.URL.Query().Get("window")
	if window == "" {
		window = defaultUsageWindow
	}
	since, err := budgets.WindowStart(window, time.Now())
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	usage, err := p.Store.OrgUsage(r.Context(), org, since, p.RunLifetime)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("read organization %s's usage: %w", org, err))
		return
	}
	writeJSON(w, UsageResponse{Window: window, Usage: usage})
}

func (p *PlatformAPI) orgBudgets(w http.ResponseWriter, r *http.Request) {
	org, ok := p.orgWithRuns(w, r)
	if !ok {
		return
	}
	statuses, err := budget.Store{DB: p.Store.DB}.Status(r.Context(), org, p.RunLifetime)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, BudgetsResponse{Budgets: statuses})
}
