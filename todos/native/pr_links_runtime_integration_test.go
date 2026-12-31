package native_test

import (
	"testing"

	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// runWithRuntime makes runtime the issue's latest prompt run.
func runWithRuntime(t *testing.T, db *gorm.DB, issueID uuid.UUID, runtime string) {
	t.Helper()
	runID := linkPhaseRun(t, db, issueID, native.StepRun, 0)
	require.NoError(t, db.Exec(`UPDATE captain_prompt_runs SET runtime = ?::jsonb WHERE id = ?`, runtime, runID).Error)
	require.NoError(t, db.Exec(`UPDATE todo_issues SET active_prompt_run_id = ? WHERE id = ?`, runID, issueID).Error)
}

// A PR page names the agent behind each linked todo by the runtime its latest
// run resolved, or the one it asked for while nothing has resolved yet.
func TestPRLinkedIssuesCarryTheLatestRunRuntime(t *testing.T) {
	repo, db, _ := openExecutionRepository(t)
	ctx := t.Context()
	workspace, err := repo.CreateWorkspace(ctx, native.CreateWorkspaceInput{RepoKey: "github.com/acme/widgets"})
	require.NoError(t, err)
	const url = "https://github.com/acme/widgets/pull/12"
	create := func(title string) *native.Issue {
		issue, err := repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: workspace.ID, Title: title, PR: &types.PR{Number: 12, URL: url}})
		require.NoError(t, err)
		return issue
	}
	resolved, requested, never := create("resolved"), create("requested only"), create("never ran")
	runWithRuntime(t, db, resolved.ID,
		`{"requested":{"provider":"claude","model":"sonnet","effort":"medium"},"resolved":{"provider":"anthropic","model":"claude-sonnet-4-5","effort":"high"}}`)
	runWithRuntime(t, db, requested.ID, `{"requested":{"provider":"openai","model":"gpt-5.6-sol","effort":"low"}}`)

	want := map[uuid.UUID]native.RunRuntime{
		resolved.ID:  {Provider: "anthropic", Model: "claude-sonnet-4-5", Effort: "high"},
		requested.ID: {Provider: "openai", Model: "gpt-5.6-sol", Effort: "low"},
		never.ID:     {},
	}
	runtimes := func(linked []native.PRLinkedIssue) map[uuid.UUID]native.RunRuntime {
		out := map[uuid.UUID]native.RunRuntime{}
		for _, entry := range linked {
			if _, ours := want[entry.Issue.ID]; ours {
				out[entry.Issue.ID] = entry.Runtime
			}
		}
		return out
	}

	perPR, err := repo.ListPRLinkedIssues(ctx, native.PRLinkedIssuesQuery{URL: url, WorkspaceID: workspace.ID})
	require.NoError(t, err)
	assert.Equal(t, want, runtimes(perPR), "the PR's own listing")

	listing, err := repo.GitHubPRLinks(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, runtimes(listing), "the PR listing index")
}
