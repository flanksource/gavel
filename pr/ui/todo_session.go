package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/captain/pkg/ai/approval"
	cmuxprov "github.com/flanksource/captain/pkg/ai/provider/cmux"
	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
)

// captainSessionStore is the native session read seam used by the TODO UI.
// Runtime providers expose Captain's handle over the same pool Gavel owns;
// tests and non-native compatibility providers can omit it and retain the
// legacy on-disk Claude stream below.
type captainSessionStore interface {
	GetSessionByIdentity(context.Context, string, string, string, string) (*captaindb.Session, error)
	ListPromptRuns(context.Context, captaindb.PromptRunFilter) ([]captaindb.PromptRun, error)
	LatestPromptRunVerification(context.Context, uuid.UUID) (*api.VerifyReport, int, error)
	// GetTranscriptSessionByIdentity is Captain's own sibling hop: one provider
	// session id names both the admission root and the row the transcript was
	// ingested into, and only Captain can say which. Gavel used to pick between
	// them here; that selection now has one implementation, in the store.
	GetTranscriptSessionByIdentity(context.Context, string) (*captaindb.Session, error)
	GetSessionOverviewByIdentity(context.Context, string) (*captaindb.SessionOverview, error)
}

type captainThreadSessionStore interface {
	ListThreadSessionOverviews(context.Context, uuid.UUID) ([]captaindb.SessionOverview, error)
}

type captainSessionProvider interface {
	Captain() *captaindb.DB
}

type captainSessionResolution struct {
	run        *captaindb.Session
	transcript *captaindb.Session
	known      bool
}

func todoCaptainSessionStore(ctx context.Context, dir string) (captainSessionStore, bool) {
	provider, err := openTodoProvider(ctx, dir)
	if err != nil {
		return nil, false
	}
	native, ok := provider.(captainSessionProvider)
	if !ok || native.Captain() == nil {
		return nil, false
	}
	return native.Captain(), true
}

// resolveCaptainSession finds the admission root and the monitored agent row.
// The root is only a provider-identity bridge; live state, timing, messages and
// accounting all come from the Claude/Codex session.
//
// Picking the transcript-bearing sibling out of the rows one provider id names
// is Captain's job, not the dashboard's: the same hop is needed by every reader
// of a Gavel run, so it lives in the session store and this delegates to it.
func resolveCaptainSession(ctx context.Context, store captainSessionStore, sessionID string) (captainSessionResolution, error) {
	var resolved captainSessionResolution
	run, err := store.GetSessionByIdentity(ctx, sessionID, "gavel", "", "")
	if err == nil {
		resolved.run = run
		resolved.known = true
	} else if !errors.Is(err, captaindb.ErrSessionNotFound) {
		return resolved, err
	}

	transcript, err := store.GetTranscriptSessionByIdentity(ctx, sessionID)
	if err != nil {
		if errors.Is(err, captaindb.ErrSessionNotFound) {
			return resolved, nil
		}
		return resolved, err
	}
	resolved.transcript = transcript
	resolved.known = true
	return resolved, nil
}

// handleTodoSessionStats returns the rolled-up stats for a TODO's agent session
// — agent/model/effort, elapsed time, token usage and derived cost. Live runs are
// served from the in-memory cache the cmux tailer feeds; sessions no tailer is
// watching are read (and cached) from the on-disk log. A session that never
// produced a log is reported as found=false, not an error, so the dashboard
// simply hides the timer.
func (s *Server) handleTodoSessionStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	sessionID := strings.TrimSpace(r.URL.Query().Get("sessionId"))
	if sessionID == "" {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("sessionId is required"))
		return
	}
	if s.hosted {
		s.writeHostedSessionStats(w, r, sessionID)
		return
	}
	if s.workspaceData != nil {
		provider, _, err := s.todoReadProviderContext(r.Context(), todoSourceFromRequest(r))
		if err != nil {
			writeTodoError(w, http.StatusBadRequest, err)
			return
		}
		native, ok := provider.(captainSessionProvider)
		if !ok || native.Captain() == nil {
			writeTodoError(w, http.StatusInternalServerError, fmt.Errorf("prepared workspace has no Captain session store"))
			return
		}
		resolved, err := resolveCaptainSession(r.Context(), native.Captain(), sessionID)
		if err != nil {
			writeTodoError(w, http.StatusInternalServerError, err)
			return
		}
		writeCaptainSessionStats(w, r, native.Captain(), sessionID, resolved)
		return
	}
	dir, err := s.resolveTodoDir(r.URL.Query().Get("dir"))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if store, ok := todoCaptainSessionStore(r.Context(), dir); ok {
		resolved, err := resolveCaptainSession(r.Context(), store, sessionID)
		if err != nil {
			writeTodoError(w, http.StatusInternalServerError, err)
			return
		}
		if resolved.known {
			writeCaptainSessionStats(w, r, store, sessionID, resolved)
			return
		}
	}
	path, err := cmuxprov.SessionLogPath(dir, sessionID)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	stats, err := cmuxprov.GlobalSessionStats().Get(sessionID, path)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	// A session with no Captain row has no durable approval table behind it, and
	// therefore nothing that could be awaiting a decision.
	json.NewEncoder(w).Encode(todoSessionStatsResponse{SessionStats: stats}) //nolint:errcheck
}

