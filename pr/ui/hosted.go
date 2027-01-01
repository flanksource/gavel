// Hosted mode's route allowlist: an organization's dashboard serves only routes known
// to be org-scoped, answers run endpoints without running anything, and 404s the rest.
package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// hostedPassThrough lists the dashboard routes a hosted organization is served, as
// the patterns Handler registers them under, optionally narrowed to a method
// ("GET /api/x" for an any-method "/api/x"). Any other route is 404 in hosted mode,
// so a route added later stays off until it is known to be org-scoped. Projects are
// the organization's repositories and todos live in them (see hosted_workspaces.go);
// runtime presets are the organization's (see runtime_presets.go).
var hostedPassThrough = []string{
	"/_assets/", "/favicon.svg", "/manifest.webmanifest", "/brand/gavel-logo.svg", "/brand/menubar.png",
	"/brand/menubar-unread.png", "/brand/apple-touch-icon.png", "/brand/icon-192.png", "/brand/icon-512.png",
	"GET /api/events", "POST /api/events/{conn}/subs", "DELETE /api/events/{conn}/subs/{id}",
	"/api/status", "GET /api/auth/config", "GET /api/me",
	"GET /api/ssh-keys", "POST /api/ssh-keys", "DELETE /api/ssh-keys/{id}",
	"GET /api/filters", "GET /api/filters/{name}", "POST /api/filters/{name}/values", "DELETE /api/filters/{name}/values",
	"GET /api/commit-identity", "PUT /api/commit-identity",
	"GET /api/model-keys", "POST /api/model-keys", "POST /api/model-keys/check", "PATCH /api/model-keys/{id}", "PUT /api/model-keys/{id}/models", "POST /api/model-keys/{id}/use",
	"DELETE /api/model-keys/{id}", "PUT /api/model-keys/{id}/budget", "DELETE /api/model-keys/{id}/budget",
	"PUT /api/model-keys/{id}/session-limits", "GET /api/preset-model-keys", "PUT /api/preset-model-keys/{id}",
	"GET /api/settings/runtime-presets", "POST /api/settings/runtime-presets", "PUT /api/settings/runtime-presets/{id}",
	"DELETE /api/settings/runtime-presets/{id}", "POST /api/settings/runtime-presets/resolve",
	"GET /api/personal-model-keys", "PUT /api/personal-model-keys", "DELETE /api/personal-model-keys/{id}",
	// The organization's git connections (see connections.go). Validating one dials it, which
	// stays off until hosted dials are limited to public addresses.
	"GET /api/connections/storage", "GET /api/connections", "POST /api/connections", "GET /api/connections/{reference}",
	"PATCH /api/connections/{reference}", "DELETE /api/connections/{reference}",
	// The same catalog as the Settings connections page reads it; its test, resolve and health
	// routes answer that hosted connections aren't dialled.
	"GET /api/catalog/connection", "POST /api/catalog/connection", "GET /api/catalog/connection/{reference}",
	"PUT /api/catalog/connection/{reference}", "DELETE /api/catalog/connection/{reference}", "GET /api/catalog/connections/dashboard",
	"POST /api/catalog/connection/test", "POST /api/catalog/connection/resolve", "POST /api/catalog/connections/health",
	"GET /api/sandbox-runs", "GET /api/sandbox-runs/{id}/log", "GET /api/usage", "GET /api/usage/measured", "GET /api/usage/series",
	"GET /api/budgets", "PUT /api/budgets/{resource}/{kind}", "DELETE /api/budgets/{resource}/{kind}",
	"GET /api/billing",
	"GET /api/models",
	"GET /api/cache-data/{resource}", "GET /api/cache-data/{resource}/{id}", "GET /api/cache-data/{resource}/changes",
	"GET /api/sandbox-template",
	"GET /api/sticky-sandboxes", "POST /api/sticky-sandboxes", "DELETE /api/sticky-sandboxes/{id}",
	"GET /api/sticky-sandboxes/utilization",
	"GET /api/sandbox-size", "PUT /api/sandbox-size", "DELETE /api/sandbox-size",

	"/api/prs", "/api/prs/stream", "/api/prs/refresh", "/api/prs/bots", "/api/prs/closed",
	"/api/prs/pause", "/api/prs/detail", "GET /api/prs/commits/diff", "GET /api/prs/files/diff",
	"GET /api/pr/lifecycle", "POST /api/pr/lifecycle",
	"POST /api/prs/merge", "POST /api/prs/approve", "POST /api/prs/draft", "POST /api/prs/update-branch",
	"/api/prs/job-logs", "/api/prs/seen",
	"GET /results/",
	"/api/config", "/api/repos", "/api/repos/favicon", "/api/orgs",

	"/api/settings/schema",
	// Hosted project actions run in sandbox jobs of the organization's repositories (see
	// hosted_project_actions.go), before the host's projects are read.
	"POST /api/projects/{name}/actions", "GET /api/projects/{name}/branches",
	// The organization's CI runs, as its repositories' GitHub Actions jobs upload them (see ci_runs.go).
	"GET /api/projects/{name}/ci-runs", "GET /api/projects/{name}/ci-runs/{run}",

	"POST /api/todos/from-comments",
	"GET /api/todos/changes", "GET /api/projects", "/api/todos", "POST /api/todos/labels/batch", "POST /api/todos/new", "GET /api/todos/new/steps", "/api/todos/item", "/api/todos/labels", "/api/todos/links",
	"/api/todos/pr-links", "POST /api/todos/criteria", "/api/todos/attachments", "GET /api/todos/attachments/{id}",
	// Runs execute in sandbox jobs (see agent_runs.go).
	"/api/todos/run", "POST /api/todos/plan/approve", "POST /api/todos/plan/revise", "POST /api/todos/plan/reject",
	"POST /api/todos/answer", "POST /api/todos/session/stop",
	"GET /api/todos/session/approvals", "POST /api/todos/session/approve",
	"GET /api/v1/sessions/{id}/approvals", "POST /api/v1/sessions/{id}/approvals/{approval}",
	"GET /api/todos/session/detail", "GET /api/todos/session/plan", "POST /api/todos/session/plan", "/api/todos/session/stats",
	"GET /api/v1/sessions/{id}", "GET /api/todos/run/context", "/api/todos/run/preview",
	// The todo entity acts for the organization's user (see todo_entity.go).
	"GET /api/entities", "GET /api/v1/todo", "POST /api/v1/todo", "GET /api/v1/todo/{id}",
	"GET /api/v1/comments", "POST /api/v1/comments", "GET /api/v1/comments/{id}",
	"GET /api/v1/comments/events", "GET /api/v1/comments/{id}/capabilities", "POST /api/v1/comments/{id}/read", "POST /api/v1/comments/read",
	"POST /api/v1/comments/{id}/reply", "POST /api/v1/comments/{id}/assign", "POST /api/v1/comments/{id}/acknowledge",
	"POST /api/v1/comments/{id}/edit", "POST /api/v1/comments/{id}/resolve", "POST /api/v1/comments/{id}/close", "POST /api/v1/comments/{id}/reopen",
	// Clicky registers the delete action on the thread itself.
	"POST /api/v1/comments/{id}", "POST /api/v1/comments/{id}/edit-reply", "POST /api/v1/comments/{id}/delete-reply",
	"POST /api/v1/comments/sync", "POST /api/v1/comments/{id}/publish", "POST /api/v1/comments/{id}/publish-reply",
	"POST /api/v1/comments/{id}/resolve-native", "POST /api/v1/comments/{id}/reopen-native", "GET /api/v1/comments/{id}/operation",
	"POST /api/v1/comments/{id}/attachments", "GET /api/v1/comments/{id}/attachments/{attachment}",
	// Only fresh sandbox runs. No session launch, settings writes or local proposals.
	"POST /api/v1/sessions/{id}/stop-comment",
	"POST /api/v1/comments/{id}/deliver", "POST /api/v1/comments/{id}/deliver/preview",
	"POST /api/v1/comments/delivery/preview",
	"GET /api/v1/comments/agent-sessions", "GET /api/v1/comments/mentionables", "GET /api/v1/comments/agent",
	"POST /api/v1/todo/steps", "DELETE /api/v1/todo/{id}/delete", "PUT /api/v1/todo/{id}/edit",
	"POST /api/v1/todo/{id}/comment", "POST /api/v1/todo/{id}/labels", "POST /api/v1/todo/{id}/priority",
	"POST /api/v1/todo/{id}/status", "POST /api/v1/todo/{id}/reopen", "POST /api/v1/todo/{id}/transfer",
	"POST /api/v1/todo/{id}/link", "POST /api/v1/todo/{id}/unlink", "POST /api/v1/todo/{id}/links",
	"POST /api/v1/todo/{id}/run", "POST /api/v1/todo/{id}/plan", "POST /api/v1/todo/{id}/triage",
	"POST /api/todos/verification/fixture", "GET /api/todos/verification/schema", "/api/todos/transfer",
	"POST /api/todos/github", "POST /api/v1/todo/{id}/push",
	"GET /api/todos/commits/diff", "GET /api/todos/commits/files", "POST /api/todos/land", "GET /api/todos/land/plan", "POST /api/todos/pr/remove-files",
	"GET /api/prs/todos", "GET /api/prs/search", "GET /api/prs/linked",
	// Answers only requests AgentSessions hands on (see agent_sessions.go).
	"POST /api/agent-sessions/turns",
}

