package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/gavel/internal/database"
	"github.com/google/uuid"
)

// sessionApprovalStore is the Captain store the Sessions page reads a session
// from: the process's shared pool locally (the one /api/captain/sessions serves),
// the organization's database when hosted. A session's approval requests live
// beside it, which a TODO workspace's own store need not be.
//
// It is a var so a test can hand the handlers a Captain database of its own.
var sessionApprovalStore = func(s *Server, ctx context.Context) (*captaindb.DB, error) {
	if s.hosted {
		return captaindb.Use(s.orgDB)
	}
	pool, err := database.Require(ctx, "Answering session approvals")
	if err != nil {
		return nil, err
	}
	return captaindb.Use(pool)
}

// sessionApprovalPayload is one decision on a session's pending request; the
// session and the request come from the path.
type sessionApprovalPayload struct {
	Action  string                   `json:"action"`
	Message string                   `json:"message,omitempty"`
	Input   map[string]any           `json:"input,omitempty"`
	Scope   api.ApprovalScope        `json:"scope,omitempty"`
	Grants  *api.NativeSandboxPolicy `json:"grants,omitempty"`
}

// handleSessionApprovals lists the unanswered requests of a Sessions-page
// session, so its transcript can offer the controls that answer them.
func (s *Server) handleSessionApprovals(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	sessionID, store, ok := s.sessionApprovalTarget(w, r, false)
	if !ok {
		return
	}
	pending, err := pendingApprovals(r.Context(), store, sessionID, nil)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	if pending == nil {
		pending = []todoApproval{}
	}
	json.NewEncoder(w).Encode(map[string]any{"approvals": pending}) //nolint:errcheck
}

// handleSessionApprove answers one pending request of a Sessions-page session.
func (s *Server) handleSessionApprove(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	requestID, err := uuid.Parse(strings.TrimSpace(r.PathValue("approval")))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("approval must be the pending request's id: %w", err))
		return
	}
	var payload sessionApprovalPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid request body: %w", err))
		return
	}
	action, err := parseApprovalAction(payload.Action)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	sessionID, store, ok := s.sessionApprovalTarget(w, r, true)
	if !ok {
		return
	}
	writeApprovalResolution(r.Context(), w, store, approvalAnswer{
		SessionID: sessionID, RequestID: requestID, Action: action, Message: payload.Message,
		Input: payload.Input, Scope: payload.Scope, Grants: payload.Grants,
	})
}

// sessionApprovalTarget is the path's session and the store holding its
// requests, once the caller may see (or, with change, answer) it.
func (s *Server) sessionApprovalTarget(w http.ResponseWriter, r *http.Request, change bool) (uuid.UUID, *captaindb.DB, bool) {
	sessionID, err := uuid.Parse(strings.TrimSpace(r.PathValue("id")))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("session must be Captain's session id: %w", err))
		return uuid.Nil, nil, false
	}
	store, err := sessionApprovalStore(s, r.Context())
	if err != nil {
		writeTodoError(w, http.StatusServiceUnavailable, fmt.Errorf("open the Captain store for session %s: %w", sessionID, err))
		return uuid.Nil, nil, false
	}
	if err := s.requireSessionAccess(r.Context(), sessionID, change); err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return uuid.Nil, nil, false
	}
	return sessionID, store, true
}
