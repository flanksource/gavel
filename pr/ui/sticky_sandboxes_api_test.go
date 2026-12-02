// Tests /api/sticky-sandboxes/utilization: every member sees how much each of the organization's
// sticky sandboxes ran and was used over the last day, week and month.
package ui

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/gavel/sandbox"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stickyHostedRuns is a hosted dashboard whose organizations keep sticky sandboxes on an
// in-process Substrate.
func stickyHostedRuns(t *testing.T) hostedRuns {
	t.Helper()
	server := substratetest.Start(t)
	server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
	client, err := substrate.Dial(server.Options())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	return serveHostedRuns(t, nil, func(d *sandbox.Dispatcher) {
		d.Templates = &sandbox.OrgTemplates{DB: d.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner"}
		d.Sticky = &sandbox.StickySandboxes{DB: d.DB, Client: client, Templates: d.Templates}
	})
}

func TestMembersSeeHowMuchEachStickySandboxRanAndWasUsed(t *testing.T) {
	h := stickyHostedRuns(t)
	status, created := hostedCall(t, h.base, http.MethodPost, "/api/sticky-sandboxes", h.ada, "org:admin", map[string]any{"name": "cache"})
	require.Equal(t, http.StatusCreated, status, created)

	status, body := hostedGet(t, h.base, "/api/sticky-sandboxes/utilization", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got struct {
		Sandboxes []sandbox.StickyUtilization `json:"sandboxes"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Len(t, got.Sandboxes, 1)
	assert.Equal(t, "cache", got.Sandboxes[0].Name)
	assert.Equal(t, created["id"], got.Sandboxes[0].Sandbox.String())
	windows := []string{}
	for _, window := range got.Sandboxes[0].Windows {
		windows = append(windows, window.Window)
		assert.Greater(t, window.UpSeconds, 0.0, "%s: the sandbox has run since it was created", window.Window)
		assert.Zero(t, window.Runs, "%s: no run has used it", window.Window)
	}
	assert.Equal(t, []string{"1d", "7d", "30d"}, windows)
}

func TestStickySandboxUtilizationWithoutSubstrate(t *testing.T) {
	h := newHostedRuns(t, nil)

	status, body := hostedGet(t, h.base, "/api/sticky-sandboxes/utilization", h.grace)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "sticky sandboxes need gavel serve with --sandbox substrate")
}
