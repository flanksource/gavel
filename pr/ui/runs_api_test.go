// Tests the run API that sandbox jobs call: only a valid run token for the run in the path is
// accepted, the spec comes back, and results are stored as a run of the job's repository.
package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	ghcache "github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunsAPI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, databasetest.Migrated("gavel_runs_api")).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	cache, err := ghcache.Open()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })

	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	var repo struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id) VALUES (?, 'acme/app', 'github', 1) RETURNING id`, org).Scan(&repo).Error)
	run, otherRun := uuid.New(), uuid.New()
	spec := sandbox.RunSpec{Kind: "test", Args: []string{"./..."}, RepoID: repo.ID, Ref: "refs/heads/main", SHA: "abc123"}
	encoded, err := json.Marshal(spec)
	require.NoError(t, err)
	for _, id := range []uuid.UUID{run, otherRun} {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, repo_id, kind, status, backend, spec) VALUES (?, ?, ?, 'test', 'running', 'memory', ?)`,
			id, org, repo.ID, string(encoded)).Error)
	}

	// A pushed repository and a run of it, for the source bundle.
	dataDir := t.TempDir()
	var pushed struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source) VALUES (?, 'app', 'push') RETURNING id`, org).Scan(&pushed).Error)
	work := t.TempDir()
	runGit(t, work, "init", "-q", "-b", "main")
	require.NoError(t, os.WriteFile(filepath.Join(work, "README.md"), []byte("pushed"), 0o644))
	runGit(t, work, "add", "README.md")
	runGit(t, work, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "first")
	runGit(t, work, "clone", "-q", "--bare", work, filepath.Join(dataDir, "repos", org.String(), pushed.ID.String()+".git"))
	pushRun, missingRefRun := uuid.New(), uuid.New()
	for id, ref := range map[uuid.UUID]string{pushRun: "refs/heads/main", missingRefRun: "refs/heads/gone"} {
		pushSpec, err := json.Marshal(sandbox.RunSpec{Kind: "push-check", RepoID: pushed.ID, Ref: ref})
		require.NoError(t, err)
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, repo_id, kind, status, backend, spec) VALUES (?, ?, ?, 'push-check', 'running', 'memory', ?)`,
			id, org, pushed.ID, string(pushSpec)).Error)
	}

	key := []byte(strings.Repeat("k", 32))
	api := &RunsAPI{DB: db, TokenKey: key, Cache: cache, Sources: &sandbox.Sources{DataDir: dataDir}}
	server := httptest.NewServer(api.Handler())
	t.Cleanup(server.Close)
	sign := func(id uuid.UUID, exp time.Time, scope sandbox.RunTokenScope) string {
		signed, err := sandbox.SignRunToken(sandbox.RunTokenOptions{Key: key, Run: id, Org: org, Expires: exp, Scope: scope})
		require.NoError(t, err)
		return signed
	}
	token := func(id uuid.UUID, exp time.Time) string { return sign(id, exp, sandbox.RunScope) }
	valid := token(run, time.Now().Add(time.Hour))
	call := func(method, path, bearer string, body []byte) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(body))
		require.NoError(t, err)
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(data)
	}

	t.Run("spec", func(t *testing.T) {
		status, body := call(http.MethodGet, "/api/runs/"+run.String()+"/spec", valid, nil)
		require.Equal(t, http.StatusOK, status, body)
		var got sandbox.RunSpec
		require.NoError(t, json.Unmarshal([]byte(body), &got))
		assert.Equal(t, spec, got)
	})

	t.Run("source", func(t *testing.T) {
		status, body := call(http.MethodGet, "/api/runs/"+pushRun.String()+"/source", token(pushRun, time.Now().Add(time.Hour)), nil)
		require.Equal(t, http.StatusOK, status, body)
		assert.True(t, strings.HasPrefix(body, "# v2 git bundle"), "a git bundle")

		status, body = call(http.MethodGet, "/api/runs/"+missingRefRun.String()+"/source", token(missingRefRun, time.Now().Add(time.Hour)), nil)
		assert.Equal(t, http.StatusInternalServerError, status)
		assert.Contains(t, body, "resolve refs/heads/gone")
	})

	t.Run("results", func(t *testing.T) {
		snapshot := []byte(`{"metadata":{"started":"2026-10-15T09:00:00Z"},"tests":[{"name":"TestA","failed":true}]}`)
		status, body := call(http.MethodPost, "/api/runs/"+run.String()+"/results", valid, snapshot)
		require.Equal(t, http.StatusCreated, status, body)
		assert.Contains(t, body, "run-2026-10-15T09-00-00Z")
		row, err := cache.ForOrg(org).GetTestRun(context.Background(), RepoWorkspace(repo.ID), "run-2026-10-15T09-00-00Z")
		require.NoError(t, err)
		require.NotNil(t, row, "stored as a run of the job's repository")
		assert.Equal(t, "abc123", row.SHA)
		assert.Equal(t, 1, row.Failed)
	})

	t.Run("a source-scoped token downloads the source and nothing else", func(t *testing.T) {
		source := sign(pushRun, time.Now().Add(time.Hour), sandbox.SourceScope)
		status, body := call(http.MethodGet, "/api/runs/"+pushRun.String()+"/source", source, nil)
		require.Equal(t, http.StatusOK, status, body)
		assert.True(t, strings.HasPrefix(body, "# v2 git bundle"), "a git bundle")
		for _, route := range []struct{ method, path string }{
			{http.MethodGet, "spec"}, {http.MethodPost, "results"}, {http.MethodPost, "pr/push"},
		} {
			status, body := call(route.method, "/api/runs/"+pushRun.String()+"/"+route.path, source, []byte("{}"))
			assert.Equal(t, http.StatusForbidden, status, route.path)
			assert.Contains(t, body, "this run token has scope source", route.path)
		}
	})

	for name, tc := range map[string]struct {
		bearer string
		path   string
		status int
		want   string
	}{
		"no token":            {"", "/api/runs/" + run.String() + "/spec", http.StatusUnauthorized, "run token"},
		"expired token":       {token(run, time.Now().Add(-time.Minute)), "/api/runs/" + run.String() + "/spec", http.StatusUnauthorized, "run token expired"},
		"another run's token": {token(otherRun, time.Now().Add(time.Hour)), "/api/runs/" + run.String() + "/spec", http.StatusForbidden, "this run token is for run " + otherRun.String()},
		"unknown run":         {token(uuid.Nil, time.Now().Add(time.Hour)), "/api/runs/" + uuid.Nil.String() + "/spec", http.StatusNotFound, "sandbox run not found"},
		"not a run id":        {valid, "/api/runs/abc/spec", http.StatusBadRequest, "is not a run id"},
	} {
		t.Run(name, func(t *testing.T) {
			status, body := call(http.MethodGet, tc.path, tc.bearer, nil)
			assert.Equal(t, tc.status, status, body)
			assert.Contains(t, body, tc.want)
		})
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)
}
