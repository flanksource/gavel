// Tests SubstrateRunner: a hosted step's run goes to captain's substrate sandbox as an agent run of
// the dispatcher, from the todo's commit, and its log, transcripts and branch come back to serve.
package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/captain/pkg/sandbox/substraterun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/commons-db/blob"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons-db/secret"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/commitauthor"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/sandbox/runclient"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// exitingExecutor runs nothing: each job exits with exitCode, and a cancelled job is recorded.
type exitingExecutor struct {
	exitCode  int
	submitted []sandbox.Job
	cancelled int
	deleted   []uuid.UUID
}

func (e *exitingExecutor) Delete(_ context.Context, id uuid.UUID) error {
	e.deleted = append(e.deleted, id)
	return nil
}

func (e *exitingExecutor) Name() string { return "exiting" }
func (e *exitingExecutor) Submit(_ context.Context, job sandbox.Job) (sandbox.Handle, error) {
	e.submitted = append(e.submitted, job)
	return exitingHandle{executor: e}, nil
}

type exitingHandle struct{ executor *exitingExecutor }

func (h exitingHandle) Logs(context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}
func (h exitingHandle) Wait(context.Context) (sandbox.Result, error) {
	return sandbox.Result{ExitCode: h.executor.exitCode}, nil
}
func (h exitingHandle) Cancel(context.Context) error {
	h.executor.cancelled++
	return nil
}
func (h exitingHandle) Ref() string { return "exiting" }

// environment stands in for captain's substrate sandbox: it keeps the selection and input it was
// handed, writes the environment's output, sends a transcript, and commits on the branch the
// selection names in the run's repository, as the sandbox brings a run's commits back.
type environment struct {
	t         *testing.T
	selection api.SandboxConfig
	in        promptrun.Input
	fail      error
	prStatus  []byte
	// deadline is when the run's context ends, as the sandbox was handed it.
	deadline time.Time
	// holds, when set, keeps the run going after its transcript until its context ends.
	holds  bool
	detach context.CancelCauseFunc
	// turns are relayed as the run's events, as an API-mode run's are.
	turns []captainai.Event
	// relays is how many messages the run relays before it holds, each told to OnRelaying.
	relays int
	// calls are the IDs of the calls the run makes of the caller's first tool, before it holds,
	// one at a time; answers are what each was answered, its output or its error.
	calls   []string
	answers map[string]string
}