// hostedAnswer is a fixed response a hosted dashboard gives instead of the handler.
type hostedAnswer struct {
	status  int
	message string
}

var (
	runsOnServe          = hostedAnswer{http.StatusNotImplemented, "this action would run code on serve; it isn't available in hosted mode until it runs in a sandbox"}
	readsHostFiles       = hostedAnswer{http.StatusNotImplemented, "this action reads or writes the host's files, which hosted mode doesn't allow"}
	projectsAreRepos     = hostedAnswer{http.StatusBadRequest, "projects are repos in hosted mode"}
	commitsFromAgentRuns = hostedAnswer{http.StatusBadRequest, "commits come from agent runs in hosted mode"}
)

// hostedAnswers lists the routes a hosted dashboard answers itself, keyed like
// hostedPassThrough: todo actions that would run code on serve or touch its files,
// and project writes, since projects come from the org's repositories.
var hostedAnswers = map[string]hostedAnswer{
	"POST /api/v1/todo/{id}/check":                 runsOnServe,
	"POST /api/v1/todo/{id}/merge":                 runsOnServe,
	"POST /api/v1/todo/sync":                       readsHostFiles,
	"POST /api/v1/todo/import":                     readsHostFiles,
	"POST /api/v1/todo/{id}/export":                readsHostFiles,
	"POST /api/projects":                           projectsAreRepos,
	"PUT /api/projects/{name}":                     projectsAreRepos,
	"DELETE /api/projects/{name}":                  projectsAreRepos,
	"POST /api/projects/{name}/commit-queue":       commitsFromAgentRuns,
	"POST /api/projects/{name}/branch/pr":          commitsFromAgentRuns,
	"POST /api/projects/{name}/branch/cherry-pick": commitsFromAgentRuns,
}

