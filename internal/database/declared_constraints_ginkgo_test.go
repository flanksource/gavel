package database

import (
	"context"
	"database/sql"

	"github.com/flanksource/commons-db/dbtest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tenantForeignKeys were installed by scripts before the tables declared them.
var tenantForeignKeys = []string{
	"todo_workspaces_org_id_fkey", "todo_labels_org_id_fkey", "session_owners_org_id_fkey", "api_token_owners_org_id_fkey",
	"runtime_profile_owners_org_id_fkey", "runtime_preset_owners_org_id_fkey", "git_agent_task_owners_org_id_fkey",
	"workflow_run_caches_org_id_fkey", "job_log_caches_org_id_fkey", "workflow_def_caches_org_id_fkey", "seen_prs_org_id_fkey",
	"pull_requests_org_id_fkey", "test_run_caches_org_id_fkey", "test_run_cursors_org_id_fkey", "file_scans_org_id_fkey",
	"violations_org_id_fkey", "linter_executions_org_id_fkey", "debounce_metadata_org_id_fkey", "task_run_history_org_id_fkey",
	"git_repos_org_id_fkey", "artifacts_tenant_fk",
}

var _ = Describe("settings that scripts used to install", func() {
	It("declares the tenant foreign keys and restores one that is missing", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_declared_tenant_keys"})
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		before := tenantKeys(ctx, db.SQL())
		for _, name := range tenantForeignKeys {
			Expect(before).To(HaveKeyWithValue(name, HaveSuffix("REFERENCES orgs(id) ON DELETE RESTRICT")))
		}

		_, err := db.SQL().ExecContext(ctx, `
			ALTER TABLE seen_prs DROP CONSTRAINT seen_prs_org_id_fkey;
			ALTER TABLE artifacts DROP CONSTRAINT artifacts_tenant_fk;
			DELETE FROM schema_migration_schema`) // As a release with a changed schema would find it.
		Expect(err).NotTo(HaveOccurred())
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		Expect(tenantKeys(ctx, db.SQL())).To(Equal(before))
	})

	It("declares the storage settings of the tables updated in place", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_declared_storage"})
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		_, err := db.SQL().ExecContext(ctx, `
			ALTER TABLE todo_issues RESET (fillfactor);
			DELETE FROM schema_migration_schema`)
		Expect(err).NotTo(HaveOccurred())
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		for table, scale := range map[string]string{"task_run_history": "0.01", "todo_issues": "0.02", "todo_issue_prompt_runs": "0.02"} {
			var matches bool
			Expect(db.SQL().QueryRowContext(ctx, `
				SELECT reloptions @> ARRAY['fillfactor=70', 'autovacuum_vacuum_cost_delay=0',
					'autovacuum_vacuum_scale_factor=' || $2, 'autovacuum_analyze_scale_factor=' || $2]
				FROM pg_class WHERE oid = to_regclass($1)`, table, scale).Scan(&matches)).To(Succeed())
			Expect(matches).To(BeTrue(), table)
		}
	})
})

// tenantKeys maps each foreign key onto orgs to its definition.
func tenantKeys(ctx context.Context, db *sql.DB) map[string]string {
	GinkgoHelper()
	rows, err := db.QueryContext(ctx, `
		SELECT conname, pg_get_constraintdef(oid) FROM pg_constraint
		WHERE contype = 'f' AND confrelid = 'public.orgs'::regclass`)
	Expect(err).NotTo(HaveOccurred())
	defer func() { Expect(rows.Close()).To(Succeed()) }()
	keys := map[string]string{}
	for rows.Next() {
		var name, definition string
		Expect(rows.Scan(&name, &definition)).To(Succeed())
		keys[name] = definition
	}
	Expect(rows.Err()).NotTo(HaveOccurred())
	return keys
}