func (e *environment) Kind() api.SandboxKind { return api.SandboxSubstrate }
func (e *environment) Prepare(context.Context, *api.Spec) (*api.SandboxSession, error) {
	return &api.SandboxSession{}, nil
}
func (e *environment) Close() error              { return nil }
func (e *environment) IsolatesWorkspace() bool   { return true }
func (e *environment) ProvidesEgressProxy() bool { return true }
func (e *environment) RunRemote(ctx context.Context, in promptrun.Input, started func(api.Spec) error) (promptrun.Result, error) {
	e.in = in
	e.deadline, _ = ctx.Deadline()
	require.NotNil(e.t, in.OnEnvironmentEvent, "the run is given somewhere to report its environment's events")
	in.OnEnvironmentEvent(promptrun.EnvironmentEvent{Kind: "created", Message: "created environment " + e.selection.Options["environment"].(string),
		Data: map[string]any{"environment": e.selection.Options["environment"]}})
	in.OnEnvironmentEvent(promptrun.EnvironmentEvent{Kind: "attached", Message: "the run's process started",
		Data: map[string]any{"environment": e.selection.Options["environment"], "process": "p-1"}})
	require.NoError(e.t, started(in.Resolved.Spec))
	_, err := io.WriteString(in.EnvironmentOutput, "the environment's output\n")
	require.NoError(e.t, err)
	in.OnTranscript("claude", "-tmp-captain-run-src/session-1.jsonl", []byte(`{"type":"user"}`+"\n"))
	for _, turn := range e.turns {
		in.OnEvent(1, turn)
	}
	for n := 1; n <= e.relays; n++ {
		in.OnRelaying(n, false)
	}
	for _, id := range e.calls {
		output, err := in.Config.Tools[0].Handler(promptrun.WithCallID(ctx, id), map[string]any{"body": "on it"})
		if e.answers == nil {
			e.answers = map[string]string{}
		}
		if err != nil {
			e.answers[id] = "error: " + err.Error()
			continue
		}
		answer, err := json.Marshal(output)
		require.NoError(e.t, err)
		e.answers[id] = string(answer)
	}
	if e.holds {
		if e.detach != nil {
			e.detach(promptrun.ErrDetached)
		}
		select {
		case <-ctx.Done():
			// A caller that detaches leaves the run running, as captain's sandbox does.
			if errors.Is(context.Cause(ctx), promptrun.ErrDetached) {
				return promptrun.Result{}, fmt.Errorf("substrate run %s: %w", e.selection.Options["environment"], promptrun.ErrDetached)
			}
			return promptrun.Result{}, ctx.Err()
		case <-time.After(10 * time.Second):
			return promptrun.Result{}, errors.New("the run was never stopped")
		}
	}
	// The step's PR hook reads its PR through the caller, as gavel's program does.
	status, err := runclient.OverHostCall(func(name string, data json.RawMessage) (json.RawMessage, error) {
		return in.HostCalls[name](context.Background(), data)
	}).Do(context.Background(), "GET", "pr/status?number=7", nil)
	require.NoError(e.t, err)
	e.prStatus, _ = io.ReadAll(status.Body)
	if e.fail != nil {
		return promptrun.Result{}, e.fail
	}
	branch := e.selection.Options["branch"].(string)
	work := e.t.TempDir()
	gitRun(e.t, work, "clone", "-q", in.Repo, ".")
	start := e.selection.Options["ref"].(string)
	if setup := in.Resolved.Spec.Setup; setup != nil && setup.Checkout != nil && setup.Checkout.Worktree != nil && setup.Checkout.Worktree.Branch != "" {
		// A step that continues on a branch works on it, as the sandbox checks it out.
		start = "origin/" + setup.Checkout.Worktree.Branch
	}
	gitRun(e.t, work, "checkout", "-q", "-b", "run", start)
	require.NoError(e.t, os.WriteFile(filepath.Join(work, "fix.txt"), []byte("fixed in "+e.selection.Options["environment"].(string)+"\n"), 0o644))
	gitRun(e.t, work, "add", "fix.txt")
	gitRun(e.t, work, "commit", "-q", "-m", "fix the build")
	gitRun(e.t, work, "push", "-q", in.Repo, "run:refs/heads/"+branch)
	head := gitRun(e.t, work, "rev-parse", "HEAD")
	return promptrun.Result{Passed: true, Response: &api.Response{Text: "done", Workspace: &api.Workspace{
		Worktree: &api.WorktreeState{Repo: in.Repo, Branch: branch, Head: head},
	}}}, nil
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

// hostedRun is a hosted todo's repository on serve, pushed, with one commit, and a runner for its
// steps whose substrate sandbox is env.
type hostedRun struct {
	runner      *SubstrateRunner
	logs        blob.Store
	gitDir      string
	base        string
	todo        uuid.UUID
	org         uuid.UUID
	transcripts []string
}

func newHostedRun(t *testing.T, env *environment) *hostedRun {
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_remote_substrate"}).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	var repo sandbox.Repo
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source) VALUES (?, 'app', 'push') RETURNING id, org_id AS org, source, name`, org).Scan(&repo).Error)
	sources := &sandbox.Sources{DataDir: t.TempDir()}
	gitDir, err := sources.GitDir(t.Context(), repo)
	require.NoError(t, err)
	work := t.TempDir()
	gitRun(t, work, "init", "-q", "-b", "main")
	gitRun(t, work, "commit", "-q", "--allow-empty", "-m", "first")
	gitRun(t, work, "clone", "-q", "--bare", work, gitDir)
	logs := blob.Local(t.TempDir())
	hosted := &hostedRun{logs: logs, gitDir: gitDir, base: gitRun(t, work, "rev-parse", "HEAD"), todo: uuid.New(), org: org}
	hosted.runner = &SubstrateRunner{TodoID: hosted.todo, Runner: agent.Runner{
		Dispatcher: &sandbox.Dispatcher{
			DB: db, Executor: &exitingExecutor{}, Server: "http://gavel.gavel.svc:8080", TokenKey: []byte(strings.Repeat("k", 32)),
			Logs: func(uuid.UUID) blob.Store { return logs }, Limits: sandbox.Limits{Timeout: time.Hour},
		},
		Sources: sources,
		Backend: map[string]any{"envAPI": "env.example:443", "control": "control.example:443", "image": "ghcr.io/flanksource/gavel-runner@sha256:" + strings.Repeat("0", 64)},
		Scope:   tenant.Scope{OrgID: org}, Repo: repo, SHA: hosted.base,
		RunAPI: runAPIFor(t, []byte(strings.Repeat("k", 32))),
		Transcripts: func(_ context.Context, run sandbox.RunRecord, source, name string, data io.Reader) ([]string, error) {
			content, err := io.ReadAll(data)
			require.NoError(t, err)
			hosted.transcripts = append(hosted.transcripts, run.Org.String()+" "+source+"/"+name+" "+string(content))
			return nil, nil
		},
	}}
	api.RegisterSandbox(api.SandboxSubstrate, func(config api.SandboxConfig) (api.Sandbox, error) {
		env.selection = config
		return env, nil
	})
	t.Cleanup(func() { api.RegisterSandbox(api.SandboxSubstrate, substraterun.Substrate) })
	return hosted
}

// step is a hosted step's run, as the lifecycle hands it to a remote runner.
func step() lifecycle.RemoteRun {
	spec := api.Spec{Model: api.Model{Name: "claude-sonnet-5", Provider: api.Anthropic, Mode: api.ModeAgent}, Prompt: api.Prompt{User: "fix the build"}}
	spec.Sandbox = &api.SandboxRef{Mode: api.SandboxOff}
	hooks := lifecycle.RunHooks{Env: map[string]string{"GAVEL_ISSUE_ID": "todo-1"}}
	data, _ := json.Marshal(hooks)
	return lifecycle.RemoteRun{
		Input: promptrun.Input{Resolved: api.ResolvedSpec{Spec: spec}, Config: captainai.Config{Model: spec.Model}, Timeout: time.Minute, HostData: data},
		Hooks: hooks,
	}
}

func TestSubstrateRunnerRunsAHostedStepOnSubstrate(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)

	result, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	assert.Equal(t, "done", result.Response.Text)

	var row struct{ ID uuid.UUID }
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT id FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&row).Error)
	id := row.ID
	record, err := sandbox.LoadRun(t.Context(), hosted.runner.Dispatcher.DB, id)
	require.NoError(t, err)
	assert.Equal(t, "succeeded", record.Status)
	assert.Equal(t, "agent", record.Spec.Kind)
	assert.Equal(t, hosted.base, record.Spec.SHA)

	options := env.selection.Options
	assert.Equal(t, sandbox.JobName(id), options["environment"], "the environment is named as serve's key checks expect")
	assert.Equal(t, hosted.base, options["ref"])
	assert.Equal(t, sandbox.RunBranch(hosted.todo, id), options["branch"])
	assert.Equal(t, []string{"gavel", "runner", "run-task"}, options["command"])
	assert.Equal(t, "env.example:443", options["envAPI"], "the backend's own options stay")
	runEnv := options["env"].(map[string]string)
	assert.NotContains(t, runEnv, "GAVEL_RUN_TOKEN", "the environment holds no token: the caller acts on the run's PR for it")
	assert.NotContains(t, runEnv, "GAVEL_SERVER")
	assert.Equal(t, `{"run":"`+id.String()+`"}`, string(env.prStatus), "the PR call went to serve's run API, as the run")

	assert.Equal(t, hosted.gitDir, env.in.Repo, "the run starts from serve's git directory of the repository")
	assert.Equal(t, &api.SandboxRef{Mode: api.SandboxSubstrate}, env.in.Resolved.Spec.Sandbox)
	assert.Equal(t, []string{hosted.org.String() + " claude/-tmp-captain-run-src/session-1.jsonl " + `{"type":"user"}` + "\n"}, hosted.transcripts)
	stored, err := hosted.logs.Read(t.Context(), "runs/"+id.String()+"/log.txt")
	require.NoError(t, err)
	defer stored.Close()
	data, err := io.ReadAll(stored)
	require.NoError(t, err)
	assert.Equal(t, "the environment's output\n", string(data))

	branch := sandbox.RunBranch(hosted.todo, id)
	assert.Equal(t, result.Response.Workspace.Worktree.Head, gitRun(t, hosted.gitDir, "rev-parse", "refs/heads/"+branch), "the run's branch is the repository's")
}

func TestSubstrateRunnerGivesTheEnvironmentTheVariablesItsCredentialsAreReadWith(t *testing.T) {
	hosted := newHostedRun(t, &environment{t: t})
	recorded := &sandbox.RecordedRun{ID: uuid.New(), Env: sandbox.GitHubCredentialEnv("acme")}

	runEnv := hosted.runner.RunOptions(recorded, hosted.base, "gavel/branch")["env"].(map[string]string)
	assert.Equal(t, "github.com/acme/*", runEnv["GOPRIVATE"])
	assert.Equal(t, "Authorization: "+substrate.Placeholder, runEnv["GIT_CONFIG_VALUE_0"])
	assert.Equal(t, "off", runEnv["GAVEL_DB"], "the run's own variables stay")
}

func TestSubstrateRunnerCleansUpAfterTakeoverSetupFails(t *testing.T) {
	env := &environment{t: t, holds: true}
	hosted := newHostedRun(t, env)
	ctx, detach := context.WithCancelCause(t.Context())
	env.detach = detach
	_, err := hosted.runner.Run(ctx, step())
	require.ErrorIs(t, err, promptrun.ErrDetached)
	id := onlyRun(t, hosted).ID
	hosted.runner.TakeOver = id
	hosted.runner.Repo.Source = "unsupported"
	_, err = hosted.runner.Run(t.Context(), step())
	require.ErrorContains(t, err, "unsupported")
	assert.Equal(t, []uuid.UUID{id}, hosted.runner.Dispatcher.Executor.(*exitingExecutor).deleted)
	assert.Equal(t, "failed", onlyRun(t, hosted).Status)
}

func TestSubstrateRunnerRestoresTheBranchItContinuedOn(t *testing.T) {
	env := &environment{t: t, holds: true}
	hosted := newHostedRun(t, env)
	branch := sandbox.RunBranch(hosted.todo, uuid.New())
	gitRun(t, hosted.gitDir, "branch", branch, hosted.base)
	ctx, detach := context.WithCancelCause(t.Context())
	env.detach = detach
	_, err := hosted.runner.Run(ctx, continuing(branch))
	require.ErrorIs(t, err, promptrun.ErrDetached)
	hosted.runner.TakeOver = onlyRun(t, hosted).ID
	env.holds = false
	result, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	assert.Equal(t, branch, result.Response.Workspace.Worktree.Branch)
	assert.Equal(t, result.Response.Workspace.Worktree.Head, gitRun(t, hosted.gitDir, "rev-parse", branch))
}

// continuing is a hosted step that continues on branch, a run branch of the todo's.
func continuing(branch string) lifecycle.RemoteRun {
	run := step()
	run.Input.Resolved.Spec.Setup = &shell.Setup{Checkout: &shell.Checkout{
		Mode: shell.CheckoutLocal, Worktree: &shell.Worktree{Mode: shell.WorktreeBranch, Branch: branch},
	}}
	return run
}

// A step that continues on the todo's previous run's branch brings its commits back on that branch,
// which moves forward, rather than on a branch of its own.
func TestSubstrateRunnerContinuesOnTheTodosRunBranch(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	first, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	previous := first.Response.Workspace.Worktree

	result, err := hosted.runner.Run(t.Context(), continuing(previous.Branch))
	require.NoError(t, err)
	assert.Equal(t, previous.Branch, env.selection.Options["branch"], "the run's commits come back on the branch it continued on")
	head := result.Response.Workspace.Worktree.Head
	assert.Equal(t, head, gitRun(t, hosted.gitDir, "rev-parse", "refs/heads/"+previous.Branch), "the branch moved to the run's head")
	assert.Equal(t, previous.Head, gitRun(t, hosted.gitDir, "rev-parse", head+"^"), "on top of the previous run's commits")
	assert.Equal(t, previous.Branch, gitRun(t, hosted.gitDir, "for-each-ref", "--format=%(refname:short)", "refs/heads/gavel/"),
		"the run made no branch of its own")
}

// onGitHub makes hosted's repository a GitHub repository that serve mirrors, and returns GitHub's
// repository.
func onGitHub(t *testing.T, hosted *hostedRun) string {
	t.Helper()
	remotes := t.TempDir()
	remote := filepath.Join(remotes, "acme", "app.git")
	gitRun(t, t.TempDir(), "clone", "-q", "--bare", hosted.gitDir, remote)
	repo := &hosted.runner.Repo
	repo.Source, repo.Name, repo.GitHubRepoID, repo.InstallationID = "github", "acme/app", 42, 7
	hosted.runner.Sources.GitHubURL = "file://" + remotes
	hosted.runner.Sources.Token = func(context.Context, int64) (string, error) { return "installation-token", nil }
	return remote
}

// On GitHub, the branch a step continues on moves forward to the run's head.
func TestSubstrateRunnerMovesTheBranchItContinuedOnForwardOnGitHub(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	remote := onGitHub(t, hosted)
	first, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	previous := first.Response.Workspace.Worktree
	require.Equal(t, previous.Head, gitRun(t, remote, "rev-parse", "refs/heads/"+previous.Branch), "the first run's branch is on GitHub")

	result, err := hosted.runner.Run(t.Context(), continuing(previous.Branch))
	require.NoError(t, err)
	assert.Equal(t, result.Response.Workspace.Worktree.Head, gitRun(t, remote, "rev-parse", "refs/heads/"+previous.Branch),
		"the branch moved forward on GitHub")
}

// planning is run as a plan-mode step, which proposes rather than edits.
func planning(run lifecycle.RemoteRun) lifecycle.RemoteRun {
	run.Input.Resolved.Spec.Permissions.Mode = api.PermissionPlan
	return run
}

// A plan-mode step's run may edit its workspace, unenforced, inside its environment; what it
// commits is discarded: a pushed repository keeps no branch of it.
func TestSubstrateRunnerDiscardsWhatAPlanningStepCommits(t *testing.T) {
	hosted := newHostedRun(t, &environment{t: t})

	result, err := hosted.runner.Run(t.Context(), planning(step()))
	require.NoError(t, err)
	assert.Nil(t, result.Response.Workspace.Worktree, "the run left no worktree to continue on")
	assert.Empty(t, gitRun(t, hosted.gitDir, "for-each-ref", "refs/heads/gavel/"), "the repository keeps no branch of the run")
}

// On GitHub, a plan-mode step's commits are never published.
func TestSubstrateRunnerPublishesNothingAPlanningStepCommitsOnGitHub(t *testing.T) {
	hosted := newHostedRun(t, &environment{t: t})
	remote := onGitHub(t, hosted)

	_, err := hosted.runner.Run(t.Context(), planning(step()))
	require.NoError(t, err)
	assert.Empty(t, gitRun(t, remote, "for-each-ref", "refs/heads/gavel/"), "GitHub has no branch of the run")
}

// A plan-mode step continuing on the todo's run branch leaves that branch where it was.
func TestSubstrateRunnerLeavesTheBranchAPlanningStepContinuesOnAsItWas(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	first, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	previous := first.Response.Workspace.Worktree

	_, err = hosted.runner.Run(t.Context(), planning(continuing(previous.Branch)))
	require.NoError(t, err)
	assert.NotEqual(t, previous.Branch, env.selection.Options["branch"], "the run's commits come back on a branch of its own")
	assert.Equal(t, previous.Head, gitRun(t, hosted.gitDir, "rev-parse", "refs/heads/"+previous.Branch))
	assert.Equal(t, previous.Branch, gitRun(t, hosted.gitDir, "for-each-ref", "--format=%(refname:short)", "refs/heads/gavel/"), "the repository keeps no branch of the run")
}

func TestSubstrateRunnerRefusesToContinueOnABranchThatIsGone(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	gone := sandbox.RunBranch(hosted.todo, uuid.New())

	_, err := hosted.runner.Run(t.Context(), continuing(gone))
	require.EqualError(t, err, "branch "+gone+" of app is gone, so a run can't continue on it: run the todo on a new branch")
	assert.Empty(t, env.in.Repo, "the run never started")
}

func TestSubstrateRunnerCreatesTheRunsEnvironmentFromItsOrganizationsTemplate(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	server := substratetest.Start(t)
	server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
	client, err := substrate.Dial(server.Options())
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	templates := &sandbox.OrgTemplates{DB: hosted.runner.Dispatcher.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner"}
	hosted.runner.Dispatcher.Templates = templates
	hosted.runner.Backend["template"] = "gavel-runner"
	want, err := templates.Resolve(t.Context(), hosted.org)
	require.NoError(t, err)

	_, err = hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	assert.Equal(t, want.Name, env.selection.Options["template"], "the organization's template replaces the backend's")
	assert.Equal(t, "gavel-runner", hosted.runner.Backend["template"], "the backend shared by every run keeps its own")
}

// budgetedRun is a hosted run whose organization's runs come from its own template and are
// admitted within its budgets, with a model cost budget of 5 USD this month.
func budgetedRun(t *testing.T, env *environment) *hostedRun {
	t.Helper()
	hosted := newHostedRun(t, env)
	server := substratetest.Start(t)
	server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
	client, err := substrate.Dial(server.Options())
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	d := hosted.runner.Dispatcher
	d.Templates = &sandbox.OrgTemplates{DB: d.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner"}
	d.Admission = &sandbox.Admission{Budgets: budget.Store{DB: d.DB}, RunLifetime: d.RunLifetime(), Wait: time.Minute, Recheck: time.Minute}
	_, err = d.Admission.Budgets.Set(t.Context(), hosted.org, nil, budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 5, Window: "now/M"})
	require.NoError(t, err)
	return hosted
}

func TestSubstrateRunnerCapsARunsSpendAtWhatItsModelCostBudgetLeaves(t *testing.T) {
	env := &environment{t: t}
	hosted := budgetedRun(t, env)

	run := step()
	_, err := hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, 5.0, env.in.Resolved.Spec.Budget.Cost, "a run's spend stops at what the organization's budget leaves")

	run = step()
	run.Input.Resolved.Spec.Budget.Cost = 2
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, 2.0, env.in.Resolved.Spec.Budget.Cost, "a step's own lower ceiling stays")
}

func TestSubstrateRunnerCapsTheSpendOfARunOnTheUsersOwnKeyToo(t *testing.T) {
	env := &environment{t: t}
	hosted := budgetedRun(t, env)
	withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", modelkeys.ModelSettings{})
	dispatcher := hosted.runner.Dispatcher
	user := uuid.New()
	require.NoError(t, dispatcher.DB.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	_, err := dispatcher.Keys.SetPersonal(t.Context(), user, "claude-code-oauth-token", "sk-ant-oat01-remote-test-9876")
	require.NoError(t, err)
	hosted.runner.Scope.UserID = &user

	_, err = hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	assert.Equal(t, 5.0, env.in.Resolved.Spec.Budget.Cost, "the organization's budget counts the calls on Ada's own key")
}

func TestSubstrateRunnerHoldsARunToTheSessionLimitsOfItsKeysTheLowerCapWinning(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", modelkeys.ModelSettings{})
	keys := hosted.runner.Dispatcher.Keys
	team, ok, err := keys.InUseOf(t.Context(), hosted.org, "anthropic")
	require.NoError(t, err)
	require.True(t, ok)
	_, err = keys.SetSessionLimits(t.Context(), hosted.org, team.ID, modelkeys.SessionLimits{Cost: 5, MaxTurns: 40, MaxTokens: 8000, RequestTimeout: "2m"})
	require.NoError(t, err)

	run := step()
	run.Input.Resolved.Spec.Budget = api.Budget{Cost: 2, MaxTurns: 90, Timeout: "20m", RequestTimeout: "5m"}
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, api.Budget{Cost: 2, MaxTurns: 40, MaxTokens: 8000, Timeout: "20m", RequestTimeout: "2m"}, env.in.Resolved.Spec.Budget,
		"the step's lower cost stays; the key lowers its turns and request timeout and caps its tokens a call")
}

func TestSubstrateRunnerStopsARunOnceItsModelCostBudgetIsUsedUp(t *testing.T) {
	env := &environment{t: t, holds: true}
	hosted := budgetedRun(t, env)
	db := hosted.runner.Dispatcher.DB
	keep := hosted.runner.Transcripts
	// Ingesting the run's transcript files the model call that uses the budget up.
	hosted.runner.Transcripts = func(ctx context.Context, run sandbox.RunRecord, source, name string, data io.Reader) ([]string, error) {
		session, turn := uuid.New(), uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
		require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, run.Org).Error)
		require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
		require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, input_cost, created_at)
			VALUES (?, ?, 0, 'claude-sonnet', 'USD', 1000, 6, now())`, uuid.New(), turn).Error)
		return keep(ctx, run, source, name, data)
	}

	_, err := hosted.runner.Run(t.Context(), step())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "budget used up: this organization has used $6.00 of its $5.00 model cost budget")
	var row struct{ Status, StatusMessage string }
	require.NoError(t, db.Raw(`SELECT status, status_message FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&row).Error)
	assert.Equal(t, "cancelled", row.Status)
	assert.Contains(t, row.StatusMessage, "stopped: budget used up")
}

// A serve that shuts down detaches from its runs, which run on in their environments for the serve
// after it to take over: their sandbox runs stay running.
func TestSubstrateRunnerLeavesARunItsCallerDetachesFromRunning(t *testing.T) {
	env := &environment{t: t, holds: true}
	hosted := newHostedRun(t, env)
	ctx, detach := context.WithCancelCause(t.Context())
	env.detach = detach

	_, err := hosted.runner.Run(ctx, step())
	require.ErrorIs(t, err, promptrun.ErrDetached)
	var row struct {
		Status, StatusMessage string
		FinishedAt            *time.Time
	}
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT status, status_message, finished_at FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&row).Error)
	assert.Equal(t, "running", row.Status, "the run runs on in its environment")
	assert.Empty(t, row.StatusMessage)
	assert.Nil(t, row.FinishedAt)
}

// The serve that takes a run over answers again, in order, the calls of every message this one
// handled, so a detaching serve records how many it handled.
func TestSubstrateRunnerRecordsHowManyOfARunsMessagesItHandledWhenItDetaches(t *testing.T) {
	env := &environment{t: t, holds: true, relays: 5}
	hosted := newHostedRun(t, env)
	ctx, detach := context.WithCancelCause(t.Context())
	env.detach = detach

	_, err := hosted.runner.Run(ctx, step())
	require.ErrorIs(t, err, promptrun.ErrDetached)
	var relayed int
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT relayed_messages FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&relayed).Error)
	assert.Equal(t, 5, relayed)
}

// A serve that starts after one that detached from a run takes the run over where it runs, from
// where it reported it lives, and finishes it as the run it is: one sandbox run, its branch
// published.
func TestSubstrateRunnerTakesOverARunAnEarlierServeDetachedFrom(t *testing.T) {
	env := &environment{t: t, holds: true, relays: 5}
	hosted := newHostedRun(t, env)
	withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", modelkeys.ModelSettings{})
	keys := hosted.runner.Dispatcher.Keys
	original, ok, err := keys.InUseOf(t.Context(), hosted.org, "anthropic")
	require.NoError(t, err)
	require.True(t, ok)
	_, err = keys.SetSessionLimits(t.Context(), hosted.org, original.ID, modelkeys.SessionLimits{MaxTurns: 7})
	require.NoError(t, err)
	ctx, detach := context.WithCancelCause(t.Context())
	env.detach = detach
	_, err = hosted.runner.Run(ctx, step())
	require.ErrorIs(t, err, promptrun.ErrDetached)
	detached := onlyRun(t, hosted)
	_, err = keys.Add(t.Context(), hosted.org, nil, modelkeys.NewKey{Name: "Replacement", Kind: "anthropic-api-key", Value: "sk-ant-api03-remote-research", InUse: true})
	require.NoError(t, err)

	env.holds, env.relays = false, 0
	hosted.runner.TakeOver = detached.ID
	result, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)

	assert.Equal(t, "done", result.Response.Text)
	assert.JSONEq(t, `{"environment":"`+sandbox.JobName(detached.ID)+`","process":"p-1"}`, string(env.in.TakeOver), "the run is taken over where it reported it lives")
	assert.EqualValues(t, 7, env.in.Resolved.Spec.Budget.MaxTurns)
	assert.Equal(t, 5, env.in.Seen, "the messages the serve before handled are replayed")
	var runs int
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT count(*) FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&runs).Error)
	assert.Equal(t, 1, runs, "the run taken over is the run, not another")
	record := onlyRun(t, hosted)
	assert.Equal(t, detached.ID, record.ID)
	assert.Equal(t, "succeeded", record.Status)
	assert.Equal(t, sandbox.RunBranch(hosted.todo, detached.ID), env.selection.Options["branch"])
	published := gitRun(t, hosted.gitDir, "rev-parse", sandbox.RunBranch(hosted.todo, detached.ID))
	assert.NotEmpty(t, published, "its branch is published")
}

// A call the serve before answered is answered again, as a run taken over replays it, with what it
// was answered then, its output or its error, and the caller's tool isn't called again.
func TestSubstrateRunnerAnswersACallTheServeBeforeAnsweredAsItWas(t *testing.T) {
	env := &environment{t: t, holds: true, relays: 2, calls: []string{"call-1", "call-2"}}
	hosted := newHostedRun(t, env)
	comments := 0
	run := step()
	run.Input.Config.Tools = []api.ToolDefinition{{Name: "todo_comment", DefaultPermission: api.ToolPolicyAllow, Handler: func(context.Context, map[string]any) (any, error) {
		comments++
		if comments == 2 {
			return nil, errors.New("the todo is locked")
		}
		return map[string]any{"comment": comments}, nil
	}}}
	ctx, detach := context.WithCancelCause(t.Context())
	env.detach = detach
	_, err := hosted.runner.Run(ctx, run)
	require.ErrorIs(t, err, promptrun.ErrDetached)
	assert.Equal(t, map[string]string{"call-1": `{"comment":1}`, "call-2": "error: the todo is locked"}, env.answers)

	env.holds, env.relays, env.answers = false, 0, nil
	env.calls = []string{"call-1", "call-2", "call-3"}
	hosted.runner.TakeOver = onlyRun(t, hosted).ID
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"call-1": `{"comment":1}`, "call-2": "error: the todo is locked", "call-3": `{"comment":3}`}, env.answers,
		"the calls answered before are answered as they were, and a call made since is answered")
	assert.Equal(t, 3, comments, "the tool is called once per call")
}

// A run whose sandbox run is gone or finished can't be taken over.
func TestSubstrateRunnerRefusesToTakeOverARunThatIsNotRunning(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	_, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	finished := onlyRun(t, hosted)

	hosted.runner.TakeOver = finished.ID
	_, err = hosted.runner.Run(t.Context(), step())
	require.EqualError(t, err, "take over sandbox run "+finished.ID.String()+": it is succeeded, so it no longer runs")
}

// spendOn files a call of org's to model costing usd with tokens input tokens, now, as ingesting
// a transcript does.
func spendOn(t *testing.T, db *gorm.DB, org uuid.UUID, model string, usd float64, tokens int64) {
	t.Helper()
	session, turn := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, org).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, 0, 'ended')`, turn, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, input_cost, created_at)
		VALUES (?, ?, 0, ?, 'USD', ?, ?, now())`, uuid.New(), turn, model, tokens, usd).Error)
}

// onlyRun is the one sandbox run hosted's organization has.
func onlyRun(t *testing.T, hosted *hostedRun) sandbox.RunRecord {
	t.Helper()
	var row struct{ ID uuid.UUID }
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT id FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&row).Error)
	record, err := sandbox.LoadRun(t.Context(), hosted.runner.Dispatcher.DB, row.ID)
	require.NoError(t, err)
	return record
}

func TestSubstrateRunnerRecordsTheModelsItsStepAsksFor(t *testing.T) {
	hosted := newHostedRun(t, &environment{t: t})
	run := step()
	run.Input.Resolved.Spec.Model.Name = "sonnet"

	_, err := hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	record := onlyRun(t, hosted)
	require.Len(t, record.Spec.Models, 2, "as the spec names it, and as captain resolves it: %v", record.Spec.Models)
	assert.Equal(t, "sonnet", record.Spec.Models[0])
	assert.True(t, strings.HasPrefix(record.Spec.Models[1], "claude-sonnet-"), record.Spec.Models[1])
}

func TestSubstrateRunnerRecordsTheProviderOfItsStepsModel(t *testing.T) {
	hosted := newHostedRun(t, &environment{t: t})
	_, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	assert.Equal(t, "anthropic", onlyRun(t, hosted).Spec.Provider)

	hosted = newHostedRun(t, &environment{t: t})
	run := step()
	run.Input.Resolved.Spec.Model = api.Model{Name: "gpt-5.5", Mode: api.ModeAgent}
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, "openai", onlyRun(t, hosted).Spec.Provider, "derived from the model's name when the spec names no provider")

	hosted = newHostedRun(t, &environment{t: t})
	run = step()
	run.Input.Resolved.Spec.Model = api.Model{Name: modelkeys.OpenRouterModelPrefix + "qwen/qwen3-coder", Provider: api.Anthropic, Mode: api.ModeAgent}
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, "openrouter", onlyRun(t, hosted).Spec.Provider, "an OpenRouter model runs on Claude's transport but calls OpenRouter")
}

func TestSubstrateRunnerRunsAnAPIModeStepOnTheKeyOfAProviderCaptainCallsOnlyThroughItsAPI(t *testing.T) {
	for _, test := range []struct{ model, kind, value, provider string }{
		{"gemini-3.5-flash", "google-api-key", "AIzaSy-remote-test-WXYZ", "google"},
		{"deepseek-v4-flash", "deepseek-api-key", "sk-remote-test-WXYZ", "deepseek"},
		{"jev-latest", "typesafe-api-key", "remote-test-WXYZ", "jev"},
	} {
		t.Run(test.provider, func(t *testing.T) {
			env := &environment{t: t}
			hosted := newHostedRun(t, env)
			withModelKey(t, hosted, test.kind, test.value, modelkeys.ModelSettings{})
			run := step()
			run.Input.Resolved.Spec.Model = api.Model{Name: test.model, Mode: api.ModeAPI}
			_, err := hosted.runner.Run(t.Context(), run)
			require.NoError(t, err)

			assert.Equal(t, test.model, env.in.Resolved.Spec.Model.Name)
			record := onlyRun(t, hosted)
			assert.Equal(t, test.provider, record.Spec.Provider)
			assert.Equal(t, []string{test.model}, record.Spec.Models)
		})
	}
}

// withModelKey gives hosted's organization a key of kind with value, which its runs use, narrowed
// to settings, and its dispatcher per-run credential URIs, as --sandbox substrate does.
func withModelKey(t *testing.T, hosted *hostedRun, kind, value string, settings modelkeys.ModelSettings) {
	t.Helper()
	previous := secret.KMSConnection
	secret.KMSConnection = modelkeys.KeeperConnection([]byte(strings.Repeat("s", 32)))
	secret.InvalidateKeeper()
	t.Cleanup(func() { secret.KMSConnection = previous; secret.InvalidateKeeper() })
	dispatcher := hosted.runner.Dispatcher
	dispatcher.Keys = modelkeys.Store{DB: dispatcher.DB}
	dispatcher.CredentialURI = func(run uuid.UUID, provider string) string {
		return "ate-secret://gavel/beta/" + run.String() + "/" + provider
	}
	key, err := dispatcher.Keys.Add(t.Context(), hosted.org, nil, modelkeys.NewKey{Name: kind, Kind: kind, Value: value, InUse: true})
	require.NoError(t, err)
	_, err = dispatcher.Keys.SetModels(t.Context(), hosted.org, key.ID, settings)
	require.NoError(t, err)
}

func TestSubstrateRunnerRunsAStepOnItsKeysDefaultInPlaceOfAModelOrEffortTheKeyDoesntEnableOrNone(t *testing.T) {
	narrowed := modelkeys.ModelSettings{
		Models:       []modelkeys.EnabledModel{{Model: "claude-opus-5-5", Efforts: []string{"high"}}, {Model: "claude-haiku-5-5"}},
		DefaultModel: "claude-haiku-5-5", DefaultEffort: "medium",
	}
	for name, test := range map[string]struct {
		asked         api.Model
		model, effort string
		requested     string
	}{
		"a model it doesn't enable": {api.Model{Name: "claude-sonnet-5-5", Effort: "max", Mode: api.ModeAgent},
			"claude-haiku-5-5", "max", "claude-sonnet-5-5 at max effort"},
		"an effort it doesn't enable for the model": {api.Model{Name: "claude-opus-5-5", Effort: "max", Mode: api.ModeAgent},
			"claude-opus-5-5", "high", "claude-opus-5-5 at max effort"},
		"what it enables": {api.Model{Name: "claude-opus-5-5", Effort: "high", Mode: api.ModeAgent},
			"claude-opus-5-5", "high", ""},
		"no effort, which runs at its default": {api.Model{Name: "claude-haiku-5-5", Mode: api.ModeAgent},
			"claude-haiku-5-5", "medium", ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := &environment{t: t}
			hosted := newHostedRun(t, env)
			withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", narrowed)
			run := step()
			run.Input.Resolved.Spec.Model = test.asked
			_, err := hosted.runner.Run(t.Context(), run)
			require.NoError(t, err)

			ran := env.in.Resolved.Spec.Model
			assert.Equal(t, test.model, ran.Name)
			assert.Equal(t, test.effort, string(ran.Effort))
			record := onlyRun(t, hosted)
			assert.Equal(t, test.requested, record.Spec.Requested, "the run says what its step asked for when it runs on something else")
			assert.Contains(t, record.Spec.Models, test.model, "budgets count the model it runs on")
		})
	}
}

func TestSubstrateRunnerRunsAStepOnTheUsersOwnKeyAsAskedWhateverTheOrganizationsKeyEnables(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", modelkeys.ModelSettings{
		Models: []modelkeys.EnabledModel{{Model: "claude-haiku-5-5"}}, DefaultModel: "claude-haiku-5-5",
	})
	dispatcher := hosted.runner.Dispatcher
	user := uuid.New()
	require.NoError(t, dispatcher.DB.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	_, err := dispatcher.Keys.SetPersonal(t.Context(), user, "claude-code-oauth-token", "sk-ant-oat01-remote-test-9876")
	require.NoError(t, err)
	hosted.runner.Scope.UserID = &user

	run := step()
	run.Input.Resolved.Spec.Model = api.Model{Name: "claude-sonnet-5-5", Effort: "max", Mode: api.ModeAgent}
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, "claude-sonnet-5-5", env.in.Resolved.Spec.Model.Name, "her own Claude subscription, which the organization's key doesn't govern")
	assert.Empty(t, onlyRun(t, hosted).Spec.Requested)
}

func TestSubstrateRunnerRunsAStepOnTheKeyItsLastPresetNamingOneNamesOverTheUsersOwn(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", modelkeys.ModelSettings{})
	dispatcher := hosted.runner.Dispatcher
	research, err := dispatcher.Keys.Add(t.Context(), hosted.org, nil, modelkeys.NewKey{Name: "Research", Kind: "anthropic-api-key", Value: "sk-ant-api03-remote-research"})
	require.NoError(t, err)
	_, err = dispatcher.Keys.SetModels(t.Context(), hosted.org, research.ID, modelkeys.ModelSettings{
		Models: []modelkeys.EnabledModel{{Model: "claude-haiku-5-5"}}, DefaultModel: "claude-haiku-5-5",
	})
	require.NoError(t, err)
	review, err := dispatcher.Keys.Add(t.Context(), hosted.org, nil, modelkeys.NewKey{Name: "Review", Kind: "anthropic-api-key", Value: "sk-ant-api03-remote-review"})
	require.NoError(t, err)
	require.NoError(t, dispatcher.Keys.SetPresetKeys(t.Context(), hosted.org, "preset:db:review", map[string]uuid.UUID{"anthropic": review.ID}))
	require.NoError(t, dispatcher.Keys.SetPresetKeys(t.Context(), hosted.org, "preset:db:research", map[string]uuid.UUID{"anthropic": research.ID}))
	user := uuid.New()
	require.NoError(t, dispatcher.DB.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	_, err = dispatcher.Keys.SetPersonal(t.Context(), user, "claude-code-oauth-token", "sk-ant-oat01-remote-test-9876")
	require.NoError(t, err)
	hosted.runner.Scope.UserID = &user

	run := step()
	run.Input.Resolved.Spec.Model = api.Model{Name: "claude-sonnet-5-5", Mode: api.ModeAgent}
	run.Input.RuntimePresets = &runtimeprofiles.PresetResolution{Presets: []runtimeprofiles.Preset{{ID: "preset:db:review"}, {ID: "preset:db:research"}}}
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, "claude-haiku-5-5", env.in.Resolved.Spec.Model.Name, "the Research key's default, which it runs on in place of what it doesn't enable")
	record := onlyRun(t, hosted)
	assert.Equal(t, map[string]uuid.UUID{"anthropic": research.ID}, record.Spec.PresetKeys)
	value, err := dispatcher.Keys.RunValue(t.Context(), hosted.org, record.ID, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, "sk-ant-api03-remote-research", value, "the key the later preset names, not Ada's own")
}

func TestSubstrateRunnerRunsAStepWithTheFallbacksItsOrganizationsKeysEnable(t *testing.T) {
	asked := api.Model{Name: "claude-haiku-5-5", Mode: api.ModeAgent, Fallbacks: api.ModelList{
		{Name: "claude-sonnet-5-5"}, {Name: "agent:claude-opus-5-5:max"}, {Name: "api:gpt-5.5:high"},
	}}
	narrowed := modelkeys.ModelSettings{
		Models:       []modelkeys.EnabledModel{{Model: "claude-opus-5-5", Efforts: []string{"high"}}, {Model: "claude-haiku-5-5"}},
		DefaultModel: "claude-haiku-5-5",
	}
	fallbacks := func(model api.Model) (names []string) {
		for _, fallback := range model.Fallbacks {
			names = append(names, fallback.Name+":"+string(fallback.Effort))
		}
		return names
	}

	t.Run("with a key of each provider", func(t *testing.T) {
		env := &environment{t: t}
		hosted := newHostedRun(t, env)
		withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", narrowed)
		withModelKey(t, hosted, "openai-api-key", "sk-proj-remote-test-WXYZ", modelkeys.ModelSettings{})
		run := step()
		run.Input.Resolved.Spec.Model = asked
		_, err := hosted.runner.Run(t.Context(), run)
		require.NoError(t, err)

		assert.Equal(t, []string{"claude-opus-5-5:high", "gpt-5.5:high"}, fallbacks(env.in.Resolved.Spec.Model),
			"a fallback runs at an effort its key enables")
		record := onlyRun(t, hosted)
		assert.Equal(t, []string{"openai"}, record.Spec.FallbackProviders, "the run is given OpenAI's key for its fallback")
		assert.Equal(t, []string{"claude-sonnet-5-5"}, record.Spec.DroppedFallbacks, "Anthropic's key doesn't enable it")
	})

	t.Run("without a key of a fallback's provider", func(t *testing.T) {
		env := &environment{t: t}
		hosted := newHostedRun(t, env)
		withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", narrowed)
		run := step()
		run.Input.Resolved.Spec.Model = asked
		_, err := hosted.runner.Run(t.Context(), run)
		require.NoError(t, err)

		assert.Equal(t, []string{"claude-opus-5-5:high"}, fallbacks(env.in.Resolved.Spec.Model))
		record := onlyRun(t, hosted)
		assert.Empty(t, record.Spec.FallbackProviders)
		assert.Equal(t, []string{"claude-sonnet-5-5", "gpt-5.5"}, record.Spec.DroppedFallbacks)
	})

	t.Run("named after the step's model", func(t *testing.T) {
		env := &environment{t: t}
		hosted := newHostedRun(t, env)
		withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", narrowed)
		run := step()
		run.Input.Resolved.Spec.Model = api.Model{Name: "agent:claude-haiku-5-5,claude-sonnet-5-5,agent:claude-opus-5-5:high"}
		_, err := hosted.runner.Run(t.Context(), run)
		require.NoError(t, err)

		ran := env.in.Resolved.Spec.Model
		assert.Equal(t, "claude-haiku-5-5", ran.Name)
		assert.Equal(t, []string{"claude-opus-5-5:high"}, fallbacks(ran))
		assert.Equal(t, []string{"claude-sonnet-5-5"}, onlyRun(t, hosted).Spec.DroppedFallbacks)
	})
}

func TestSubstrateRunnerCapsARunsSpendAtWhatTheBudgetOfAFallbackLeaves(t *testing.T) {
	env := &environment{t: t}
	hosted := budgetedRun(t, env)
	withModelKey(t, hosted, "anthropic-api-key", "sk-ant-api03-remote-test-WXYZ", modelkeys.ModelSettings{})
	withModelKey(t, hosted, "openai-api-key", "sk-proj-remote-test-WXYZ", modelkeys.ModelSettings{})
	_, err := hosted.runner.Dispatcher.Admission.Budgets.Set(t.Context(), hosted.org, nil,
		budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 1, Window: "now/M", Model: "gpt-5*"})
	require.NoError(t, err)

	run := step()
	run.Input.Resolved.Spec.Model = api.Model{Name: "claude-opus-5-5", Mode: api.ModeAgent, Fallbacks: api.ModelList{{Name: "api:gpt-5.5"}}}
	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	assert.Equal(t, 1.0, env.in.Resolved.Spec.Budget.Cost, "its fallback's budget leaves less than the organization's $5")
}

func TestSubstrateRunnerRefusesAStepWhoseModelNamesNoProvider(t *testing.T) {
	hosted := newHostedRun(t, &environment{t: t})
	run := step()
	run.Input.Resolved.Spec.Model = api.Model{Name: "mystery-model", Mode: api.ModeAgent}

	_, err := hosted.runner.Run(t.Context(), run)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `the step's model "mystery-model" is no provider's gavel knows, so it can't tell which model key the run needs: `)
	var runs int64
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT count(*) FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&runs).Error)
	assert.Zero(t, runs)
}

