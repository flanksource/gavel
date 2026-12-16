// Splits what one organization used in a window into hour or day buckets for the usage chart: the
// CPU and memory its runs and sticky sandboxes held, its model calls, and its most storage held.
package platform

import (
	"context"
	"fmt"
	"strings"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/google/uuid"
)

// Step is how long a series' buckets are.
type Step string

const (
	Hour Step = "hour"
	Day  Step = "day"
)

// UsageSeries is what an organization used from From until To, bucket by bucket.
type UsageSeries struct {
	From    time.Time     `json:"from"`
	To      time.Time     `json:"to"`
	Step    Step          `json:"step"`
	Buckets []UsageBucket `json:"buckets"`
}

// UsageBucket is what an organization used from Start until the next bucket's start, or the
// series' end.
type UsageBucket struct {
	Start time.Time `json:"start"`
	// CoreSeconds and GiBSeconds count its runs and its sticky sandboxes together, as Compute does.
	CoreSeconds float64 `json:"coreSeconds"`
	GiBSeconds  float64 `json:"gibSeconds"`
	// SandboxCoreSeconds and SandboxGiBSeconds are its sticky sandboxes' share of them.
	SandboxCoreSeconds float64 `json:"sandboxCoreSeconds"`
	SandboxGiBSeconds  float64 `json:"sandboxGibSeconds"`
	// StorageBytes is the most disk its sticky sandboxes held together in the bucket's hour or day,
	// as measured; nil when none was measured in it.
	StorageBytes *int64 `json:"storageBytes,omitempty"`
	// Models are its model calls by model, filed in the bucket.
	Models []ModelSpend `json:"models"`
}

// hourlyUpTo is the longest window drawn in hours; longer ones are drawn in days.
const hourlyUpTo = 48 * time.Hour

// SeriesStep is how a window from from until to is drawn: in hours up to two days, else in days.
func SeriesStep(from, to time.Time) Step {
	if to.Sub(from) <= hourlyUpTo {
		return Hour
	}
	return Day
}

// stepLength is how long a whole bucket of step lasts.
func stepLength(step Step) time.Duration {
	if step == Hour {
		return time.Hour
	}
	return 24 * time.Hour
}

// SeriesEdges are where the buckets of a window from from until to start, in UTC as budget windows
// are, and its end: from, every whole hour or UTC midnight after it, and to.
func SeriesEdges(from, to time.Time, step Step) []time.Time {
	from, to = from.UTC(), to.UTC()
	edges := []time.Time{from}
	next := func(edge time.Time) time.Time {
		if step == Hour {
			return edge.Truncate(time.Hour).Add(time.Hour)
		}
		return time.Date(edge.Year(), edge.Month(), edge.Day()+1, 0, 0, 0, 0, time.UTC)
	}
	for edge := next(from); edge.Before(to); edge = next(edge) {
		edges = append(edges, edge)
	}
	return append(edges, to)
}

// bucketEdges pairs each bucket's start with its end, for the series queries; @edges is an
// edgesArray.
const bucketEdges = `edges AS (
			SELECT edge AS bucket_start, lead(edge) OVER (ORDER BY edge) AS bucket_end
			FROM unnest(CAST(@edges AS timestamptz[])) AS edge
		)`

// edgesArray is edges as one PostgreSQL array literal: gorm would spread a slice into a list.
func edgesArray(edges []time.Time) string {
	formatted := make([]string, len(edges))
	for i, edge := range edges {
		formatted[i] = edge.UTC().Format(time.RFC3339Nano)
	}
	return "{" + strings.Join(formatted, ",") + "}"
}

// orgSpansSeriesQuery is each bucket's share of the CPU and memory organization @org's sized runs
// and sticky sandboxes held, counted as orgRunsQuery and OrgUsage count them.
const orgSpansSeriesQuery = `
		WITH ` + bucketEdges + `, spans AS (
			SELECT false AS sticky, cpu_millicores, memory_bytes, started_at AS span_start,
				LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second') AS span_end
			FROM sandbox_runs
			WHERE org_id = @org AND started_at > CAST(@from AS timestamptz) - @lifetime * interval '1 second'
				AND cpu_millicores IS NOT NULL AND memory_bytes IS NOT NULL
			UNION ALL
			SELECT true, cpu_millicores, memory_bytes, started_at, COALESCE(ended_at, now())
			FROM ` + workspaceSpans + ` WHERE org_id = @org AND COALESCE(ended_at, now()) > @from
		), shares AS (
			SELECT edges.bucket_start, spans.sticky, spans.cpu_millicores / 1000.0 AS cores, spans.memory_bytes / 1073741824.0 AS gib,
				EXTRACT(EPOCH FROM LEAST(spans.span_end, edges.bucket_end) - GREATEST(spans.span_start, edges.bucket_start)) AS seconds
			FROM edges JOIN spans ON spans.span_end > edges.bucket_start AND spans.span_start < edges.bucket_end
			WHERE edges.bucket_end IS NOT NULL
		)
		SELECT bucket_start, sum(cores * seconds) AS core_seconds, sum(gib * seconds) AS gib_seconds,
			COALESCE(sum(cores * seconds) FILTER (WHERE sticky), 0) AS sandbox_core_seconds,
			COALESCE(sum(gib * seconds) FILTER (WHERE sticky), 0) AS sandbox_gib_seconds
		FROM shares GROUP BY bucket_start`

