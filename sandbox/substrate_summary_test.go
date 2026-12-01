// Tests that a run's events fold into a summary of where and how its substrate environment ran,
// as a hosted step's prompt run records it.
package sandbox

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSubstrateSummarySaysWhereAndHowARunsEnvironmentRan(t *testing.T) {
	id := uuid.MustParse("6f1c2d3e-4a5b-6c7d-8e9f-0a1b2c3d4e5f")
	events := []RunEvent{
		{Source: "gavel", Kind: "queued", Message: "queued"},
		{Source: "gavel", Kind: "created", Data: map[string]any{"environment": "gavel-run-1", "atespace": "ate-env", "template": "gavel-org-acme"}},
		{Source: "substrate", Kind: "assigned", Data: map[string]any{"worker": "worker-a", "pool": "default", "node": "node-1", "workerPod": "worker-a-0"}},
		{Source: "gavel", Kind: "workspace", Data: map[string]any{"repository": "/data/repos/app.git", "commit": "abc123", "bundleBytes": float64(2048)}},
		{Source: "substrate", Kind: "snapshotted", Data: map[string]any{"generation": float64(1), "locality": "node-1", "durable": true}},
		{Source: "substrate", Kind: "suspended", Data: map[string]any{"assignedNode": "node-1"}},
		{Source: "substrate", Kind: "resumed", Data: map[string]any{"worker": "worker-b", "pool": "default", "node": "node-1", "generation": float64(1)}},
		{Source: "substrate", Kind: "moved", Data: map[string]any{"from": "worker-b", "to": "worker-c", "pool": "default", "node": "node-2"}},
		{Source: "gavel", Kind: "commits", Data: map[string]any{"branch": "gavel/run", "head": "def456"}},
		{Source: "gavel", Kind: "exited", Data: map[string]any{"code": float64(2)}},
		{Source: "gavel", Kind: "delete-failed", Data: map[string]any{"environment": "gavel-run-1", "error": "object-store upload failed"}},
		{Source: "gavel", Kind: "swept", Data: map[string]any{"environment": "gavel-run-1"}},
	}

	assert.Equal(t, map[string]any{
		"sandboxRun":  id.String(),
		"environment": "gavel-run-1", "atespace": "ate-env", "template": "gavel-org-acme",
		"worker":    map[string]any{"worker": "worker-c", "pool": "default", "node": "node-2", "generation": float64(1)},
		"workspace": map[string]any{"repository": "/data/repos/app.git", "commit": "abc123", "bundleBytes": float64(2048)},
		"snapshots": []any{map[string]any{"generation": float64(1), "locality": "node-1", "durable": true}},
		"state":     "running",
		"commits":   map[string]any{"branch": "gavel/run", "head": "def456"},
		"exit":      map[string]any{"code": float64(2)},
		"end":       "swept", "deleteError": "object-store upload failed",
	}, SubstrateSummary(id, events))
}

func TestSubstrateSummaryOfARunThatHasNotReachedSubstrateNamesOnlyTheRun(t *testing.T) {
	id := uuid.New()
	assert.Equal(t, map[string]any{"sandboxRun": id.String()}, SubstrateSummary(id, []RunEvent{{Source: "gavel", Kind: "queued"}}))
}
