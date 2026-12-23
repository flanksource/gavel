package workspaceusage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Change struct {
	ID        string           `json:"reservationId"`
	Workspace string           `json:"workspace"`
	Epoch     string           `json:"ledgerEpoch"`
	Version   int64            `json:"policyVersion"`
	Amounts   map[string]int64 `json:"amounts"`
}
type Event struct {
	Organization string    `json:"organization"`
	Sequence     int64     `json:"sequence"`
	Time         time.Time `json:"time"`
	Operation    string    `json:"operation"`
	Change
	Storage int64 `json:"storageBytes"`
}

const group = "gavel-history"

type History struct {
	DB       *gorm.DB
	Redis    *redis.Client
	Consumer string
}

func (h History) Run(ctx context.Context) {
	defer h.Redis.Close()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		var orgs []uuid.UUID
		if err := h.DB.WithContext(ctx).Table("proxy_budget_versions").Pluck("org_id", &orgs).Error; err != nil {
			logger.Errorf("workspace history: %v", err)
		}
		for _, org := range orgs {
			if err := h.Drain(ctx, org); err != nil && ctx.Err() == nil {
				logger.Errorf("workspace history %s: %v", org, err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (h History) Drain(ctx context.Context, org uuid.UUID) error {
	stream := "gavel:{" + org.String() + "}:checkpoints"
	if err := h.Redis.XGroupCreate(ctx, stream, group, "0").Err(); err != nil && !strings.HasPrefix(err.Error(), "BUSYGROUP") {
		if strings.Contains(err.Error(), "requires the key to exist") {
			return nil
		}
		return err
	}
	pending, err := h.Redis.XPending(ctx, stream, group).Result()
	if err != nil {
		return err
	}
	var batch []redis.XMessage
	if pending.Count > 0 {
		batch, _, err = h.Redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{Stream: stream, Group: group, Consumer: h.Consumer, MinIdle: 15 * time.Second, Start: "0-0", Count: 1000}).Result()
	} else {
		var entries []redis.XStream
		entries, err = h.Redis.XReadGroup(ctx, &redis.XReadGroupArgs{Group: group, Consumer: h.Consumer, Streams: []string{stream, ">"}, Count: 1000, Block: -1}).Result()
		if len(entries) > 0 {
			batch = entries[0].Messages
		}
	}
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil || len(batch) == 0 {
		return err
	}
	if err = h.Store(ctx, org, batch); err != nil {
		return err
	}
	ids := make([]string, len(batch))
	for i, msg := range batch {
		ids[i] = msg.ID
	}
	_, err = h.Redis.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.XAck(ctx, stream, group, ids...)
		p.XDel(ctx, stream, ids...)
		return nil
	})
	return err
}
func (h History) Store(ctx context.Context, org uuid.UUID, batch []redis.XMessage) error {
	return h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?,0))", org.String()).Error; err != nil {
			return err
		}
		var cursor struct {
			Epoch    string
			Sequence int64
		}
		if err := tx.Raw("SELECT epoch,sequence FROM proxy_usage_checkpoints WHERE org_id=? FOR UPDATE", org).Scan(&cursor).Error; err != nil {
			return err
		}
		for _, msg := range batch {
			raw, _ := msg.Values["event"].(string)
			snapshot, _ := msg.Values["snapshot"].(string)
			var event Event
			if err := json.Unmarshal([]byte(raw), &event); err != nil {
				return err
			}
			if event.Organization != org.String() || event.Epoch == "" || event.Sequence < 1 || event.Time.IsZero() || !json.Valid([]byte(snapshot)) || cursor.Epoch != "" && event.Epoch != cursor.Epoch {
				return fmt.Errorf("invalid checkpoint %s", msg.ID)
			}
			if event.Sequence <= cursor.Sequence {
				var equal bool
				if err := tx.Raw("SELECT event=?::jsonb FROM proxy_usage_history WHERE org_id=? AND epoch=? AND sequence=?", raw, org, event.Epoch, event.Sequence).Scan(&equal).Error; err != nil {
					return err
				}
				if !equal {
					return fmt.Errorf("conflicting checkpoint %d", event.Sequence)
				}
				continue
			}
			// gavel-proxy drops the oldest checkpoints of a stream nothing has read yet.
			if cursor.Epoch != "" && event.Sequence != cursor.Sequence+1 {
				return fmt.Errorf("checkpoint gap after %d", cursor.Sequence)
			}
			if err := record(tx, event, raw, snapshot); err != nil {
				return err
			}
			cursor.Epoch, cursor.Sequence = event.Epoch, event.Sequence
		}
		return nil
	})
}
func record(tx *gorm.DB, e Event, raw, snapshot string) error {
	if err := tx.Exec("INSERT INTO proxy_usage_history(org_id,epoch,sequence,observed_at,event) VALUES(?,?,?,?,?::jsonb)", e.Organization, e.Epoch, e.Sequence, e.Time, raw).Error; err != nil {
		return err
	}
	if (e.Operation == "extend" || e.Operation == "settle") && e.Amounts["seconds"] > 0 {
		if err := applyClosedUsage(tx, e); err != nil {
			return err
		}
	}
	for table, unit := range map[string]string{"org_storage_hours": "hour", "org_storage_days": "day"} {
		if err := tx.Exec("INSERT INTO "+table+"(org_id,start,max_bytes) VALUES(?,date_trunc(?,?::timestamptz,'UTC'),?) ON CONFLICT(org_id,start) DO UPDATE SET max_bytes=greatest("+table+".max_bytes,excluded.max_bytes)", e.Organization, unit, e.Time, e.Storage).Error; err != nil {
			return err
		}
	}
	return tx.Exec(`INSERT INTO proxy_usage_checkpoints(org_id,epoch,sequence,snapshot) VALUES(?,?,?,?::jsonb)
 ON CONFLICT(org_id) DO UPDATE SET epoch=excluded.epoch,sequence=excluded.sequence,snapshot=excluded.snapshot`, e.Organization, e.Epoch, e.Sequence, snapshot).Error
}

