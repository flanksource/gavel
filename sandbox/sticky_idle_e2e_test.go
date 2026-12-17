// Suspends an idle sticky sandbox on a live Substrate cluster when GAVEL_SANDBOX_SUBSTRATE_TEST=1
// (setup in docs/sandbox.md): its worker frees what it held, and the next run resumes it, caches kept.
package sandbox

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/sandbox/substratetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// allocated is what substrate's workers have allocated to their actors, together.
func allocated(t *testing.T, ctx context.Context, client *substrate.Client) substrate.Resources {
	t.Helper()
	workers, err := client.ListWorkers(ctx)
	require.NoError(t, err)
	var total substrate.Resources
	for _, worker := range workers {
		total.CPUMillicores += worker.Allocated.CPUMillicores
		total.MemoryBytes += worker.Allocated.MemoryBytes
		total.Actors += worker.Allocated.Actors
	}
	return total
}

// run runs command in environment and fails t unless it exits 0, returning its output.
func run(t *testing.T, ctx context.Context, client *substrate.Client, environment, command string) string {
	t.Helper()
	env, err := client.Open(ctx, substrate.Environment{ID: environment})
	require.NoError(t, err)
	proc, err := env.Start(ctx, substrate.Process{Command: []string{"sh", "-c", command}})
	require.NoError(t, err)
	output, err := io.ReadAll(proc.Output(ctx))
	require.NoError(t, err)
	code, err := proc.Wait(ctx)
	require.NoError(t, err)
	require.Zero(t, code, "%s: %s", command, output)
	return string(output)
}

func TestAnIdleStickySandboxIsSuspendedOnSubstrate(t *testing.T) {
	cluster := substratetest.FromEnv(t)
	_, db, _, org := newDispatcher(t, &memoryExecutor{})
	client, err := substrate.Dial(substrate.Options{EnvAPI: cluster.EnvAPI, Control: cluster.Control, ControlTokenFile: cluster.TokenFile, Atespace: "ate-env"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	templates := &OrgTemplates{DB: db, Client: client, Atespace: "ate-env", Base: cluster.Template, Gavel: "e2e"}
	sticky := &StickySandboxes{DB: db, Client: client, Templates: templates, IdleSuspend: time.Minute}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	template, err := templates.Resolve(ctx, org)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, client.DeleteTemplate(context.Background(), template.Name)) })
	sandbox, err := sticky.Create(ctx, tenant.Scope{OrgID: org}, "idle")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, sticky.Delete(context.Background(), org, sandbox.ID)) })
	run(t, ctx, client, sandbox.Environment, `echo warm > "$HOME/cache.txt" && sync`)
	running := allocated(t, ctx, client)

	idleFor(t, sticky, sandbox, 2*time.Minute)
	sticky.Maintain(ctx)
	got, err := sticky.Get(ctx, org, sandbox.ID)
	require.NoError(t, err)
	require.Equal(t, "suspended", got.Status, got.StatusMessage)
	actor, err := client.GetActor(ctx, sandbox.Environment)
	require.NoError(t, err)
	assert.Equal(t, "suspended", actor.State)
	assert.Empty(t, actor.Worker, "a suspended actor is on no worker")
	suspended := allocated(t, ctx, client)
	t.Logf("workers' allocation running %+v, suspended %+v; template %s holds %+v", running, suspended, template.Name, template.Size)
	assert.Equal(t, running.Actors-1, suspended.Actors, "its worker no longer holds it")
	assert.Less(t, suspended.CPUMillicores, running.CPUMillicores, "its worker freed its CPU")
	assert.Less(t, suspended.MemoryBytes, running.MemoryBytes, "its worker freed its memory")

	started := time.Now()
	var reported []promptrun.EnvironmentEvent
	lease, err := sticky.Acquire(ctx, org, sticky.Join(sandbox.ID), func(event promptrun.EnvironmentEvent) { reported = append(reported, event) })
	require.NoError(t, err)
	t.Logf("resuming took %s", time.Since(started))
	assert.Equal(t, "resumed", reported[0].Kind)
	assert.Equal(t, "warm\n", run(t, ctx, client, sandbox.Environment, `cat "$HOME/cache.txt"`), "its caches survive the suspension")
	lease.Release()
	got, err = sticky.Get(ctx, org, sandbox.ID)
	require.NoError(t, err)
	assert.Equal(t, "ready", got.Status)
	assert.True(t, got.Running)
}
