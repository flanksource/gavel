package testui

import (
	"time"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/builder/workspace"
)

// States of a RemoteWork, the same words the terminal, gavel's dashboard and a
// builder's use.
const (
	RemoteQueued    = "queued"    // waits for a job slot
	RemotePreparing = "preparing" // connects, pushes, or prepares the workspace
	RemoteRunning   = "running"
	RemoteDone      = "done"
	RemoteFailed    = "failed"
)

// RemoteWork is what a run has one runner do now: a whole job, or one shard of
// a routed run.
type RemoteWork struct {
	// ID is the same in every update of the work.
	ID string `json:"id"`
	// Runner is its name. It may be "local": work of a routed run that waits for a
	// slot of this machine, which has a Route once it is placed.
	Runner string `json:"runner"`
	Kind   string `json:"kind"` // "test" or "lint"
	State  string `json:"state"`
	// Message is the state in one sentence for people, as the terminal prints it.
	Message string `json:"message"`
	// Queue is the place in line while State is RemoteQueued, if the builder tells it.
	Queue *workspace.Queue `json:"queue,omitempty"`
	// Since is when State began.
	Since time.Time `json:"since"`
	// Job is its ID on a gavel-proxy builder, and Route the ID of its status.Route in a routed run.
	Job   string `json:"job,omitempty"`
	Route int    `json:"route,omitempty"`
	// Usage is what that job uses now, or used in all once it has ended, if the builder tells it.
	Usage *client.Usage `json:"usage,omitempty"`
	// AI is what the calls to models of the work used in all so far. It is a part of the run's own (SnapshotMetadata.AI).
	AI []client.AIUsage `json:"ai,omitempty"`
}
