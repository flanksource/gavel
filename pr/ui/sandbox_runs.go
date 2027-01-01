// Serves /api/sandbox-runs: a hosted organization's sandbox runs (push checks and agent runs) as
// the signed-in member may see them, and each run's stored log.
package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
)

// sandboxRunsLimit is how many of the newest runs the list returns.
const sandboxRunsLimit = 200

// sandboxRun is one run as the runs tab shows it.
type sandboxRun struct {
	ID     uuid.UUID `json:"id"`
	Kind   string    `json:"kind"`
	Status string    `json:"status"`
	// StatusMessage says why the run waits, or why it was refused or failed before it ran.
	StatusMessage string     `json:"statusMessage,omitempty"`
	ExitCode      *int       `json:"exitCode,omitempty"`
	Ref           string     `json:"ref,omitempty"`
	SHA           string     `json:"sha,omitempty"`
	Repo          string     `json:"repo,omitempty"`
	RepoID        *uuid.UUID `json:"repoId,omitempty"`
	// RepoURL is the repository's page on GitHub or GitHub Enterprise; empty for a repository hosted elsewhere.
	RepoURL    string     `json:"repoUrl,omitempty"`
	User       string     `json:"user,omitempty"`
	TodoID     *uuid.UUID `json:"todoId,omitempty"`
	TodoTitle  string     `json:"todoTitle,omitempty"`
	Backend    string     `json:"backend"`
	HasLog     bool       `json:"hasLog"`
	CreatedAt  time.Time  `json:"createdAt"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	// BackendRef names the run's job in its backend.
	BackendRef    string `json:"backendRef,omitempty"`
	Template      string `json:"template,omitempty"`
	CPUMillicores *int64 `json:"cpuMillicores,omitempty"`
	MemoryBytes   *int64 `json:"memoryBytes,omitempty"`
	// Spec is the sandbox.RunSpec the job ran.
	Spec json.RawMessage `json:"spec,omitempty" gorm:"-"`
	// SpecText holds spec::text as scanned: database/sql cannot store a text column in a
	// json.RawMessage.
	SpecText string `json:"-" gorm:"column:spec"`
	// Events are what happened to the run, oldest first: [{id, at, source, kind, message, data}], from
	// sandbox_run_events.
	Events     []sandbox.RunEvent `json:"events,omitempty" gorm:"-"`
	EventsText string             `json:"-" gorm:"column:events"`
	// ResultRuns are the IDs of the results runs (test_run_caches.run_id) the run uploaded, oldest
	// first, served by /api/projects/{repo}/ci-runs/{run}.
	ResultRuns     []string `json:"resultRuns,omitempty" gorm:"-"`
	ResultRunsText string   `json:"-" gorm:"column:result_runs"`
	// Phase is the status the run is shown with, which its events refine (sandbox.RunPhase).
	Phase string `json:"phase" gorm:"-"`
	// TimeoutSeconds is the longest the run may work.
	TimeoutSeconds int64 `json:"timeoutSeconds"`
	// Lost marks a run still recorded as provisioning or running past its lifetime: its job can no longer
	// report how it ended.
	Lost bool `json:"lost,omitempty"`
}

var errNoSandboxRuns = errors.New("sandbox runs exist only on a hosted dashboard with a sandbox (gavel serve --auth clerk --sandbox ...)")

// sandboxRunsQuery selects the organization's runs the context's user may see: a run on a todo
// is seen by those who see the todo.
func (s *Server) sandboxRunsQuery(r *http.Request, where string, args ...any) (string, []any) {
	visible, visibleArgs := native.VisibleIssue(r.Context(), "todo")
	query := `SELECT run.id, run.kind, run.status, run.status_message, run.exit_code, run.ref, run.sha, repo.name AS repo, run.repo_id,
			CASE WHEN repo.github_repo_id IS NULL THEN ''
				WHEN repo.remote_url IS NULL THEN 'https://github.com/' || repo.name
				WHEN repo.remote_url ~ '^https://[^@]+$' THEN regexp_replace(repo.remote_url, '(\.git/*|/+)$', '')
				ELSE '' END AS repo_url,
			COALESCE(NULLIF(u.name, ''), u.email, '') AS "user", run.todo_id, todo.title AS todo_title, run.backend,
			run.log_key <> '' AS has_log, run.created_at, run.started_at, run.finished_at,
			run.backend_ref, run.template, run.cpu_millicores, run.memory_bytes, run.spec::text AS spec,
			(SELECT COALESCE(json_agg(json_build_object('id', e.id::text, 'at', e.at, 'source', e.source, 'kind', e.kind, 'message', e.message, 'data', e.data) ORDER BY e.at, e.id), '[]')
				FROM sandbox_run_events AS e WHERE e.run_id = run.id)::text AS events,
			(SELECT COALESCE(json_agg(tr.run_id ORDER BY tr.started_ts, tr.run_id), '[]')
				FROM test_run_caches AS tr WHERE tr.org_id = run.org_id AND tr.sandbox_run_id = run.id)::text AS result_runs
		FROM sandbox_runs AS run
		LEFT JOIN repos AS repo ON repo.id = run.repo_id
		LEFT JOIN users AS u ON u.id = run.user_id
		LEFT JOIN todo_issues AS todo ON todo.id = run.todo_id
		WHERE run.org_id = ? AND (run.todo_id IS NULL OR (todo.id IS NOT NULL AND ` + visible + `)) AND ` + where
	return query, append(append([]any{s.orgID()}, visibleArgs...), args...)
}

// sandboxRunsAvailable answers why there are no runs when this dashboard has none.
func (s *Server) sandboxRunsAvailable(w http.ResponseWriter, r *http.Request) bool {
	if !s.hosted || s.agentRuns == nil || tenant.Current(r.Context()).UserID == nil {
		writeJSONError(w, http.StatusNotFound, errNoSandboxRuns)
		return false
	}
	return true
}

func (s *Server) handleSandboxRuns(w http.ResponseWriter, r *http.Request) {
	if !s.sandboxRunsAvailable(w, r) {
		return
	}
	// ?exclude=hidden-projects leaves out the runs of the repositories the caller hides.
	excluded, err := s.excludedWorkspaces(r)
	if err != nil {
		writeJSONError(w, filterErrorStatus(err), err)
		return
	}
	// ?todo=<id> lists only that todo's runs, as its detail shows them.
	query, args := s.sandboxRunsQuery(r, "TRUE")
	if len(excluded) > 0 {
		query, args = s.sandboxRunsQuery(r, "(run.repo_id IS NULL OR 'repo:' || run.repo_id::text NOT IN ?)", slices.Sorted(maps.Keys(excluded)))
	}
	if todo := r.URL.Query().Get("todo"); todo != "" {
		id, err := uuid.Parse(todo)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, fmt.Errorf("%q is not a todo ID", todo))
			return
		}
		query, args = s.sandboxRunsQuery(r, "run.todo_id = ?", id)
	}
	// ?group=<id> lists the runs one action started, and ?id=<id>, repeated for each, those runs.
	if group := r.URL.Query().Get("group"); group != "" {
		if _, err := uuid.Parse(group); err != nil {
			writeJSONError(w, http.StatusBadRequest, fmt.Errorf("%q is not a run group ID", group))
			return
		}
		query, args = s.sandboxRunsQuery(r, "run.spec->>'group' = ?", group)
	}
	if ids := r.URL.Query()["id"]; len(ids) > 0 {
		for _, id := range ids {
			if _, err := uuid.Parse(id); err != nil {
				writeJSONError(w, http.StatusBadRequest, fmt.Errorf("%q is not a run ID", id))
				return
			}
		}
		query, args = s.sandboxRunsQuery(r, "run.id IN ?", ids)
	}
	runs := []sandboxRun{}
	if err := s.agentRuns.Dispatcher.DB.WithContext(r.Context()).Raw(query+` ORDER BY run.created_at DESC, run.id LIMIT ?`,
		append(args, sandboxRunsLimit)...).Scan(&runs).Error; err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("list sandbox runs: %w", err))
		return
	}
	timeout, lifetime := s.agentRuns.Dispatcher.RunTimeout(), s.agentRuns.Dispatcher.RunLifetime()
	for i := range runs {
		runs[i].Spec = json.RawMessage(runs[i].SpecText)
		if err := json.Unmarshal([]byte(runs[i].EventsText), &runs[i].Events); err != nil {
			writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("decode the events of sandbox run %s: %w", runs[i].ID, err))
			return
		}
		if err := json.Unmarshal([]byte(runs[i].ResultRunsText), &runs[i].ResultRuns); err != nil {
			writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("decode the results runs of sandbox run %s: %w", runs[i].ID, err))
			return
		}
		runs[i].Phase = sandbox.RunPhase(runs[i].Status, runs[i].Backend, runs[i].Events)
		runs[i].TimeoutSeconds = int64(timeout / time.Second)
		active := runs[i].Status == "provisioning" || runs[i].Status == "running"
		runs[i].Lost = active && runs[i].StartedAt != nil && time.Since(*runs[i].StartedAt) > lifetime
	}
	writeJSON(w, runs)
}

func (s *Server) handleSandboxRunLog(w http.ResponseWriter, r *http.Request) {
	if !s.sandboxRunsAvailable(w, r) {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Errorf("%q is not a run ID", r.PathValue("id")))
		return
	}
	query, args := s.sandboxRunsQuery(r, "run.id = ?", id)
	var found []struct{ LogKey string }
	if err := s.agentRuns.Dispatcher.DB.WithContext(r.Context()).Raw(`SELECT run.log_key FROM (`+query+`) AS visible JOIN sandbox_runs AS run ON run.id = visible.id`,
		args...).Scan(&found).Error; err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Errorf("look up sandbox run %s: %w", id, err))
		return
	}
	if len(found) == 0 {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("no sandbox run %s in this organization", id))
		return
	}
	var store blob.Store
	if logs := s.agentRuns.Dispatcher.Logs; logs != nil {
		store = logs(s.orgID())
	}
	if found[0].LogKey == "" || store == nil {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("sandbox run %s has no stored log: logs are kept once a run ends, when serve has a blob store", id))
		return
	}
	log, err := store.Read(r.Context(), found[0].LogKey)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, fmt.Errorf("read the log of sandbox run %s: %w", id, err))
		return
	}
	defer log.Close()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.Copy(w, log)
}
