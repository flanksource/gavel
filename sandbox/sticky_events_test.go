// Tests that what a sticky sandbox's next run finds and fixes, a crash reverted or a suspension
// resumed, is reported as the run's environment events, with the same kinds and details as a
// run's own environment.
package sandbox

import (
	"context"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stickySandboxOn is a sticky sandbox of a new organization on an in-process Substrate.
func stickySandboxOn(t *testing.T) (*StickySandboxes, *substratetest.Server, StickySandbox) {
	t.Helper()
	templates, server, org := newOrgTemplates(t, substrate.Size{})
	sticky := &StickySandboxes{DB: templates.DB, Client: templates.Client, Templates: templates}
	sandbox, err := sticky.Create(t.Context(), tenant.Scope{OrgID: org}, "cache")
	require.NoError(t, err)
	return sticky, server, sandbox
}

// acquireReports are the events a run reports while it takes sandbox for its own.
func acquireReports(t *testing.T, sticky *StickySandboxes, sandbox StickySandbox) []promptrun.EnvironmentEvent {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var reported []promptrun.EnvironmentEvent
	lease, err := sticky.Acquire(ctx, sandbox.OrgID, sticky.Join(sandbox.ID), func(event promptrun.EnvironmentEvent) {
		reported = append(reported, event)
	})
	require.NoError(t, err)
	lease.Release()
	return reported
}

func TestAStickySandboxThatCrashedIsRevertedAndItsRunSaysSo(t *testing.T) {
	sticky, server, sandbox := stickySandboxOn(t)
	environment, found := server.Environment("ate-env", sandbox.Environment)
	require.True(t, found)
	// captain's in-process Substrate reports no crash reason, so the crash has none here.
	server.Place("ate-env", sandbox.Environment, substrate.Actor{State: "crashed", Template: environment.Template})

	assert.Equal(t, []promptrun.EnvironmentEvent{{Kind: "crashed",
		Message: "sticky sandbox cache crashed and was reverted to its last durable snapshot, from its creation; what its caches gained since then is lost",
		Data:    map[string]any{"environment": sandbox.Environment, "reason": "", "reverted": true, "snapshotFrom": "its creation"}}},
		acquireReports(t, sticky, sandbox))
}

func TestASuspendedStickySandboxIsResumedAndItsRunSaysSo(t *testing.T) {
	sticky, server, sandbox := stickySandboxOn(t)
	environment, found := server.Environment("ate-env", sandbox.Environment)
	require.True(t, found)
	server.Place("ate-env", sandbox.Environment, substrate.Actor{State: "suspended", Template: environment.Template})

	assert.Equal(t, []promptrun.EnvironmentEvent{{Kind: "resumed", Message: "resuming sticky sandbox cache, which was suspended",
		Data: map[string]any{"environment": sandbox.Environment}}}, acquireReports(t, sticky, sandbox))
}
