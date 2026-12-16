// Reads what one organization used in a window from the usage rollups: whole days and hours from
// them, and only the window's partial first hour and the hours not rolled up yet from the raw tables.
package platform

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// orgRangeQuery is the CPU and memory organization @org's sized runs and sticky sandboxes held from
// @from to @to, and how long its runs ran, counted as orgRunsQuery counts them; a run started no
// earlier than @from less @lifetime and before @to, and a span started before @to and running or
// ended after @from.
const orgRangeQuery = `
	WITH spans AS (
		SELECT false AS sticky, cpu_millicores IS NOT NULL AND memory_bytes IS NOT NULL AS sized, cpu_millicores, memory_bytes,
			GREATEST(started_at, @from) AS span_start,
			LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second', @to) AS span_end
		FROM sandbox_runs
		WHERE org_id = @org AND started_at > CAST(@from AS timestamptz) - @lifetime * interval '1 second' AND started_at < @to
		UNION ALL
		SELECT true, true, cpu_millicores, memory_bytes, GREATEST(started_at, @from), LEAST(COALESCE(ended_at, now()), @to)
		FROM ` + workspaceSpans + ` WHERE org_id = @org AND started_at < @to AND (ended_at IS NULL OR ended_at > @from)
	)
	SELECT COALESCE(sum(cpu_millicores / 1000.0 * EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE sized), 0) AS core_seconds,
		COALESCE(sum(memory_bytes / 1073741824.0 * EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE sized), 0) AS gib_seconds,
		COALESCE(sum(EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE NOT sticky), 0) AS run_seconds,
		COALESCE(sum(cpu_millicores / 1000.0 * EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE sticky), 0) AS sandbox_core_seconds,
		COALESCE(sum(memory_bytes / 1073741824.0 * EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE sticky), 0) AS sandbox_gib_seconds
	FROM spans WHERE span_end > span_start`

// unrolledRunsQuery counts organization @org's sized runs in the window from @since that the compute
// rollups don't: those started before @first that ran after @since, and those started from @rolled on.
const unrolledRunsQuery = `
	SELECT count(*) FROM sandbox_runs
	WHERE org_id = @org AND cpu_millicores IS NOT NULL AND memory_bytes IS NOT NULL
		AND ((started_at > CAST(@since AS timestamptz) - @lifetime * interval '1 second' AND started_at < @first
				AND LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second') > GREATEST(started_at, @since))
			OR (started_at >= @rolled AND LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second') > started_at))`

// rolledComputeQuery sums organization @org's compute rollups from @first to @rolled: whole days from
// @days to @daysEnd, hours for the rest.
const rolledComputeQuery = `
	SELECT COALESCE(sum(core_seconds), 0) AS core_seconds, COALESCE(sum(gib_seconds), 0) AS gib_seconds,
		COALESCE(sum(sandbox_core_seconds), 0) AS sandbox_core_seconds, COALESCE(sum(sandbox_gib_seconds), 0) AS sandbox_gib_seconds,
		COALESCE(sum(run_seconds), 0) AS run_seconds, COALESCE(sum(runs_started), 0) AS runs
	FROM (
		SELECT core_seconds, gib_seconds, sandbox_core_seconds, sandbox_gib_seconds, run_seconds, runs_started FROM org_usage_days
		WHERE org_id = @org AND start >= @days AND start < @daysEnd
		UNION ALL
		SELECT core_seconds, gib_seconds, sandbox_core_seconds, sandbox_gib_seconds, run_seconds, runs_started FROM org_usage_hours
		WHERE org_id = @org AND start >= @first AND start < @rolled AND (start < @days OR start >= @daysEnd)
	) rolled`

// rolledModelsQuery sums organization @org's model rollups from @first on, by model: whole days from
// @days to @daysEnd, hours for the rest.
const rolledModelsQuery = `
	SELECT model, sum(input) AS input, sum(output) AS output, sum(reasoning) AS reasoning, sum(cache_read) AS cache_read,
		sum(cache_write) AS cache_write, sum(cost_usd) AS cost_usd, sum(calls) AS calls, sum(other_currency_calls) AS other_currency_calls
	FROM (
		SELECT model, input, output, reasoning, cache_read, cache_write, cost_usd, calls, other_currency_calls FROM org_model_usage_days
		WHERE org_id = @org AND start >= @days AND start < @daysEnd
		UNION ALL
		SELECT model, input, output, reasoning, cache_read, cache_write, cost_usd, calls, other_currency_calls FROM org_model_usage_hours
		WHERE org_id = @org AND start >= @first AND (start < @days OR start >= @daysEnd)
	) rolled
	GROUP BY model HAVING sum(calls) <> 0 ORDER BY model`

// RolledUpOrgUsage is what org used from since until now, as OrgUsage counts it, read from the usage
// rollups: the CPU and memory of whole hours from them and of the window's partial first hour and the
// hours not rolled up yet from the raw tables, and model calls from the hour since falls in on, so
// that hour's calls count whole. Until both rollups have run it reads the raw tables, as OrgUsage.
func (s Store) RolledUpOrgUsage(ctx context.Context, org uuid.UUID, since time.Time, runLifetime time.Duration) (OrgUsage, error) {
	db := s.DB.WithContext(ctx)
	var progress struct {
		Now     time.Time
		Compute *time.Time
		Calls   *time.Time
	}
	if err := db.Raw(`SELECT now() AS now,
		(SELECT at FROM usage_rollup_progress WHERE name = 'compute_hours') AS compute,
		(SELECT at FROM usage_rollup_progress WHERE name = 'captain_model_calls') AS calls`).Scan(&progress).Error; err != nil {
		return OrgUsage{}, fmt.Errorf("read how far the usage rollups have rolled up: %w", err)
	}
	if progress.Compute == nil || progress.Calls == nil {
		return s.OrgUsage(ctx, org, since, runLifetime)
	}
	usage := OrgUsage{Since: since}
	if err := heldNow(db, org, runLifetime, &usage); err != nil {
		return OrgUsage{}, err
	}
	since, now := since.UTC(), progress.Now.UTC()
	if err := rolledUpCompute(db, org, since, now, progress.Compute.UTC(), runLifetime, &usage); err != nil {
		return OrgUsage{}, err
	}
	if err := rolledUpModels(db, org, since.Truncate(time.Hour), now, &usage); err != nil {
		return OrgUsage{}, err
	}
	return usage, nil
}

