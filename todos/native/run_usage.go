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
	PromptRunID      uuid.UUID `json:"-"`
	DurationMS       int64     `json:"durationMs"`
	CostUSD          float64   `json:"costUsd"`
	InputTokens      int64     `json:"inputTokens"`
	OutputTokens     int64     `json:"outputTokens"`
	ReasoningTokens  int64     `json:"reasoningTokens"`
	CacheReadTokens  int64     `json:"cacheReadTokens"`
	CacheWriteTokens int64     `json:"cacheWriteTokens"`
	TotalTokens      int64     `json:"totalTokens"`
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
// A run's time stops when it finishes, and while it waits for an answer.
const issueRunThreads = `
	runs AS MATERIALIZED (
		SELECT link.issue_id, run.id AS run_id,
		       GREATEST(0, EXTRACT(EPOCH FROM COALESCE(
		           run.finished_at,
		           CASE WHEN run.state = 'waiting' THEN run.updated_at END,
		           statement_timestamp()) - run.started_at) * 1000) AS duration_ms,
		       COALESCE(run.started_at, run.queued_at) AS began_at,
		       COALESCE(root.id, run.session_id) AS root_id
		FROM selected
		JOIN todo_issue_prompt_runs AS link ON link.issue_id = selected.id
		JOIN captain_prompt_runs AS run ON run.id = link.prompt_run_id
		JOIN captain_sessions AS admission ON admission.id = run.session_id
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
		       COALESCE(runs.duration_ms, 0)::bigint AS duration_ms,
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
		       sum(input_cost) AS input_cost, sum(output_cost) AS output_cost, sum(reasoning_cost) AS reasoning_cost,
		       sum(cache_read_cost) AS cache_read_cost, sum(cache_write_cost) AS cache_write_cost,
		       sum(`+callCostUSD+`) AS provider_cost_usd
		FROM calls WHERE run_id = ?
		GROUP BY 1 ORDER BY 1`, issues[0], runID,
	).Scan(&costs).Error
	return costs, err
}

// RunTotalsSelection selects the issues ListRunTotals totals.
type RunTotalsSelection struct {
	WorkspaceIDs []uuid.UUID
	// IssueID, when set, keeps only that issue.
	IssueID *uuid.UUID
}

// ListRunTotals returns what all of each issue's runs came to, by issue. An issue
// that never ran is absent.
//
// It reads Captain's per-session sums rather than each model call, so a listing
// stays one cheap query however long the histories are.
func (r *Repository) ListRunTotals(ctx context.Context, selection RunTotalsSelection) (map[uuid.UUID]types.RunTotals, error) {
	where := `issue.workspace_id IN ? AND ` + inOrgWorkspace("issue.workspace_id")
	args := []any{selection.WorkspaceIDs, r.org}
	if selection.IssueID != nil {
		where += ` AND issue.id = ?`
		args = append(args, *selection.IssueID)
	}
	var rows []struct {
		IssueID    uuid.UUID
		Runs       int
		CostUSD    float64
		DurationMS int64
	}
	if err := r.db.WithContext(ctx).Raw(`
		WITH RECURSIVE selected AS (
			SELECT issue.id FROM todo_issues AS issue WHERE `+where+`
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
		GROUP BY runs.issue_id`, args...,
	).Scan(&rows).Error; err != nil {
		return nil, err
	}
	totals := make(map[uuid.UUID]types.RunTotals, len(rows))
	for _, row := range rows {
		totals[row.IssueID] = types.RunTotals{Runs: row.Runs, CostUSD: row.CostUSD, DurationMS: row.DurationMS}
	}
	return totals, nil
}