// writeHostedSessionStats answers the stats of a hosted run's session, which Captain records,
// when it is a run of one of the organization's todos the request's user can see.
func (s *Server) writeHostedSessionStats(w http.ResponseWriter, r *http.Request, sessionID string) {
	store, status, err := s.approvalStore(r.Context(), r.URL.Query().Get("dir"))
	if err != nil {
		writeTodoError(w, status, err)
		return
	}
	resolved, err := s.hostedSession(r.Context(), store, sessionID)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	writeCaptainSessionStats(w, r, store, sessionID, resolved)
}

// hostedSession resolves sessionID, a run's admission or agent session, failing unless it is a
// run of one of the organization's todos the request's user can see.
func (s *Server) hostedSession(ctx context.Context, store captainSessionStore, sessionID string) (captainSessionResolution, error) {
	resolved, err := resolveCaptainSession(ctx, store, sessionID)
	if err != nil {
		return resolved, err
	}
	session := resolved.run
	if session == nil {
		session = resolved.transcript
	}
	if session == nil {
		return resolved, fmt.Errorf("%w: session %s isn't a run of this organization's todos", native.ErrNotFound, sessionID)
	}
	return resolved, s.requireSessionAccess(ctx, session.ID, false)
}

// captainSessionRead reads or follows a Captain session through local, Captain's own handler. A
// hosted dashboard reads it from the organization's database instead, for a run of one of its
// todos the request's user can see.
func (s *Server) captainSessionRead(local http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hosted {
			s.serveRunSession(w, r, local)
			return
		}
		if s.workspaces == nil {
			writeTodoError(w, http.StatusNotFound, errNoHostedWorkspaces)
			return
		}
		captain, err := captaindb.Use(s.orgDB)
		if err != nil {
			writeTodoError(w, http.StatusServiceUnavailable, fmt.Errorf("open the Captain store of organization %s: %w", s.orgID(), err))
			return
		}
		resolved, err := s.hostedSession(r.Context(), captain, r.PathValue("id"))
		if err != nil {
			writeTodoError(w, http.StatusInternalServerError, err)
			return
		}
		session := resolved.run
		if session == nil {
			session = resolved.transcript
		}
		ctx := captaincli.WithSessionStreamAuthorization(r.Context(), func(ctx context.Context) error {
			if err := tenant.CheckMembership(ctx); err != nil {
				return err
			}
			return s.requireSessionAccess(ctx, session.ID, false)
		})
		s.serveRunSession(w, r.WithContext(ctx), http.StripPrefix("/api/v1/sessions", captaincli.SessionReader(captain)))
	})
}

// writeCaptainSessionStats answers the stats of a session Captain knows, with its pending
// approval.
func writeCaptainSessionStats(w http.ResponseWriter, r *http.Request, store captainSessionStore, sessionID string, resolved captainSessionResolution) {
	resp, err := captainSessionStats(r.Context(), store, sessionID, resolved)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	if err := attachPendingApproval(r.Context(), store, resolved, &resp); err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}

