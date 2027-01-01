// Tests how the dispatcher hands a test, lint or push-check job from a stopping serve to the next:
// the serve that detaches leaves the job's run as it is, and the next takes the job over and
// records how it ended.
package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// heldExecutor's jobs report where they run, then run until let go; a job taken over prints output
// and exits with exitCode.
type heldExecutor struct {
	output   string
	exitCode int
	// takeOverErr, when set, is why a job can't be taken over.
	takeOverErr error
	onTakeOver  func()

	mu        sync.Mutex
	submitted []Job
	takenOver []takenOverJob
	deleted   []uuid.UUID
}

type takenOverJob struct {
	job        Job
	attachment string
}

func (e *heldExecutor) Name() string { return "held" }

func (e *heldExecutor) Submit(_ context.Context, job Job) (Handle, error) {
	e.mu.Lock()
	e.submitted = append(e.submitted, job)
	e.mu.Unlock()
	job.OnEnvironmentEvent(promptrun.EnvironmentEvent{Kind: "attached", Message: "the run's program runs as process p-1",
		Data: map[string]any{"environment": JobName(job.RunID), "process": "p-1"}})
	return &heldHandle{ref: JobName(job.RunID), let: make(chan error, 1)}, nil
}

func (e *heldExecutor) TakeOver(_ context.Context, job Job, attachment json.RawMessage, _ int) (Handle, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.takenOver = append(e.takenOver, takenOverJob{job: job, attachment: string(attachment)})
	if e.onTakeOver != nil {
		e.onTakeOver()
	}
	if e.takeOverErr != nil {
		return nil, e.takeOverErr
	}
	return &endedHandle{ref: JobName(job.RunID), output: e.output, exitCode: e.exitCode}, nil
}

type heldHandle struct {
	ref string
	let chan error
}

func (h *heldHandle) Logs(context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("started\n")), nil
}
func (h *heldHandle) Wait(ctx context.Context) (Result, error) {
	select {
	case err := <-h.let:
		return Result{}, err
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
}
func (h *heldHandle) Cancel(context.Context) error {
	h.let <- errors.New("cancelled")
	return nil
}
func (h *heldHandle) Detach(context.Context) error {
	h.let <- promptrun.ErrDetached
	return nil
}
func (h *heldHandle) Ref() string { return h.ref }

func (e *heldExecutor) Delete(_ context.Context, run uuid.UUID) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.deleted = append(e.deleted, run)
	return nil
}

type endedHandle struct {
	ref      string
	output   string
	exitCode int
}

func (h *endedHandle) Logs(context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(h.output)), nil
}
func (h *endedHandle) Wait(context.Context) (Result, error) { return Result{ExitCode: h.exitCode}, nil }
func (h *endedHandle) Cancel(context.Context) error         { return nil }
func (h *endedHandle) Ref() string                          { return h.ref }

