// Tests a job's GitHub checks across a deploy: the serve that lets go of the job leaves its checks
// in progress, and the serve that takes it over completes each once the job, or its group, ends.
package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/git"
	githubapi "github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/checks"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// checkRuns is GitHub's check runs of one repository, keeping each run and the order runs were
// completed in; it refuses to change a run once complete, as GitHub's client does.
type checkRuns struct {
	mu        sync.Mutex
	runs      map[int64]*checkRun
	completed []string
}

type checkRun struct {
	name, externalID string
	complete         bool
	// summary is what the run was completed with.
	summary string
}

func (c *checkRuns) SetPullRequestCheck(_ context.Context, _ git.RepoURL, options git.PullRequestCheckOptions) (git.PullRequestCheckResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if options.CheckRunID == 0 {
		id := int64(len(c.runs) + 1)
		c.runs[id] = &checkRun{name: options.Status.Context, externalID: options.Run.ExternalID}
		return git.PullRequestCheckResult{ID: id}, nil
	}
	run, ok := c.runs[options.CheckRunID]
	if !ok || run.complete || run.externalID != options.Run.ExternalID {
		return git.PullRequestCheckResult{}, fmt.Errorf("GitHub check run %d belongs to another execution or is complete", options.CheckRunID)
	}
	if !options.Run.InProgress {
		run.complete, run.summary = true, options.Status.Description
		c.completed = append(c.completed, run.name)
	}
	return git.PullRequestCheckResult{ID: options.CheckRunID}, nil
}

func (c *checkRuns) completedRuns() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.completed...)
}

// heldJobs runs each job until it is let go, saying where it runs; a job taken over runs until
// the test ends it.
type heldJobs struct {
	mu     sync.Mutex
	ending map[uuid.UUID]chan struct{}
}

func (e *heldJobs) Name() string { return "held" }

func (e *heldJobs) Submit(_ context.Context, job sandbox.Job) (sandbox.Handle, error) {
	job.OnEnvironmentEvent(promptrun.EnvironmentEvent{Kind: "attached", Message: "the run's program runs as process p-1",
		Data: map[string]any{"environment": sandbox.JobName(job.RunID), "process": "p-1"}})
	return &heldJob{ended: make(chan struct{}), let: make(chan error, 1)}, nil
}

func (e *heldJobs) TakeOver(_ context.Context, job sandbox.Job, _ json.RawMessage, _ int) (sandbox.Handle, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ended := make(chan struct{})
	e.ending[job.RunID] = ended
	return &heldJob{ended: ended, let: make(chan error, 1)}, nil
}

// end ends the job of run id, taken over, with exit code 0.
func (e *heldJobs) end(id uuid.UUID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	close(e.ending[id])
}

type heldJob struct {
	ended chan struct{}
	let   chan error
}

func (h *heldJob) Logs(context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}
func (h *heldJob) Wait(ctx context.Context) (sandbox.Result, error) {
	select {
	case <-h.ended:
		return sandbox.Result{}, nil
	case err := <-h.let:
		return sandbox.Result{}, err
	case <-ctx.Done():
		return sandbox.Result{}, ctx.Err()
	}
}
func (h *heldJob) Cancel(context.Context) error {
	h.let <- context.Canceled
	return nil
}
func (h *heldJob) Detach(context.Context) error {
	h.let <- promptrun.ErrDetached
	return nil
}
func (h *heldJob) Ref() string { return "held" }

// checkingServer is a serve's dashboard of org, which publishes its jobs' checks to GitHub.
func checkingServer(t *testing.T, db *gorm.DB, org uuid.UUID, executor sandbox.Executor, github *checkRuns) *Server {
	t.Helper()
	ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: org})
	srv := &Server{ghOpts: githubapi.Options{Context: ctx, RepoTokenSource: func(string) (string, error) { return "ghs_install", nil }}, checkWriter: github}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)
	srv.SetHostedWorkspaces(HostedWorkspaces{DB: db, PublicURL: "https://gavel.example"})
	logs := blob.Local(t.TempDir())
	srv.SetAgentRuns(AgentRuns{Dispatcher: &sandbox.Dispatcher{
		DB: db, Image: "runner", Server: "https://gavel.example", TokenKey: []byte(strings.Repeat("k", 32)),
		Logs: func(uuid.UUID) blob.Store { return logs }, Limits: sandbox.Limits{Timeout: time.Minute}, Executor: executor,
	}})
	return srv
}

func TestAJobsChecksAreCompletedByTheServeThatTakesItOver(t *testing.T) {
	t.Run("both attached", func(t *testing.T) { verifyRecoveredGroup(t, false) })
	t.Run("interrupted sibling", func(t *testing.T) { verifyRecoveredGroup(t, true) })
}

