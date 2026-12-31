package ui

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
)

func TestParseRouteRequest(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantOK     bool
		wantPath   []string
		wantFormat string
		wantExport bool
		wantFilter prRouteFilters
	}{
		{
			name:   "root path",
			target: "/",
			wantOK: true,
		},
		{
			name:   "prs tab",
			target: "/prs",
			wantOK: true,
		},
		{
			name:     "prs with repo/number",
			target:   "/prs/flanksource/gavel/42",
			wantOK:   true,
			wantPath: []string{"flanksource", "gavel", "42"},
		},
		{
			name:       "prs json export",
			target:     "/prs.json",
			wantOK:     true,
			wantFormat: "json",
			wantExport: true,
		},
		{
			name:       "single PR markdown export",
			target:     "/prs/flanksource/gavel/42.md",
			wantOK:     true,
			wantPath:   []string{"flanksource", "gavel", "42"},
			wantFormat: "markdown",
			wantExport: true,
		},
		{
			name:   "filters in query string",
			target: "/prs?state=open,draft&checks=failing&repos=flanksource/gavel&authors=alice,bob",
			wantOK: true,
			wantFilter: prRouteFilters{
				State:   []string{"open", "draft"},
				Checks:  []string{"failing"},
				Repos:   []string{"flanksource/gavel"},
				Authors: []string{"alice", "bob"},
			},
		},
		{
			name:   "unknown tab",
			target: "/lint",
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", tc.target, nil)
			req, ok := parseRouteRequest(r)
			if ok != tc.wantOK {
				t.Fatalf("ok: got %v want %v", ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if !reflect.DeepEqual(req.NodePath, tc.wantPath) && !(len(req.NodePath) == 0 && len(tc.wantPath) == 0) {
				t.Errorf("NodePath: got %v want %v", req.NodePath, tc.wantPath)
			}
			if req.Format != tc.wantFormat {
				t.Errorf("Format: got %q want %q", req.Format, tc.wantFormat)
			}
			if req.IsExport != tc.wantExport {
				t.Errorf("IsExport: got %v want %v", req.IsExport, tc.wantExport)
			}
			if !reflect.DeepEqual(req.PRFilters, tc.wantFilter) &&
				!(isEmptyFilters(req.PRFilters) && isEmptyFilters(tc.wantFilter)) {
				t.Errorf("Filters: got %+v want %+v", req.PRFilters, tc.wantFilter)
			}
		})
	}
}

func isEmptyFilters(f prRouteFilters) bool {
	return len(f.State) == 0 && len(f.Checks) == 0 && len(f.Repos) == 0 && len(f.Authors) == 0
}

func TestFilterPRNodes(t *testing.T) {
	prs := []*PRViewNode{
		{Repo: "org/a", Number: 1, Author: "alice", State: "OPEN", CheckStatus: &github.CheckSummary{Failed: 1}},
		{Repo: "org/b", Number: 2, Author: "bob", State: "OPEN", IsDraft: true, CheckStatus: &github.CheckSummary{}},
		{Repo: "org/a", Number: 3, Author: "alice", State: "MERGED"},
	}

	got := filterPRNodes(prs, prRouteFilters{State: []string{"draft"}})
	if len(got) != 1 || got[0].Number != 2 {
		t.Errorf("draft filter: got %+v", got)
	}

	got = filterPRNodes(prs, prRouteFilters{Checks: []string{"failing"}})
	if len(got) != 1 || got[0].Number != 1 {
		t.Errorf("failing checks filter: got %+v", got)
	}

	got = filterPRNodes(prs, prRouteFilters{Repos: []string{"org/a"}})
	if len(got) != 2 {
		t.Errorf("repo filter: got %d want 2", len(got))
	}

	got = filterPRNodes(prs, prRouteFilters{Authors: []string{"bob"}})
	if len(got) != 1 || got[0].Author != "bob" {
		t.Errorf("author filter: got %+v", got)
	}
}

func TestAnnotatePRRoutePaths(t *testing.T) {
	nodes := []*PRViewNode{
		{Repo: "flanksource/gavel", Number: 42},
		{Repo: "flanksource/commons", Number: 7},
	}
	annotatePRRoutePaths(nodes)
	if nodes[0].RoutePath != "flanksource/gavel/42" {
		t.Errorf("first route path: got %q", nodes[0].RoutePath)
	}
	if nodes[1].RoutePath != "flanksource/commons/7" {
		t.Errorf("second route path: got %q", nodes[1].RoutePath)
	}
}

func TestParseRouteRequestAcceptHeader(t *testing.T) {
	t.Run("html accept renders SPA", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/prs", nil)
		r.Header.Set("Accept", "text/html,application/xhtml+xml")
		req, ok := parseRouteRequest(r)
		if !ok || req.IsExport {
			t.Errorf("expected SPA render, got ok=%v export=%v format=%q", ok, req.IsExport, req.Format)
		}
	})
	t.Run("json accept triggers export", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/prs", nil)
		r.Header.Set("Accept", "application/json")
		req, ok := parseRouteRequest(r)
		if !ok || !req.IsExport || req.Format != "json" {
			t.Errorf("expected json export, got ok=%v export=%v format=%q", ok, req.IsExport, req.Format)
		}
	})
	t.Run("markdown accept triggers export", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/prs", nil)
		r.Header.Set("Accept", "text/markdown")
		req, ok := parseRouteRequest(r)
		if !ok || !req.IsExport || req.Format != "markdown" {
			t.Errorf("expected markdown export, got ok=%v export=%v format=%q", ok, req.IsExport, req.Format)
		}
	})
}