// attachPendingApproval overrides the derived state when a tool request is
// outstanding, so the dashboard renders the "needs approval" affordance and its
// Approve/Deny controls. The request is read from Captain's durable table, so a
// dashboard that reconnected — or one in a different process from the run —
// sees it just the same.
func attachPendingApproval(
	ctx context.Context,
	store captainSessionStore,
	resolved captainSessionResolution,
	resp *todoSessionStatsResponse,
) error {
	approvals, ok := store.(approvalStore)
	if !ok || resolved.run == nil {
		return nil
	}
	pending, err := pendingApprovals(ctx, approvals, resolved.run.ID, nil)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		return nil
	}
	resp.State = "approval"
	resp.Approval = &pending[0]
	resp.Approvals = pending
	return nil
}

// todoSessionApprovePayload is what the dashboard's approval controls POST.
//
// ApprovalID names the durable request rather than the session, because a run
// can have more than one outstanding and a session id cannot tell them apart.
type todoSessionApprovePayload struct {
	ApprovalID string `json:"approvalId"`
	// Action is approve, deny, respond or cancel. `respond` answers with Input
	// (replacement tool input, question answers or form content) or, for a
	// permissions request, Grants; `deny` refuses and feeds Message back as the
	// reason; `cancel` refuses the same way and also interrupts the turn.
	Action  string         `json:"action"`
	Message string         `json:"message,omitempty"`
	Input   map[string]any `json:"input,omitempty"`
	// Scope widens an approval to the turn or session where the request offers
	// it; empty means this request only.
	Scope api.ApprovalScope `json:"scope,omitempty"`
	// Grants is the approved subset of a permissions request; nil with an
	// approval grants everything requested.
	Grants *api.NativeSandboxPolicy `json:"grants,omitempty"`
}

// handleTodoSessionApprove answers one pending tool-permission request — the
// dashboard's Approve/Deny/Respond controls POST here, which unblocks the
// broker awaiting the decision.
//
// The decision is written to captain's durable approval table, not to an
// in-process registry: the run may have been started by a different process, and
// an approval outstanding across a dashboard restart must still be answerable.
func (s *Server) handleTodoSessionApprove(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var payload todoSessionApprovePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid request body: %w", err))
		return
	}
	requestID, err := uuid.Parse(strings.TrimSpace(payload.ApprovalID))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("approvalId must be the pending approval's id: %w", err))
		return
	}
	action, err := parseApprovalAction(payload.Action)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	store, status, err := s.approvalStore(r.Context(), r.URL.Query().Get("dir"))
	if err != nil {
		writeTodoError(w, status, err)
		return
	}
	sessionID, err := approvalSessionID(strings.TrimSpace(r.URL.Query().Get("sessionId")))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if s.hosted {
		request, err := store.GetTurnRequest(r.Context(), requestID)
		if err != nil {
			writeTodoError(w, http.StatusNotFound, err)
			return
		}
		if err := s.requireSessionAccess(r.Context(), request.SessionID, true); err != nil {
			writeTodoError(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeApprovalResolution(r.Context(), w, store, approvalAnswer{
		SessionID: sessionID, RequestID: requestID, Action: action, Message: payload.Message,
		Input: payload.Input, Scope: payload.Scope, Grants: payload.Grants,
	})
}

// writeApprovalResolution answers one durable request and writes the outcome:
// the resolved state, or the status the refusal maps to.
func writeApprovalResolution(ctx context.Context, w http.ResponseWriter, store *captaindb.DB, answer approvalAnswer) {
	resolvedRequest, err := resolveApproval(ctx, store, answer)
	if errors.Is(err, captaindb.ErrTurnRequestNotFound) {
		writeTodoError(w, http.StatusNotFound, err)
		return
	}
	if errors.Is(err, approval.ErrInvalidResolution) {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if err != nil {
		writeTodoError(w, http.StatusConflict, err)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{ //nolint:errcheck
		"resolved":   true,
		"approvalId": resolvedRequest.ID.String(),
		"state":      string(resolvedRequest.State),
	})
}

// approvalSessionID is the session a client says the approval belongs to. A
// client that only has the approval id from a notification sends none, and
// uuid.Nil lets captain take the session off the row; one that sends a session
// that is not a UUID is refused rather than silently answered without it.
func approvalSessionID(requested string) (uuid.UUID, error) {
	if requested == "" {
		return uuid.Nil, nil
	}
	sessionID, err := uuid.Parse(requested)
	if err != nil {
		return uuid.Nil, fmt.Errorf("sessionId %q must be Captain's admitted session id: %w", requested, err)
	}
	return sessionID, nil
}

// handleTodoSessionApprovals lists a run's unanswered tool requests, so a
// dashboard that reconnected can show what is blocking it.
func (s *Server) handleTodoSessionApprovals(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	sessionID, err := uuid.Parse(strings.TrimSpace(r.URL.Query().Get("sessionId")))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("sessionId must be Captain's admitted session id: %w", err))
		return
	}
	var promptRunID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("promptRunId")); raw != "" {
		parsed, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid promptRunId: %w", parseErr))
			return
		}
		promptRunID = &parsed
	}
	store, status, err := s.approvalStore(r.Context(), r.URL.Query().Get("dir"))
	if err != nil {
		writeTodoError(w, status, err)
		return
	}
	if err := s.requireSessionAccess(r.Context(), sessionID, false); err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	pending, err := pendingApprovals(r.Context(), store, sessionID, promptRunID)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	if pending == nil {
		pending = []todoApproval{}
	}
	json.NewEncoder(w).Encode(map[string]any{"approvals": pending}) //nolint:errcheck
}