// Store deduplicates by sequence in this transaction. Add only the overlap
// already rolled up. Rebuilding old days from expired hours loses other usage.
func applyClosedUsage(tx *gorm.DB, e Event) error {
	if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended('compute_hours',0))").Error; err != nil {
		return err
	}
	var progress struct{ At time.Time }
	// Before any rollup, record where the first pass starts: it never covers usage older than that.
	if err := tx.Raw(`INSERT INTO usage_rollup_progress(name,at) VALUES('compute_hours',?)
 ON CONFLICT(name) DO UPDATE SET at=usage_rollup_progress.at RETURNING at`, platform.FirstUsageHour(time.Now())).Scan(&progress).Error; err != nil {
		return err
	}
	end := e.Time.UTC()
	if progress.At.Before(end) {
		end = progress.At
	}
	start := e.Time.UTC().Add(-time.Duration(e.Amounts["seconds"]) * time.Second)
	for start.Before(end) {
		hour := start.Truncate(time.Hour)
		until := hour.Add(time.Hour)
		if end.Before(until) {
			until = end
		}
		seconds := until.Sub(start).Seconds()
		cpu := seconds * float64(e.Amounts["millicores"]) / 1000
		memory := seconds * float64(e.Amounts["memory_bytes"]) / (1 << 30)
		for table, at := range map[string]time.Time{"org_usage_hours": hour, "org_usage_days": hour.Truncate(24 * time.Hour)} {
			if err := tx.Exec(`INSERT INTO `+table+` AS totals(org_id,start,core_seconds,gib_seconds,sandbox_core_seconds,sandbox_gib_seconds,run_seconds,runs_started)
 VALUES(?,?,?,?,?,?,0,0) ON CONFLICT(org_id,start) DO UPDATE SET
 core_seconds=totals.core_seconds+excluded.core_seconds,gib_seconds=totals.gib_seconds+excluded.gib_seconds,
 sandbox_core_seconds=totals.sandbox_core_seconds+excluded.sandbox_core_seconds,
 sandbox_gib_seconds=totals.sandbox_gib_seconds+excluded.sandbox_gib_seconds`, e.Organization, at, cpu, memory, cpu, memory).Error; err != nil {
				return err
			}
		}
		start = until
	}
	return nil
}