// SetHostedMode restricts the dashboard to the hosted route allowlist. Call it
// before Handler.
func (s *Server) SetHostedMode(hosted bool) {
	s.hosted = hosted
}

// hostedRoutes gates mux by the pattern mux itself resolves each request to, so the
// allowlist can never disagree with the handler that would run. Unmatched page loads
// reach mux's "/" route, which serves only the dashboard's own pages.
func (s *Server) hostedRoutes(mux *http.ServeMux) http.Handler {
	allowed := map[string]bool{}
	for _, pattern := range hostedPassThrough {
		allowed[pattern] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		narrowed := r.Method + " " + pattern
		if answer, ok := hostedAnswers[pattern]; ok {
			writeJSONError(w, answer.status, errors.New(answer.message))
			return
		}
		if answer, ok := hostedAnswers[narrowed]; ok {
			writeJSONError(w, answer.status, errors.New(answer.message))
			return
		}
		page := pattern == "/" && (r.Method == http.MethodGet || r.Method == http.MethodHead) && !strings.HasPrefix(r.URL.Path, "/api/")
		if pattern == "GET /api/entities" {
			serveHostedCatalog(w, r, mux, func(method, path string) bool { return hostedServes(mux, allowed, method, path) })
			return
		}
		if r.Method == http.MethodGet && (r.URL.Path == "/api/chat/models" || r.URL.Path == "/api/chat/runtimes") {
			s.serveHostedRuntimeCatalog(w, r)
			return
		}
		if allowed[pattern] || allowed[narrowed] || page {
			mux.ServeHTTP(w, r.WithContext(withEntityServer(r.Context(), s)))
			return
		}
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("%s %s is not available in hosted mode", r.Method, r.URL.Path))
	})
}

var routePlaceholder = regexp.MustCompile(`\{[^}]+\}`)

// hostedServes reports whether a hosted dashboard passes method path through to mux's own
// handler: allowlisted, and not answered by the dashboard itself. A route template's
// placeholders are resolved the way mustRegisterHostedRoutes samples them.
func hostedServes(mux *http.ServeMux, allowed map[string]bool, method, path string) bool {
	req, err := http.NewRequest(method, routePlaceholder.ReplaceAllString(path, "x"), nil)
	if err != nil {
		return false
	}
	_, pattern := mux.Handler(req)
	narrowed := method + " " + pattern
	if _, answered := hostedAnswers[pattern]; answered {
		return false
	}
	if _, answered := hostedAnswers[narrowed]; answered {
		return false
	}
	return allowed[pattern] || allowed[narrowed]
}