func TestSubstrateRunnerRefusesAStepWhoseModelsBudgetIsUsedUp(t *testing.T) {
	env := &environment{t: t}
	hosted := budgetedRun(t, env)
	db := hosted.runner.Dispatcher.DB
	spendOn(t, db, hosted.org, "claude-sonnet-5", 0, 200)
	_, err := hosted.runner.Dispatcher.Admission.Budgets.Set(t.Context(), hosted.org, nil,
		budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 100, Window: "now/M", Model: "claude-sonnet-*"})
	require.NoError(t, err)

	_, err = hosted.runner.Run(t.Context(), step())
	require.ErrorIs(t, err, sandbox.ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "this organization has used 200 tokens of its 100 tokens budget for claude-sonnet-* since ")
	assert.Contains(t, err.Error(), "which counts claude-sonnet-5")
	assert.Nil(t, env.in.OnTranscript, "the step never started")
}

func TestSubstrateRunnerStopsARunOnceItCallsAModelWhoseBudgetIsUsedUp(t *testing.T) {
	env := &environment{t: t, holds: true}
	hosted := budgetedRun(t, env)
	db := hosted.runner.Dispatcher.DB
	_, err := hosted.runner.Dispatcher.Admission.Budgets.Set(t.Context(), hosted.org, nil,
		budget.Budget{Resource: budget.Tokens, Kind: budget.Cumulative, Amount: 100, Window: "now/M", Model: "claude-opus-*"})
	require.NoError(t, err)
	// The step asks for Sonnet, but its transcript shows a call to Opus that uses Opus's budget up.
	hosted.runner.Transcripts = func(_ context.Context, run sandbox.RunRecord, _, _ string, _ io.Reader) ([]string, error) {
		spendOn(t, db, run.Org, "claude-opus-4-1", 0, 200)
		return []string{"claude-opus-4-1"}, nil
	}

	_, err = hosted.runner.Run(t.Context(), step())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "budget used up: this organization has used 200 tokens of its 100 tokens budget for claude-opus-*")
	assert.Contains(t, err.Error(), "which counts claude-opus-4-1")
}

