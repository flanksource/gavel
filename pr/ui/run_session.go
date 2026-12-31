package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/captain/pkg/api"
	"github.com/google/uuid"
)

// serveRunSession serves a session read, as serveSession does. When the request names one of the
// session's runs (?run=), the session's cost is that run's own: an agent session holds every run
// that resumed it, and Captain adds them all up. A followed session streams no cost, and is served
// as it is.
func (s *Server) serveRunSession(w http.ResponseWriter, r *http.Request, handler http.Handler) {
	run := r.URL.Query().Get("run")
	if run == "" || r.URL.Query().Get("follow") != "" {
		s.serveSession(w, r, handler)
		return
	}
	runID, err := uuid.Parse(run)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid run %q: %w", run, err))
		return
	}
	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("invalid session %q: %w", r.PathValue("id"), err))
		return
	}
	costs, err := s.runCosts(r.Context(), sessionID, runID)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	read := httptest.NewRecorder()
	s.serveSession(read, r, handler)
	body := read.Body.Bytes()
	if read.Code == http.StatusOK {
		if body, err = withRunCosts(body, costs); err != nil {
			writeTodoError(w, http.StatusInternalServerError, err)
			return
		}
	}
	for name, values := range read.Header() {
		w.Header()[name] = values
	}
	w.Header().Del("Content-Length")
	w.WriteHeader(read.Code)
	w.Write(body) //nolint:errcheck
}

func (s *Server) runCosts(ctx context.Context, sessionID, runID uuid.UUID) (api.Costs, error) {
	provider, err := s.globalTodoProvider(ctx)
	if err != nil {
		return nil, err
	}
	stored, ok := provider.(sessionDetailProvider)
	if !ok || stored.Repository() == nil {
		return nil, errors.New("run costs require native TODO storage")
	}
	return stored.Repository().ListRunCosts(ctx, sessionID, runID)
}

// withRunCosts replaces what an encoded session spent with costs, one per model.
func withRunCosts(body []byte, costs api.Costs) ([]byte, error) {
	var session map[string]json.RawMessage
	if err := json.Unmarshal(body, &session); err != nil {
		return nil, fmt.Errorf("decode Captain session: %w", err)
	}
	total := costs.Sum()
	for name, value := range map[string]any{
		"cost": total,
		"usage": api.Usage{
			InputTokens: total.InputTokens, OutputTokens: total.OutputTokens, ReasoningTokens: total.ReasoningTokens,
			CacheReadTokens: total.CacheReadTokens, CacheWriteTokens: total.CacheWriteTokens,
		},
		"toolCosts": costs,
	} {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		session[name] = encoded
	}
	return json.Marshal(session)
}
