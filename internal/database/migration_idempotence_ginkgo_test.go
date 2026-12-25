package database

import (
	"context"
	"database/sql"
	"encoding/json"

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
})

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