func TestSubstrateRunnerCapsARunsSpendAtWhatItsModelsCostBudgetLeaves(t *testing.T) {
	env := &environment{t: t}
	hosted := budgetedRun(t, env)
	_, err := hosted.runner.Dispatcher.Admission.Budgets.Set(t.Context(), hosted.org, nil,
		budget.Budget{Resource: budget.USD, Kind: budget.Cumulative, Amount: 1.5, Window: "now/M", Model: "claude-sonnet-*"})
	require.NoError(t, err)

	_, err = hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	assert.Equal(t, 1.5, env.in.Resolved.Spec.Budget.Cost, "less than the organization's $5 leaves")
}

func TestSubstrateRunnerBoundsARunByTheDispatchersTimeout(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	hosted.runner.Dispatcher.Limits.Timeout = 10 * time.Minute
	run := step()
	run.Input.Timeout = 30 * time.Minute

	_, err := hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	require.False(t, env.deadline.IsZero(), "the run has a deadline")
	assert.LessOrEqual(t, time.Until(env.deadline), 10*time.Minute, "the run ends within the dispatcher's timeout, not its step's longer budget")
	assert.Equal(t, hosted.runner.Dispatcher.RunLifetime().String(), env.selection.Options["maxLifetime"], "its environment outlives it")
}

