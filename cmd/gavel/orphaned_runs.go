// Reclaims, for hosted serve, the prompt runs whose driver is gone, such as the runs the pod a
// deploy replaced was driving, so none reads as in flight forever.
package main

import (
	"context"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/runowner"
	"github.com/flanksource/commons/logger"
)

// orphanedRunInterval is how often hosted serve looks for runs whose driver is gone. A driver is
// gone once it has missed its heartbeats for runowner.HeartbeatTTL.
var orphanedRunInterval = time.Minute

// reclaimOrphanedRunsEvery cancels the pending and running prompt runs of every organization whose
// driver is gone, now and every orphanedRunInterval until ctx ends. A run waiting on an answer
// has no driver and is left to wait. After each pass, release, when set, frees the sandboxes of the
// runs reclaimed, which nothing drives any more.
func reclaimOrphanedRunsEvery(ctx context.Context, db *captaindb.DB, release func(context.Context) (int, error)) {
	ticker := time.NewTicker(orphanedRunInterval)
	defer ticker.Stop()
	for {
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
