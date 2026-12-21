// Hosted serve's sandbox workers fail the runs a stopped serve was following before serve takes any
// request, and delete the environments that were theirs alone.
package main

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/flanksource/commons-db/blob"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/flanksource/gavel/sandbox"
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

	startSandboxWorkers(ctx, dispatcher)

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
