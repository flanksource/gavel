package ui

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"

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
	return "gavel:sessions:v2:" + s.orgID().String()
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
	var result []captaindb.SessionListSummary
	if s.sessionCache != nil {
		cursor, err := registry.ChangeCursor(ctx, s.sessionChanges)
		if err != nil {
			return nil, err
		}
		w.Header().Set(registry.ChangeCursorHeader, cursor)
		before := s.sessionCache.WindowStart()
		rows, warm, err := s.sessionCache.Rows(ctx, func(captaindb.SessionCacheRow) bool { return true })
		if err != nil {
			return nil, err
		}
		if warm && before.Equal(s.sessionCache.WindowStart()) {
			for _, row := range rows[:min(len(rows), filter.Limit)] {
				row.ActivityAt = row.Activity
				result = append(result, row.SessionListSummary)
			}
			if len(result) == filter.Limit {
				return result, nil
			}
			filter.Limit -= len(result)
			filter.ActivityBefore = &before
		}
	}
	page, err := db.ListSessionSummaries(ctx, filter)
	if err != nil {
		return nil, err
	}
	return append(result, page.Rows...), nil
}
