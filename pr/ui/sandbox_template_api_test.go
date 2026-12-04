// Tests /api/sandbox-template: every member sees the substrate template their organization's runs
// are created from, what it runs and what runs may reach, without anything being made.
package ui

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/flanksource/gavel/sandbox"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMembersSeeTheTemplateTheirOrganizationsRunsAreCreatedFrom(t *testing.T) {
	h := stickyHostedRuns(t)

	status, body := hostedGet(t, h.base, "/api/sandbox-template", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var before SandboxTemplate
	require.NoError(t, json.Unmarshal([]byte(body), &before))
	assert.Regexp(t, "^gavel-", before.Name)
	assert.Empty(t, before.UID, "not made until a run or sticky sandbox needs it")
	assert.Equal(t, "gavel-runner", before.Base)
	assert.Equal(t, PlatformSize{CPUMillicores: 2000, MemoryBytes: 4 << 30}, before.Size)
	assert.Equal(t, append(append([]string{}, sandbox.DefaultSubstrateEgress...), "proxy.example.com"), before.Egress)

	status, created := hostedCall(t, h.base, http.MethodPost, "/api/sticky-sandboxes", h.ada, "org:admin", map[string]any{"name": "cache"})
	require.Equal(t, http.StatusCreated, status, created)
	status, body = hostedGet(t, h.base, "/api/sandbox-template", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var after SandboxTemplate
	require.NoError(t, json.Unmarshal([]byte(body), &after))
	assert.Equal(t, before.Name, after.Name)
	assert.NotEmpty(t, after.UID, "the sticky sandbox made it")
}

func TestSandboxTemplateWithoutSubstrate(t *testing.T) {
	h := newHostedRuns(t, nil)

	status, body := hostedGet(t, h.base, "/api/sandbox-template", h.grace)
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "an organization's sandbox template is a substrate actor template: serve runs without --sandbox substrate")
}
