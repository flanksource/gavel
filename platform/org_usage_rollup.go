// Rolls closed UTC hours of every organization's runs and sticky sandboxes into the compute rollups:
// the CPU and memory each held in the hour, its sticky sandboxes' share, how long its runs ran, and
// the runs it started.
package platform

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ComputeSettle is how long after an hour ends it is rolled up: a run's end is written as it ends,
// so this leaves time for writes in flight to land. Once rolled, an hour is final.
const ComputeSettle = 5 * time.Minute

// rollHoursChunk is how many hours one statement rolls, so a first pass over UsageHoursWindow is
// many short transactions rather than one long one.
const rollHoursChunk = 24

// rollHoursQuery rolls hours @from to @to of every organization: each sized run and sticky sandbox
// span clipped to the hour, counted as orgSpansSeriesQuery counts one organization's, a run left
// running counting at most @lifetime seconds; how long every run, sized or not, ran in it; and the
// runs that started in it and ran, as OrgUsage counts runs. Each hour's row replaces any rolled
// before.
const rollHoursQuery = `
	WITH hours AS (
		SELECT start, start + interval '1 hour' AS "end"
		FROM generate_series(CAST(@from AS timestamptz), CAST(@to AS timestamptz) - interval '1 hour', interval '1 hour') AS start
	), spans AS (
		SELECT org_id, false AS sticky, cpu_millicores IS NOT NULL AND memory_bytes IS NOT NULL AS sized, cpu_millicores, memory_bytes,
			started_at AS span_start, LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second') AS span_end
		FROM sandbox_runs
		WHERE started_at > CAST(@from AS timestamptz) - @lifetime * interval '1 second' AND started_at < @to
		UNION ALL
		SELECT org_id, true, true, cpu_millicores, memory_bytes, started_at, COALESCE(ended_at, now())
		FROM ` + workspaceSpans + ` WHERE started_at < @to AND (ended_at IS NULL OR ended_at > @from)
	), held AS (
		SELECT spans.org_id, hours.start,
			COALESCE(sum(spans.cpu_millicores / 1000.0 * EXTRACT(EPOCH FROM LEAST(spans.span_end, hours."end") - GREATEST(spans.span_start, hours.start))) FILTER (WHERE spans.sized), 0) AS core_seconds,
			COALESCE(sum(spans.memory_bytes / 1073741824.0 * EXTRACT(EPOCH FROM LEAST(spans.span_end, hours."end") - GREATEST(spans.span_start, hours.start))) FILTER (WHERE spans.sized), 0) AS gib_seconds,
			COALESCE(sum(EXTRACT(EPOCH FROM LEAST(spans.span_end, hours."end") - GREATEST(spans.span_start, hours.start))) FILTER (WHERE NOT spans.sticky), 0) AS run_seconds,
			COALESCE(sum(spans.cpu_millicores / 1000.0 * EXTRACT(EPOCH FROM LEAST(spans.span_end, hours."end") - GREATEST(spans.span_start, hours.start))) FILTER (WHERE spans.sticky), 0) AS sandbox_core_seconds,
			COALESCE(sum(spans.memory_bytes / 1073741824.0 * EXTRACT(EPOCH FROM LEAST(spans.span_end, hours."end") - GREATEST(spans.span_start, hours.start))) FILTER (WHERE spans.sticky), 0) AS sandbox_gib_seconds
		FROM hours JOIN spans ON spans.span_end > hours.start AND spans.span_start < hours."end"
		GROUP BY spans.org_id, hours.start
	), started AS (
		SELECT org_id, date_trunc('hour', started_at AT TIME ZONE 'UTC') AT TIME ZONE 'UTC' AS start, count(*) AS runs_started
		FROM sandbox_runs
		WHERE started_at >= @from AND started_at < @to AND cpu_millicores IS NOT NULL AND memory_bytes IS NOT NULL
			AND LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second') > started_at
		GROUP BY 1, 2
	)
	INSERT INTO org_usage_hours (org_id, start, core_seconds, gib_seconds, sandbox_core_seconds, sandbox_gib_seconds, run_seconds, runs_started)
	SELECT COALESCE(held.org_id, started.org_id), COALESCE(held.start, started.start),
		COALESCE(held.core_seconds, 0), COALESCE(held.gib_seconds, 0), COALESCE(held.sandbox_core_seconds, 0),
		COALESCE(held.sandbox_gib_seconds, 0), COALESCE(held.run_seconds, 0), COALESCE(started.runs_started, 0)
	FROM held FULL JOIN started ON started.org_id = held.org_id AND started.start = held.start
	ON CONFLICT (org_id, start) DO UPDATE SET core_seconds = EXCLUDED.core_seconds, gib_seconds = EXCLUDED.gib_seconds,
		sandbox_core_seconds = EXCLUDED.sandbox_core_seconds, sandbox_gib_seconds = EXCLUDED.sandbox_gib_seconds,
		run_seconds = EXCLUDED.run_seconds, runs_started = EXCLUDED.runs_started`