// rolledUpCompute fills in the CPU and memory org's runs and sticky sandboxes held from since until
// now: the rollups' whole hours from the first after since to rolled, where they have rolled up to,
// and the raw tables for the rest.
func rolledUpCompute(db *gorm.DB, org uuid.UUID, since, now, rolled time.Time, runLifetime time.Duration, usage *OrgUsage) error {
	first := since.Truncate(time.Hour)
	if first.Before(since) {
		first = first.Add(time.Hour)
	}
	if !first.Before(rolled) {
		// Nothing in the window rolled up yet: the raw tables count it all.
		first, rolled = since, since
	}
	var compute struct {
		CoreSeconds        float64 `gorm:"column:core_seconds"`
		GiBSeconds         float64 `gorm:"column:gib_seconds"`
		SandboxCoreSeconds float64 `gorm:"column:sandbox_core_seconds"`
		SandboxGiBSeconds  float64 `gorm:"column:sandbox_gib_seconds"`
		RunSeconds         float64 `gorm:"column:run_seconds"`
		Runs               int     `gorm:"column:runs"`
	}
	add := func() {
		usage.Compute.CoreSeconds += compute.CoreSeconds
		usage.Compute.GiBSeconds += compute.GiBSeconds
		usage.Compute.RunSeconds += compute.RunSeconds
		usage.Compute.Sandboxes.CoreSeconds += compute.SandboxCoreSeconds
		usage.Compute.Sandboxes.GiBSeconds += compute.SandboxGiBSeconds
		usage.Compute.Runs += compute.Runs
	}
	if first.Before(rolled) {
		days, daysEnd := wholeDays(first, rolled)
		if err := db.Raw(rolledComputeQuery, map[string]any{"org": org, "first": first, "rolled": rolled, "days": days, "daysEnd": daysEnd}).
			Scan(&compute).Error; err != nil {
			return fmt.Errorf("read the CPU and memory organization %s used from the rollups: %w", org, err)
		}
		add()
	}
	for _, part := range [][2]time.Time{{since, first}, {rolled, now}} {
		if !part[0].Before(part[1]) {
			continue
		}
		compute.Runs = 0
		if err := db.Raw(orgRangeQuery, map[string]any{"org": org, "from": part[0], "to": part[1], "lifetime": runLifetime.Seconds()}).
			Scan(&compute).Error; err != nil {
			return fmt.Errorf("read the CPU and memory organization %s used from %s to %s: %w", org, part[0].Format(time.RFC3339), part[1].Format(time.RFC3339), err)
		}
		add()
	}
	var unrolled int
	if err := db.Raw(unrolledRunsQuery, map[string]any{"org": org, "since": since, "first": first, "rolled": rolled, "lifetime": runLifetime.Seconds()}).
		Scan(&unrolled).Error; err != nil {
		return fmt.Errorf("count organization %s's runs the rollups don't: %w", org, err)
	}
	usage.Compute.Runs += unrolled
	return nil
}

// rolledUpModels fills in org's model calls from the hour first on, from the rollups.
func rolledUpModels(db *gorm.DB, org uuid.UUID, first, now time.Time, usage *OrgUsage) error {
	days, daysEnd := wholeDays(first, now)
	var rows []struct {
		Model string
		Tokens
		CostUSD            float64
		Calls              int
		OtherCurrencyCalls int
	}
	if err := db.Raw(rolledModelsQuery, map[string]any{"org": org, "first": first, "days": days, "daysEnd": daysEnd}).Scan(&rows).Error; err != nil {
		return fmt.Errorf("read organization %s's model calls from the rollups: %w", org, err)
	}
	usage.Models = []ModelSpend{}
	for _, row := range rows {
		counted := row.Input + row.CacheWrite + row.Output + row.Reasoning
		usage.Tokens.Input += row.Input
		usage.Tokens.Output += row.Output
		usage.Tokens.Reasoning += row.Reasoning
		usage.Tokens.CacheRead += row.CacheRead
		usage.Tokens.CacheWrite += row.CacheWrite
		usage.Tokens.Counted += counted
		usage.CostUSD += row.CostUSD
		usage.Calls += row.Calls
		usage.OtherCurrencyCalls += row.OtherCurrencyCalls
		usage.Models = append(usage.Models, ModelSpend{Model: row.Model, Counted: counted, CostUSD: row.CostUSD})
	}
	return nil
}

// wholeDays are the first and the end of the UTC days wholly from from to to; the first is not
// before the end when there are none.
func wholeDays(from, to time.Time) (time.Time, time.Time) {
	days := from.Truncate(24 * time.Hour)
	if days.Before(from) {
		days = days.Add(24 * time.Hour)
	}
	return days, to.Truncate(24 * time.Hour)
}
