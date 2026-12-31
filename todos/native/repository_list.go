package native

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// CountIssuesByStatus groups the given workspaces' top-level issues by workspace
// and the four columns the derived TODO status is a function of, in one query
// however many workspaces are asked for. Callers fold the groups through the same
// derivation List uses, so counting never has to materialize issue bodies. It
// joins the sources of those columns rather than todo_issue_overview, which
// summarizes every issue's session transcript.
//
// Children are left out: a backlog counts the work it lists, and a child is
// listed under its parent rather than beside it. ListIssues still returns them.
// Archived issues are left out too: lists hide them unless asked.
func (r *Repository) CountIssuesByStatus(ctx context.Context, workspaceIDs []uuid.UUID) ([]IssueStatusCount, error) {
	if len(workspaceIDs) == 0 {
		return nil, fmt.Errorf("%w: at least one workspace ID is required to count issues", ErrInvalidInput)
	}
	var counts []IssueStatusCount
	visible, visibleArgs := visibleIssue(ctx, "issue")
	result := r.db.WithContext(ctx).Raw(`
		SELECT issue.workspace_id,
		       issue.status,
		       COALESCE(runtime.execution_state, 'idle') AS execution_state,
		       COALESCE(link.step_kind::text, '')        AS step_kind,
		       COALESCE(plan.approval_state::text, '')   AS approval_state,
		       COUNT(*)                                  AS count
		FROM todo_issues AS issue
		LEFT JOIN todo_issue_runtime AS runtime ON runtime.issue_id = issue.id
		LEFT JOIN todo_issue_prompt_runs AS link
		  ON link.issue_id = issue.id AND link.prompt_run_id = issue.active_prompt_run_id
		LEFT JOIN LATERAL (
		  SELECT approval_state FROM captain_session_plans WHERE id = issue.selected_plan_id OFFSET 0
		) AS plan ON true
		WHERE issue.workspace_id IN ? AND `+inOrgWorkspace("issue.workspace_id")+` AND `+visible+`
		  AND issue.parent_issue_id IS NULL AND issue.archived_at IS NULL
		GROUP BY 1, 2, 3, 4, 5`,
		append([]any{workspaceIDs, r.org}, visibleArgs...)...,
	).Scan(&counts)
	if result.Error != nil {
		return nil, result.Error
	}
	return counts, nil
}