func TestSubstrateRunnerRecordsAFailedRun(t *testing.T) {
	env := &environment{t: t, fail: errors.New("the agent gave up")}
	hosted := newHostedRun(t, env)

	_, err := hosted.runner.Run(t.Context(), step())
	require.EqualError(t, err, "the agent gave up")
	var status string
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT status FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&status).Error)
	assert.Equal(t, "failed", status)
}

func TestSubstrateRunnerRecordsWhatHappensToTheRunsEnvironment(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)

	_, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	var events []struct{ ID, Source, Kind, Message, Data string }
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT run.id, e.source, e.kind, e.message, e.data::text AS data
		FROM sandbox_run_events AS e JOIN sandbox_runs AS run ON run.id = e.run_id
		WHERE run.org_id = ? AND e.data IS NOT NULL ORDER BY e.id`, hosted.org).Scan(&events).Error)
	require.Len(t, events, 2)
	environment := sandbox.JobName(uuid.MustParse(events[0].ID))
	assert.Equal(t, []string{"gavel", "created", "created environment " + environment}, []string{events[0].Source, events[0].Kind, events[0].Message})
	assert.JSONEq(t, `{"environment":"`+environment+`"}`, events[0].Data)
	assert.Equal(t, []string{"gavel", "attached", "the run's process started"}, []string{events[1].Source, events[1].Kind, events[1].Message})
	assert.JSONEq(t, `{"environment":"`+environment+`","process":"p-1"}`, events[1].Data, "where the run lives, which a serve after this one takes it over from")
}

// runAPIFor stands in for serve's run API: it answers a run's PR status with the run its token is
// for.
func runAPIFor(t *testing.T, key []byte) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/runs/{id}/pr/status", func(w http.ResponseWriter, r *http.Request) {
		token, err := sandbox.VerifyRunToken(sandbox.VerifyRunTokenOptions{Key: key, Token: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), Now: time.Now()})
		require.NoError(t, err)
		assert.Equal(t, r.PathValue("id"), token.Run.String())
		_, _ = w.Write([]byte(`{"run":"` + token.Run.String() + `"}`))
	})
	return mux
}

// The run's commits are by the user who started it: serve sends who that is with gavel's hooks.
func TestSubstrateRunnerSendsTheRunsAuthorWithItsHooks(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	hosted.runner.Author = &commitauthor.Author{Name: "ada", Email: "42+ada@users.noreply.github.com"}

	_, err := hosted.runner.Run(t.Context(), step())
	require.NoError(t, err)
	var sent lifecycle.RunHooks
	require.NoError(t, json.Unmarshal(env.in.HostData, &sent))
	assert.Equal(t, &commitauthor.Author{Name: "ada", Email: "42+ada@users.noreply.github.com"}, sent.Author)
	assert.Equal(t, map[string]string{"GAVEL_ISSUE_ID": "todo-1"}, sent.Env, "the step's own hook data stays")
}

// An API-mode step's calls reach serve as the transcript captain writes of them on this host, one
// turn at a time, since the environment's run relays its turns rather than shipping a transcript.
func TestSubstrateRunnerKeepsTheTranscriptOfAnAPIModeRunAsItsTurnsArrive(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	reply := captainai.Event{Kind: captainai.EventTurn, Model: "claude-haiku-5-5", Usage: &captainai.Usage{InputTokens: 2000, OutputTokens: 500},
		Message: &api.Message{Role: api.RoleAssistant, Parts: []api.Part{{Type: api.PartText, Text: "triaged"}}}}
	env := &environment{t: t, turns: []captainai.Event{reply}}
	hosted := newHostedRun(t, env)
	captain, err := captaindb.Open(t.Context(), captaindb.WithDSN(os.Getenv(database.EnvDSN)))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, captain.Close()) })
	run := step()
	run.Input.Resolved.Spec.Model = api.Model{Name: "claude-haiku-5-5", Provider: api.Anthropic, Mode: api.ModeAPI}
	run.Input.Config.Model = run.Input.Resolved.Spec.Model
	run.Input.Record = &promptrun.Recording{DB: captain, PromptRunID: uuid.New(), Origin: "gavel.todos",
		Placement: promptrun.Placement{Sessions: []captaindb.CreateSessionInput{{ID: uuid.New(), Source: "gavel", Provider: "todos", HostID: captaindb.LocalHostID(), CWD: "/work", Title: "Triage"}}}}

	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)
	recorded, err := captain.GetPromptRun(t.Context(), run.Input.Record.PromptRunID)
	require.NoError(t, err)
	require.NotNil(t, recorded.ExecutionSessionID)
	session, err := captain.GetSession(t.Context(), *recorded.ExecutionSessionID)
	require.NoError(t, err)
	require.Len(t, hosted.transcripts, 2, "the agent's transcript, then the API transcript as of the turn")
	kept := hosted.transcripts[1]
	assert.True(t, strings.HasPrefix(kept, hosted.org.String()+" api/"+session.ProviderSessionID+".jsonl "), kept)
	assert.Contains(t, kept, `"triaged"`, "the turn was written before it was kept")
}

// A hosted step's prompt run says where and how its environment ran, in its metadata's substrate.
func TestSubstrateRunnerWritesWhereTheRunRanIntoItsPromptRun(t *testing.T) {
	env := &environment{t: t}
	hosted := newHostedRun(t, env)
	captain, err := captaindb.Open(t.Context(), captaindb.WithDSN(os.Getenv(database.EnvDSN)))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, captain.Close()) })
	run := step()
	run.Input.Record = &promptrun.Recording{DB: captain, PromptRunID: uuid.New(), Origin: "gavel.todos",
		Placement: promptrun.Placement{Sessions: []captaindb.CreateSessionInput{{ID: uuid.New(), Source: "gavel", Provider: "todos", HostID: "remote-test", CWD: "/work", Title: "Fix the build"}}}}

	_, err = hosted.runner.Run(t.Context(), run)
	require.NoError(t, err)

	var row struct{ ID uuid.UUID }
	require.NoError(t, hosted.runner.Dispatcher.DB.Raw(`SELECT id FROM sandbox_runs WHERE org_id = ?`, hosted.org).Scan(&row).Error)
	recorded, err := captain.GetPromptRun(t.Context(), run.Input.Record.PromptRunID)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"sandboxRun": row.ID.String(), "environment": sandbox.JobName(row.ID)}, recorded.Metadata["substrate"])
}
