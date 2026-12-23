// Takes over, for hosted serve, the agent runs the pod a deploy replaced left running, and reclaims
// the other prompt runs whose driver is gone, so none reads as in flight forever.
package main

import (
	"context"
	"errors"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/runowner"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/sandbox"
	"gorm.io/gorm"
)

// orphanedRunInterval is how often hosted serve looks for runs whose driver is gone. A driver is
// gone once it has missed its heartbeats for runowner.HeartbeatTTL.
var orphanedRunInterval = time.Minute

// reclaimOrphanedRunsEvery cancels the pending and running prompt runs of every organization whose
// driver is gone, now and every orphanedRunInterval until ctx ends. A run waiting on an answer
// has no driver and is left to wait. Before each pass, takeOver, when set, takes over the runs
// the serve before left running where they run, which this serve then drives. After each pass,
// release, when set, frees the sandboxes of the runs reclaimed, which nothing drives any more.
func reclaimOrphanedRunsEvery(ctx context.Context, db *captaindb.DB, takeOver, release func(context.Context) (int, error)) {
	ticker := time.NewTicker(orphanedRunInterval)
	defer ticker.Stop()
	for {
		if takeOver != nil {
			taken, err := takeOver(ctx)
			if err != nil && ctx.Err() == nil {
				logger.Warnf("take over the agent runs the serve before left running: %v", err)
			}
			if taken > 0 {
				logger.Infof("took over %d agent runs the serve before left running", taken)
			}
		}
		reclaimed, err := runowner.ReclaimOrphans(ctx, db)
		if err != nil && ctx.Err() == nil {
			logger.Warnf("reclaim the prompt runs whose driver is gone: %v", err)
		}
		if reclaimed > 0 {
			logger.Infof("reclaimed %d prompt runs whose driver is gone", reclaimed)
		}
		if release != nil {
			released, err := release(ctx)
			if err != nil && ctx.Err() == nil {
				logger.Warnf("release the sandboxes of the runs whose prompt run was reclaimed: %v", err)
			}
			if released > 0 {
				logger.Infof("released the sandboxes of %d runs whose prompt run was reclaimed", released)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// takeOverDetachedRuns takes over, through their organizations' Servers, the agent runs the serve
// before left running, returning how many it took over. A run it fails to take over is tried
// again on the next pass, until it is reclaimed once its driver has stopped reporting.
func takeOverDetachedRuns(ctx context.Context, db *gorm.DB, orgs *ui.OrgServers) (int, error) {
	runs, err := sandbox.DetachedRuns(ctx, db)
	if err != nil {
		return 0, err
	}
	taken := 0
	var failures []error
	for _, run := range runs {
		if err := orgs.TakeOverRun(ctx, run); err != nil {
			failures = append(failures, err)
			continue
		}
		taken++
	}
	return taken, errors.Join(failures...)
}