func TestAJobItsServeDetachesFromIsLeftRunningForTheNextServe(t *testing.T) {
	executor := &heldExecutor{output: "started\nok  ./...\n"}
	dispatcher, db, logs, org := newDispatcher(t, executor)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	spec := RunSpec{Kind: "test", Args: []string{"./..."}, Ref: "refs/heads/main", SHA: "abc123"}

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, spec, nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return readRun(t, db, run.ID).Status == "running" }, 10*time.Second, 20*time.Millisecond)
	require.NoError(t, dispatcher.DetachJobs(ctx))
	_, err = dispatcher.Start(ctx, tenant.Scope{OrgID: org}, spec, nil)
	require.ErrorIs(t, err, errShuttingDown)
	_, err = run.Wait(ctx)
	require.ErrorIs(t, err, promptrun.ErrDetached)
	row := readRun(t, db, run.ID)
	assert.Equal(t, "running", row.Status, "the job runs on, for the next serve to take over")
	assert.Nil(t, row.FinishedAt)
	require.Len(t, executor.submitted, 1)
	assert.Equal(t, run.ID, executor.submitted[0].calls.run, "the job's calls are answered once")

	detached, err := DetachedJobs(ctx, db)
	require.NoError(t, err)
	assert.Equal(t, []DetachedJob{{Run: run.ID, Org: org}}, detached)

	// The next serve takes the job over, from where its environment said it runs.
	next := &Dispatcher{DB: db, Executor: executor, Logs: dispatcher.Logs, Image: dispatcher.Image, Server: dispatcher.Server,
		TokenKey: dispatcher.TokenKey, Limits: dispatcher.Limits}
	size := substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}
	require.NoError(t, db.Exec("UPDATE sandbox_runs SET cpu_millicores = ?, memory_bytes = ? WHERE id = ?", size.CPUMillicores, size.MemoryBytes, run.ID).Error)
	next.Admission = &Admission{}
	executor.onTakeOver = func() {
		assert.Equal(t, size, next.Admission.held[org])
	}
	taken, err := next.ResumeJob(ctx, run.ID, tenant.Scope{OrgID: org})
	require.NoError(t, err)
	result, err := taken.Wait(ctx)
	require.NoError(t, err)
	assert.Zero(t, next.Admission.held[org])
	assert.Equal(t, 0, result.ExitCode)
	require.Len(t, executor.takenOver, 1)
	assert.JSONEq(t, `{"environment":"`+JobName(run.ID)+`","process":"p-1"}`, executor.takenOver[0].attachment)
	assert.Equal(t, run.ID, executor.takenOver[0].job.calls.run, "its replayed calls are answered as they were")
	row = readRun(t, db, run.ID)
	assert.Equal(t, "succeeded", row.Status)
	require.NotNil(t, row.ExitCode)
	assert.Equal(t, 0, *row.ExitCode)
	stored, err := logs.Read(ctx, "orgs/"+org.String()+"/runs/"+run.ID.String()+"/log.txt")
	require.NoError(t, err)
	output, err := io.ReadAll(stored)
	require.NoError(t, err)
	require.NoError(t, stored.Close())
	assert.Equal(t, "started\nok  ./...\n", string(output), "the log is the whole job's, from its start")
	var adopted int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM sandbox_run_events WHERE run_id = ? AND kind = 'adopted'`, run.ID).Scan(&adopted).Error)
	assert.Equal(t, int64(1), adopted, "its events say which serve took it over")

	detached, err = DetachedJobs(ctx, db)
	require.NoError(t, err)
	assert.Empty(t, detached)
}

// A job that never said where it runs can't be taken over, and is failed at startup as before; one
// that did is left to be taken over.
func TestServeStartingFailsOnlyTheJobsItCannotTakeOver(t *testing.T) {
	executor := &heldExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	detached, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint", Ref: "refs/heads/main", SHA: "abc123"}, nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return readRun(t, db, detached.ID).Status == "running" }, 10*time.Second, 20*time.Millisecond)
	require.NoError(t, dispatcher.DetachJobs(ctx))
	_, err = detached.Wait(ctx)
	require.ErrorIs(t, err, promptrun.ErrDetached)
	unplaced := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, 'test', 'running', 'held')`, unplaced, org).Error)

	failed, _, err := dispatcher.FailInterruptedRuns(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), failed)
	assert.Equal(t, "failed", readRun(t, db, unplaced).Status, "it never said where it runs")
	assert.Equal(t, "running", readRun(t, db, detached.ID).Status, "the next serve takes it over")
}

