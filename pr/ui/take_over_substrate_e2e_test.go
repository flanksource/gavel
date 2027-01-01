// Lets go of a push check mid-job on a live Substrate cluster when GAVEL_SANDBOX_SUBSTRATE_TEST=1, as
// a deploying serve does, and checks the next serve takes it over in its environment to its end.
package ui

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/substratetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPushCheckOutlivesItsServeOnSubstrate(t *testing.T) {
	cluster := substratetest.FromEnv(t)
	db, store, org := openOrgDB(t)
	dataDir := t.TempDir()
	api := &RunsAPI{DB: db, Cache: store, Sources: &sandbox.Sources{DataDir: dataDir}}
	logs := blob.Local(t.TempDir())
	stopping := substrateDispatcher(t, cluster, api)
	stopping.Logs = func(uuid.UUID) blob.Store { return logs }
	user := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	repo, sha := pushedRepoWith(t, db, org, dataDir, "deployed", map[string]string{
		"go.mod":      "module example.com/app\n\ngo 1.26\n",
		"app_test.go": "package app\n\nimport \"testing\"\n\nfunc TestAcrossTheDeploy(t *testing.T) {}\n",
		// The check runs gavel's tests, whose results it posts, once the deploy has let it go.
		".gavel.yaml": "ssh:\n  cmd: echo before the deploy && sleep 40 && gavel test --work-dir . && echo after the deploy\n",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	var output runLog
	run, err := stopping.Start(ctx, tenant.Scope{OrgID: org, UserID: &user},
		sandbox.RunSpec{Kind: "push-check", RepoID: repo, Ref: "refs/heads/main", SHA: sha}, &output)
	require.NoError(t, err)
	for deadline := time.Now().Add(6 * time.Minute); !strings.Contains(output.String(), "before the deploy"); time.Sleep(time.Second) {
		require.True(t, time.Now().Before(deadline), "the job never started its tests:\n%s", output.String())
	}

	// The serve deploys: it lets go of the job mid-test, which runs on without it.
	require.NoError(t, stopping.DetachJobs(ctx))
	_, err = run.Wait(ctx)
	require.ErrorIs(t, err, promptrun.ErrDetached)
	status, _ := runStatus(t, db, run.ID)
	assert.Equal(t, "running", status, "the job runs on, for the next serve to take over")

	detached, err := sandbox.DetachedJobs(ctx, db)
	require.NoError(t, err)
	require.Equal(t, []sandbox.DetachedJob{{Run: run.ID, Org: org}}, detached)
	next := substrateJobs(t, cluster, api)
	next.Logs = stopping.Logs
	taken, err := next.ResumeJob(ctx, run.ID, tenant.Scope{OrgID: org})
	require.NoError(t, err)
	result, err := taken.Wait(ctx)
	stored := storedRunLog(t, logs, run.ID)
	require.NoError(t, err, stored)
	assert.Equal(t, 0, result.ExitCode, stored)
	assert.Equal(t, 1, strings.Count(stored, "before the deploy"), "the log is the whole job's, once:\n%s", stored)
	assert.Equal(t, 1, strings.Count(stored, "after the deploy"), "the job ran to its end:\n%s", stored)
	status, message := runStatus(t, db, run.ID)
	assert.Equal(t, "succeeded", status, message)
	var results int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM test_run_caches WHERE sandbox_run_id = ?`, run.ID).Scan(&results).Error)
	assert.Equal(t, int64(1), results, "the job's results are stored once")

	client, err := substrate.Dial(substrate.Options{EnvAPI: cluster.EnvAPI, Control: cluster.Control, ControlTokenFile: cluster.TokenFile})
	require.NoError(t, err)
	actors, err := client.ListActors(ctx, "ate-env")
	require.NoError(t, err)
	for _, actor := range actors {
		assert.NotEqual(t, sandbox.JobName(run.ID), actor.Name, "the job's environment is gone")
	}
}

// storedRunLog is run's log as serve stored it.
func storedRunLog(t *testing.T, logs blob.Store, run uuid.UUID) string {
	t.Helper()
	reader, err := logs.Read(t.Context(), "runs/"+run.String()+"/log.txt")
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()
	stored, err := io.ReadAll(reader)
	require.NoError(t, err)
	return string(stored)
}
