// Recounts Captain turns into the model usage rollups: each turn's calls by organization, UTC hour and
// model, replacing what the turn counted before and applying the difference to the hours and days.
package platform

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UsageHoursWindow is how long the usage rollups keep hours and each turn's share of them: a budget
// reaches back at most 31 days, and a day more covers a window's first hour, counted whole, and the
// time between two runs of retention.
const UsageHoursWindow = 32 * 24 * time.Hour

// FirstUsageHour is the first whole hour the rollups keep at now, where their first pass starts.
func FirstUsageHour(now time.Time) time.Time {
	return now.UTC().Add(-UsageHoursWindow).Truncate(time.Hour).Add(time.Hour)
}

// modelMeasures are the columns org_model_turn_usage, org_model_usage_hours and _days share.
var modelMeasures = []string{"input", "output", "reasoning", "cache_read", "cache_write", "cost_usd", "calls", "other_currency_calls"}

// turnUsageQuery is what the calls of turns @turns filed from @from on spent, by turn, UTC hour, model
// and the organization owning the turn's session or its root session; unowned calls count for none.
const turnUsageQuery = `
	SELECT calls.turn_id, date_trunc('hour', calls.created_at AT TIME ZONE 'UTC') AT TIME ZONE 'UTC' AS start,
		calls.model, ` + modelCallOwner + ` AS org_id,
		sum(calls.input_tokens) AS input, sum(calls.output_tokens) AS output, sum(calls.reasoning_tokens) AS reasoning,
		sum(calls.cache_read_tokens) AS cache_read, sum(calls.cache_write_tokens) AS cache_write,
		sum(` + captaindb.ModelCallCostUSD + `) AS cost_usd, count(*) AS calls,
		count(*) FILTER (WHERE upper(calls.currency) <> 'USD') AS other_currency_calls
	FROM ` + modelCallOwners + `
	WHERE calls.turn_id = ANY(CAST(@turns AS uuid[])) AND calls.created_at >= @from AND ` + modelCallOwner + ` IS NOT NULL
	GROUP BY 1, 2, 3, 4`

