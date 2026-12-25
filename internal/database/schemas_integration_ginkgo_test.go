package database

import (
	"context"
	"database/sql"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// openInSchemas migrates a new database into schemas and opens it as Gavel does.
// other is a pool on the same database with PostgreSQL's default search path.
func openInSchemas(ctx context.Context, name string, schemas Schemas) (db *DB, other *sql.DB, dsn string) {
	GinkgoHelper()
	lease := dbtest.ForGinkgo(dbtest.Options{Name: name})
	GinkgoT().Setenv(EnvDSN, lease.DSN())
	GinkgoT().Setenv(EnvDisable, "")
	GinkgoT().Setenv(EnvSchema, schemas.Gavel)
	GinkgoT().Setenv(EnvCaptainSchema, schemas.Captain)
	db, err := Open(ctx, WithMigrations())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { Expect(db.Close()).To(Succeed()) })
	return db, lease.SQL(), lease.DSN()
}

// schemaObjects describes every relation, constraint, trigger and function of
// a schema by its definition, except the constraint that Captain's second apply
// drops because a script adds it and its HCL does not declare it.
func schemaObjects(ctx context.Context, db *sql.DB, schema string) []string {
	GinkgoHelper()
	return queryStrings(ctx, db, `
		SELECT format('%s %s %s', c.relkind, c.relname, c.reloptions) || CASE WHEN c.relkind = 'v' THEN pg_get_viewdef(c.oid) ELSE '' END
		FROM pg_class c WHERE c.relnamespace = $1::regnamespace
		UNION ALL SELECT format('%s %s %s', conrelid::regclass, conname, pg_get_constraintdef(oid)) FROM pg_constraint
			WHERE connamespace = $1::regnamespace AND conname <> 'captain_sessions_parent_relation_valid'
		UNION ALL SELECT pg_get_triggerdef(t.oid) FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid
			WHERE c.relnamespace = $1::regnamespace AND NOT t.tgisinternal
		UNION ALL SELECT pg_get_functiondef(oid) FROM pg_proc WHERE pronamespace = $1::regnamespace
		ORDER BY 1`, schema)
}

func sqlPool(db *DB) *sql.DB {
	GinkgoHelper()
	pool, err := db.Gorm().DB()
	Expect(err).NotTo(HaveOccurred())
	return pool
}

func queryStrings(ctx context.Context, db *sql.DB, query string, args ...any) []string {
	GinkgoHelper()
	rows, err := db.QueryContext(ctx, query, args...)
	Expect(err).NotTo(HaveOccurred())
	defer func() { Expect(rows.Close()).To(Succeed()) }()
	var out []string
	for rows.Next() {
		var value string
		Expect(rows.Scan(&value)).To(Succeed())
		out = append(out, value)
	}
	Expect(rows.Err()).NotTo(HaveOccurred())
	return out
}

