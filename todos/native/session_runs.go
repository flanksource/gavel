package native

import (
	"context"
	"fmt"

	"github.com/flanksource/captain/pkg/api"
	"github.com/google/uuid"
)

// SessionRun is the newest prompt run a session executed. IssueID is uuid.Nil,
// and the issue's fields empty, when that run is linked to no selected issue.
type SessionRun struct {
	SessionID   uuid.UUID
	Worktree    *api.WorktreeState `gorm:"serializer:json"`
	WorkspaceID uuid.UUID
	IssueID     uuid.UUID
	Title       string
	Status      IssueStatus
}

type SessionRunSelection struct {
	SessionIDs []uuid.UUID
	// WorkspaceIDs are the workspaces whose issues are joined.
	WorkspaceIDs []uuid.UUID
}

// ListSessionRuns returns each selected session's newest run with its issue, in
// one query. The run is picked before its issue is joined: an unlinked retry
// must not inherit an older attempt's TODO.
func (r *Repository) ListSessionRuns(ctx context.Context, selection SessionRunSelection) ([]SessionRun, error) {
	if len(selection.SessionIDs) == 0 {
		return nil, nil
	}
	visible, visibleArgs := visibleIssue(ctx, "issue")
	var runs []SessionRun
	err := r.db.WithContext(ctx).Raw(`
		WITH latest AS (
			SELECT DISTINCT ON (execution_session_id) execution_session_id, id, workspace
			FROM captain_prompt_runs
			WHERE execution_session_id IN ?
			ORDER BY execution_session_id, created_at DESC, queued_at DESC, id DESC
		)
		SELECT latest.execution_session_id AS session_id, latest.workspace->'worktree' AS worktree,
		       issue.workspace_id, issue.id AS issue_id, issue.title, issue.status
		FROM latest
		LEFT JOIN todo_issue_prompt_runs AS link ON link.prompt_run_id = latest.id
		LEFT JOIN todo_issues AS issue ON issue.id = link.issue_id AND issue.workspace_id IN ?
			AND `+inOrgWorkspace("issue.workspace_id")+` AND `+visible,
		append([]any{selection.SessionIDs, selection.WorkspaceIDs, r.org}, visibleArgs...)...).Scan(&runs).Error
	if err != nil {
		return nil, fmt.Errorf("list the runs of %d sessions: %w", len(selection.SessionIDs), err)
	}
	return runs, nil
}
