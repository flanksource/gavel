package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"

	"github.com/flanksource/captain/migrations"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/commons-db/dbtest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("shared database migrations", func() {
	It("preserves partial indexes when run again while plans are being read", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_partial_index_migrations"})
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		before := partialIndexOIDs(ctx, db.SQL())
		Expect(before).To(HaveKey("captain_plans_prompt_variant_key"))
		Expect(before).To(HaveKey("comment_operations_active"))

		reader, err := db.SQL().BeginTx(ctx, nil)
		Expect(err).NotTo(HaveOccurred())
		defer func() { Expect(reader.Rollback()).To(Succeed()) }()
		_, err = reader.ExecContext(ctx, `LOCK TABLE public.captain_plans IN ACCESS SHARE MODE`)
		Expect(err).NotTo(HaveOccurred())

		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		Expect(partialIndexOIDs(ctx, db.SQL())).To(Equal(before))
	})

	// Captain drops captain_* functions, views and triggers it no longer
	// declares. Gavel's share the schema and must not be dropped or rebuilt.
	It("keeps Gavel's functions, views and triggers when Captain migrates", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_objects_survive_captain"})
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		before := gavelObjectOIDs(ctx, db.SQL())
		Expect(before).To(HaveKey("view todo_issue_runtime"))
		Expect(before).To(HaveKey("trigger todo_issues.gavel_workspace_change"))
		Expect(before).To(HaveKey(HavePrefix("function gavel_")))

		Expect(captaindb.Migrate(ctx, db.DSN())).To(Succeed())
		Expect(gavelObjectOIDs(ctx, db.SQL())).To(Equal(before))
	})

	// The apply drops functions, views and triggers neither Captain nor Gavel
	// declares any more. Theirs and the artifact store's must survive that.
	It("drops only retired functions, views and triggers", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_retired_objects"})
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		gavel := gavelObjectOIDs(ctx, db.SQL())
		exec := func(query string) {
			GinkgoHelper()
			_, err := db.SQL().ExecContext(ctx, query)
			Expect(err).NotTo(HaveOccurred())
		}
		// A trigger the artifact store might add.
		exec(`CREATE TRIGGER unprefixed AFTER UPDATE ON artifacts FOR EACH ROW EXECUTE FUNCTION captain_set_updated_at()`)
		others := captainObjectOIDs(ctx, db.SQL())
		Expect(others).To(HaveKey("trigger artifacts.unprefixed"))
		Expect(others).To(HaveKey("view captain_session_overview"))

		exec(`CREATE FUNCTION gavel_project_todo_issue(uuid) RETURNS boolean LANGUAGE sql AS 'SELECT false'`)
		exec(`CREATE VIEW todo_retired AS SELECT id FROM todo_issues`)
		exec(`CREATE TRIGGER gavel_retired AFTER INSERT ON todo_issues FOR EACH ROW EXECUTE FUNCTION gavel_notify_workspace_change()`)
		exec(`DELETE FROM schema_migration_schema`) // As a release with a changed schema would find it.
		Expect(Migrate(ctx, db.DSN())).To(Succeed())

		Expect(captainObjectOIDs(ctx, db.SQL())).To(Equal(others))
		gavel["trigger artifacts.unprefixed"] = others["trigger artifacts.unprefixed"]
		Expect(gavelObjectOIDs(ctx, db.SQL())).To(Equal(gavel))
	})

	It("records every script under its own name and runs none twice", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_script_names"})
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		first := scriptHistory(ctx, db.SQL(), "gavel")
		Expect(slices.Collect(maps.Keys(first))).To(ConsistOf(slices.Concat(recordedScripts, captainScripts())))
		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		Expect(scriptHistory(ctx, db.SQL(), "gavel")).To(Equal(first))
	})

	// Captain used to migrate by itself first, recording its scripts under "captain".
	It("does not repeat the scripts Captain recorded under its own name", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_captain_history"})
		Expect(captaindb.Migrate(ctx, db.DSN())).To(Succeed())
		captain := scriptHistory(ctx, db.SQL(), "captain")
		Expect(slices.Collect(maps.Keys(captain))).To(ConsistOf(captainScripts()))

		// A path both recorded keeps Gavel's record.
		const shared = "120_backfill_todo_labels.sql"
		_, err := db.SQL().ExecContext(ctx, `INSERT INTO schema_migration_scripts (scope, path, hash) VALUES ('captain', $1, 'captain'), ('gavel', $1, 'gavel')`, shared)
		Expect(err).NotTo(HaveOccurred())
		captain = scriptHistory(ctx, db.SQL(), "captain")
		Expect(adoptCaptainScriptHistory(ctx, db.DSN())).To(Succeed())
		adopted := scriptHistory(ctx, db.SQL(), "gavel")
		Expect(adopted[shared]).To(HavePrefix("gavel "))
		Expect(adoptCaptainScriptHistory(ctx, db.DSN())).To(Succeed(), "adopting twice changes nothing")
		Expect(scriptHistory(ctx, db.SQL(), "gavel")).To(Equal(adopted))

		Expect(Migrate(ctx, db.DSN())).To(Succeed())
		migrated := scriptHistory(ctx, db.SQL(), "gavel")
		for _, script := range captainScripts() {
			Expect(migrated).To(HaveKeyWithValue(script, captain[script]), "%s ran again", script)
		}
		Expect(scriptHistory(ctx, db.SQL(), "captain")).To(Equal(captain), "Captain's own record stays for a Captain or an older Gavel that migrates again")
	})

	It("has no history to adopt on an empty database", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_no_history"})
		Expect(adoptCaptainScriptHistory(ctx, db.DSN())).To(Succeed())
	})
})

