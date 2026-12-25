// Tests landing a hosted run: it opens a pull request from the run's branch on GitHub through the
// organization's GitHub App, titled as the user asks, leaving out the files they chose.
package ui

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	dbcontext "github.com/flanksource/commons-db/context"
	cdbgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/connections"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// hostedLanding is a hosted server whose organization links acme/app from GitHub, a local
// repository here, with a GitHub API that records the pull requests it opens.
type hostedLanding struct {
	db                *gorm.DB
	srv               *Server
	org               uuid.UUID
	creator, member   uuid.UUID
	base, workspace   string
	origin, dataDir   string
	mirror            string
	work              string
	setup             string
	git               func(args ...string) string
	mu                sync.Mutex
	opened            map[string]any
	openedCount       int
	refusePullRequest bool
}

func newHostedLanding(t *testing.T) *hostedLanding {
	useHostedTenancy(t)
	db, store, org := openOrgDB(t)
	h := &hostedLanding{db: db, org: org, creator: uuid.New(), member: uuid.New()}
	for name, id := range map[string]uuid.UUID{"ada": h.creator, "grace": h.member} {
		require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', ?)`, id, "user_"+name).Error)
	}
	// GitHub's repository, here a local one.
	githubDir := t.TempDir()
	h.origin = filepath.Join(githubDir, "acme", "app.git")
	h.work = t.TempDir()
	h.git = func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = h.work
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "git %v: %s", args, out)
		return strings.TrimSpace(string(out))
	}
	h.git("init", "-q", "-b", "main")
	require.NoError(t, os.WriteFile(filepath.Join(h.work, "README.md"), []byte("app"), 0o644))
	h.git("add", ".")
	h.git("commit", "-q", "-m", "init")
	h.setup = h.git("rev-parse", "HEAD")
	h.git("clone", "-q", "--bare", h.work, h.origin)
	require.NoError(t, db.Exec(`INSERT INTO github_installations (id, org_id, account_login, account_type) VALUES (2, ?, 'acme', 'Organization')`, org).Error)
	var linked struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id, installation_id) VALUES (?, 'acme/app', 'github', 1, 2) RETURNING id`, org).Scan(&linked).Error)
	h.workspace = "repo:" + linked.ID.String()

	// GitHub's API, here a local one.
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer ghs_install", r.Header.Get("Authorization"), "the repository's installation opens it")
		if r.Method == http.MethodGet && r.URL.Path == "/repos/acme/app" {
			_, _ = w.Write([]byte(`{"default_branch":"main"}`))
			return
		}
		require.Equal(t, "/repos/acme/app/pulls", r.URL.Path)
		h.mu.Lock()
		defer h.mu.Unlock()
		if r.Method == http.MethodGet {
			// The open pull requests from the head branch named: the one opened, if it's from there.
			if h.opened == nil || r.URL.Query().Get("state") != "open" || r.URL.Query().Get("head") != "acme:"+h.opened["head"].(string) {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			_, _ = w.Write([]byte(`[{"number":7,"html_url":"https://github.com/acme/app/pull/7","title":"Fix the build","state":"open","base":{"ref":"` + h.opened["base"].(string) + `"}}]`))
			return
		}
		if h.refusePullRequest {
			http.Error(w, `{"message":"Validation Failed"}`, http.StatusUnprocessableEntity)
			return
		}
		var opening map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&opening))
		if h.opened != nil && h.opened["head"] == opening["head"] {
			http.Error(w, `{"message":"Validation Failed","errors":[{"message":"A pull request already exists for acme:`+opening["head"].(string)+`."}]}`, http.StatusUnprocessableEntity)
			return
		}
		h.opened = opening
		h.openedCount++
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"number":7,"html_url":"https://github.com/acme/app/pull/7","title":"Fix the build","state":"open"}`))
	}))
	t.Cleanup(api.Close)
	t.Setenv("GITHUB_API_URL", api.URL)

	h.dataDir = t.TempDir()
	h.mirror = (&sandbox.Sources{DataDir: h.dataDir}).LocalGitDir(sandbox.Repo{ID: linked.ID, Org: org, Source: "github"})
	// As serve gives each organization, its GitHub calls use its own cache, never the shared one.
	ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: org})
	srv := &Server{ghOpts: github.Options{Context: ctx, TokenSource: func() (string, error) { return "ghs_app", nil }, Cache: store.ForOrg(org)}, githubCache: store}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	srv.SetHostedWorkspaces(HostedWorkspaces{DB: db, Sources: &sandbox.Sources{
		DataDir: h.dataDir, GitHubURL: githubDir,
		Token: func(context.Context, int64) (string, error) { return "ghs_install", nil },
	}})
	h.srv = srv
	h.base = serveActingAs(t, srv, org)
	return h
}