// RecountTurns counts turns' calls into the model usage rollups again, after Captain filed, rewrote
// or pruned them or their session changed owner: each turn's rows are replaced and the difference
// from what it counted before applied to its organizations' hours and days. Calls in hours retention
// may have started deleting are left alone on both sides, so none is counted twice.
func (s Store) RecountTurns(ctx context.Context, turns []uuid.UUID) error {
	if len(turns) == 0 {
		return nil
	}
	turns = slices.Compact(sortedTurns(slices.Clone(turns)))
	args := map[string]any{
		"turns": uuidArray(turns),
		// The first whole hour retention, deleting what started before now less the window, keeps.
		"from": FirstUsageHour(time.Now()),
	}
	sums := make([]string, len(modelMeasures))
	negated := make([]string, len(modelMeasures))
	added := make([]string, len(modelMeasures))
	nonZero := make([]string, len(modelMeasures))
	for i, m := range modelMeasures {
		sums[i] = fmt.Sprintf("sum(%s) AS %s", m, m)
		negated[i] = "-" + m
		added[i] = fmt.Sprintf("%s = rollup.%s + EXCLUDED.%s", m, m, m)
		nonZero[i] = fmt.Sprintf("sum(%s) <> 0", m)
	}
	measures := strings.Join(modelMeasures, ", ")
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Two recounts of a turn at once would both take its old rows off the hours.
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(turn::text, 0))
			FROM unnest(CAST(@turns AS uuid[])) AS turn ORDER BY turn`, args).Error; err != nil {
			return fmt.Errorf("lock the turns: %w", err)
		}
		// Only the turns whose count differs are written: the change feed recounts many unchanged.
		var changed []string
		if err := tx.Raw(`
			WITH fresh AS (`+turnUsageQuery+`),
			old AS (SELECT * FROM org_model_turn_usage WHERE turn_id = ANY(CAST(@turns AS uuid[])) AND start >= @from)
			SELECT DISTINCT turn_id::text FROM (
				SELECT turn_id FROM (SELECT turn_id, org_id, start, model, `+measures+` FROM fresh
					UNION ALL SELECT turn_id, org_id, start, model, `+strings.Join(negated, ", ")+` FROM old) changes
				GROUP BY turn_id, org_id, start, model
				HAVING `+strings.Join(nonZero, " OR ")+`) differing`, args).Scan(&changed).Error; err != nil {
			return fmt.Errorf("compare the turns with what they counted: %w", err)
		}
		if len(changed) == 0 {
			return nil
		}
		args["turns"] = "{" + strings.Join(changed, ",") + "}"
		if err := tx.Exec(`
			WITH fresh AS (`+turnUsageQuery+`),
			old AS (SELECT * FROM org_model_turn_usage WHERE turn_id = ANY(CAST(@turns AS uuid[])) AND start >= @from),
			delta AS (
				SELECT org_id, start, model, `+strings.Join(sums, ", ")+`
				FROM (SELECT org_id, start, model, `+measures+` FROM fresh
					UNION ALL SELECT org_id, start, model, `+strings.Join(negated, ", ")+` FROM old) changes
				GROUP BY org_id, start, model
				HAVING `+strings.Join(nonZero, " OR ")+`),
			hours AS (
				INSERT INTO org_model_usage_hours AS rollup (org_id, start, model, `+measures+`)
				SELECT org_id, start, model, `+measures+` FROM delta
				ON CONFLICT (org_id, start, model) DO UPDATE SET `+strings.Join(added, ", ")+`)
			INSERT INTO org_model_usage_days AS rollup (org_id, start, model, `+measures+`)
			SELECT org_id, date_trunc('day', start AT TIME ZONE 'UTC') AT TIME ZONE 'UTC', model, `+strings.Join(sums, ", ")+`
			FROM delta GROUP BY 1, 2, 3
			ON CONFLICT (org_id, start, model) DO UPDATE SET `+strings.Join(added, ", "), args).Error; err != nil {
			return fmt.Errorf("apply the difference to the hours and days: %w", err)
		}
		if err := tx.Exec(`DELETE FROM org_model_turn_usage WHERE turn_id = ANY(CAST(@turns AS uuid[])) AND start >= @from`, args).Error; err != nil {
			return fmt.Errorf("drop what the turns counted before: %w", err)
		}
		if err := tx.Exec(`INSERT INTO org_model_turn_usage (turn_id, start, model, org_id, `+measures+`)
			SELECT turn_id, start, model, org_id, `+measures+` FROM (`+turnUsageQuery+`) fresh`, args).Error; err != nil {
			return fmt.Errorf("record what the turns count now: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("recount %d Captain turns into the model usage rollups: %w", len(turns), err)
	}
	return nil
}

// uuidArray is ids as a PostgreSQL array literal, which gorm passes as one value where it would spread
// a slice into a list.
func uuidArray(ids []uuid.UUID) string {
	formatted := make([]string, len(ids))
	for i, id := range ids {
		formatted[i] = id.String()
	}
	return "{" + strings.Join(formatted, ",") + "}"
}

// ModelCallsOverlap is how far before where the last read ended each read of the change feed starts:
// a call's updated_at is when its transaction began, so one that commits after a read lands behind it.
const ModelCallsOverlap = 5 * time.Minute

// changedCallsQuery reads the next batch of Captain's model calls changed after the call at
// @after and @afterID and by @until, in the order they changed.
const changedCallsQuery = `SELECT id::text, turn_id::text, updated_at FROM captain_model_calls
	WHERE updated_at <= @until AND (updated_at, id) > (CAST(@after AS timestamptz), CAST(@afterID AS uuid))
	ORDER BY updated_at, id LIMIT @batch`

// changedCallsBatch is how many changed calls RecountChangedCalls reads at a time.
var changedCallsBatch = 1000

// RecountChangedCalls recounts the turns of Captain's model calls inserted or updated since its last
// read, less ModelCallsOverlap, and returns how many turns it recounted. Every writer of model calls
// changes updated_at, Captain's own included. The first read starts UsageHoursWindow back, as a
// call's updated_at is never before it was filed. Where it read up to is kept only once every turn
// is recounted, so a failure repeats the read rather than skipping calls.
func (s Store) RecountChangedCalls(ctx context.Context) (int, error) {
	db := s.DB.WithContext(ctx)
	var read struct {
		Until time.Time
		From  *time.Time
	}
	if err := db.Raw(`SELECT now() AS until,
		(SELECT at FROM usage_rollup_progress WHERE name = 'captain_model_calls') AS "from"`).Scan(&read).Error; err != nil {
		return 0, fmt.Errorf("read where the model usage rollups read Captain's calls up to: %w", err)
	}
	after := read.Until.Add(-UsageHoursWindow)
	if read.From != nil {
		after = read.From.Add(-ModelCallsOverlap)
	}
	afterID := uuid.Nil
	recounted := 0
	for {
		var calls []struct {
			ID        string
			TurnID    string
			UpdatedAt time.Time
		}
		if err := db.Raw(changedCallsQuery, map[string]any{"until": read.Until, "after": after, "afterID": afterID, "batch": changedCallsBatch}).
			Scan(&calls).Error; err != nil {
			return recounted, fmt.Errorf("read Captain's model calls changed since %s: %w", after.Format(time.RFC3339), err)
		}
		if len(calls) == 0 {
			break
		}
		turns := make([]uuid.UUID, 0, len(calls))
		for _, call := range calls {
			turn, err := uuid.Parse(call.TurnID)
			if err != nil {
				return recounted, fmt.Errorf("read Captain model call %s's turn %q: %w", call.ID, call.TurnID, err)
			}
			turns = append(turns, turn)
		}
		turns = slices.Compact(sortedTurns(turns))
		if err := s.RecountTurns(ctx, turns); err != nil {
			return recounted, err
		}
		recounted += len(turns)
		last := calls[len(calls)-1]
		after = last.UpdatedAt
		parsed, err := uuid.Parse(last.ID)
		if err != nil {
			return recounted, fmt.Errorf("read Captain model call ID %q: %w", last.ID, err)
		}
		afterID = parsed
	}
	if err := db.Exec(`INSERT INTO usage_rollup_progress (name, at) VALUES ('captain_model_calls', ?)
		ON CONFLICT (name) DO UPDATE SET at = EXCLUDED.at`, read.Until).Error; err != nil {
		return recounted, fmt.Errorf("record that the model usage rollups read Captain's calls up to %s: %w", read.Until.Format(time.RFC3339), err)
	}
	return recounted, nil
}

// sortedTurns sorts turns in place, in the order their locks are taken, and returns them.
func sortedTurns(turns []uuid.UUID) []uuid.UUID {
	slices.SortFunc(turns, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return turns
}