func captainScripts() []string {
	GinkgoHelper()
	bundle, err := migrations.Bundle(migrations.DefaultSchema)
	Expect(err).NotTo(HaveOccurred())
	var ids []string
	for _, source := range bundle.ScriptSources {
		ids = append(ids, source.ID)
	}
	return ids
}

// scriptHistory maps each script recorded under scope to its hash and run time.
func scriptHistory(ctx context.Context, db *sql.DB, scope string) map[string]string {
	GinkgoHelper()
	rows, err := db.QueryContext(ctx, `SELECT path, encode(hash, 'escape') || ' ' || updated_at FROM schema_migration_scripts WHERE scope = $1`, scope)
	Expect(err).NotTo(HaveOccurred())
	defer func() { Expect(rows.Close()).To(Succeed()) }()
	recorded := map[string]string{}
	for rows.Next() {
		var path, record string
		Expect(rows.Scan(&path, &record)).To(Succeed())
		recorded[path] = record
	}
	Expect(rows.Err()).NotTo(HaveOccurred())
	return recorded
}

func captainObjectOIDs(ctx context.Context, db *sql.DB) map[string]int64 {
	GinkgoHelper()
	return queryOIDs(ctx, db, `
		SELECT jsonb_object_agg(name, oid::bigint) FROM (
			SELECT 'function ' || p.oid::regprocedure AS name, p.oid
			FROM pg_proc p
			WHERE p.pronamespace = 'public'::regnamespace AND starts_with(p.proname, 'captain_')
			UNION ALL
			SELECT 'view ' || c.relname, c.oid
			FROM pg_class c
			WHERE c.relnamespace = 'public'::regnamespace AND c.relkind = 'v' AND starts_with(c.relname, 'captain_')
			UNION ALL
			SELECT 'trigger ' || c.relname || '.' || t.tgname, t.oid
			FROM pg_trigger t
			JOIN pg_class c ON c.oid = t.tgrelid
			WHERE c.relnamespace = 'public'::regnamespace AND NOT t.tgisinternal AND (starts_with(c.relname, 'captain_') OR c.relname = 'artifacts')
		) objects
	`)
}

func gavelObjectOIDs(ctx context.Context, db *sql.DB) map[string]int64 {
	GinkgoHelper()
	return queryOIDs(ctx, db, `
		SELECT jsonb_object_agg(name, oid::bigint) FROM (
			SELECT 'function ' || p.oid::regprocedure AS name, p.oid
			FROM pg_proc p
			WHERE p.pronamespace = 'public'::regnamespace AND NOT starts_with(p.proname, 'captain_')
			UNION ALL
			SELECT 'view ' || c.relname, c.oid
			FROM pg_class c
			WHERE c.relnamespace = 'public'::regnamespace AND c.relkind = 'v' AND NOT starts_with(c.relname, 'captain_')
			UNION ALL
			SELECT 'trigger ' || c.relname || '.' || t.tgname, t.oid
			FROM pg_trigger t
			JOIN pg_class c ON c.oid = t.tgrelid
			WHERE c.relnamespace = 'public'::regnamespace AND NOT t.tgisinternal AND NOT starts_with(t.tgname, 'captain_')
		) objects
	`)
}

func partialIndexOIDs(ctx context.Context, db *sql.DB) map[string]int64 {
	GinkgoHelper()
	return queryOIDs(ctx, db, `
		SELECT jsonb_object_agg(idx.relname, idx.oid::bigint)
		FROM pg_index i
		JOIN pg_class idx ON idx.oid = i.indexrelid
		JOIN pg_namespace ns ON ns.oid = idx.relnamespace
		WHERE ns.nspname = 'public' AND i.indpred IS NOT NULL
	`)
}

func queryOIDs(ctx context.Context, db *sql.DB, query string) map[string]int64 {
	GinkgoHelper()
	var raw []byte
	Expect(db.QueryRowContext(ctx, query).Scan(&raw)).To(Succeed())
	var oids map[string]int64
	Expect(json.Unmarshal(raw, &oids)).To(Succeed())
	return oids
}