// run makes a public todo titled title whose run committed files on the branch serve put its
// commits on, and returns the todo, the branch and the run's head.
func (h *hostedLanding) run(t *testing.T, title string, files ...string) (uuid.UUID, string, string) {
	_, created := hostedCall(t, h.base, http.MethodPost, "/api/todos", h.creator, "org:member", map[string]any{"dir": h.workspace, "title": title, "visibility": "public"})
	todo := uuid.MustParse(created["id"].(string))
	h.git("checkout", "-q", "-B", "agent", h.setup)
	for _, file := range files {
		require.NoError(t, os.WriteFile(filepath.Join(h.work, file), []byte("written by the agent\n"), 0o644))
		h.git("add", ".")
		h.git("commit", "-q", "-m", "add "+file)
	}
	head := h.git("rev-parse", "HEAD")
	branch := sandbox.RunBranch(todo, uuid.New())
	h.returnCommits()
	h.git("push", "-q", h.origin, "HEAD:refs/heads/"+branch)
	h.linkRun(t, todo, h.setup, head)
	return todo, branch, head
}

// returnCommits brings the run's commits back into serve's copy of the repository, as a sandbox
// run's come back before serve puts its branch on GitHub.
func (h *hostedLanding) returnCommits() {
	h.git("-C", h.mirror, "fetch", "-q", h.work, "HEAD")
}

// continueRun makes a run of todo that continued on branch, a run branch at from: it commits
// files on top of from and moves branch forward to them, and it returns the run's head.
func (h *hostedLanding) continueRun(t *testing.T, todo uuid.UUID, branch, from string, files ...string) string {
	h.git("checkout", "-q", "-B", "agent", from)
	for _, file := range files {
		require.NoError(t, os.WriteFile(filepath.Join(h.work, file), []byte("written by the agent\n"), 0o644))
		h.git("add", ".")
		h.git("commit", "-q", "-m", "add "+file)
	}
	head := h.git("rev-parse", "HEAD")
	h.returnCommits()
	h.git("push", "-q", h.origin, "HEAD:refs/heads/"+branch)
	h.linkRun(t, todo, from, head)
	return head
}

