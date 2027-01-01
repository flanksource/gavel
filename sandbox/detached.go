// Finds the agent runs a serve takes over from the one that drove them: runs still running where
// they reported they live, whose serve detached from them or stopped without detaching.
package sandbox

import (
	"context"
	"fmt"

	"github.com/flanksource/captain/pkg/runowner"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DetachedRun is an agent run that runs on in its environment with no serve following it, and the
// prompt run it is the run of.
type DetachedRun struct {
	SandboxRun, PromptRun, Org uuid.UUID
	// User started the run, Todo is the todo whose step it runs, and Repo the repository it runs
	// on; nil when the run names none.
	User, Todo, Repo *uuid.UUID
	// Detached is set when its serve detached from it; otherwise its serve stopped without, and
	// stopped reporting for runowner.HeartbeatTTL.
	Detached bool
}

// DetachedRuns are the agent runs still running where they reported their process started, whether
// or not it has said anything yet, whose prompt run hasn't finished, even as it waits on a question
// that still stands, and whose serve detached from them or stopped reporting. A run a serve has
// begun to take over is not one, unless that serve stopped reporting too.
func DetachedRuns(ctx context.Context, db *gorm.DB) ([]DetachedRun, error) {
	var runs []DetachedRun
	if err := db.WithContext(ctx).Raw(`SELECT r.id AS sandbox_run, p.id AS prompt_run, r.org_id AS org, r.user_id AS "user",
		r.todo_id AS todo, r.repo_id AS repo, last.kind = 'detached' AS detached
		FROM sandbox_runs AS r
		JOIN captain_prompt_runs AS p ON p.metadata->'substrate'->>'sandboxRun' = r.id::text
		CROSS JOIN LATERAL (SELECT e.kind FROM sandbox_run_events AS e
			WHERE e.run_id = r.id AND e.kind IN ('attached', 'detached', 'taken-over', 'adopted') ORDER BY e.id DESC LIMIT 1) AS last
		WHERE r.kind = 'agent' AND r.status IN ('provisioning', 'running') AND p.state IN ('pending', 'running', 'waiting')
			AND (last.kind = 'detached' OR p.owner_heartbeat_at IS NULL OR p.owner_heartbeat_at < now() - make_interval(secs => ?))`,
		runowner.HeartbeatTTL.Seconds()).Scan(&runs).Error; err != nil {
		return nil, fmt.Errorf("find the agent runs left running without their serve: %w", err)
	}
	return runs, nil
}
