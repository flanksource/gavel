// Measures a sticky sandbox's disk against a live Substrate cluster when GAVEL_SANDBOX_SUBSTRATE_TEST=1
// (setup in docs/sandbox.md): what the guest's df reports it wrote, leaving out /tmp, which is memory.
package sandbox

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/sandbox/substratetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStickySandboxStorageOnSubstrate(t *testing.T) {
	cluster := substratetest.FromEnv(t)
	_, db, _, org := newDispatcher(t, &memoryExecutor{})
	client, err := substrate.Dial(substrate.Options{EnvAPI: cluster.EnvAPI, Control: cluster.Control, ControlTokenFile: cluster.TokenFile, Atespace: "ate-env"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	templates := &OrgTemplates{DB: db, Client: client, Atespace: "ate-env", Base: cluster.Template, Gavel: "e2e"}
	sticky := &StickySandboxes{DB: db, Client: client, Templates: templates}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	template, err := templates.Resolve(ctx, org)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, client.DeleteTemplate(context.Background(), template.Name)) })
	sandbox, err := sticky.Create(ctx, tenant.Scope{OrgID: org}, "cache")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, sticky.Delete(context.Background(), org, sandbox.ID)) })
	env, err := client.Open(ctx, substrate.Environment{ID: sandbox.Environment})
	require.NoError(t, err)
	proc, err := env.Start(ctx, substrate.Process{Command: []string{"sh", "-c",
		`dd if=/dev/urandom of="$HOME/cache.bin" bs=1M count=64 status=none && dd if=/dev/urandom of=/tmp/scratch.bin bs=1M count=32 status=none && sync`}})
	require.NoError(t, err)
	output, err := io.ReadAll(proc.Output(ctx))
	require.NoError(t, err)
	code, err := proc.Wait(ctx)
	require.NoError(t, err)
	require.Zero(t, code, "writing the files: %s", output)

	sticky.Maintain(ctx)
	got, err := sticky.Get(ctx, org, sandbox.ID)
	require.NoError(t, err)
	require.NotNil(t, got.StorageBytes)
	assert.InDelta(t, 64<<20, *got.StorageBytes, 4<<20, "the 64 MiB it wrote to disk, not the 32 MiB in /tmp")
}