// linkRun records a run step of todo whose worktree went from setup to head.
func (h *hostedLanding) linkRun(t *testing.T, todo uuid.UUID, setup, head string) {
	session, promptRun := uuid.New(), uuid.New()
	require.NoError(t, h.db.Exec(`INSERT INTO captain_sessions (id, source, provider, host_id) VALUES (?, 'gavel', 'todos', 'local')`, session).Error)
	workspaceRecord, err := json.Marshal(map[string]any{"cwd": "/workspace/src", "worktree": map[string]any{
		"repo": "/workspace/src", "branch": "agent", "setup": setup, "head": head,
	}})
	require.NoError(t, err)
	require.NoError(t, h.db.Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin, workspace) VALUES (?, ?, ?, 'gavel.todos', ?)`,
		promptRun, session, session, string(workspaceRecord)).Error)
	repository, err := native.NewRepository(h.db)
	require.NoError(t, err)
	issues := repository.ForOrg(h.org)
	ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: h.org})
	issue, err := issues.GetIssue(ctx, todo)
	require.NoError(t, err)
	runs, err := issues.ListPromptRuns(ctx, todo)
	require.NoError(t, err)
	_, err = issues.LinkPromptRun(ctx, todo, promptRun, native.StepRun, len(runs), issue.Version, "test")
	require.NoError(t, err)
}

func TestHostedRunsLandAsPullRequests(t *testing.T) {
	h := newHostedLanding(t)
	todo, branch, head := h.run(t, "Fix the build", "fix.go")

	land := map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr", "base": "main"}
	status, refused := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.member, "org:member", land)
	assert.Equal(t, http.StatusForbidden, status, "another member can't land it: %v", refused)

	status, refused = hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "merge"})
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "a hosted run lands as a pull request; land it with via pr", refused["error"])

	status, landed := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", land)
	require.Equal(t, http.StatusOK, status, landed)
	landing := landed["landing"].(map[string]any)
	assert.Equal(t, "pr", landing["via"])
	assert.Equal(t, float64(7), landing["prNumber"])
	assert.Equal(t, "https://github.com/acme/app/pull/7", landing["prUrl"])
	assert.Equal(t, head, landing["landedSha"])
	assert.Equal(t, "main", landing["targetBranch"])
	assert.Equal(t, float64(1), landing["commitCount"])
	h.mu.Lock()
	assert.Equal(t, branch, h.opened["head"], "from the run's branch")
	assert.Equal(t, "main", h.opened["base"])
	assert.Equal(t, "Fix the build", h.opened["title"], "titled from the todo")
	assert.Contains(t, h.opened["body"], "add fix.go", "described from the run's commits")
	assert.NotContains(t, h.opened["body"], "Left out")
	h.mu.Unlock()

	status, refused = hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", land)
	assert.Equal(t, http.StatusConflict, status, "it landed once: %v", refused)

	pushed := "repo:" + pushedRepo(t, h.db, h.org, h.dataDir, "tool").String()
	_, other := hostedCall(t, h.base, http.MethodPost, "/api/todos", h.creator, "org:member", map[string]any{"dir": pushed, "title": "Tool fix"})
	status, refused = hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", map[string]any{"dir": pushed, "ref": other["id"], "via": "pr"})
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "repository tool was pushed to gavel, not linked from GitHub or a git connection, so its runs can't land as pull requests", refused["error"])
}

func TestHostedLandingTakesItsTitleAndLeavesFilesOut(t *testing.T) {
	h := newHostedLanding(t)
	todo, branch, head := h.run(t, "Rate limit /login", "ratelimit.go", "notes.md")
	land := func(fields map[string]any) (int, map[string]any) {
		body := map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr", "base": "main"}
		for key, value := range fields {
			body[key] = value
		}
		return hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", body)
	}

	status, refused := land(map[string]any{"leaveOut": []string{"ratelimit.go", "notes.md"}})
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "can't leave those files out: that is every file the branch changed, leaving nothing to land", refused["error"])
	status, refused = land(map[string]any{"leaveOut": []string{"main.go"}})
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "can't leave those files out: the branch didn't change main.go", refused["error"])

	h.mu.Lock()
	h.refusePullRequest = true
	h.mu.Unlock()
	status, refused = land(map[string]any{"leaveOut": []string{"notes.md"}})
	assert.NotEqual(t, http.StatusOK, status, refused)
	assert.Equal(t, head, h.git("--git-dir", h.origin, "rev-parse", "refs/heads/"+branch), "a landing that failed takes its leave-out commit back off the branch")
	h.mu.Lock()
	h.refusePullRequest = false
	h.mu.Unlock()

	status, landed := land(map[string]any{"title": "  Limit login attempts  ", "leaveOut": []string{"notes.md"}})
	require.Equal(t, http.StatusOK, status, landed)
	landing := landed["landing"].(map[string]any)
	tip := h.git("--git-dir", h.origin, "rev-parse", "refs/heads/"+branch)
	assert.Equal(t, head, h.git("--git-dir", h.origin, "rev-parse", tip+"^"), "the leave-out commit is on top of the run's")
	assert.Equal(t, "ratelimit.go", h.git("--git-dir", h.origin, "diff", "--name-only", h.setup, tip), "the PR carries only the kept file")
	assert.Equal(t, tip, landing["landedSha"])
	assert.Equal(t, float64(3), landing["commitCount"], "the run's two commits and the leave-out one")
	h.mu.Lock()
	defer h.mu.Unlock()
	assert.Equal(t, branch, h.opened["head"], "from the run's own branch")
	assert.Equal(t, "Limit login attempts", h.opened["title"], "titled as the user asked")
	assert.Equal(t, "Lands todo "+todo.String()[:8]+": Rate limit /login\n\n## Commits\n\n- add ratelimit.go\n- add notes.md\n- Leave out notes.md\n\n## Left out\n\n- notes.md\n", h.opened["body"])
}

func TestHostedLandingOfARunThatContinuedOnALandedBranchIsThatBranchsPullRequest(t *testing.T) {
	h := newHostedLanding(t)
	todo, branch, first := h.run(t, "Fix the build", "fix.go")
	land := map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr", "base": "main"}
	status, landed := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", land)
	require.Equal(t, http.StatusOK, status, landed)

	head := h.continueRun(t, todo, branch, first, "fix_test.go")
	status, refused := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member",
		map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr", "leaveOut": []string{"fix.go"}})
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "pull request #7 from "+branch+" is open and already carries the run's commits, so files come out of it through removing them from the pull request, not by leaving them out of a landing", refused["error"])
	assert.Equal(t, head, h.git("--git-dir", h.origin, "rev-parse", "refs/heads/"+branch), "the branch is left as it was")

	status, landed = hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", land)
	require.Equal(t, http.StatusOK, status, landed)
	landing := landed["landing"].(map[string]any)
	assert.Equal(t, float64(7), landing["prNumber"], "the branch's pull request already carries the run's commits")
	assert.Equal(t, "https://github.com/acme/app/pull/7", landing["prUrl"])
	assert.Equal(t, head, landing["landedSha"])
	assert.Equal(t, "main", landing["targetBranch"])
	assert.Equal(t, float64(2), landing["commitCount"], "every commit the pull request carries")
	h.mu.Lock()
	defer h.mu.Unlock()
	assert.Equal(t, 1, h.openedCount, "no second pull request is opened from the branch")
}

func TestHostedLandingOfARunThatContinuedOnABranchCarriesEveryRunOnIt(t *testing.T) {
	h := newHostedLanding(t)
	todo, branch, first := h.run(t, "Rate limit /login", "ratelimit.go", "notes.md")
	head := h.continueRun(t, todo, branch, first, "ratelimit_test.go")
	// main moves on after the runs, so the branch starts where it left main, not at main's tip.
	h.git("checkout", "-q", "main")
	require.NoError(t, os.WriteFile(filepath.Join(h.work, "README.md"), []byte("app, documented"), 0o644))
	h.git("commit", "-q", "-am", "document the app")
	h.git("push", "-q", h.origin, "main")
	land := func(fields map[string]any) (int, map[string]any) {
		body := map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr", "base": "main"}
		for key, value := range fields {
			body[key] = value
		}
		return hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", body)
	}

	status, refused := land(map[string]any{"leaveOut": []string{"README.md"}})
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "can't leave those files out: the branch didn't change README.md", refused["error"])

	status, landed := land(map[string]any{"leaveOut": []string{"notes.md"}})
	require.Equal(t, http.StatusOK, status, landed)
	landing := landed["landing"].(map[string]any)
	tip := h.git("--git-dir", h.origin, "rev-parse", "refs/heads/"+branch)
	assert.Equal(t, head, h.git("--git-dir", h.origin, "rev-parse", tip+"^"), "the leave-out commit is on top of the last run's")
	assert.Equal(t, "ratelimit.go\nratelimit_test.go", h.git("--git-dir", h.origin, "diff", "--name-only", h.setup, tip),
		"an earlier run's file can be left out too")
	assert.Equal(t, float64(4), landing["commitCount"], "both runs' three commits and the leave-out one")
	h.mu.Lock()
	defer h.mu.Unlock()
	assert.Equal(t, "Lands todo "+todo.String()[:8]+": Rate limit /login\n\n## Commits\n\n- add ratelimit.go\n- add notes.md\n- add ratelimit_test.go\n- Leave out notes.md\n\n## Left out\n\n- notes.md\n", h.opened["body"])
}

// planPaths is the paths of the files a landing plan lists, in its order.
func planPaths(plan map[string]any) []string {
	var paths []string
	files, _ := plan["files"].([]any)
	for _, file := range files {
		paths = append(paths, file.(map[string]any)["path"].(string))
	}
	return paths
}

func TestHostedLandingPlanListsEveryFileOnTheBranchAndItsOpenPullRequest(t *testing.T) {
	h := newHostedLanding(t)
	todo, branch, first := h.run(t, "Rate limit /login", "ratelimit.go", "notes.md")
	head := h.continueRun(t, todo, branch, first, "ratelimit_test.go")
	planURL := "/api/todos/land/plan?dir=" + h.workspace + "&ref=" + todo.String()

	status, refused := hostedCall(t, h.base, http.MethodGet, planURL, h.member, "org:member", nil)
	assert.Equal(t, http.StatusForbidden, status, "only who may land the run sees its plan: %v", refused)

	status, plan := hostedCall(t, h.base, http.MethodGet, planURL, h.creator, "org:member", nil)
	require.Equal(t, http.StatusOK, status, plan)
	assert.Equal(t, branch, plan["branch"])
	assert.Equal(t, "main", plan["base"], "the repository's default branch")
	assert.Equal(t, h.setup, plan["start"])
	assert.Equal(t, head, plan["head"])
	assert.Equal(t, []string{"notes.md", "ratelimit.go", "ratelimit_test.go"}, planPaths(plan), "every run's files on the branch")
	assert.Nil(t, plan["pullRequest"])

	status, landed := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member",
		map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr"})
	require.Equal(t, http.StatusOK, status, landed)
	status, plan = hostedCall(t, h.base, http.MethodGet, planURL, h.creator, "org:member", nil)
	require.Equal(t, http.StatusOK, status, plan)
	assert.Equal(t, map[string]any{"number": float64(7), "url": "https://github.com/acme/app/pull/7"}, plan["pullRequest"])

	pushed := "repo:" + pushedRepo(t, h.db, h.org, h.dataDir, "tool").String()
	_, other := hostedCall(t, h.base, http.MethodPost, "/api/todos", h.creator, "org:member", map[string]any{"dir": pushed, "title": "Tool fix"})
	status, refused = hostedCall(t, h.base, http.MethodGet, "/api/todos/land/plan?dir="+pushed+"&ref="+other["id"].(string), h.creator, "org:member", nil)
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "repository tool was pushed to gavel, not linked from GitHub or a git connection, so its runs can't land as pull requests", refused["error"])
}

func TestHostedPullRequestsLoseTheFilesRemovedFromThem(t *testing.T) {
	h := newHostedLanding(t)
	todo, branch, first := h.run(t, "Rate limit /login", "ratelimit.go", "notes.md")
	head := h.continueRun(t, todo, branch, first, "ratelimit_test.go")
	remove := func(user uuid.UUID, paths ...string) (int, map[string]any) {
		return hostedCall(t, h.base, http.MethodPost, "/api/todos/pr/remove-files", user, "org:member",
			map[string]any{"dir": h.workspace, "ref": todo.String(), "paths": paths})
	}
	plan := func() map[string]any {
		status, plan := hostedCall(t, h.base, http.MethodGet, "/api/todos/land/plan?dir="+h.workspace+"&ref="+todo.String(), h.creator, "org:member", nil)
		require.Equal(t, http.StatusOK, status, plan)
		return plan
	}

	status, refused := remove(h.creator, "notes.md")
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "no pull request is open from "+branch+", so there is none to remove files from: land the run first", refused["error"])

	status, landed := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member",
		map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr"})
	require.Equal(t, http.StatusOK, status, landed)

	status, refused = remove(h.member, "notes.md")
	assert.Equal(t, http.StatusForbidden, status, "only who may change the todo changes its pull request: %v", refused)
	status, refused = remove(h.creator)
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "paths is required: name the files to remove from the pull request", refused["error"])
	status, refused = remove(h.creator, "main.go")
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "can't leave those files out: the branch didn't change main.go", refused["error"])
	assert.Equal(t, head, h.git("--git-dir", h.origin, "rev-parse", "refs/heads/"+branch))

	status, removed := remove(h.creator, "notes.md")
	require.Equal(t, http.StatusOK, status, removed)
	tip := h.git("--git-dir", h.origin, "rev-parse", "refs/heads/"+branch)
	assert.Equal(t, tip, removed["head"])
	assert.Equal(t, head, h.git("--git-dir", h.origin, "rev-parse", tip+"^"), "on top of the runs' commits, on the pull request's branch")
	assert.Equal(t, "ratelimit.go\nratelimit_test.go", h.git("--git-dir", h.origin, "diff", "--name-only", h.setup, tip))
	after := plan()
	assert.Equal(t, []string{"ratelimit.go", "ratelimit_test.go"}, planPaths(after))
	assert.Equal(t, tip, after["head"])
	assert.Equal(t, map[string]any{"number": float64(7), "url": "https://github.com/acme/app/pull/7"}, after["pullRequest"])

	status, removed = remove(h.creator, "ratelimit_test.go")
	require.Equal(t, http.StatusOK, status, "files come out of a branch an earlier removal moved on: %v", removed)
	assert.Equal(t, []string{"ratelimit.go"}, planPaths(plan()))
	status, refused = remove(h.creator, "ratelimit.go")
	assert.Equal(t, http.StatusBadRequest, status, refused)
	assert.Equal(t, "can't leave those files out: that is every file the branch changed, leaving nothing to land", refused["error"])
	h.mu.Lock()
	defer h.mu.Unlock()
	assert.Equal(t, 1, h.openedCount, "removing files opens no pull request")
}

func TestHostedPRTodosFindTheWorkspaceFromThePullRequest(t *testing.T) {
	h := newHostedLanding(t)
	const prURL = "https://github.com/acme/app/pull/7"
	_, created := hostedCall(t, h.base, http.MethodPost, "/api/todos", h.creator, "org:member", map[string]any{"dir": h.workspace, "title": "Fix the build", "visibility": "public"})
	status, linked := hostedCall(t, h.base, http.MethodPost, "/api/todos/pr-links", h.creator, "org:member", map[string]any{"dir": h.workspace, "id": created["id"], "url": prURL})
	require.Equal(t, http.StatusCreated, status, linked)

	status, body := hostedRaw(t, h.base, http.MethodGet, "/api/prs/todos?url="+prURL, h.member)
	require.Equal(t, http.StatusOK, status, body)
	assert.Contains(t, body, "Fix the build", "the todos of acme/app, the pull request's repository")

	status, body = hostedRaw(t, h.base, http.MethodGet, "/api/prs/todos?url=https://github.com/other/lib/pull/3", h.member)
	require.Equal(t, http.StatusOK, status, body)
	assert.JSONEq(t, "[]", body, "no todo of this organization's links a repository it doesn't have")
}

func TestHostedPRLinksReadThroughTheOrgsApp(t *testing.T) {
	useHostedTenancy(t)
	db, store, org := openOrgDB(t)
	creator, member := uuid.New(), uuid.New()
	for name, id := range map[string]uuid.UUID{"ada": creator, "grace": member} {
		require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', ?)`, id, "user_"+name).Error)
	}
	dataDir := t.TempDir()
	workspace := "repo:" + pushedRepo(t, db, org, dataDir, "app").String()
	t.Setenv("GITHUB_TOKEN", "serve-own-token")
	var mu sync.Mutex
	var tokens []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		tokens = append(tokens, r.Header.Get("Authorization"))
		mu.Unlock()
		http.Error(w, `{"message":"unavailable"}`, http.StatusServiceUnavailable)
	}))
	t.Cleanup(api.Close)
	t.Setenv("GITHUB_API_URL", api.URL)
	// As serve gives each organization, its GitHub calls use its own cache, never the shared one.
	ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: org})
	srv := &Server{ghOpts: github.Options{Context: ctx, TokenSource: func() (string, error) { return "ghs_app", nil }, Cache: store.ForOrg(org)}, githubCache: store}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	srv.SetHostedWorkspaces(HostedWorkspaces{DB: db, Sources: &sandbox.Sources{DataDir: dataDir}})
	base := serveActingAs(t, srv, org)
	const prURL = "https://github.com/acme/app/pull/7"
	for title, visibility := range map[string]string{"Private": "private", "Shared": "public"} {
		_, created := hostedCall(t, base, http.MethodPost, "/api/todos", creator, "org:member", map[string]any{"dir": workspace, "title": title, "visibility": visibility})
		status, linked := hostedCall(t, base, http.MethodPost, "/api/todos/pr-links", creator, "org:member", map[string]any{"dir": workspace, "id": created["id"], "url": prURL})
		require.Equal(t, http.StatusCreated, status, linked)
	}

	status, body := hostedRaw(t, base, http.MethodGet, "/api/prs/todos?dir="+workspace+"&url="+prURL, member)
	require.Equal(t, http.StatusOK, status, body)
	assert.Contains(t, body, "Shared")
	assert.NotContains(t, body, "Private", "another member doesn't see a private todo linked to the PR")

	status, body = hostedRaw(t, base, http.MethodGet, "/api/prs/search?q=fix", member)
	require.Equal(t, http.StatusOK, status, body)

	status, body = hostedRaw(t, base, http.MethodGet, "/api/prs/linked?url="+prURL, member)
	assert.Equal(t, http.StatusBadGateway, status, body)
	mu.Lock()
	defer mu.Unlock()
	require.NotEmpty(t, tokens, "the PR was read from GitHub")
	for _, token := range tokens {
		assert.Equal(t, "Bearer ghs_app", token, "through the organization's App, never serve's own token")
	}
}

