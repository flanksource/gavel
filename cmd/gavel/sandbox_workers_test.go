// Hosted serve's sandbox workers take over the jobs a stopped serve left running and fail the other
// runs it was following before serve takes any request, deleting the environments that were theirs
// alone; a stopping serve lets go of its jobs.
package main

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons-db/blob"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos/run"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// deletingExecutor is a scriptedExecutor that records the environments it deletes.
type deletingExecutor struct {
	scriptedExecutor
	mu      sync.Mutex
	deleted []uuid.UUID
}

func (e *deletingExecutor) Delete(_ context.Context, run uuid.UUID) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.deleted = append(e.deleted, run)
	return nil
}

func (e *deletingExecutor) deletedRuns() []uuid.UUID {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]uuid.UUID(nil), e.deleted...)
}

func TestHostedServeFailsTheRunsItWasFollowingBeforeItServes(t *testing.T) {
	logged := logtest.Capture(t)
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_sandbox_workers"}).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	interrupted, agent := uuid.New(), uuid.New()
	for id, kind := range map[uuid.UUID]string{interrupted: "test", agent: "agent"} {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, ?, 'running', 'substrate')`, id, org, kind).Error)
	}
	executor := &deletingExecutor{}
	logs := blob.Local(t.TempDir())
	dispatcher := &sandbox.Dispatcher{
		DB: db, Executor: executor, Image: "runner", Server: "https://gavel.example", TokenKey: []byte(strings.Repeat("k", 32)),
		Logs: func(o uuid.UUID) blob.Store { return blob.WithPrefix(logs, "orgs/"+o.String()+"/") },
	}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	require.NoError(t, startSandboxWorkers(ctx, dispatcher, nil))

	var status string
	require.NoError(t, db.Raw(`SELECT status FROM sandbox_runs WHERE id = ?`, interrupted).Scan(&status).Error)
	assert.Equal(t, "failed", status, "the run is failed before serve takes a request that could start another")
	require.NoError(t, db.Raw(`SELECT status FROM sandbox_runs WHERE id = ?`, agent).Scan(&status).Error)
	assert.Equal(t, "running", status, "an agent run is left to its prompt run")
	assert.Contains(t, logged.String(), "failed 1 sandbox runs serve was following when it stopped")
	require.Eventually(t, func() bool {
		return len(executor.deletedRuns()) > 0
	}, 10*time.Second, 10*time.Millisecond, "serve deletes the environment of the run it failed")
	assert.Equal(t, []uuid.UUID{interrupted}, executor.deletedRuns())
}

// A job that said where it runs is taken over through its organization rather than failed.
func TestHostedServeTakesOverTheJobsTheServeBeforeLeftRunning(t *testing.T) {
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_sandbox_workers"}).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	placed, unplaced := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{placed, unplaced} {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, 'test', 'running', 'substrate')`, id, org).Error)
	}
	require.NoError(t, db.Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message, data) VALUES (?, 'substrate', 'attached', 'its program runs as process p-1', '{"environment":"gavel-run-1","process":"p-1"}')`, placed).Error)
	dispatcher := &sandbox.Dispatcher{DB: db, Executor: &deletingExecutor{}, Image: "runner", Server: "https://gavel.example", TokenKey: []byte(strings.Repeat("k", 32))}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	var taken []sandbox.DetachedJob
	takeOver := func(_ context.Context, job sandbox.DetachedJob) error {
		var interrupted string
		require.NoError(t, db.Raw("SELECT status FROM sandbox_runs WHERE id = ?", unplaced).Scan(&interrupted).Error)
		assert.Equal(t, "failed", interrupted, "group recovery must see every interrupted member as finished")
		taken = append(taken, job)
		return nil
	}

	require.NoError(t, startSandboxWorkers(ctx, dispatcher, takeOver))

	var status string
	require.NoError(t, db.Raw(`SELECT status FROM sandbox_runs WHERE id = ?`, placed).Scan(&status).Error)
	assert.Equal(t, "running", status, "the job runs on, for this serve to take over")
	require.NoError(t, db.Raw(`SELECT status FROM sandbox_runs WHERE id = ?`, unplaced).Scan(&status).Error)
	assert.Equal(t, "failed", status, "a job that never said where it runs can't be taken over")
	assert.Equal(t, []sandbox.DetachedJob{{Run: placed, Org: org}}, taken)
}

// detachingExecutor's jobs run until the serve following them lets go.
type detachingExecutor struct{ scriptedExecutor }

func (e *detachingExecutor) Submit(ctx context.Context, job sandbox.Job) (sandbox.Handle, error) {
	if _, err := e.scriptedExecutor.Submit(ctx, job); err != nil {
		return nil, err
	}
	return &detachingHandle{let: make(chan error, 1)}, nil
}

type detachingHandle struct{ let chan error }

func (h *detachingHandle) Logs(context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}
func (h *detachingHandle) Wait(ctx context.Context) (sandbox.Result, error) {
	select {
	case err := <-h.let:
		return sandbox.Result{}, err
	case <-ctx.Done():
		return sandbox.Result{}, ctx.Err()
	}
}
func (h *detachingHandle) Cancel(context.Context) error {
	h.let <- context.Canceled
	return nil
}
func (h *detachingHandle) Detach(context.Context) error {
	h.let <- promptrun.ErrDetached
	return nil
}
func (h *detachingHandle) Ref() string { return "detaching" }

// A stopping serve lets go of its jobs with its agent runs, for the serve after it to take over.
func TestAStoppingServeLetsGoOfItsJobs(t *testing.T) {
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, commonsdbtest.Options{Name: "gavel_sandbox_workers"}).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context(), database.WithMigrations())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	logs := blob.Local(t.TempDir())
	dispatcher := &sandbox.Dispatcher{
		DB: db, Executor: &detachingExecutor{}, Image: "runner", Server: "https://gavel.example", TokenKey: []byte(strings.Repeat("k", 32)),
		Logs: func(o uuid.UUID) blob.Store { return blob.WithPrefix(logs, "orgs/"+o.String()+"/") },
	}
	job, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, sandbox.RunSpec{Kind: "test", Ref: "refs/heads/main", SHA: "abc123"}, nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		var status string
		require.NoError(t, db.Raw(`SELECT status FROM sandbox_runs WHERE id = ?`, job.ID).Scan(&status).Error)
		return status == "running"
	}, 10*time.Second, 10*time.Millisecond)

	detachRuns(run.Shared(), dispatcher)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	_, err = job.Wait(ctx)
	require.ErrorIs(t, err, promptrun.ErrDetached)
}