// A job the next serve can't take over, its process gone with its environment, would read as
// running forever: it is failed, and what is left of its environment deleted.
func TestAJobThatCannotBeTakenOverIsFailed(t *testing.T) {
	executor := &heldExecutor{takeOverErr: errors.New(`environment "gavel-run-1" has no process p-1`)}
	dispatcher, db, _, org := newDispatcher(t, executor)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "test", Ref: "refs/heads/main", SHA: "abc123"}, nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return readRun(t, db, run.ID).Status == "running" }, 10*time.Second, 20*time.Millisecond)
	require.NoError(t, dispatcher.DetachJobs(ctx))
	_, err = run.Wait(ctx)
	require.ErrorIs(t, err, promptrun.ErrDetached)

	_, err = dispatcher.ResumeJob(ctx, run.ID, tenant.Scope{OrgID: org})
	require.ErrorContains(t, err, `take over sandbox run `+run.ID.String()+`: environment "gavel-run-1" has no process p-1`)
	var row struct{ Status, StatusMessage string }
	require.NoError(t, db.Raw(`SELECT status, status_message FROM sandbox_runs WHERE id = ?`, run.ID).Scan(&row).Error)
	assert.Equal(t, "failed", row.Status)
	assert.Equal(t, `serve could not take the job over after a deploy: environment "gavel-run-1" has no process p-1`, row.StatusMessage)
	assert.Equal(t, []uuid.UUID{run.ID}, executor.deleted)
}

// A job taken over has what is left of its time, not its time again: across deploys it runs no
// longer than its timeout, and one whose time ran out is failed.
func TestAJobTakenOverHasOnlyTheTimeItHasLeft(t *testing.T) {
	executor := &heldExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var runs []uuid.UUID
	for range 2 {
		run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "test", Ref: "refs/heads/main", SHA: "abc123"}, nil)
		require.NoError(t, err)
		require.Eventually(t, func() bool { return readRun(t, db, run.ID).Status == "running" }, 10*time.Second, 20*time.Millisecond)
		runs = append(runs, run.ID)
	}
	require.NoError(t, dispatcher.DetachJobs(ctx))
	require.NoError(t, db.Exec(`UPDATE sandbox_runs SET started_at = now() - interval '20 minutes' WHERE id = ?`, runs[0]).Error)
	require.NoError(t, db.Exec(`UPDATE sandbox_runs SET started_at = now() - interval '31 minutes' WHERE id = ?`, runs[1]).Error)

	_, err := dispatcher.ResumeJob(ctx, runs[0], tenant.Scope{OrgID: org})
	require.NoError(t, err)
	require.Len(t, executor.takenOver, 1)
	left := executor.takenOver[0].job.Limits.Timeout
	assert.True(t, left > 9*time.Minute && left <= 10*time.Minute, "the job has 10 of its 30 minutes left, not %s", left)

	_, err = dispatcher.ResumeJob(ctx, runs[1], tenant.Scope{OrgID: org})
	require.ErrorContains(t, err, "take over sandbox run "+runs[1].String()+": it ran out of its 30m0s")
	assert.Equal(t, "failed", readRun(t, db, runs[1]).Status)
	assert.Len(t, executor.takenOver, 1, "a job out of time is not taken over")
}

// A job in a sticky sandbox is not let go: which run holds the sandbox only this serve knows, so
// the next serve can't take it over, and it would run on in a sandbox the next run is given.
func TestAJobInAStickySandboxIsNotLetGo(t *testing.T) {
	executor := &heldExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	templates, _ := orgTemplatesOn(t, db, substrate.Size{})
	dispatcher.Templates = templates
	dispatcher.Sticky = &StickySandboxes{DB: db, Client: templates.Client, Templates: templates}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	scope := tenant.Scope{OrgID: org}
	sticky, err := dispatcher.Sticky.Create(ctx, scope, "cache")
	require.NoError(t, err)
	var repo struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source) VALUES (?, 'app', 'push') RETURNING id`, org).Scan(&repo).Error)
	run, err := dispatcher.Start(ctx, scope, RunSpec{Kind: "test", RepoID: repo.ID, Ref: "refs/heads/main", SHA: "abc123", Sandbox: &sticky.ID}, nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return readRun(t, db, run.ID).Status == "running" }, 10*time.Second, 20*time.Millisecond)

	require.NoError(t, dispatcher.DetachJobs(ctx))
	require.NoError(t, run.Cancel(ctx))
	_, err = run.Wait(ctx)
	assert.NotErrorIs(t, err, promptrun.ErrDetached)
	assert.NotEqual(t, "running", readRun(t, db, run.ID).Status, "this serve still followed it to its end")
}