func verifyRecoveredGroup(t *testing.T, interrupted bool) {
	useHostedTenancy(t)
	db, _, org := openOrgDB(t)
	github := &checkRuns{runs: map[int64]*checkRun{}}
	repo := sandbox.Repo{Org: org, Name: "acme/app", Source: "github"}
	var row struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id) VALUES (?, 'acme/app', 'github', 1) RETURNING id`, org).Scan(&row).Error)
	repo.ID = row.ID
	executor := &heldJobs{ending: map[uuid.UUID]chan struct{}{}}
	ctx, cancel := context.WithTimeout(tenant.WithScope(t.Context(), tenant.Scope{OrgID: org}), time.Minute)
	defer cancel()

	// A verify of two cells: a check for each, and Gavel / Verify for both.
	stopping := checkingServer(t, db, org, executor, github)
	group := uuid.New()
	var specs []sandbox.RunSpec
	var runs []*sandbox.Run
	for _, cell := range []string{"a", "b"} {
		spec := sandbox.RunSpec{Kind: "test", Cell: cell, Args: []string{"--cell", cell, "--lint=false"}, RepoID: repo.ID,
			Ref: "refs/heads/main", SHA: "abc123", Group: &group}
		run, err := stopping.agentRuns.Dispatcher.Start(ctx, tenant.Scope{OrgID: org}, spec, nil)
		require.NoError(t, err)
		specs, runs = append(specs, spec), append(runs, run)
	}
	require.NoError(t, stopping.publishHostedChecks(ctx, repo, specs, runs, true, checks.Config{}))
	require.Eventually(t, func() bool {
		var running int64
		require.NoError(t, db.Raw(`SELECT count(*) FROM sandbox_runs WHERE org_id = ? AND status = 'running'`, org).Scan(&running).Error)
		return running == 2
	}, 10*time.Second, 20*time.Millisecond)

	// The deploy: the stopping serve lets go of both jobs, and the next takes them over.
	require.NoError(t, stopping.agentRuns.Dispatcher.DetachJobs(ctx))
	for _, run := range runs {
		_, err := run.Wait(ctx)
		require.ErrorIs(t, err, promptrun.ErrDetached)
	}
	next := checkingServer(t, db, org, executor, github)
	if interrupted {
		// The second job never reported an attachment before the deploy.
		require.NoError(t, db.Exec("DELETE FROM sandbox_run_events WHERE run_id = ? AND kind = 'attached'", runs[1].ID).Error)
		failed, _, err := next.agentRuns.Dispatcher.FailInterruptedRuns(ctx)
		require.NoError(t, err)
		require.EqualValues(t, 1, failed)
		require.NoError(t, next.TakeOverJob(ctx, runs[0].ID))
		executor.end(runs[0].ID)
		require.Eventually(t, func() bool { return len(github.completedRuns()) == 3 }, 10*time.Second, 20*time.Millisecond)
		assert.ElementsMatch(t, []string{"Gavel / Test / a", "Gavel / Test / b", "Gavel / Verify"}, github.completedRuns())
		for _, check := range github.runs {
			if check.name == groupCheckName {
				assert.Contains(t, check.summary, "interrupted")
			}
		}
		return
	}
	detached, err := sandbox.DetachedJobs(ctx, db)
	require.NoError(t, err)
	require.ElementsMatch(t, []sandbox.DetachedJob{{Run: runs[0].ID, Org: org}, {Run: runs[1].ID, Org: org}}, detached)
	for _, job := range detached {
		require.NoError(t, next.TakeOverJob(ctx, job.Run))
	}

	executor.end(runs[0].ID)
	require.Eventually(t, func() bool { return len(github.completedRuns()) == 1 }, 10*time.Second, 20*time.Millisecond)
	executor.end(runs[1].ID)
	require.Eventually(t, func() bool { return len(github.completedRuns()) == 3 }, 10*time.Second, 20*time.Millisecond)

	completed := github.completedRuns()
	assert.Equal(t, "Gavel / Test / a", completed[0], "a's check is completed as a ends")
	assert.ElementsMatch(t, []string{"Gavel / Test / a", "Gavel / Test / b", "Gavel / Verify"}, completed, "each check is completed once")
	// Gavel / Verify completed while b ran would read b as interrupted.
	for _, run := range github.runs {
		assert.NotContains(t, run.summary, promptrun.ErrDetached.Error(), "%s is completed with how its job ended, not with the serve letting go", run.name)
		assert.NotContains(t, run.summary, "interrupted", "%s's jobs ran to their end", run.name)
	}
}
