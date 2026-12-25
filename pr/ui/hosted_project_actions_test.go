// Tests hosted project actions: test and lint run as sandbox jobs of the project's repository on
// the branch a member picks, several at once, seen by the whole organization.
package ui

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pushBranch pushes a branch with one more commit than main to the bare repository and returns
// its commit.
func pushBranch(t *testing.T, bare, branch string) string {
	t.Helper()
	return pushFiles(t, bare, branch, map[string]string{"feature.txt": branch})
}

// pushFiles pushes a branch with a commit of files on top of main to the bare repository and
// returns the commit.
func pushFiles(t *testing.T, bare, branch string, files map[string]string) string {
	t.Helper()
	work := t.TempDir()
	git := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "git %v: %s", args, out)
		return strings.TrimSpace(string(out))
	}
	git("clone", "-q", bare, ".")
	git("checkout", "-q", "-b", branch)
	for name, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(work, name), []byte(content), 0o644))
	}
	git("add", ".")
	git("commit", "-q", "-m", "feature")
	git("push", "-q", "origin", branch)
	return git("rev-parse", "HEAD")
}

func TestHostedProjectActionsRunOnTheBranchAMemberPicks(t *testing.T) {
	h := newHostedRuns(t, nil)
	repo := uuid.MustParse(strings.TrimPrefix(h.workspace, "repo:"))
	sha := pushBranch(t, h.executor.bareDir(repo), "feat/x")

	status, branches := hostedCall(t, h.base, http.MethodGet, "/api/projects/app/branches", h.ada, "org:member", nil)
	require.Equal(t, http.StatusOK, status, branches)
	assert.Equal(t, map[string]any{"default": "main", "names": []any{"feat/x", "main"}}, branches)

	started := map[string]string{}
	for _, action := range []string{"test", "lint", "test"} {
		status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/app/actions", h.ada, "org:member", map[string]any{"action": action, "branch": "feat/x"})
		require.Equal(t, http.StatusAccepted, status, body)
		id := body["runId"].(string)
		assert.Equal(t, action, body["action"])
		assert.Equal(t, true, body["running"])
		assert.Equal(t, "/runs/"+id, body["href"])
		started[id] = action
	}
	require.Len(t, started, 3, "a project runs several actions at once")

	type run struct {
		ID     uuid.UUID
		Kind   string
		Status string
		Ref    string
		SHA    string
		UserID uuid.UUID
		RepoID uuid.UUID
		TodoID *uuid.UUID
	}
	var runs []run
	require.Eventually(t, func() bool {
		runs = nil
		require.NoError(t, h.db.Raw(`SELECT id, kind, status, ref, sha, user_id, repo_id, todo_id FROM sandbox_runs WHERE org_id = ?`, h.org).Scan(&runs).Error)
		for _, r := range runs {
			if r.Status != "succeeded" {
				return false
			}
		}
		return len(runs) == 3
	}, 30*time.Second, 50*time.Millisecond, "every job checked out the branch's commit: %+v", runs)
	for _, r := range runs {
		assert.Equal(t, started[r.ID.String()], r.Kind)
		assert.Equal(t, "refs/heads/feat/x", r.Ref)
		assert.Equal(t, sha, r.SHA)
		assert.Equal(t, h.ada, r.UserID)
		assert.Equal(t, repo, r.RepoID)
		assert.Nil(t, r.TodoID)
	}

	status, listed := hostedCall(t, h.base, http.MethodGet, "/api/sandbox-runs", h.grace, "org:member", nil)
	require.Equal(t, http.StatusOK, status, listed)
	assert.Len(t, listed["items"], 3, "another member sees the project's runs")
}

func TestHostedProjectActionsRefuseWhatTheyCantRun(t *testing.T) {
	h := newHostedRuns(t, nil)
	for _, c := range []struct {
		name, project string
		body          map[string]any
		status        int
		message       string
	}{
		{"no branch", "app", map[string]any{"action": "test"}, http.StatusBadRequest, "pick the branch to run test on"},
		{"unknown branch", "app", map[string]any{"action": "lint", "branch": "nope"}, http.StatusBadRequest, `unknown branch "nope": app has no such branch`},
		{"options", "app", map[string]any{"action": "test", "branch": "main", "options": map[string]any{"paths": []string{"./..."}}}, http.StatusBadRequest,
			"hosted test and lint run on the whole branch; files and options aren't supported"},
		{"files", "app", map[string]any{"action": "lint", "branch": "main", "files": []string{"a.go"}}, http.StatusBadRequest,
			"hosted test and lint run on the whole branch; files and options aren't supported"},
		{"unknown action", "app", map[string]any{"action": "deploy", "branch": "main"}, http.StatusBadRequest, `unsupported project action "deploy"`},
		{"commit", "app", map[string]any{"action": "commit", "branch": "main"}, http.StatusBadRequest, "commits come from agent runs in hosted mode"},
		{"unknown project", "elsewhere", map[string]any{"action": "test", "branch": "main"}, http.StatusNotFound, `project "elsewhere" is not one of this organization's repositories`},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/"+c.project+"/actions", h.ada, "org:member", c.body)
			assert.Equal(t, c.status, status, body)
			assert.Equal(t, c.message, body["error"])
		})
	}
	status, body := hostedCall(t, h.base, http.MethodGet, "/api/projects/elsewhere/branches", h.ada, "org:member", nil)
	assert.Equal(t, http.StatusNotFound, status, body)
	assert.Equal(t, `project "elsewhere" is not one of this organization's repositories`, body["error"])

	var runs int64
	require.NoError(t, h.db.Raw(`SELECT count(*) FROM sandbox_runs`).Scan(&runs).Error)
	assert.Zero(t, runs, "nothing was dispatched")
}