// handleTodoSessionFocus switches cmux to the workspace running a TODO's agent
// session, so the dashboard's "focus" control brings the live terminal to the
// front. The workspace is identified by the run's working directory and agent
// (claude/codex), matching how the cmux executor names it. A closed terminal or
// a stopped cmux yields a 4xx with the reason rather than a silent no-op.
func (s *Server) handleTodoSessionFocus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dir, err := s.resolveTodoDir(r.URL.Query().Get("dir"))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	agent, err := sessionTerminalAgent(r.Context(), dir, r.URL.Query().Get("sessionId"))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if err := cmuxprov.FocusSession(r.Context(), cmuxprov.NewClient(""), dir, agent); err != nil {
		writeTodoError(w, http.StatusBadGateway, err)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"focused": true}) //nolint:errcheck
}

// todoSessionCmuxResponse locates the cmux terminal a session maps to. It is
// best-effort: a stopped cmux or a closed terminal reports found=false with the
// reason rather than an error, so the dashboard's cmux control still renders (and
// can offer Resume) instead of the whole request failing.
type todoSessionCmuxResponse struct {
	Found     bool   `json:"found"`
	Workspace string `json:"workspace,omitempty"`
	Surface   string `json:"surface,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// handleTodoSessionCmux resolves the cmux workspace and surface a TODO's agent
// session lives on, so the dashboard can label the "Focus / Resume in cmux"
// control with the concrete terminal it targets (e.g. "workspace:2 surface:1").
// Resolution reuses the same workspace naming the cmux executor uses, so no cmux
// reference has to be tracked on the issue.
func (s *Server) handleTodoSessionCmux(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dir, err := s.resolveTodoDir(r.URL.Query().Get("dir"))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	agent, err := sessionTerminalAgent(r.Context(), dir, r.URL.Query().Get("sessionId"))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	workspace, surface, err := resolveCmuxSurface(r.Context(), dir, agent)
	resp := todoSessionCmuxResponse{Found: err == nil}
	if err != nil {
		resp.Reason = err.Error()
	} else {
		resp.Workspace = workspace
		resp.Surface = surface
	}
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}

// resolveCmuxSurface finds the cmux workspace running the agent session for
// workDir — named the same way the cmux executor names it — and the surface its
// terminal currently shows. The surface read is best-effort: a workspace whose
// tree can't be read still yields the workspace reference.
func resolveCmuxSurface(ctx context.Context, workDir, agent string) (workspace, surface string, err error) {
	client := cmuxprov.NewClient("")
	if err := client.Available(ctx); err != nil {
		return "", "", err
	}
	name := cmuxprov.AgentWorkspaceName(workDir, agent)
	ref, found, err := client.FindWorkspace(ctx, name, workDir)
	if err != nil {
		return "", "", err
	}
	if !found {
		return "", "", fmt.Errorf("no cmux workspace %q for %s; the session terminal may have been closed", name, workDir)
	}
	surface, _ = client.ResolveSurface(ctx, ref.String())
	return ref.String(), surface, nil
}
