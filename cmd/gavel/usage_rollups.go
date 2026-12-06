// Runs the usage rollups from gavel serve: recounts Captain's model calls changed since the last pass
// and rolls closed hours of runs and sticky sandboxes, at startup and every usage.rollup.interval.
package main

import (
	"context"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/retention"
	"github.com/flanksource/gavel/platform"
	"gorm.io/gorm"
)

// startUsageRollups runs a pass now and then every usage.rollup.interval (15s by default) until ctx
// ends: how soon a call Captain files itself, rather than through gavel, reaches the budgets.
// runLifetime is the longest a run can last; zero without a sandbox, which leaves no runs to roll.
func startUsageRollups(ctx context.Context, db *gorm.DB, runLifetime time.Duration) error {
	interval, err := retention.Window("usage.rollup.interval", 15*time.Second)
	if err != nil {
		return err
	}
	store := platform.Store{DB: db}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			if _, err := store.RecountChangedCalls(ctx); err != nil && ctx.Err() == nil {
				logger.Warnf("usage rollups: %v", err)
			}
			if runLifetime > 0 {
				if _, err := store.RollClosedHours(ctx, runLifetime); err != nil && ctx.Err() == nil {
					logger.Warnf("usage rollups: %v", err)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return nil
}