func TestHostedProjectActionsSayWhenThePlansPaymentIsPastDue(t *testing.T) {
	h := serveHostedRuns(t, map[string]any{"envAPI": "env.example:443", "control": "control.example:443"}, func(d *sandbox.Dispatcher) {
		server := substratetest.Start(t)
		server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
		client, err := substrate.Dial(server.Options())
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })
		d.Templates = &sandbox.OrgTemplates{DB: d.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner"}
		d.Admission = &sandbox.Admission{Budgets: budget.Store{DB: d.DB}, RunLifetime: d.RunLifetime(), Wait: time.Minute, Recheck: time.Minute}
		billed(d)
	})
	pastDue(t, h.db, h.org)

	status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/app/actions", h.ada, "org:member", map[string]any{"action": "test", "branch": "main"})
	assert.Equal(t, http.StatusPaymentRequired, status, body)
	assert.Contains(t, body["error"], "the payment for this organization's Hobby plan is past due, so it can't start anything until an organization admin pays it in Settings → Billing")
}

func TestHostedProjectActionsSayWhenTheOrganizationsBudgetsHaveNoRoom(t *testing.T) {
	h := serveHostedRuns(t, map[string]any{"envAPI": "env.example:443", "control": "control.example:443"}, func(d *sandbox.Dispatcher) {
		server := substratetest.Start(t)
		server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
		client, err := substrate.Dial(server.Options())
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })
		d.Templates = &sandbox.OrgTemplates{DB: d.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner"}
		d.Admission = &sandbox.Admission{Budgets: budget.Store{DB: d.DB}, RunLifetime: d.RunLifetime(), Wait: time.Minute, Recheck: time.Minute}
	})
	status, set := hostedCall(t, h.base, http.MethodPut, "/api/budgets/cpu/concurrent", h.ada, "org:admin", map[string]any{"amount": 1})
	require.Equal(t, http.StatusOK, status, set)

	status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/app/actions", h.ada, "org:member", map[string]any{"action": "test", "branch": "main"})
	assert.Equal(t, http.StatusTooManyRequests, status, body)
	assert.Contains(t, body["error"], "a run of 2 cores can never start under this organization's concurrent cpu budget of 1 core")
}

const matrixConfig = `test:
  matrix:
    axes: {DB: [postgres, sqlite]}
  partitions:
    - {name: unit, paths: [./unit]}
    - {name: rest}
`

// startedRun is one run of the group an action started, as recorded.
type startedRun struct {
	Kind, Ref, SHA, Cell, Args string
	Grouped                    bool
}

func (h hostedRuns) startedRuns(t *testing.T) []startedRun {
	t.Helper()
	var runs []startedRun
	require.NoError(t, h.db.Raw(`SELECT kind, ref, sha, COALESCE(spec->>'cell', '') AS cell, COALESCE(spec->>'args', '') AS args, spec->>'group' IS NOT NULL AS grouped
		FROM sandbox_runs WHERE org_id = ? ORDER BY kind DESC, cell`, h.org).Scan(&runs).Error)
	return runs
}