func TestAHostedRunOfAnAzureRepositoryLandsThroughItsConnection(t *testing.T) {
	useHostedTenancy(t)
	db, store, org := openOrgDB(t)
	t.Setenv("GAVEL_SECRET_KEEPER_CONNECTION", "local_kms://"+base64.URLEncoding.EncodeToString(bytes.Repeat([]byte("h"), 32)))
	h := &hostedLanding{db: db, org: org, creator: uuid.New(), member: uuid.New(), work: t.TempDir()}
	for name, id := range map[string]uuid.UUID{"ada": h.creator, "grace": h.member} {
		require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', ?)`, id, "user_"+name).Error)
	}
	root := t.TempDir()
	h.origin = filepath.Join(root, "app")
	h.git = func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = h.work
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "git %v: %s", args, out)
		return strings.TrimSpace(string(out))
	}
	h.git("init", "-q", "-b", "main")
	require.NoError(t, os.WriteFile(filepath.Join(h.work, "README.md"), []byte("app"), 0o644))
	h.git("add", ".")
	h.git("commit", "-q", "-m", "init")
	h.setup = h.git("rev-parse", "HEAD")
	h.git("clone", "-q", "--bare", h.work, h.origin)

	// Azure DevOps: the repository over git's smart HTTP, and the API that lists and opens pull
	// requests, where none is open yet.
	var listedFrom []string
	gitPath, err := exec.LookPath("git")
	require.NoError(t, err)
	backend := &cgi.Handler{Path: gitPath, Args: []string{"http-backend"}, Root: "/acme/Platform/_git",
		Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}}
	azure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/acme/Platform/_git/") {
			backend.ServeHTTP(w, r)
			return
		}
		if r.URL.Path != "/acme/Platform/_apis/git/repositories/app/pullrequests" {
			http.NotFound(w, r)
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		if r.Method == http.MethodGet {
			listedFrom = append(listedFrom, r.URL.Query().Get("searchCriteria.sourceRefName"))
			_, _ = w.Write([]byte(`{"value":[]}`))
			return
		}
		require.Equal(t, http.MethodPost, r.Method)
		require.NoError(t, json.NewDecoder(r.Body).Decode(&h.opened))
		_, _ = w.Write([]byte(`{"pullRequestId":12,"status":"active","title":"Fix the build","sourceRefName":"` + h.opened["sourceRefName"].(string) +
			`","targetRefName":"refs/heads/main","repository":{"name":"app","project":{"name":"Platform"}}}`))
	}))
	t.Cleanup(azure.Close)
	client, err := cdbgit.FromConnection(dbcontext.New(), models.Connection{Name: "acme", Type: models.ConnectionTypeAzureDevops,
		URL: azure.URL + "/acme", Password: "azure-pat", InsecureTLS: true})
	require.NoError(t, err)
	scope := tenant.Scope{OrgID: org, Role: "org:admin"}
	catalogStore, closeStore, err := connections.OpenStore(t.Context(), connections.Options{DB: db, Scope: scope})
	require.NoError(t, err)
	saved, err := catalogStore.SaveConnection(t.Context(), &models.Connection{Name: "acme", Type: models.ConnectionTypeAzureDevops,
		URL: azure.URL + "/acme", Password: "azure-pat", InsecureTLS: true})
	require.NoError(t, err)
	require.NoError(t, closeStore())
	var linked struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, connection_id, remote_url, provider_repo_id, default_branch)
		VALUES (?, 'Platform/app', 'azure_devops', ?, ?, 'app-id', 'main') RETURNING id`, org, saved.ID, azure.URL+"/acme/Platform/_git/app").Scan(&linked).Error)
	h.workspace = "repo:" + linked.ID.String()

	h.dataDir = t.TempDir()
	h.mirror = (&sandbox.Sources{DataDir: h.dataDir}).LocalGitDir(sandbox.Repo{ID: linked.ID, Org: org, Source: "azure_devops"})
	srv := &Server{githubCache: store}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	srv.SetHostedWorkspaces(HostedWorkspaces{DB: db, Sources: &sandbox.Sources{DataDir: h.dataDir,
		Connection: func(_ context.Context, repo sandbox.Repo) (*cdbgit.Repository, error) {
			return client.Repository(repo.RemoteURL)
		}}})
	h.base = serveActingAs(t, srv, org)

	todo, branch, head := h.run(t, "Fix the build", "fix.go")
	status, refused := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.member, "org:member", map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr"})
	assert.Equal(t, http.StatusForbidden, status, "another member can't land it: %v", refused)

	status, landed := hostedCall(t, h.base, http.MethodPost, "/api/todos/land", h.creator, "org:member", map[string]any{"dir": h.workspace, "ref": todo.String(), "via": "pr"})
	require.Equal(t, http.StatusOK, status, landed)
	landing := landed["landing"].(map[string]any)
	assert.Equal(t, float64(12), landing["prNumber"])
	assert.Equal(t, azure.URL+"/acme/Platform/_git/app/pullrequest/12", landing["prUrl"])
	assert.Equal(t, "main", landing["targetBranch"], "onto the default branch its sync recorded")
	assert.Equal(t, head, landing["landedSha"])
	h.mu.Lock()
	assert.Equal(t, []string{"refs/heads/" + branch}, listedFrom, "it looked for a pull request already open from the run's branch")
	assert.Equal(t, "refs/heads/"+branch, h.opened["sourceRefName"], "from the run's branch")
	assert.Equal(t, "refs/heads/main", h.opened["targetRefName"])
	assert.Contains(t, h.opened["description"], "add fix.go", "described from the run's commits")
	h.mu.Unlock()
}
