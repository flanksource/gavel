// Tests /api/sandbox-size: every member of a hosted organization sees the size of its substrate
// environments; its admins set it, up to the largest serve allows them, or return it to the default.
package ui

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/sandbox"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sizedHostedRuns is a hosted dashboard whose organizations' templates are copies of gavel-runner,
// of 2 CPU and 4 GiB, which their admins may size up to 4 CPU and 8 GiB; configure, when set,
// adjusts the dispatcher further.
func sizedHostedRuns(t *testing.T, configure func(*sandbox.Dispatcher)) hostedRuns {
	t.Helper()
	server := substratetest.Start(t)
	server.AddTemplate("ate-env", "gavel-runner", substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30})
	client, err := substrate.Dial(server.Options())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	return serveHostedRuns(t, nil, func(d *sandbox.Dispatcher) {
		d.Templates = &sandbox.OrgTemplates{DB: d.DB, Client: client, Atespace: "ate-env", Base: "gavel-runner",
			MaxSize: substrate.Size{CPUMillicores: 4000, MemoryBytes: 8 << 30}}
		if configure != nil {
			configure(d)
		}
	})
}

func TestAdminsSizeTheirOrganizationWithinTheMax(t *testing.T) {
	h := sizedHostedRuns(t, nil)
	defaults := &PlatformSize{CPUMillicores: 2000, MemoryBytes: 4 << 30}
	max := &PlatformSize{CPUMillicores: 4000, MemoryBytes: 8 << 30}

	status, body := hostedGet(t, h.base, "/api/sandbox-size", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got OrgSandboxSize
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, OrgSandboxSize{PlatformSandboxSize: PlatformSandboxSize{Default: defaults}, Max: max}, got,
		"a member sees the default and the max, and can't change the size")

	status, set := hostedCall(t, h.base, http.MethodPut, "/api/sandbox-size", h.ada, "org:admin", PlatformSize{CPUMillicores: 4000, MemoryBytes: 8 << 30})
	require.Equal(t, http.StatusOK, status, set)
	assert.Equal(t, true, set["canEdit"])
	assert.Equal(t, map[string]any{"cpuMillicores": 4000.0, "memoryBytes": float64(8 << 30)}, set["size"])
	stored, err := sandbox.OrgSize(t.Context(), h.db, h.org)
	require.NoError(t, err)
	assert.Equal(t, &substrate.Size{CPUMillicores: 4000, MemoryBytes: 8 << 30}, stored)

	status, reset := hostedCall(t, h.base, http.MethodDelete, "/api/sandbox-size", h.ada, "org:admin", nil)
	require.Equal(t, http.StatusOK, status, reset)
	assert.Nil(t, reset["size"], "the organization is back on the default")
}

func TestAnAdminCantSizeAboveTheMax(t *testing.T) {
	h := sizedHostedRuns(t, nil)

	status, refused := hostedCall(t, h.base, http.MethodPut, "/api/sandbox-size", h.ada, "org:admin", PlatformSize{CPUMillicores: 8000, MemoryBytes: 8 << 30})
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, refused["error"], "above the largest size an organization admin can set, 4 CPU and 8 GiB; a platform admin can set more")
	stored, err := sandbox.OrgSize(t.Context(), h.db, h.org)
	require.NoError(t, err)
	assert.Nil(t, stored, "a refused size isn't stored")

	status, refused = hostedCall(t, h.base, http.MethodPut, "/api/sandbox-size", h.ada, "org:admin", PlatformSize{CPUMillicores: 1000})
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, refused["error"], "an organization's sandbox size needs both CPU and memory")
}

func TestOnlyAdminsChangeTheSandboxSize(t *testing.T) {
	h := sizedHostedRuns(t, nil)

	status, refused := hostedCall(t, h.base, http.MethodPut, "/api/sandbox-size", h.grace, "org:member", PlatformSize{CPUMillicores: 1000, MemoryBytes: 1 << 30})
	assert.Equal(t, http.StatusForbidden, status)
	assert.Equal(t, "only an organization admin can change its sandbox size", refused["error"])
	status, _ = hostedCall(t, h.base, http.MethodDelete, "/api/sandbox-size", h.grace, "org:member", nil)
	assert.Equal(t, http.StatusForbidden, status)
}

func TestAdminsCantSizeTheirOrganizationWhileGavelBillsMinutes(t *testing.T) {
	h := sizedHostedRuns(t, func(d *sandbox.Dispatcher) {
		d.Plans = &billing.Catalog{Default: "free", Plans: []billing.Plan{{Slug: "free", Name: "Free", Minutes: 15, Once: true}}}
	})

	status, got := hostedCall(t, h.base, http.MethodGet, "/api/sandbox-size", h.ada, "org:admin", nil)
	require.Equal(t, http.StatusOK, status, got)
	assert.Equal(t, false, got["canEdit"], "an admin can't change a size the plans' minutes count")

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		status, refused := hostedCall(t, h.base, method, "/api/sandbox-size", h.ada, "org:admin", PlatformSize{CPUMillicores: 4000, MemoryBytes: 8 << 30})
		assert.Equal(t, http.StatusForbidden, status, method)
		assert.Equal(t, "the sandbox size is fixed while gavel bills compute minutes, which are counted at that size: only a platform admin can change it", refused["error"], method)
	}
	stored, err := sandbox.OrgSize(t.Context(), h.db, h.org)
	require.NoError(t, err)
	assert.Nil(t, stored, "a refused size isn't stored")
}

func TestSandboxSizeWithoutSubstrate(t *testing.T) {
	h := newHostedRuns(t, nil)

	status, body := hostedGet(t, h.base, "/api/sandbox-size", h.grace)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "--sandbox substrate")
}