// ListIssuePhaseRuns returns the latest prompt run per (issue, phase) for a
// whole workspace in one query, so a backlog can render per-phase status,
// progress and elapsed time without a lookup per row. Resolving a todo's phases
// as it is rendered is the N+1 that made /api/projects take 46 seconds.
//
// Two things the SQL does that the phase model does not make obvious:
//
//   - The verify phase has two sources. A standalone step_kind='verify' run is
//     the rare case; most verification happens as phase='verify' INSIDE a
//     step_kind='run' run, which is why the second arm of the UNION re-emits
//     those runs as verify. gavel_todo_issue_execution_state already folds the
//     same two sources (schema/definitions/gavel_resync_todo_activity.sql), and a verify column
//     that skipped this would read empty for almost every todo.
//   - It reads captain_prompt_run_overview rather than captain_prompt_runs. The
//     view already computes duration, iteration counts and cost that
//     ListPromptRunOverviews does not return.
//   - The workspace's runs are resolved by primary key through a LATERAL join
//     fenced with OFFSET 0, not by joining the view directly. The view computes
//     four correlated aggregates per row, and nothing pushes the workspace
//     predicate into it: a plain join makes the planner evaluate every prompt
//     run in the database — twice, once per UNION arm — and then discard all but
//     this workspace's. The fence blocks subquery pull-up so the aggregates run
//     only for the ids this workspace actually links. Removing OFFSET 0 silently
//     restores the full scan; measured on a developer database it cost 24.8ms
//     and 7752 shared buffers against 3.8ms and 1192 for this shape.
//   - The verification report never travels with the rows being ranked. A
//     report holds every check's output: 455MB across 1,441 runs on a developer
//     database, 114MB in one of them. Selected beside the other columns it was
//     detoasted for every linked run and then sorted, an 11.8s query spilling
//     480MB to disk. Only its presence is read while ranking, and only the
//     summary of the surviving verify rows is read afterwards: 0.17s.
func (r *Repository) ListIssuePhaseRuns(ctx context.Context, workspaceIDs ...uuid.UUID) ([]IssuePhaseRun, error) {
	const phaseColumns = `
		link.issue_id,
		link.prompt_run_id,
		%s AS phase,
		link.ordinal,
		run.state::text                      AS state,
		run.phase::text                      AS run_phase,
		run.started_at,
		run.finished_at,
		run.queued_at,
		run.duration_seconds,
		run.iteration_count                  AS iterations,
		run.succeeded_iteration_count        AS succeeded,
		run.failed_iteration_count           AS failed,
		run.cost_usd,
		(run.id = link.active_prompt_run_id) AS active`

	const phaseFrom = `
		FROM workspace_links AS link
		JOIN workspace_runs AS run ON run.id = link.prompt_run_id`

	var records []IssuePhaseRun
	result := r.db.WithContext(ctx).Raw(`
		WITH workspace_links AS MATERIALIZED (
			SELECT link.issue_id, link.step_kind::text AS step_kind, link.ordinal,
			       link.prompt_run_id, issue.active_prompt_run_id
			FROM todo_issue_prompt_runs AS link
			JOIN todo_issues AS issue ON issue.id = link.issue_id
			WHERE issue.workspace_id IN ? AND `+inOrgWorkspace("issue.workspace_id")+`
		),
		workspace_runs AS MATERIALIZED (
			SELECT run.id, run.state, run.phase, run.started_at, run.finished_at,
			       run.queued_at, run.duration_seconds, run.iteration_count,
			       run.succeeded_iteration_count, run.failed_iteration_count,
			       (run.latest_verification_result IS NOT NULL) AS verified, run.cost_usd
			FROM (SELECT DISTINCT prompt_run_id FROM workspace_links) AS ids
			JOIN LATERAL (
				SELECT * FROM captain_prompt_run_overview AS o
				WHERE o.id = ids.prompt_run_id
				OFFSET 0
			) AS run ON true
		),
		phase_runs AS (
			SELECT `+fmt.Sprintf(phaseColumns, "link.step_kind")+phaseFrom+`
			UNION ALL
			SELECT `+fmt.Sprintf(phaseColumns, "'verify'")+phaseFrom+`
			WHERE link.step_kind = 'run'
			  AND (run.phase = 'verify' OR run.verified)
		),
		latest AS (
			SELECT DISTINCT ON (issue_id, phase)
			       issue_id, prompt_run_id, phase, state, run_phase, started_at, finished_at,
			       duration_seconds, iterations, succeeded, failed, cost_usd, active
			FROM phase_runs
			-- queued_at leads, not ordinal: ordinals are numbered per step_kind, so
			-- for the verify phase — whose rows come from two different kinds — a
			-- standalone verify at ordinal 0 would otherwise lose to an older run at
			-- ordinal 3. Within one kind the two agree anyway.
			ORDER BY issue_id, phase, queued_at DESC NULLS LAST, ordinal DESC
		)
		SELECT latest.*,
		       CASE WHEN latest.phase = 'verify' THEN COALESCE((
		           SELECT (o.latest_verification_result -> 'summary')::text
		           FROM captain_prompt_run_overview AS o
		           WHERE o.id = latest.prompt_run_id
		       ), '') ELSE '' END AS verification_summary
		FROM latest`,
		workspaceIDs, r.org,
	).Scan(&records)
	if result.Error != nil {
		return nil, result.Error
	}
	return records, nil
}

func (r *Repository) ListIssues(ctx context.Context, workspaceID uuid.UUID) ([]Issue, error) {
	return r.ListWorkspaceIssues(ctx, IssueSelection{WorkspaceIDs: []uuid.UUID{workspaceID}})
}