// orgModelsSeriesQuery is organization @org's model calls filed in each bucket, by model, counted as
// OrgUsage counts them.
const orgModelsSeriesQuery = `
		WITH ` + bucketEdges + `
		SELECT edges.bucket_start, calls.model,
			COALESCE(sum(calls.input_tokens), 0) + COALESCE(sum(calls.cache_write_tokens), 0) + COALESCE(sum(calls.output_tokens), 0)
				+ COALESCE(sum(calls.reasoning_tokens), 0) AS counted,
			COALESCE(sum(` + captaindb.ModelCallCostUSD + `), 0) AS cost_usd
		FROM edges JOIN ` + modelCallOwners + ` ON calls.created_at >= edges.bucket_start AND calls.created_at < edges.bucket_end
		WHERE ` + modelCallOwner + ` = @org AND edges.bucket_end IS NOT NULL
		GROUP BY edges.bucket_start, calls.model ORDER BY edges.bucket_start, calls.model`

// storagePeaks are the tables keeping an organization's most storage per hour and per day.
var storagePeaks = map[Step]string{Hour: "org_storage_hours", Day: "org_storage_days"}

// OrgUsageSeries is what org used from from until to, bucket by bucket, at SeriesStep's step.
// runLifetime is the longest a run can last.
func (s Store) OrgUsageSeries(ctx context.Context, org uuid.UUID, from, to time.Time, runLifetime time.Duration) (UsageSeries, error) {
	step := SeriesStep(from, to)
	edges := SeriesEdges(from, to, step)
	series := UsageSeries{From: from.UTC(), To: to.UTC(), Step: step, Buckets: make([]UsageBucket, len(edges)-1)}
	index := make(map[time.Time]int, len(series.Buckets))
	for i := range series.Buckets {
		series.Buckets[i] = UsageBucket{Start: edges[i], Models: []ModelSpend{}}
		index[edges[i]] = i
	}
	args := map[string]any{"org": org, "from": from, "edges": edgesArray(edges), "lifetime": runLifetime.Seconds()}
	db := s.DB.WithContext(ctx)

	var spans []struct {
		BucketStart        time.Time
		CoreSeconds        float64
		GiBSeconds         float64 `gorm:"column:gib_seconds"`
		SandboxCoreSeconds float64
		SandboxGiBSeconds  float64 `gorm:"column:sandbox_gib_seconds"`
	}
	if err := db.Raw(orgSpansSeriesQuery, args).Scan(&spans).Error; err != nil {
		return UsageSeries{}, fmt.Errorf("read the CPU and memory organization %s used, bucket by bucket: %w", org, err)
	}
	for _, row := range spans {
		bucket := &series.Buckets[index[row.BucketStart.UTC()]]
		bucket.CoreSeconds, bucket.GiBSeconds = row.CoreSeconds, row.GiBSeconds
		bucket.SandboxCoreSeconds, bucket.SandboxGiBSeconds = row.SandboxCoreSeconds, row.SandboxGiBSeconds
	}

	var calls []struct {
		BucketStart time.Time
		ModelSpend
	}
	if err := db.Raw(orgModelsSeriesQuery, args).Scan(&calls).Error; err != nil {
		return UsageSeries{}, fmt.Errorf("read organization %s's model calls, bucket by bucket: %w", org, err)
	}
	for _, row := range calls {
		bucket := &series.Buckets[index[row.BucketStart.UTC()]]
		bucket.Models = append(bucket.Models, row.ModelSpend)
	}

	// The first bucket starts within the hour or day its peak is kept for.
	var peaks []struct {
		Start    time.Time
		MaxBytes int64
	}
	if err := db.Raw(`SELECT start, max_bytes FROM `+storagePeaks[step]+` WHERE org_id = ? AND start > ? AND start < ?`,
		org, from.Add(-stepLength(step)), to).Scan(&peaks).Error; err != nil {
		return UsageSeries{}, fmt.Errorf("read the most storage organization %s held, %s by %s: %w", org, step, step, err)
	}
	for _, row := range peaks {
		start := row.Start.UTC()
		if start.Before(series.From) {
			start = series.From
		}
		series.Buckets[index[start]].StorageBytes = &row.MaxBytes
	}
	return series, nil
}