func TestParseRouteRequestTabs(t *testing.T) {
	for _, path := range []string{"/projects/gavel", "/projects/gavel/runs/run-2026-07-21T10-59-33Z", "/todos", "/activity", "/tasks", "/tasks/run-123", "/prompts", "/prompts/commit.message", "/sessions", "/sessions/0199f0aa-0000-7000-8000-00000000c0de", "/runs", "/runs/0199f0aa-0000-7000-8000-00000000c0de", "/platform", "/platform/0199f0aa-0000-7000-8000-00000000c0de", "/settings", "/settings/connections", "/runners"} {
		t.Run(path, func(t *testing.T) {
			req, ok := parseRouteRequest(httptest.NewRequest(http.MethodGet, path, nil))
			if !ok || req.IsExport {
				t.Errorf("%s: expected SPA render, got ok=%v export=%v", path, ok, req.IsExport)
			}
		})
	}
	t.Run("removed tests tab is rejected", func(t *testing.T) {
		if _, ok := parseRouteRequest(httptest.NewRequest(http.MethodGet, "/tests/gavel/run-1", nil)); ok {
			t.Error("expected removed /tests route to be rejected (404), got ok=true")
		}
	})
	t.Run("unknown tab is rejected", func(t *testing.T) {
		if _, ok := parseRouteRequest(httptest.NewRequest(http.MethodGet, "/bogus", nil)); ok {
			t.Error("expected /bogus to be rejected (404), got ok=true")
		}
	})
}

func TestHandleRouteTabsServeShell(t *testing.T) {
	s := NewServer(gavelctx.New(t.Context()), 0, github.Options{}, SearchConfig{})
	setFixtureDashboard(t, s)
	for _, path := range []string{"/prs", "/projects/gavel/runs/run-2026-07-21T10-59-33Z", "/todos", "/activity", "/prompts/commit.message", "/sessions/0199f0aa-0000-7000-8000-00000000c0de", "/platform", "/settings/usage"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.handleRoute(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s status: got %d want 200", path, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
				t.Fatalf("%s content-type: got %q want text/html", path, ct)
			}
		})
	}
}

// The ES-module bundle is served from /_assets/ (entry + code-split chunks) and
// the page loads it as a module — not inlined — so the lazy editor chunk can load.
func TestServesESModuleBundle(t *testing.T) {
	s := NewServer(gavelctx.New(t.Context()), 0, github.Options{}, SearchConfig{})
	setFixtureDashboard(t, s)

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_assets/prui.js", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/_assets/prui.js status: got %d want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("/_assets/prui.js content-type: got %q want a javascript type", ct)
	}
	if rec.Body.Len() == 0 {
		t.Error("/_assets/prui.js served an empty body")
	}

	page := httptest.NewRecorder()
	s.handleRoute(page, httptest.NewRequest(http.MethodGet, "/prs", nil))
	if !strings.Contains(page.Body.String(), `<script type="module" src="/_assets/prui.js">`) {
		t.Error("page should load the bundle as an ES module from /_assets/prui.js")
	}
}

// A GET /todos/new must serve the SPA shell (the focused new-todo form) even
// though POST /todos/new is registered as the create endpoint — the Go mux falls
// the GET through to the "/" catch-all. Routed through the full Handler so the
// method/path coexistence is exercised, not just handleRoute.
func TestHandleRouteTodosNewServesShell(t *testing.T) {
	s := NewServer(gavelctx.New(t.Context()), 0, github.Options{}, SearchConfig{})
	setFixtureDashboard(t, s)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/todos/new", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /todos/new status: got %d want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("GET /todos/new content-type: got %q want text/html", ct)
	}
	if body := rec.Body.String(); !strings.Contains(body, "gavel · PR Dashboard") {
		t.Fatal("GET /todos/new body does not look like the PR UI shell")
	}
}

func TestHandleRouteMenubar(t *testing.T) {
	s := NewServer(gavelctx.New(t.Context()), 0, github.Options{}, SearchConfig{})
	setFixtureDashboard(t, s)
	for _, path := range []string{"/menubar", "/processes"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()

			s.handleRoute(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status: got %d want %d", rec.Code, http.StatusOK)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
				t.Fatalf("content-type: got %q want text/html", ct)
			}
			if body := rec.Body.String(); !strings.Contains(body, "gavel · PR Dashboard") {
				t.Fatalf("body does not look like the PR UI shell")
			}
		})
	}
}

func TestFindPRNode(t *testing.T) {
	nodes := []*PRViewNode{
		{Repo: "flanksource/gavel", Number: 42, RoutePath: "flanksource/gavel/42"},
		{Repo: "flanksource/commons", Number: 7, RoutePath: "flanksource/commons/7"},
	}
	got := findPRNode(nodes, []string{"flanksource", "gavel", "42"})
	if got == nil || got.Number != 42 {
		t.Errorf("expected to find #42, got %+v", got)
	}
	if findPRNode(nodes, []string{"unknown", "1"}) != nil {
		t.Error("expected nil for unknown path")
	}
}
