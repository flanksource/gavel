package ui

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	captaindb "github.com/flanksource/captain/pkg/database"
	sessionquery "github.com/flanksource/captain/pkg/session/query"
	sessioncache "github.com/flanksource/captain/pkg/session/query/cache"
	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/gavel/listcache"
	"gorm.io/gorm"
)

func dashboardSessions() captaindb.SessionListFilter {
	return captaindb.SessionListFilter{ExcludeSubagents: true, ExcludeInactiveEmpty: true, Limit: sessionSummaryScan}
}

func (s *Server) newSessionCache(ctx context.Context, db *gorm.DB, store *listcache.Store) (*sessioncache.Service, error) {
	captain, err := captaindb.Use(db)
	if err != nil {
		return nil, fmt.Errorf("session cache database: %w", err)
	}
	filter := dashboardSessions()
	// The page nests subagents under their parent, so their rows are cached too.
	filter.ExcludeSubagents = false
	return captaincli.NewSessionCache(ctx, captain, captaincli.SessionCacheOptions{
		Namespace: s.sessionNamespace(),
		Scoped:    s.hosted, Store: store.ChangeStore, RowFilter: &filter,
	})
}

func (s *Server) startSessionCache(ctx context.Context, db *gorm.DB, store *listcache.Store) error {
	service, err := s.newSessionCache(ctx, db, store)
	if err != nil {
		return err
	}
	s.sessionCache = service
	stop := captaincli.RunSessionCache(ctx, service)
	s.workspaceData.workers.Go(func() {
		<-ctx.Done()
		stop()
	})
	return nil
}

func (s *Server) sessionNamespace() string {
	return "gavel:sessions:v3:" + s.orgID().String()
}

func (s *Server) serveSession(w http.ResponseWriter, r *http.Request, handler http.Handler) {
	if s.sessionCache != nil {
		handler = captaincli.SessionCacheMiddleware(s.sessionCache)(handler)
	}
	ctx := sessionquery.WithTranscriptNamespace(r.Context(), s.sessionNamespace())
	if s.listings != nil && s.listings.transcripts != nil {
		ctx = sessionquery.WithTranscriptOptions(ctx, s.listings.transcripts)
	}
	handler.ServeHTTP(w, r.WithContext(ctx))
}

func (s *Server) sessionChanges(context.Context) (cache.ChangeFeed, error) {
	if s.hosted || s.sessionCache == nil {
		return cache.ChangeFeed{}, fs.ErrPermission
	}
	return s.sessionCache.RowChanges(), nil
}

func (s *Server) handleSessionChanges(w http.ResponseWriter, r *http.Request) {
	registry.StreamChanges(w, r, s.sessionChanges)
}

func addDashboardCacheOpenAPI(document map[string]any) {
	paths := document["paths"].(map[string]any)
	paths["/api/v1/sessions/changes"] = map[string]any{"get": map[string]any{
		"operationId": "session_changes", "summary": "Follow local session summary changes through the SSE hub", "tags": []string{"sessions"},
		"parameters": []any{queryParam("after", "X-Change-Cursor returned by GET /api/v1/sessions", false)},
		"responses": map[string]any{
			"200": map[string]any{"description": "Changes since the snapshot, with event IDs for resume", "content": map[string]any{"text/event-stream": map[string]any{"schema": typed("string")}}},
			"400": map[string]any{"description": "Invalid cursor"},
		},
	}}
}

func (s *Server) sessionSummaries(w http.ResponseWriter, ctx context.Context, db *captaindb.DB) ([]captaindb.SessionListSummary, error) {
	filter := dashboardSessions()
	if s.sessionCache != nil {
		cursor, err := registry.ChangeCursor(ctx, s.sessionChanges)
		if err != nil {
			return nil, err
		}
		w.Header().Set(registry.ChangeCursorHeader, cursor)
	}
	recent, before, err := s.cachedSessions(ctx, func(row captaindb.SessionCacheRow) bool {
		return row.ParentRelation != captaindb.SessionParentRelationAgent
	})
	if err != nil {
		return nil, err
	}
	if before != nil {
		if len(recent) >= filter.Limit {
			return recent[:filter.Limit], nil
		}
		filter.Limit -= len(recent)
		filter.ActivityBefore = before
	}
	page, err := db.ListSessionSummaries(ctx, filter)
	if err != nil {
		return nil, err
	}
	return append(recent, page.Rows...), nil
}

// cachedSessions returns the matching cached sessions, newest first, and the time
// since which the cache holds every session. The time is nil, and nothing is
// returned, while the cache is off, cold or moving its window.
func (s *Server) cachedSessions(ctx context.Context, match func(captaindb.SessionCacheRow) bool) ([]captaindb.SessionListSummary, *time.Time, error) {
	if s.sessionCache == nil {
		return nil, nil, nil
	}
	since := s.sessionCache.WindowStart()
	rows, warm, err := s.sessionCache.Rows(ctx, match)
	if err != nil || !warm || !since.Equal(s.sessionCache.WindowStart()) {
		return nil, nil, err
	}
	summaries := make([]captaindb.SessionListSummary, 0, len(rows))
	for _, row := range rows {
		row.ActivityAt = row.Activity
		summaries = append(summaries, row.SessionListSummary)
	}
	return summaries, &since, nil
}