// rollDaysQuery sums every organization's hours into the days hours @from to @to fall in.
const rollDaysQuery = `
	INSERT INTO org_usage_days (org_id, start, core_seconds, gib_seconds, sandbox_core_seconds, sandbox_gib_seconds, run_seconds, runs_started)
	SELECT org_id, date_trunc('day', start AT TIME ZONE 'UTC') AT TIME ZONE 'UTC',
		sum(core_seconds), sum(gib_seconds), sum(sandbox_core_seconds), sum(sandbox_gib_seconds), sum(run_seconds), sum(runs_started)
	FROM org_usage_hours
	WHERE start >= date_trunc('day', CAST(@from AS timestamptz) AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		AND start < date_trunc('day', CAST(@to AS timestamptz) AT TIME ZONE 'UTC') AT TIME ZONE 'UTC' + interval '1 day'
	GROUP BY 1, 2
	ON CONFLICT (org_id, start) DO UPDATE SET core_seconds = EXCLUDED.core_seconds, gib_seconds = EXCLUDED.gib_seconds,
		sandbox_core_seconds = EXCLUDED.sandbox_core_seconds, sandbox_gib_seconds = EXCLUDED.sandbox_gib_seconds,
		run_seconds = EXCLUDED.run_seconds, runs_started = EXCLUDED.runs_started`

// RollClosedHours rolls every hour closed at least ComputeSettle ago and not rolled yet into
// org_usage_hours and the days they fall in, for every organization, and returns how many hours it
// rolled. runLifetime is the longest a run can last. The first pass starts at the first whole hour
// the rollups keep. Each chunk of hours moves where the rollups have rolled up to in the same
// transaction, so a failure rolls those hours again rather than skipping them.
func (s Store) RollClosedHours(ctx context.Context, runLifetime time.Duration) (int, error) {
	db := s.DB.WithContext(ctx)
	var read struct {
		Now  time.Time
		From *time.Time
	}
	if err := db.Raw(`SELECT now() AS now, (SELECT at FROM usage_rollup_progress WHERE name = 'compute_hours') AS "from"`).Scan(&read).Error; err != nil {
		return 0, fmt.Errorf("read where the compute rollups rolled up to: %w", err)
	}
	from := read.Now.UTC().Add(-UsageHoursWindow).Truncate(time.Hour).Add(time.Hour)
	if read.From != nil {
		from = read.From.UTC()
	}
	closed := read.Now.UTC().Add(-ComputeSettle).Truncate(time.Hour)
	errAdvanced := errors.New("another rollup already advanced")
	rolled := 0
	for from.Before(closed) {
		to := from.Add(rollHoursChunk * time.Hour)
		if to.After(closed) {
			to = closed
		}
		args := map[string]any{"from": from, "to": to, "lifetime": runLifetime.Seconds()}
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended('compute_hours',0))").Error; err != nil {
				return err
			}
			var advanced bool
			if err := tx.Raw("SELECT EXISTS (SELECT FROM usage_rollup_progress WHERE name='compute_hours' AND at>?)", from).Scan(&advanced).Error; err != nil {
				return err
			}
			if advanced {
				return errAdvanced
			}
			if err := tx.Exec(rollHoursQuery, args).Error; err != nil {
				return fmt.Errorf("roll the hours: %w", err)
			}
			if err := tx.Exec(rollDaysQuery, args).Error; err != nil {
				return fmt.Errorf("sum the hours into their days: %w", err)
			}
			return tx.Exec(`INSERT INTO usage_rollup_progress (name, at) VALUES ('compute_hours', @to)
				ON CONFLICT (name) DO UPDATE SET at = EXCLUDED.at`, args).Error
		})
		if errors.Is(err, errAdvanced) {
			return rolled, nil
		}
		if err != nil {
			return rolled, fmt.Errorf("roll the CPU and memory of hours %s to %s: %w", from.Format(time.RFC3339), to.Format(time.RFC3339), err)
		}
		rolled += int(to.Sub(from) / time.Hour)
		from = to
	}
	return rolled, nil
}