func TestHostedVerifyRunsAJobPerTestCellAndALint(t *testing.T) {
	h := newHostedRuns(t, nil)
	bare := h.executor.bareDir(uuid.MustParse(strings.TrimPrefix(h.workspace, "repo:")))
	sha := pushFiles(t, bare, "feat/matrix", map[string]string{".gavel.yaml": matrixConfig})

	status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/app/actions", h.ada, "org:member", map[string]any{"action": "verify", "ref": sha[:10]})
	require.Equal(t, http.StatusAccepted, status, body)
	require.Len(t, body["runs"], 5)
	assert.Equal(t, body["runs"].([]any)[0].(map[string]any)["runId"], body["runId"])
	test := func(cell string) startedRun {
		return startedRun{Kind: "test", Ref: "refs/heads/feat/matrix", SHA: sha, Cell: cell, Args: `["--cell", "` + cell + `", "--lint=false"]`, Grouped: true}
	}
	assert.Equal(t, []startedRun{
		test("DB=postgres,partition=rest"), test("DB=postgres,partition=unit"), test("DB=sqlite,partition=rest"), test("DB=sqlite,partition=unit"),
		{Kind: "lint", Ref: "refs/heads/feat/matrix", SHA: sha, Grouped: true},
	}, h.startedRuns(t))

	status, listed := hostedCall(t, h.base, http.MethodGet, "/api/sandbox-runs?group="+body["group"].(string), h.grace, "org:member", nil)
	require.Equal(t, http.StatusOK, status, listed)
	assert.Len(t, listed["items"], 5)
	status, listed = hostedCall(t, h.base, http.MethodGet, "/api/sandbox-runs?group="+uuid.NewString(), h.grace, "org:member", nil)
	require.Equal(t, http.StatusOK, status, listed)
	assert.Empty(t, listed["items"])
	status, listed = hostedCall(t, h.base, http.MethodGet, "/api/sandbox-runs?id="+body["runId"].(string), h.grace, "org:member", nil)
	require.Equal(t, http.StatusOK, status, listed)
	assert.Len(t, listed["items"], 1)
}

func TestHostedActionsOnARef(t *testing.T) {
	h := newHostedRuns(t, nil)
	bare := h.executor.bareDir(uuid.MustParse(strings.TrimPrefix(h.workspace, "repo:")))
	matrix := pushFiles(t, bare, "matrix", map[string]string{".gavel.yaml": matrixConfig})
	pushFiles(t, bare, "invalid", map[string]string{".gavel.yaml": "test: {matrix: {DB: [a]}}\n"})
	pushFiles(t, bare, "many", map[string]string{".gavel.yaml": "test: {shards: 51}\n"})
	pushFiles(t, bare, "most", map[string]string{".gavel.yaml": "test: {shards: 50}\n"})
	main, err := exec.Command("git", "-C", bare, "rev-parse", "main").Output()
	require.NoError(t, err)

	for _, c := range []struct {
		name string
		body map[string]any
		runs []startedRun
	}{
		{"verify without cells is one job", map[string]any{"action": "verify", "ref": "main"},
			[]startedRun{{Kind: "test", Ref: "refs/heads/main", SHA: strings.TrimSpace(string(main)), Args: `["--lint"]`}}},
		{"a picked cell", map[string]any{"action": "test", "ref": "matrix", "cells": []string{"DB=sqlite,partition=unit"}},
			[]startedRun{{Kind: "test", Ref: "refs/heads/matrix", SHA: matrix, Cell: "DB=sqlite,partition=unit", Args: `["--cell", "DB=sqlite,partition=unit"]`, Grouped: true}}},
		{"lint", map[string]any{"action": "lint", "branch": "matrix"}, []startedRun{{Kind: "lint", Ref: "refs/heads/matrix", SHA: matrix}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			settleRuns(t, h.db)
			require.NoError(t, h.db.Exec(`DELETE FROM sandbox_runs`).Error)
			status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/app/actions", h.ada, "org:member", c.body)
			require.Equal(t, http.StatusAccepted, status, body)
			assert.Equal(t, c.runs, h.startedRuns(t))
		})
	}

	settleRuns(t, h.db)
	require.NoError(t, h.db.Exec(`DELETE FROM sandbox_runs`).Error)
	for _, c := range []struct {
		body    map[string]any
		message string
	}{
		{map[string]any{"action": "test", "ref": "nope"}, `unknown ref "nope": app has no such branch or tag`},
		{map[string]any{"action": "test", "ref": "matrix", "cells": []string{"DB=mysql"}}, `no test cell "DB=mysql"`},
		{map[string]any{"action": "lint", "ref": "matrix", "cells": []string{"DB=sqlite,partition=unit"}}, "lint has no test cells"},
		{map[string]any{"action": "verify", "ref": "invalid"}, "axes go under test.matrix.axes"},
		{map[string]any{"action": "test", "ref": "many"}, "it takes 51 sandbox jobs, more than the 50 one action starts"},
		{map[string]any{"action": "verify", "ref": "most"}, "it takes 51 sandbox jobs, more than the 50 one action starts"},
	} {
		status, body := hostedCall(t, h.base, http.MethodPost, "/api/projects/app/actions", h.ada, "org:member", c.body)
		assert.Equal(t, http.StatusBadRequest, status, body)
		assert.Contains(t, body["error"], c.message)
	}
	assert.Empty(t, h.startedRuns(t), "nothing was dispatched")
}