// serveHostedCatalog serves the entity catalog with only the entities and actions a hosted
// dashboard serves, so neither the sidebar nor the selection toolbar offers a route that 404s
// or that the dashboard answers itself.
func serveHostedCatalog(w http.ResponseWriter, r *http.Request, next http.Handler, served func(method, path string) bool) {
	buffered := &bufferedResponse{header: http.Header{}, status: http.StatusOK}
	next.ServeHTTP(buffered, r)
	body := buffered.body.Bytes()
	if buffered.status == http.StatusOK {
		filtered, err := hostedCatalog(body, served)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		body = filtered
	}
	for name, values := range buffered.header {
		w.Header()[name] = values
	}
	w.Header().Del("Content-Length")
	w.WriteHeader(buffered.status)
	_, _ = w.Write(body)
}

// hostedCatalog keeps of an entity catalog the entities whose list route served accepts, and
// of those the actions whose route it accepts.
func hostedCatalog(catalog []byte, served func(method, path string) bool) ([]byte, error) {
	var entities []map[string]json.RawMessage
	if err := json.Unmarshal(catalog, &entities); err != nil {
		return nil, fmt.Errorf("read the entity catalog: %w", err)
	}
	kept := make([]map[string]json.RawMessage, 0, len(entities))
	for _, entity := range entities {
		var name string
		if err := json.Unmarshal(entity["name"], &name); err != nil {
			return nil, fmt.Errorf("read the entity catalog's entity name: %w", err)
		}
		if !served(http.MethodGet, "/api/v1/"+name) {
			continue
		}
		for _, field := range []string{"actions", "bulk_actions"} {
			if raw, ok := entity[field]; ok {
				actions, err := servedActions(raw, served)
				if err != nil {
					return nil, fmt.Errorf("read entity %s's %s: %w", name, field, err)
				}
				entity[field] = actions
			}
		}
		kept = append(kept, entity)
	}
	return json.Marshal(kept)
}

// servedActions keeps the catalog actions in raw whose route served accepts.
func servedActions(raw json.RawMessage, served func(method, path string) bool) (json.RawMessage, error) {
	var actions []struct {
		Method string `json:"method"`
		Path   string `json:"path"`
	}
	if err := json.Unmarshal(raw, &actions); err != nil {
		return nil, err
	}
	var whole []json.RawMessage
	if err := json.Unmarshal(raw, &whole); err != nil {
		return nil, err
	}
	kept := make([]json.RawMessage, 0, len(actions))
	for i, action := range actions {
		if served(strings.ToUpper(action.Method), action.Path) {
			kept = append(kept, whole[i])
		}
	}
	return json.Marshal(kept)
}

// bufferedResponse holds a handler's response so it can be rewritten before it is sent.
type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
	// tail keeps only about the last tail bytes of the body, or up to twice as many; 0 keeps it whole.
	tail int
	// dropped counts the lines that ended in what tail left out.
	dropped   int
	truncated bool
}

func (b *bufferedResponse) Header() http.Header    { return b.header }
func (b *bufferedResponse) WriteHeader(status int) { b.status = status }

func (b *bufferedResponse) Write(p []byte) (int, error) {
	written := len(p)
	if left := len(p) - b.tail; b.tail > 0 && left > 0 {
		b.truncated = true
		b.dropped += bytes.Count(b.body.Bytes(), []byte("\n")) + bytes.Count(p[:left], []byte("\n"))
		b.body.Reset()
		p = p[left:]
	}
	b.body.Write(p)
	if b.tail > 0 && b.body.Len() > 2*b.tail {
		b.trim()
	}
	return written, nil
}

// trim drops all but the last tail bytes.
func (b *bufferedResponse) trim() {
	if left := b.body.Len() - b.tail; left > 0 {
		b.truncated = true
		b.dropped += bytes.Count(b.body.Next(left), []byte("\n"))
	}
}

// mustRegisterHostedRoutes panics unless every allowlist entry names a pattern mux
// registers. A mistyped entry would otherwise turn its route off without a trace.
func mustRegisterHostedRoutes(mux *http.ServeMux) {
	var missing []string
	entries := append([]string{}, hostedPassThrough...)
	for pattern := range hostedAnswers {
		entries = append(entries, pattern)
	}
	for _, entry := range entries {
		method, path, narrowed := strings.Cut(entry, " ")
		if !narrowed {
			method, path = http.MethodGet, entry
		}
		sample := routePlaceholder.ReplaceAllString(path, "x")
		req, err := http.NewRequest(method, sample, nil)
		if err != nil {
			panic(fmt.Sprintf("ui: hosted route %q: %v", entry, err))
		}
		_, got := mux.Handler(req)
		if got != entry && got != path {
			missing = append(missing, fmt.Sprintf("%q (resolves to %q)", entry, got))
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		panic("ui: hosted routes that the dashboard doesn't register: " + strings.Join(missing, ", "))
	}
}
