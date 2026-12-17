// Serves /api/sticky-sandboxes: a hosted organization's sticky sandboxes, which its test and lint
// runs can pick to run in with their caches warm. Every member sees them and runs in them; only its
// admins create and delete them, since each holds its size, and counts towards its budgets, for as
// long as it runs.
package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

var errNoStickySandboxes = errors.New("sticky sandboxes need gavel serve with --sandbox substrate")

// StickySandboxesResponse is the organization's sticky sandboxes; CanEdit says whether the caller
// may create and delete them.
type StickySandboxesResponse struct {
	Sandboxes []sandbox.StickySandbox `json:"sandboxes"`
	CanEdit   bool                    `json:"canEdit"`
}

// stickySandboxesFor answers why there are no sticky sandboxes on this dashboard, and, when admin
// is set, why the caller may not change them.
func (s *Server) stickySandboxesFor(w http.ResponseWriter, r *http.Request, admin bool) (tenant.Scope, *sandbox.StickySandboxes, bool) {
	if !s.sandboxRunsAvailable(w, r) {
		return tenant.Scope{}, nil, false
	}
	sticky := s.agentRuns.Dispatcher.Sticky
	if sticky == nil {
		writeJSONError(w, http.StatusNotFound, errNoStickySandboxes)
		return tenant.Scope{}, nil, false
	}
	scope := tenant.FromContext(r.Context())
	if admin && !scope.IsAdmin() {
		writeJSONError(w, http.StatusForbidden, errors.New("only an organization admin can create and delete its sticky sandboxes"))
		return scope, nil, false
	}
	return scope, sticky, true
}

func (s *Server) handleStickySandboxList(w http.ResponseWriter, r *http.Request) {
	scope, sticky, ok := s.stickySandboxesFor(w, r, false)
	if !ok {
		return
	}
	sandboxes, err := sticky.List(r.Context(), s.orgID())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	if sandboxes == nil {
		sandboxes = []sandbox.StickySandbox{}
	}
	writeJSON(w, StickySandboxesResponse{Sandboxes: sandboxes, CanEdit: scope.IsAdmin()})
}

func (s *Server) handleStickySandboxUtilization(w http.ResponseWriter, r *http.Request) {
	_, sticky, ok := s.stickySandboxesFor(w, r, false)
	if !ok {
		return
	}
	utilization, err := sticky.Utilization(r.Context(), s.orgID(), s.agentRuns.Dispatcher.RunLifetime())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string][]sandbox.StickyUtilization{"sandboxes": utilization})
}

func (s *Server) handleStickySandboxCreate(w http.ResponseWriter, r *http.Request) {
	scope, sticky, ok := s.stickySandboxesFor(w, r, true)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf(`a sticky sandbox is JSON like {"name": "gavel"}: %w`, err))
		return
	}
	created, err := sticky.Create(r.Context(), scope, body.Name)
	switch {
	case errors.Is(err, sandbox.ErrStickySandboxName):
		writeJSONError(w, http.StatusBadRequest, err)
	case errors.Is(err, sandbox.ErrBudgetUsedUp):
		writeJSONError(w, http.StatusTooManyRequests, err)
	case errors.Is(err, sandbox.ErrPaymentPastDue):
		writeJSONError(w, http.StatusPaymentRequired, err)
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, err)
	default:
		respondJSON(w, http.StatusCreated, created)
	}
}

func (s *Server) handleStickySandboxDelete(w http.ResponseWriter, r *http.Request) {
	_, sticky, ok := s.stickySandboxesFor(w, r, true)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("sticky sandbox ID %q: %w", r.PathValue("id"), err))
		return
	}
	err = sticky.Delete(r.Context(), s.orgID(), id)
	switch {
	case errors.Is(err, sandbox.ErrStickySandboxNotFound):
		writeJSONError(w, http.StatusNotFound, err)
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
