package database

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/flanksource/captain/migrations"
	"github.com/flanksource/sqlglot-go/database/migrate/scripts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stepKindComparisons matches any comparison of a step_kind column against a
// value: `step_kind = 'run'`, `step_kind <> 'verify'`, `step_kind IN (...)`.
var stepKindComparisons = regexp.MustCompile(`step_kind\s*(=|<>|!=|IN\s*\()`)

// recordedScripts are the names Gavel's scripts are recorded under in
// schema_migration_scripts. Removing one is fine. Renaming one runs it again on
// every existing database.
var recordedScripts = []string{
	"089_drop_captain_table_hooks.sql",
	"090_prepare_runtime_state.sql",
	"095_tenancy_prepare.sql",
	"096_workflow_cache_prepare.sql",
	"102_todo_prompt_run_step_kind.sql",
	"115_backfill_todo_activity.sql",
	"116_backfill_triage_step_kind.sql",
	"120_backfill_todo_labels.sql",
	"130_task_history_storage_params.sql",
	"131_todo_storage_params.sql",
	"140_todo_prompt_run_step_open.sql",
	"141_deselect_rejected_plans.sql",
	"150_drop_commit_stat_caches.sql",
	"150_local/150_seed_local_org.sql",
	"151_tenancy_local_org.sql",
	"160_backfill_todo_pr_links.sql",
	"170_git_worktree_overview.sql",
	"171_git_repo_overview.sql",
	"180_drop_editor_file_threads.sql",
	"182_reset_line_count_caches.sql",
	"183_drop_comment_routes.sql",
	"184_comment_agent_sessions_per_session.sql",
	"185_backfill_todo_archived_at.sql",
	"186_artifact_tenant.sql",
	"186_named_model_keys.sql",
	"186_reroll_usage_hours_for_run_seconds.sql",
	"187_merge_anthropic_key_kinds.sql",
}

func loadGavelScripts(t *testing.T, hosted bool) map[string]scripts.Script {
	t.Helper()
	files, sources, err := gavelSchema(hosted)
	require.NoError(t, err)
	loaded, err := scripts.Load(scripts.LoadOptions{FS: files, Skip: []string{"definitions"}, Sources: sources})
	require.NoError(t, err)
	byID := map[string]scripts.Script{}
	for _, script := range loaded {
		byID[script.ID] = script
	}
	return byID
}

// Both variants load as one bundle, with Captain's scripts under the names Captain
// records them by and all of them ahead of Gavel's.
func TestSchemaBundleHoldsCaptainAndGavel(t *testing.T) {
	t.Parallel()
	captain, err := migrations.Bundle(migrations.DefaultSchema)
	require.NoError(t, err)
	for _, hosted := range []bool{false, true} {
		bundle, err := newSchemaBundle(hosted)
		require.NoError(t, err)
		loaded, err := scripts.Load(scripts.LoadOptions{FS: bundle.Files, Skip: []string{"definitions"}, Sources: bundle.Sources})
		require.NoError(t, err)
		gavel := loadGavelScripts(t, hosted)
		assert.Len(t, loaded, len(captain.ScriptSources)+len(gavel))
		for _, phase := range []scripts.Phase{scripts.Pre, scripts.Post} {
			var gavelStarted bool
			for _, script := range loaded {
				if script.Phase != phase {
					continue
				}
				_, isGavel := gavel[script.ID]
				assert.False(t, gavelStarted && !isGavel, "Captain's %s runs after a Gavel script", script.ID)
				gavelStarted = gavelStarted || isGavel
			}
		}
		assert.Subset(t, bundle.Exclude, captain.Exclude)
	}
}

func TestSchemaScriptsKeepTheirRecordedNames(t *testing.T) {
	t.Parallel()
	assert.ElementsMatch(t, recordedScripts, slices.Collect(maps.Keys(loadGavelScripts(t, false))))
	hosted := slices.DeleteFunc(slices.Clone(recordedScripts), func(name string) bool { return strings.HasPrefix(name, "150_local/") })
	assert.ElementsMatch(t, hosted, slices.Collect(maps.Keys(loadGavelScripts(t, true))))
}

// 116, 120, 140 and 141 follow 115, and a script with new text takes its
// dependents with it: 120 would bring back labels people deleted. 115 must keep
// the text it has always had, retired dependency name included.
func TestActivityBackfillIsNotRerun(t *testing.T) {
	t.Parallel()
	backfill := loadGavelScripts(t, false)["115_backfill_todo_activity.sql"]
	assert.Contains(t, backfill.SQL, "-- dependsOn: 110_todo_projection_functions.sql")
	assert.Equal(t, []string{"090_prepare_runtime_state.sql"}, backfill.DependsOn)
	assert.Equal(t, "6971722f2b44fe4884314a39c4f80169733420467ca3235b87d9b2c02cf7f541", fmt.Sprintf("%x", sha256.Sum256([]byte(backfill.SQL))))
}