// IssueSelection selects the issues ListWorkspaceIssues returns.
type IssueSelection struct {
	// IssueID, when set, keeps only that issue.
	IssueID      *uuid.UUID
	WorkspaceIDs []uuid.UUID
	// UpdatedSince, when set, keeps only issues updated, or whose active run
	// last moved (todo_issue_overview.run_at), at or after it.
	UpdatedSince time.Time
	Visibility   Visibility
	CreatedBy    string
}

func (r *Repository) ListWorkspaceIssues(ctx context.Context, selection IssueSelection) ([]Issue, error) {
	var records []issueRecord
	visible, visibleArgs := visibleIssue(ctx, "issue")
	query := `SELECT ` + issueColumns + ` FROM ` + issueFrom + ` WHERE issue.workspace_id IN ? AND ` + inOrgWorkspace("issue.workspace_id") + ` AND ` + visible
	args := append([]any{selection.WorkspaceIDs, r.org}, visibleArgs...)
	if selection.IssueID != nil {
		query += " AND issue.id = ?"
		args = append(args, *selection.IssueID)
	}
	if selection.Visibility != "" {
		query += " AND issue.visibility = ?"
		args = append(args, selection.Visibility)
	}
	if selection.CreatedBy != "" {
		query += " AND issue.created_by_user_id = ?"
		args = append(args, selection.CreatedBy)
	}
	if !selection.UpdatedSince.IsZero() {
		query += ` AND (issue.updated_at >= ? OR EXISTS (
			SELECT 1 FROM captain_prompt_runs AS run
			WHERE run.id = issue.active_prompt_run_id
			  AND COALESCE(run.finished_at, run.started_at, run.queued_at) >= ?))`
		args = append(args, selection.UpdatedSince, selection.UpdatedSince)
	}
	result := r.db.WithContext(ctx).Raw(query+` ORDER BY issue.updated_at DESC, issue.id`, args...).Scan(&records)
	if result.Error != nil {
		return nil, result.Error
	}
	issues := make([]Issue, 0, len(records))
	for _, record := range records {
		issues = append(issues, *record.issue())
	}
	return issues, nil
}

// WorkspaceSelection selects the workspaces ListOrgWorkspaces returns.
type WorkspaceSelection struct {
	// IDs, when set, keeps only these workspaces.
	IDs []uuid.UUID
	// ExcludeRootPaths drops the workspaces whose primary path is one of these.
	ExcludeRootPaths []string
}

// ListOrgWorkspaces returns the organization's selected workspaces, so a caller
// can list every workspace's issues with ListWorkspaceIssues without naming them.
func (r *Repository) ListOrgWorkspaces(ctx context.Context, selection WorkspaceSelection) ([]Workspace, error) {
	query := `SELECT ` + workspaceColumns + ` FROM ` + workspaceFrom + ` WHERE workspace.org_id = ?`
	args := []any{r.org}
	if len(selection.IDs) > 0 {
		query += ` AND workspace.id IN ?`
		args = append(args, selection.IDs)
	}
	if len(selection.ExcludeRootPaths) > 0 {
		excluded := make([]string, 0, len(selection.ExcludeRootPaths))
		for _, path := range selection.ExcludeRootPaths {
			excluded = append(excluded, normalizeWorkspacePath(path))
		}
		query += ` AND COALESCE(primary_path.path, '') NOT IN ?`
		args = append(args, excluded)
	}
	var records []workspaceRecord
	if err := r.db.WithContext(ctx).Raw(query+` ORDER BY workspace.id`, args...).Scan(&records).Error; err != nil {
		return nil, err
	}
	workspaces := make([]Workspace, 0, len(records))
	for _, record := range records {
		workspaces = append(workspaces, *record.workspace())
	}
	return workspaces, nil
}