var _ = Describe("Configurable schemas", func() {
	DescribeTable("runs Gavel's views, functions and triggers",
		func(ctx SpecContext, name string, schemas Schemas, functionPath string) {
			db, other, dsn := openInSchemas(ctx, name, schemas)
			schemas, err := schemas.resolved()
			Expect(err).NotTo(HaveOccurred())
			gavel, captain := schemas.gavelTable, schemas.captainTable

			By("creating everything in the configured schemas")
			if schemas.Gavel != defaultSchema && schemas.Captain != defaultSchema {
				Expect(schemaObjects(ctx, other, defaultSchema)).To(BeEmpty())
			}
			Expect(queryStrings(ctx, other, `
				SELECT DISTINCT nspname FROM pg_class JOIN pg_namespace n ON n.oid = relnamespace
				WHERE relname ~ '^(todo|git|comment)_' AND relkind IN ('r', 'v')`)).To(ConsistOf(schemas.Gavel))

			By("pinning the search path of every function")
			for _, config := range queryStrings(ctx, other, `
				SELECT proname || ' ' || COALESCE(array_to_string(proconfig, ';'), 'none') FROM pg_proc
				WHERE pronamespace = $1::regnamespace AND proname LIKE 'gavel\_%' AND prosrc ~ 'captain_|gavel_|todo_|git_'`, schemas.Gavel) {
				Expect(config).To(Or(HaveSuffix(" search_path="+functionPath), HaveSuffix(` search_path="`+schemas.Gavel+`", pg_temp`),
					HaveSuffix(" search_path="+schemas.Gavel+", pg_temp")), config)
			}

			By("changing nothing when applied again")
			before := schemaObjects(ctx, other, schemas.Gavel)
			again, err := Open(ctx, WithMigrations())
			Expect(err).NotTo(HaveOccurred())
			Expect(again.Close()).To(Succeed())
			Expect(schemaObjects(ctx, other, schemas.Gavel)).To(Equal(before))

			By("finding both schemas from the application's connection")
			captainDB, err := captaindb.Use(db.Gorm())
			Expect(err).NotTo(HaveOccurred())
			workspaceID := uuid.New()
			Expect(db.Gorm().Exec(`INSERT INTO todo_workspaces (id, repo_key, display_name) VALUES (?, 'github.com/acme/schemas', 'schemas')`, workspaceID).Error).To(Succeed())
			issueID, planID := seedMigrationPlan(ctx, db.Gorm(), captainDB, workspaceID, "Plan", captaindb.PlanApprovalApproved)
			var sessionID uuid.UUID
			Expect(db.Gorm().Raw(`SELECT id FROM captain_sessions LIMIT 1`).Row().Scan(&sessionID)).To(Succeed())
			runID := uuid.New()
			Expect(db.Gorm().Exec(`INSERT INTO captain_prompt_runs (id, session_id, root_session_id, origin) VALUES (?, ?, ?, 'test')`, runID, sessionID, sessionID).Error).To(Succeed())
			Expect(db.Gorm().Exec(`INSERT INTO todo_issue_prompt_runs (issue_id, prompt_run_id, step_kind, ordinal) VALUES (?, ?, 'run', 0)`, issueID, runID).Error).To(Succeed())
			Expect(db.Gorm().Exec(`UPDATE todo_issues SET active_prompt_run_id = ? WHERE id = ?`, runID, issueID).Error).To(Succeed())

			// From here on the connection has the default search path, and a
			// temporary table that a function must not take for Gavel's.
			conn, err := other.Conn(ctx)
			Expect(err).NotTo(HaveOccurred())
			defer func() { Expect(conn.Close()).To(Succeed()) }()
			exec := func(query string, args ...any) {
				GinkgoHelper()
				_, err := conn.ExecContext(ctx, query, args...)
				Expect(err).NotTo(HaveOccurred())
			}
			value := func(query string, args ...any) (out string) {
				GinkgoHelper()
				Expect(conn.QueryRowContext(ctx, query, args...).Scan(&out)).To(Succeed())
				return out
			}
			exec(`CREATE TEMP TABLE todo_issues (id uuid, workspace_id uuid)`)
			exec(`CREATE TEMP TABLE captain_prompt_runs (id uuid)`)

			By("reading the views")
			Expect(value(`SELECT plan_id FROM `+gavel("todo_issue_plan_revision_details")+` WHERE issue_id = $1`, issueID)).To(Equal(planID.String()))
			Expect(value(`SELECT execution_state FROM `+gavel("todo_issue_runtime")+` WHERE issue_id = $1`, issueID)).To(Equal("running"))
			Expect(value(`SELECT overview_run_id FROM `+gavel("todo_issue_overview")+` WHERE issue_id = $1`, issueID)).To(Equal(runID.String()))

			By("calling the functions")
			Expect(value(`SELECT `+gavel("gavel_todo_issue_execution_state")+`($1)`, issueID)).To(Equal("running"))
			for _, project := range []struct {
				function string
				id       uuid.UUID
			}{{"gavel_project_todo_prompt_run", runID}, {"gavel_project_todo_session", sessionID}, {"gavel_project_todo_root_session", sessionID}, {"gavel_project_todo_turn_request", uuid.New()}} {
				value(`SELECT `+gavel(project.function)+`($1)`, project.id)
			}
			Expect(value(`SELECT `+gavel("gavel_touch_todo_prompt_run")+`($1, now() + interval '1 hour')`, runID)).To(Equal("1"))
			exec(`UPDATE `+gavel("todo_issues")+` SET updated_at = now() - interval '1 day' WHERE id = $1`, issueID)
			Expect(value(`SELECT ` + gavel("gavel_resync_todo_activity") + `()`)).To(Equal("1"))

			By("firing the triggers")
			listener, err := captaindb.Listen(ctx, sqlPool(db), "gavel_workspace_change")
			Expect(err).NotTo(HaveOccurred())
			exec(`INSERT INTO `+gavel("todo_issue_events")+` (issue_id, sequence, kind) VALUES ($1, 100, 'schema_test')`, issueID)
			payloads := make(chan string, 1)
			listenCtx, cancel := context.WithCancel(ctx)
			done := make(chan error, 1)
			go func() {
				done <- listener.Run(listenCtx, func(payload string) error { payloads <- payload; cancel(); return nil }, func() error { return nil })
			}()
			Eventually(payloads, "10s").Should(Receive(ContainSubstring(workspaceID.String())))
			cancel()
			Eventually(done, "10s").Should(Receive())

			repoID := uuid.New()
			exec(`INSERT INTO `+gavel("git_repos")+` (id, root_dir, common_dir) VALUES ($1, '/repo', '/repo/.git')`, repoID)
			exec(`INSERT INTO `+gavel("git_worktrees")+` (repo_id, path) VALUES ($1, '/repo')`, repoID)
			exec(`INSERT INTO `+gavel("git_branches")+` (repo_id, name, head_sha) VALUES ($1, 'main', 'abc')`, repoID)
			Expect(value(`SELECT count(*) FROM `+gavel("git_repo_overview")+` WHERE repo_id = $1`, repoID)).To(Equal("1"))
			Expect(value(`SELECT count(*) FROM `+gavel("git_worktree_overview")+` WHERE repo_id = $1`, repoID)).To(Equal("1"))
			exec(`TRUNCATE ` + gavel("git_repo_overview") + `, ` + gavel("git_worktree_overview"))
			Expect(value(`SELECT ` + gavel("gavel_git_overview_ensure") + `()`)).To(Equal("true"))

			By("guarding linked Captain rows")
			_, err = conn.ExecContext(ctx, `DELETE FROM `+captain("captain_plans")+` WHERE id = $1`, planID)
			Expect(err).To(MatchError(MatchRegexp(`"?` + schemas.Gavel + `"?\.todo_issue_plans\.plan_id`)))

			By("sweeping ownership rows in the configured schemas")
			Expect(sweepOwnershipOrphans(ctx, dsn, schemas)).To(Succeed())
		},
		Entry("both in public", "gavel_schemas_default", Schemas{}, "public, pg_temp"),
		Entry("Gavel in its own schema", "gavel_schemas_gavel", Schemas{Gavel: "gavel"}, "gavel, public, pg_temp"),
		Entry("Captain in its own schema", "gavel_schemas_captain", Schemas{Captain: "captain"}, "public, captain, pg_temp"),
		Entry("each in its own schema", "gavel_schemas_both", Schemas{Gavel: "gavel", Captain: "captain"}, "gavel, captain, pg_temp"),
		// Captain does not quote its own schema, so only Gavel's can be a reserved word.
		Entry("Gavel's schema named by a reserved word", "gavel_schemas_reserved", Schemas{Gavel: "user", Captain: "captain"}, `"user", captain, pg_temp`),
	)

	It("leaves an older Gavel in public alone when installed beside it", func(ctx SpecContext) {
		_, other, dsn := openInSchemas(ctx, "gavel_schemas_beside", Schemas{})
		for _, statement := range []string{
			`CREATE TABLE comment_routes (id int)`, // Dropped by 183 when public is migrated.
			`INSERT INTO todo_workspaces (id, repo_key, display_name) VALUES (gen_random_uuid(), 'github.com/acme/old', 'old')`,
		} {
			_, err := other.ExecContext(ctx, statement)
			Expect(err).NotTo(HaveOccurred())
		}
		before := schemaObjects(ctx, other, defaultSchema)

		Expect(Migrate(ctx, dsn, WithSchemas(Schemas{Gavel: "gavel"}))).To(Succeed())

		Expect(schemaObjects(ctx, other, defaultSchema)).To(Equal(before))
		Expect(queryStrings(ctx, other, `SELECT display_name FROM public.todo_workspaces`)).To(Equal([]string{"old"}))
		Expect(queryStrings(ctx, other, `SELECT display_name FROM gavel.todo_workspaces`)).To(BeEmpty())
	})

	It("points the views and functions at Captain's new schema", func(ctx SpecContext) {
		_, other, dsn := openInSchemas(ctx, "gavel_schemas_moved", Schemas{Gavel: "gavel"})

		Expect(Migrate(ctx, dsn, WithSchemas(Schemas{Gavel: "gavel", Captain: "captain"}))).To(Succeed())

		for _, view := range []string{"todo_issue_plan_revision_details", "todo_issue_runtime", "todo_issue_overview"} {
			Expect(queryStrings(ctx, other, `SELECT DISTINCT table_schema::text FROM information_schema.view_table_usage
				WHERE view_name = $1 AND table_name LIKE 'captain\_%'`, view)).To(Equal([]string{"captain"}), view)
		}
		Expect(queryStrings(ctx, other, `SELECT proconfig[1] FROM pg_proc WHERE proname = 'gavel_resync_todo_activity'`)).
			To(Equal([]string{"search_path=gavel, captain, pg_temp"}))
	})

	It("refuses a Captain schema without tables when Gavel has rows that point to Captain", func(ctx SpecContext) {
		_, other, dsn := openInSchemas(ctx, "gavel_schemas_missing_captain", Schemas{Gavel: "gavel"})
		_, err := other.ExecContext(ctx, `WITH session AS (
				INSERT INTO captain_sessions (id, source, provider, host_id) VALUES (gen_random_uuid(), 'test', 'test', 'local') RETURNING id
			) INSERT INTO gavel.session_owners (session_id, org_id) SELECT id, '00000000-0000-0000-0000-000000000001' FROM session`)
		Expect(err).NotTo(HaveOccurred())

		err = Migrate(ctx, dsn, WithSchemas(Schemas{Gavel: "gavel", Captain: "captian"}))

		Expect(err).To(MatchError(And(ContainSubstring("captain has no tables in schema captian"), ContainSubstring(EnvCaptainSchema))))
		Expect(queryStrings(ctx, other, `SELECT count(*)::text FROM gavel.session_owners`)).To(Equal([]string{"1"}))
	})

	It("refuses to use Captain tables left behind in Gavel's schema", func(ctx SpecContext) {
		_, other, dsn := openInSchemas(ctx, "gavel_schemas_two_captains", Schemas{})

		err := Migrate(ctx, dsn, WithSchemas(Schemas{Captain: "captain"}))

		Expect(err).To(MatchError(ContainSubstring("Gavel's schema public also has Captain's tables")))
		Expect(queryStrings(ctx, other, `SELECT nspname FROM pg_namespace WHERE nspname = 'captain'`)).To(BeEmpty())
	})

	It("keeps hosted mode's rules outside public", func(ctx SpecContext) {
		tenant.SetHosted(true)
		DeferCleanup(func() { tenant.SetHosted(false) })
		db, other, _ := openInSchemas(ctx, "gavel_schemas_hosted", Schemas{Gavel: "gavel", Captain: "captain"})

		Expect(schemaObjects(ctx, other, defaultSchema)).To(BeEmpty())
		Expect(queryStrings(ctx, other, `SELECT id::text FROM gavel.orgs`)).To(BeEmpty())
		Expect(db.Gorm().Exec(`INSERT INTO todo_workspaces (repo_key) VALUES ('missing')`).Error).To(MatchError(ContainSubstring("23502")))
	})
})