func TestSchemaBundleIncludesCaptainProjectionSQL(t *testing.T) {
	t.Parallel()

	loaded := loadGavelScripts(t, false)
	for id, script := range loaded {
		assert.False(t, script.Always, "%s: objects to restore on every migration belong in schema/definitions", id)
	}

	prepareSQL := readEmbeddedSchemaFile(t, "schema/scripts/090_prepare_runtime_state.sql")
	assert.Contains(t, prepareSQL, "-- phase: pre")
	assert.Contains(t, prepareSQL, "-- dependsOn: 089_drop_captain_table_hooks.sql",
		"090 drops the trigger functions, so the triggers using them must already be gone")
	assert.Contains(t, prepareSQL, "DROP VIEW IF EXISTS public.todo_issue_runtime")
	assert.NotContains(t, prepareSQL, "DROP TRIGGER")

	dropHooksSQL := readEmbeddedSchemaFile(t, "schema/scripts/089_drop_captain_table_hooks.sql")
	assert.Contains(t, dropHooksSQL, "-- phase: pre")
	for _, trigger := range []string{
		"gavel_todo_prompt_run_projection ON public.captain_prompt_runs",
		"gavel_todo_session_projection ON public.captain_sessions",
		"gavel_todo_session_delete_projection ON public.captain_sessions",
		"gavel_todo_turn_request_projection ON public.captain_turn_requests",
		"gavel_todo_prompt_run_iteration_projection ON public.captain_prompt_run_iterations",
	} {
		assert.Contains(t, dropHooksSQL, "DROP TRIGGER IF EXISTS "+trigger+";")
	}
	assert.Contains(t, dropHooksSQL, "DROP CONSTRAINT IF EXISTS todo_issue_prompt_runs_captain_prompt_run_fkey;")
	assert.Contains(t, dropHooksSQL, "DROP CONSTRAINT IF EXISTS todo_issue_plans_captain_plan_fkey;")
	assert.NotContains(t, dropHooksSQL, "CREATE")

	assert.Contains(t, readEmbeddedSchemaFile(t, "schema/definitions/todo_issue_plan_revision_details.sql"),
		"CREATE OR REPLACE VIEW public.todo_issue_plan_revision_details")

	// Every function the row-change projection (todoprojection/steps.go) calls.
	var functionsSQL string
	for _, fn := range []string{
		"gavel_todo_issue_execution_state",
		"gavel_touch_todo_issue", "gavel_project_todo_prompt_run",
		"gavel_touch_todo_prompt_run", "gavel_project_todo_session",
		"gavel_project_todo_turn_request", "gavel_project_todo_root_session",
		"gavel_resync_todo_activity",
	} {
		body := readEmbeddedSchemaFile(t, "schema/definitions/"+fn+".sql")
		assert.Contains(t, body, "CREATE OR REPLACE FUNCTION public."+fn+"(")
		functionsSQL += body
	}
	assert.Contains(t, functionsSQL, "GREATEST(updated_at, p_activity_at)")
	assert.GreaterOrEqual(t, strings.Count(functionsSQL, "SET search_path = pg_catalog, public"), 7)

	// Execution state is derived from what the run was asked to do — its
	// rendered spec's permission mode, the verify-only shape of its spec, its
	// phase, its iterations' verdicts — never from a step's name. Steps are
	// project-defined lifecycle data, so any literal the projection compared
	// against would be one a project may not use.
	assert.Contains(t, functionsSQL, "#>> '{permissions,mode}' = 'plan'")
	assert.Contains(t, functionsSQL, "#> '{workflow,verify}' IS NOT NULL")
	assert.Empty(t, stepKindComparisons.FindAllString(functionsSQL, -1),
		"the projection must not compare step_kind against any literal step name")

	// Durable status is written exactly once, by the Go lifecycle host's
	// OnOutcome. The projection must not race it with a second writer, and the
	// stubbed second writer it used to expose is dropped rather than kept.
	assert.NotContains(t, functionsSQL, "desired_status")
	assert.NotContains(t, functionsSQL, "UPDATE public.todo_issues\n     SET status")
	assert.NotContains(t, functionsSQL, "verification_succeeded")
	assert.NotContains(t, functionsSQL, "verification_required")
	assert.NotContains(t, functionsSQL, "{workflow,autoVerifyWithoutFixture}")
	// Gavel installs no DDL on Captain's tables: the triggers became Captain's
	// captain_row_change feed and the foreign keys Captain delete guards.
	require.NoError(t, fs.WalkDir(schemaFS, "schema/definitions", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			assert.NotRegexp(t, `(?s)CREATE TRIGGER[^;]* ON public\.captain_`, readEmbeddedSchemaFile(t, name), name)
		}
		return err
	}))

	backfillSQL := readEmbeddedSchemaFile(t, "schema/scripts/115_backfill_todo_activity.sql")
	assert.Contains(t, backfillSQL, "GREATEST(issue.updated_at, activity.activity_at)")

	// Atlas leaves a renamed-nothing CHECK alone even when its expression
	// changed, so the declared step_kind domain only reaches an existing
	// database through an explicit reconciliation script. 102 is the historical
	// one: it exists solely to admit 'triage' so the 116 backfill can write it,
	// and it is superseded by 140. Its literal is deliberately frozen rather
	// than compared against todos.hcl, which now declares the open domain.
	stepKindSQL := readEmbeddedSchemaFile(t, "schema/scripts/102_todo_prompt_run_step_kind.sql")
	assert.Contains(t, stepKindSQL, "-- phase: post")
	assert.Contains(t, stepKindSQL,
		"CHECK (step_kind = ANY (ARRAY['plan'::text, 'run'::text, 'verify'::text, 'triage'::text]))",
		"102 must keep admitting exactly the kinds the 116 backfill writes")

	triageSQL := readEmbeddedSchemaFile(t, "schema/scripts/116_backfill_triage_step_kind.sql")
	assert.Contains(t, triageSQL, "102_todo_prompt_run_step_kind.sql")

	// Lifecycle steps are project-defined data, so step_kind is an open string
	// column: 140 replaces the closed enum with a shape constraint. It has to
	// land after the triage backfill, and — because Atlas will never plan the
	// ModifyCheck itself — has to spell the declaration in todos.hcl exactly.
	stepOpenSQL := readEmbeddedSchemaFile(t, "schema/scripts/140_todo_prompt_run_step_open.sql")
	assert.Contains(t, stepOpenSQL, "-- phase: post")
	assert.Contains(t, stepOpenSQL, "-- dependsOn: 116_backfill_triage_step_kind.sql")
	assert.Contains(t, stepOpenSQL, declaredCheckExpr(t, "todo_issue_prompt_runs_step_kind_check"),
		"140 must reconcile the CHECK exactly as todos.hcl declares it")
	assert.NotContains(t, stepOpenSQL, "'triage'::text",
		"140 opens the domain rather than extending the closed enum")

	taskHistorySchema := readEmbeddedSchemaFile(t, "schema/tables/task_history.hcl")
	assert.Contains(t, taskHistorySchema, `table "task_run_history"`)
	assert.Contains(t, taskHistorySchema, `type = jsonb`)
	assert.Contains(t, taskHistorySchema, `index "idx_task_run_history_expires_at"`)

	// Atlas OSS cannot express storage parameters, so the update-in-place churn
	// settings for task_run_history live in post-phase SQL rather than the HCL.
	storageParamsSQL := readEmbeddedSchemaFile(t, "schema/scripts/130_task_history_storage_params.sql")
	assert.Contains(t, storageParamsSQL, "-- phase: post")
	assert.Contains(t, storageParamsSQL, "ALTER TABLE public.task_run_history SET (")
	assert.Contains(t, storageParamsSQL, "fillfactor = 70")
	assert.NotContains(t, taskHistorySchema, "fillfactor")
}

// declaredCheckExpr returns the expr of the named check block in todos.hcl, so
// a reconciliation script can be compared against the single declaration rather
// than against a second hand-copied literal.
func declaredCheckExpr(t *testing.T, constraint string) string {
	t.Helper()
	lines := strings.Split(readEmbeddedSchemaFile(t, "schema/tables/todos.hcl"), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != `check "`+constraint+`" {` {
			continue
		}
		require.Less(t, i+1, len(lines), "check %q declares no expr", constraint)
		expr := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i+1]), "expr ="))
		expr, err := strconv.Unquote(expr)
		require.NoError(t, err, "check %q has an unreadable expr", constraint)
		return expr
	}
	t.Fatalf("todos.hcl declares no check %q", constraint)
	return ""
}

func readEmbeddedSchemaFile(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(schemaFS, name)
	require.NoError(t, err)
	return string(data)
}