// GetIssueByRef resolves exact workspace aliases before UUIDs so imported
// UUID-shaped aliases remain authoritative. It then accepts native UUID and
// unambiguous UUID/alias prefixes of at least MinShortReferenceLength.
func (r *Repository) GetIssueByRef(ctx context.Context, workspaceID uuid.UUID, ref string) (*Issue, error) {
	ref = normalizeToken(ref)
	if ref == "" {
		return nil, fmt.Errorf("%w: issue reference is required", ErrInvalidInput)
	}

	var exactAlias struct{ IssueID uuid.UUID }
	aliasResult := r.db.WithContext(ctx).Raw(`
		SELECT issue_id FROM todo_issue_aliases
		WHERE workspace_id = ? AND alias = ? AND `+inOrgWorkspace("workspace_id"), workspaceID, ref, r.org,
	).Scan(&exactAlias)
	if aliasResult.Error != nil {
		return nil, aliasResult.Error
	}
	if aliasResult.RowsAffected > 0 {
		return getIssue(r.db.WithContext(ctx), r.org, `workspace_id = ? AND id = ?`, workspaceID, exactAlias.IssueID)
	}

	if id, err := uuid.Parse(ref); err == nil {
		issue, err := getIssue(r.db.WithContext(ctx), r.org, `workspace_id = ? AND id = ?`, workspaceID, id)
		if err == nil || !errors.Is(err, ErrNotFound) {
			return issue, err
		}
	}

	compact := strings.ReplaceAll(ref, "-", "")
	if len(compact) < MinShortReferenceLength {
		return nil, fmt.Errorf("%w: short issue reference must contain at least %d characters", ErrInvalidInput, MinShortReferenceLength)
	}
	prefix := escapeLike(ref) + "%"
	compactPrefix := escapeLike(compact) + "%"
	var matches []struct{ IssueID uuid.UUID }
	result := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT issue_id
		FROM (
			SELECT id AS issue_id
			FROM todo_issues
			WHERE workspace_id = ?
			  AND replace(id::text, '-', '') LIKE ? ESCAPE '\'
			UNION
			SELECT issue_id
			FROM todo_issue_aliases
			WHERE workspace_id = ? AND alias LIKE ? ESCAPE '\'
		) AS matched_refs
		WHERE `+inOrgIssue("issue_id")+`
		LIMIT 2`, workspaceID, compactPrefix, workspaceID, prefix, r.org,
	).Scan(&matches)
	if result.Error != nil {
		return nil, result.Error
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("%w: issue reference %q", ErrNotFound, ref)
	case 1:
		return getIssue(r.db.WithContext(ctx), r.org, `workspace_id = ? AND id = ?`, workspaceID, matches[0].IssueID)
	default:
		return nil, fmt.Errorf("%w: issue reference %q", ErrAmbiguousReference, ref)
	}
}

// GetIssueByGlobalRef resolves issue references without consulting a runtime
// provider or requiring a workspace. Exact aliases remain authoritative over
// UUIDs, including when an alias happens to be a valid native UUID. References
// that identify issues in multiple workspaces are rejected as ambiguous.
func (r *Repository) GetIssueByGlobalRef(ctx context.Context, ref string) (*Issue, error) {
	ref = normalizeToken(ref)
	if ref == "" {
		return nil, fmt.Errorf("%w: issue reference is required", ErrInvalidInput)
	}

	var exactAliases []struct{ IssueID uuid.UUID }
	aliasResult := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT issue_id
		FROM todo_issue_aliases
		WHERE alias = ? AND `+inOrgWorkspace("workspace_id")+`
		LIMIT 2`, ref, r.org,
	).Scan(&exactAliases)
	if aliasResult.Error != nil {
		return nil, aliasResult.Error
	}
	switch len(exactAliases) {
	case 1:
		return getIssue(r.db.WithContext(ctx), r.org, `id = ?`, exactAliases[0].IssueID)
	case 2:
		return nil, fmt.Errorf("%w: issue reference %q", ErrAmbiguousReference, ref)
	}

	if id, err := uuid.Parse(ref); err == nil {
		issue, err := getIssue(r.db.WithContext(ctx), r.org, `id = ?`, id)
		if err == nil || !errors.Is(err, ErrNotFound) {
			return issue, err
		}
	}

	compact := strings.ReplaceAll(ref, "-", "")
	if len(compact) < MinShortReferenceLength {
		return nil, fmt.Errorf("%w: short issue reference must contain at least %d characters", ErrInvalidInput, MinShortReferenceLength)
	}
	prefix := escapeLike(ref) + "%"
	compactPrefix := escapeLike(compact) + "%"
	var matches []struct{ IssueID uuid.UUID }
	result := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT issue_id
		FROM (
			SELECT id AS issue_id
			FROM todo_issues
			WHERE replace(id::text, '-', '') LIKE ? ESCAPE '\'
			UNION
			SELECT issue_id
			FROM todo_issue_aliases
			WHERE alias LIKE ? ESCAPE '\'
		) AS matched_refs
		WHERE `+inOrgIssue("issue_id")+`
		LIMIT 2`, compactPrefix, prefix, r.org,
	).Scan(&matches)
	if result.Error != nil {
		return nil, result.Error
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("%w: issue reference %q", ErrNotFound, ref)
	case 1:
		return getIssue(r.db.WithContext(ctx), r.org, `id = ?`, matches[0].IssueID)
	default:
		return nil, fmt.Errorf("%w: issue reference %q", ErrAmbiguousReference, ref)
	}
}

// GetIssueBySessionRef resolves either a Captain-native session UUID or a
// provider session UUID to the one native issue whose prompt run is linked to
// that session. A provider session can have separate Gavel orchestration and
// Claude/Codex transcript rows; matching the shared provider identity bridges
// those rows without making Captain own Gavel's issue links.
func (r *Repository) GetIssueBySessionRef(ctx context.Context, ref string) (*Issue, string, error) {
	ref = normalizeToken(ref)
	parsed, err := uuid.Parse(ref)
	if err != nil {
		return nil, "", fmt.Errorf("%w: session reference must be a UUID", ErrInvalidInput)
	}
	ref = parsed.String()

	var matches []struct {
		IssueID         uuid.UUID
		SessionIdentity string
	}
	result := r.db.WithContext(ctx).Raw(`
		WITH target_sessions AS (
			SELECT id, NULLIF(btrim(provider_session_id), '') AS provider_session_id
			FROM captain_sessions
			WHERE id = ? OR provider_session_id = ?
		), candidate_sessions AS (
			SELECT DISTINCT
				session.id,
				COALESCE(NULLIF(btrim(session.provider_session_id), ''), session.id::text) AS session_identity
			FROM captain_sessions AS session
			WHERE session.id IN (SELECT id FROM target_sessions)
			   OR NULLIF(btrim(session.provider_session_id), '') IN (
				SELECT provider_session_id
				FROM target_sessions
				WHERE provider_session_id IS NOT NULL
			   )
		)
		SELECT
			link.issue_id,
			MIN(candidate.session_identity) AS session_identity
		FROM todo_issue_prompt_runs AS link
		JOIN captain_prompt_runs AS run ON run.id = link.prompt_run_id
		JOIN candidate_sessions AS candidate ON candidate.id = run.session_id
		WHERE `+inOrgIssue("link.issue_id")+`
		GROUP BY link.issue_id
		LIMIT 2`, parsed, ref, r.org,
	).Scan(&matches)
	if result.Error != nil {
		return nil, "", result.Error
	}
	switch len(matches) {
	case 0:
		return nil, "", fmt.Errorf("%w: session reference %q", ErrNotFound, ref)
	case 1:
		issue, err := getIssue(r.db.WithContext(ctx), r.org, `id = ?`, matches[0].IssueID)
		return issue, matches[0].SessionIdentity, err
	default:
		return nil, "", fmt.Errorf("%w: session reference %q", ErrAmbiguousReference, ref)
	}
}
