// Measures how much each of an organization's sticky sandboxes ran and how much of that its runs
// used, over the last day, week and month: up time from its environment's spans, busy time and runs
// from the runs it held.
package sandbox

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// StickyUtilization is how much a sticky sandbox ran and was used in each window, the last day,
// week and month.
type StickyUtilization struct {
	Sandbox uuid.UUID           `json:"sandbox"`
	Name    string              `json:"name"`
	Windows []UtilizationWindow `json:"windows"`
}

// UtilizationWindow is a sticky sandbox's use in one window: UpSeconds its environment ran, the
// time it counts in usage and budgets, BusySeconds runs used it, and Runs the runs started in it.
type UtilizationWindow struct {
	Window      string  `json:"window"`
	UpSeconds   float64 `json:"upSeconds"`
	BusySeconds float64 `json:"busySeconds"`
	Runs        int     `json:"runs"`
}

// utilizationWindows are the windows utilization is measured over, as Postgres intervals.
var utilizationWindows = []struct{ name, interval string }{{"1d", "1 day"}, {"7d", "7 days"}, {"30d", "30 days"}}

// Utilization is how much each of org's sticky sandboxes, by name, deleted ones left out, ran and
// was used in each window until now. A run serve left running counts only as long as a run can
// live, runLifetime.
func (s *StickySandboxes) Utilization(ctx context.Context, org uuid.UUID, runLifetime time.Duration) ([]StickyUtilization, error) {
	var rows []struct {
		ID   uuid.UUID `gorm:"column:id"`
		Name string    `gorm:"column:name"`
		UtilizationWindow
	}
	if err := s.DB.WithContext(ctx).Raw(`
		WITH windows (position, name, since) AS (
			VALUES (1, ?, now() - ?::interval), (2, ?, now() - ?::interval), (3, ?, now() - ?::interval)
		),
		runs AS (
			SELECT sticky_sandbox_id, started_at,
				LEAST(COALESCE(finished_at, now()), started_at + ? * interval '1 second') AS ended_at
			FROM sandbox_runs WHERE org_id = ? AND sticky_sandbox_id IS NOT NULL AND started_at IS NOT NULL
		)
		SELECT sandboxes.id, sandboxes.name, windows.name AS window,
			COALESCE((SELECT sum(EXTRACT(EPOCH FROM COALESCE(spans.ended_at, now()) - GREATEST(spans.started_at, windows.since)))
				FROM sticky_sandbox_spans spans
				WHERE spans.sandbox_id = sandboxes.id AND COALESCE(spans.ended_at, now()) > windows.since), 0) AS up_seconds,
			COALESCE((SELECT sum(EXTRACT(EPOCH FROM runs.ended_at - GREATEST(runs.started_at, windows.since)))
				FROM runs WHERE runs.sticky_sandbox_id = sandboxes.id AND runs.ended_at > windows.since), 0) AS busy_seconds,
			(SELECT count(*) FROM runs WHERE runs.sticky_sandbox_id = sandboxes.id AND runs.started_at >= windows.since) AS runs
		FROM sticky_sandboxes sandboxes CROSS JOIN windows
		WHERE sandboxes.org_id = ? AND sandboxes.deleted_at IS NULL
		ORDER BY sandboxes.name, windows.position`,
		utilizationWindows[0].name, utilizationWindows[0].interval,
		utilizationWindows[1].name, utilizationWindows[1].interval,
		utilizationWindows[2].name, utilizationWindows[2].interval,
		runLifetime.Seconds(), org, org).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("measure the utilization of organization %s's sticky sandboxes: %w", org, err)
	}
	utilization := []StickyUtilization{}
	for _, row := range rows {
		if len(utilization) == 0 || utilization[len(utilization)-1].Sandbox != row.ID {
			utilization = append(utilization, StickyUtilization{Sandbox: row.ID, Name: row.Name})
		}
		last := &utilization[len(utilization)-1]
		last.Windows = append(last.Windows, row.UtilizationWindow)
	}
	return utilization, nil
}
