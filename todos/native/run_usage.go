package native

import (
	"context"
	"fmt"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

// RunUsage is what one of an issue's prompt runs spent.
type RunUsage struct {
	PromptRunID uuid.UUID `json:"-"`
	// DurationMS is the time the run worked, and WaitedMS the time it was held up
	// on an answer or an approval. Together they are its elapsed time.
	DurationMS       int64   `json:"durationMs"`
	WaitedMS         int64   `json:"waitedMs"`
	CostUSD          float64 `json:"costUsd"`
	InputTokens      int64   `json:"inputTokens"`
	OutputTokens     int64   `json:"outputTokens"`
	ReasoningTokens  int64   `json:"reasoningTokens"`
	CacheReadTokens  int64   `json:"cacheReadTokens"`
	CacheWriteTokens int64   `json:"cacheWriteTokens"`
	TotalTokens      int64   `json:"totalTokens"`
	// ContextTokens and ContextWindow describe the run's last model call, and
	// are zero when no call reported its context.
	ContextTokens int64 `json:"contextTokens"`
	ContextWindow int64 `json:"contextWindow"`
}

// issueRunThreads resolves the session thread behind every run linked to the
// issues `selected` names. It resolves a thread the way todo_issue_overview does
// for the active run: of the transcripts recorded under one provider session id,
// exactly one is the root, and its sub-agents count with it. A run whose provider
// never reported a session falls back to its admission session. Runs that resumed
// one another share a root, so a sum over threads must count each root once.
//
// A run's time leaves out what it spent waiting: on an approval or a question
// (Captain's turn requests), and parked on an ask until its answer was recorded
// (the issue's history). An ask answered from Captain is noticed only when gavel
// next reads the run, which is also when gavel ends it: that wait ends when the
// answer's turn started, or when Captain recorded the answer if that is earlier,
// and what follows the turn's end is idle too.
// Waits can overlap, as parallel tool calls each raise an
// approval, so they are merged before they are subtracted.
const issueRunThreads = `
	runs AS MATERIALIZED (
		SELECT link.issue_id, run.id AS run_id,
		       GREATEST(0, EXTRACT(EPOCH FROM clock.until - run.started_at) - waited.seconds) * 1000 AS duration_ms,
		       waited.seconds * 1000 AS waited_ms,
		       COALESCE(run.started_at, run.queued_at) AS began_at,
		       COALESCE(root.id, run.session_id) AS root_id
		FROM selected
		JOIN todo_issue_prompt_runs AS link ON link.issue_id = selected.id
		JOIN captain_prompt_runs AS run ON run.id = link.prompt_run_id
		JOIN captain_sessions AS admission ON admission.id = run.session_id
		CROSS JOIN LATERAL (
			SELECT GREATEST(run.started_at, COALESCE(
				run.finished_at,
				CASE WHEN run.state = 'waiting' AND NOT EXISTS (
					SELECT 1 FROM todo_issue_events AS answered
					WHERE answered.issue_id = link.issue_id AND answered.kind = 'ask_answered' AND answered.source = 'captain'
					  AND answered.payload->>'promptRunId' = run.id::text AND answered.created_at >= run.updated_at
				) THEN run.updated_at END,
				statement_timestamp())) AS until
		) AS clock
		CROSS JOIN LATERAL (
			SELECT COALESCE(sum(EXTRACT(EPOCH FROM upper(gap) - lower(gap))), 0) AS seconds
			FROM unnest((
				SELECT range_agg(tstzrange(run.started_at, clock.until)
				                 * tstzrange(wait.began_at, GREATEST(wait.began_at, COALESCE(wait.ended_at, 'infinity'))))
				FROM (
					WITH turns AS (
						SELECT answered.sequence, turn.started_at, turn.finished_at
						FROM todo_issue_events AS answered
						JOIN LATERAL (
							SELECT sent.started_at, sent.finished_at FROM captain_prompt_runs AS sent
							WHERE sent.session_id = run.execution_session_id AND sent.origin = 'captain'
							  AND answered.body = '**Answer (Captain):** ' || btrim(sent.prompt_markdown, E' \t\r\n')
							  AND sent.created_at > (
								SELECT max(parked.created_at) FROM todo_issue_events AS parked
								WHERE parked.issue_id = answered.issue_id AND parked.sequence < answered.sequence
								  AND parked.kind = 'lifecycle_outcome' AND parked.payload->>'status' = 'ask'
								  AND parked.payload->>'promptRunId' = run.id::text)
							ORDER BY sent.created_at, sent.id LIMIT 1
						) AS turn ON true
						WHERE answered.issue_id = link.issue_id AND answered.kind = 'ask_answered'
						  AND answered.source = 'captain' AND answered.payload->>'promptRunId' = run.id::text
					)
					SELECT request.created_at AS began_at, request.resolved_at AS ended_at
					FROM captain_turn_requests AS request
					WHERE request.prompt_run_id = run.id AND request.kind <> 'prompt'
					UNION ALL
					SELECT parked.created_at, (
						SELECT min(COALESCE(LEAST(turn.started_at, answer.recorded_at), next.created_at)) FROM todo_issue_events AS next
						LEFT JOIN turns AS turn ON turn.sequence = next.sequence
						LEFT JOIN captain_messages AS answer ON answer.id = CASE
							WHEN next.kind = 'ask_answered' AND next.source = 'captain'
							THEN split_part(next.source_id, ':', 3)::uuid END
						WHERE next.issue_id = parked.issue_id AND next.sequence > parked.sequence
						  AND next.kind IN ('ask_answered', 'lifecycle_outcome')
						  AND next.payload->>'promptRunId' = run.id::text)
					FROM todo_issue_events AS parked
					WHERE parked.issue_id = link.issue_id AND parked.kind = 'lifecycle_outcome'
					  AND parked.payload->>'status' = 'ask' AND parked.payload->>'promptRunId' = run.id::text
					UNION ALL
					SELECT turn.finished_at, (
						SELECT min(next.created_at) FROM todo_issue_events AS next
						WHERE next.issue_id = link.issue_id AND next.sequence > turn.sequence
						  AND next.kind = 'lifecycle_outcome' AND next.payload->>'promptRunId' = run.id::text)
					FROM turns AS turn WHERE turn.finished_at IS NOT NULL
				) AS wait
				WHERE run.started_at IS NOT NULL
			)) AS gap
		) AS waited
		LEFT JOIN LATERAL (
			SELECT identity.id
			FROM captain_sessions AS identity
			LEFT JOIN LATERAL (
				SELECT history_file, message_count, turn_count
				FROM captain_session_overview WHERE id = identity.id OFFSET 0
			) AS metadata ON true
			WHERE identity.provider_session_id = admission.provider_session_id
			  AND identity.source IN ('claude', 'codex', 'api')
			ORDER BY (identity.path IS NOT NULL OR metadata.history_file IS NOT NULL) DESC,
			         COALESCE(metadata.message_count > 0 OR metadata.turn_count > 0, false) DESC,
			         metadata.message_count DESC NULLS LAST, identity.id
			LIMIT 1
		) AS root ON true
	),
	thread AS (
		SELECT DISTINCT root_id, root_id AS session_id FROM runs
		UNION
		SELECT parent.root_id, child.id
		FROM thread AS parent
		JOIN captain_sessions AS child ON
			(child.parent_session_id = parent.session_id
			 OR (child.root_session_id = parent.session_id AND child.parent_session_id IS NULL))
			AND child.parent_relation IS DISTINCT FROM 'transcript'
	)`

// issueRunCalls follows issueRunThreads with every model call of those threads, each
// under the one run it counts for.
//
// Captain meters model calls per session, and stamps the prompt run only on the
// calls it makes itself: a call read from an agent's transcript names no run. So
// a call belongs to the run it names, and otherwise to the run that was latest on
// its thread when the call began.
const issueRunCalls = `,
	spans AS (
		SELECT run_id, root_id,
		       CASE WHEN row_number() OVER thread_runs = 1 THEN '-infinity' ELSE began_at END AS began_at,
		       COALESCE(lead(began_at) OVER thread_runs, 'infinity') AS until
		FROM runs
		WINDOW thread_runs AS (PARTITION BY root_id ORDER BY began_at, run_id)
	),
	calls AS (
		SELECT COALESCE(named.run_id, span.run_id) AS run_id, call.*,
		       turn.session_id = thread.root_id AS on_root,
		       COALESCE(call.started_at, turn.started_at, call.created_at) AS called_at,
		       turn.turn_index
		FROM thread
		JOIN captain_turns AS turn ON turn.session_id = thread.session_id
		JOIN captain_model_calls AS call ON call.turn_id = turn.id
		LEFT JOIN runs AS named ON named.run_id = call.prompt_run_id AND named.root_id = thread.root_id
		JOIN spans AS span ON span.root_id = thread.root_id
			AND COALESCE(call.started_at, turn.started_at, call.created_at) >= span.began_at
			AND COALESCE(call.started_at, turn.started_at, call.created_at) < span.until
	)`

// callCostUSD is what one model call cost: what the provider billed, else its list price.
const callCostUSD = `CASE WHEN upper(currency) IS DISTINCT FROM 'USD' THEN 0 WHEN provider_cost_usd > 0 THEN provider_cost_usd
	ELSE input_cost + output_cost + reasoning_cost + cache_read_cost + cache_write_cost END`

// ListRunUsage returns what each run linked to an issue spent, one row per run.
//
// Every call is counted for exactly one run, so the rows add up to the issue's
// RunTotals.
func (r *Repository) ListRunUsage(ctx context.Context, issueID uuid.UUID) ([]RunUsage, error) {
	var usage []RunUsage
	err := r.db.WithContext(ctx).Raw(`
		WITH RECURSIVE selected AS (
			SELECT ?::uuid AS id WHERE ?::uuid IN (SELECT id FROM todo_issues WHERE `+inOrgWorkspace("workspace_id")+`)
		),`+issueRunThreads+issueRunCalls+`,
		context AS (
			SELECT DISTINCT ON (run_id) run_id, context_tokens, context_window_tokens
			FROM calls
			WHERE on_root AND context_free_percent IS NOT NULL
			ORDER BY run_id, turn_index DESC, call_index DESC
		),
		spent AS (
			SELECT run_id,
			       sum(`+callCostUSD+`) AS cost_usd,
			       sum(input_tokens) AS input_tokens, sum(output_tokens) AS output_tokens,
			       sum(reasoning_tokens) AS reasoning_tokens,
			       sum(cache_read_tokens) AS cache_read_tokens, sum(cache_write_tokens) AS cache_write_tokens
			FROM calls GROUP BY run_id
		)
		SELECT runs.run_id AS prompt_run_id,
		       COALESCE(runs.duration_ms, 0)::bigint AS duration_ms, runs.waited_ms::bigint AS waited_ms,
		       COALESCE(spent.cost_usd, 0) AS cost_usd,
		       COALESCE(spent.input_tokens, 0)::bigint AS input_tokens,
		       COALESCE(spent.output_tokens, 0)::bigint AS output_tokens,
		       COALESCE(spent.reasoning_tokens, 0)::bigint AS reasoning_tokens,
		       COALESCE(spent.cache_read_tokens, 0)::bigint AS cache_read_tokens,
		       COALESCE(spent.cache_write_tokens, 0)::bigint AS cache_write_tokens,
		       COALESCE(spent.input_tokens + spent.output_tokens + spent.reasoning_tokens
		                + spent.cache_read_tokens + spent.cache_write_tokens, 0)::bigint AS total_tokens,
		       COALESCE(context.context_tokens, 0) AS context_tokens,
		       COALESCE(context.context_window_tokens, 0) AS context_window
		FROM runs
		LEFT JOIN spent ON spent.run_id = runs.run_id
		LEFT JOIN context ON context.run_id = runs.run_id`,
		issueID, issueID, r.org,
	).Scan(&usage).Error
	return usage, err
}

// ListRunCosts returns what one run linked to an issue spent on each model, or
// ErrNotFound when the run did not run in session, its admission or agent session.
// The costs add up to the run's RunUsage, also when the session holds other runs.
func (r *Repository) ListRunCosts(ctx context.Context, session, runID uuid.UUID) (api.Costs, error) {
	db := r.db.WithContext(ctx)
	var issues []uuid.UUID
	if err := db.Raw(`
		SELECT link.issue_id FROM todo_issue_prompt_runs AS link
		JOIN captain_prompt_runs AS run ON run.id = link.prompt_run_id
		WHERE run.id = ? AND (run.session_id = ? OR run.execution_session_id = ?) AND `+inOrgIssue("link.issue_id"),
		runID, session, session, r.org,
	).Scan(&issues).Error; err != nil {
		return nil, err
	}
	if len(issues) == 0 {
		return nil, fmt.Errorf("%w: prompt run %s of session %s", ErrNotFound, runID, session)
	}
	var costs api.Costs
	err := db.Raw(`
		WITH RECURSIVE selected AS (SELECT ?::uuid AS id),`+issueRunThreads+issueRunCalls+`
		SELECT COALESCE(model, '') AS model,
		       sum(input_tokens)::bigint AS input_tokens, sum(output_tokens)::bigint AS output_tokens,
		       sum(reasoning_tokens)::bigint AS reasoning_tokens,
		       sum(cache_read_tokens)::bigint AS cache_read_tokens, sum(cache_write_tokens)::bigint AS cache_write_tokens,
		       sum(input_tokens + output_tokens + reasoning_tokens + cache_read_tokens + cache_write_tokens)::bigint AS total_tokens,
		       COALESCE(sum(input_cost) FILTER (WHERE upper(currency) = 'USD'), 0) AS input_cost,
		       COALESCE(sum(output_cost) FILTER (WHERE upper(currency) = 'USD'), 0) AS output_cost,
		       COALESCE(sum(reasoning_cost) FILTER (WHERE upper(currency) = 'USD'), 0) AS reasoning_cost,
		       COALESCE(sum(cache_read_cost) FILTER (WHERE upper(currency) = 'USD'), 0) AS cache_read_cost,
		       COALESCE(sum(cache_write_cost) FILTER (WHERE upper(currency) = 'USD'), 0) AS cache_write_cost,
		       sum(`+callCostUSD+`) AS provider_cost_usd
		FROM calls WHERE run_id = ?
		GROUP BY 1 ORDER BY 1`, issues[0], runID,
	).Scan(&costs).Error
	return costs, err
}

// ListRunTotals returns what all the runs of each of the named issues came to, by
// issue. An issue that never ran is absent.
//
// It reads Captain's per-session sums rather than each model call, so a listing
// stays one cheap query however long the histories are.
func (r *Repository) ListRunTotals(ctx context.Context, issueIDs []uuid.UUID) (map[uuid.UUID]types.RunTotals, error) {
	if len(issueIDs) == 0 {
		return nil, nil
	}
	var rows []struct {
		IssueID    uuid.UUID
		Runs       int
		CostUSD    float64
		DurationMS int64
	}
	if err := r.db.WithContext(ctx).Raw(`
		WITH RECURSIVE selected AS (
			SELECT issue.id FROM todo_issues AS issue WHERE issue.id IN ? AND `+inOrgWorkspace("issue.workspace_id")+`
		),`+issueRunThreads+`,
		spent AS (
			SELECT thread.root_id, sum(session.cost_usd) AS cost_usd
			FROM thread
			JOIN LATERAL (
				SELECT cost_usd FROM captain_session_overview WHERE id = thread.session_id OFFSET 0
			) AS session ON true
			GROUP BY thread.root_id
		),
		costs AS (
			SELECT roots.issue_id, sum(spent.cost_usd) AS cost_usd
			FROM (SELECT DISTINCT issue_id, root_id FROM runs) AS roots
			JOIN spent ON spent.root_id = roots.root_id
			GROUP BY roots.issue_id
		)
		SELECT runs.issue_id, count(*) AS runs, COALESCE(max(costs.cost_usd), 0) AS cost_usd,
		       COALESCE(sum(runs.duration_ms), 0)::bigint AS duration_ms
		FROM runs
		LEFT JOIN costs ON costs.issue_id = runs.issue_id
		GROUP BY runs.issue_id`, issueIDs, r.org,
	).Scan(&rows).Error; err != nil {
		return nil, err
	}
	totals := make(map[uuid.UUID]types.RunTotals, len(rows))
	for _, row := range rows {
		totals[row.IssueID] = types.RunTotals{Runs: row.Runs, CostUSD: row.CostUSD, DurationMS: row.DurationMS}
	}
	return totals, nil
}
