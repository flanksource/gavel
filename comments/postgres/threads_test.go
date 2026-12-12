package postgres_test

import (
	"sync/atomic"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/postgres"
	"github.com/flanksource/gavel/internal/database"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

// countQueries counts the SELECTs db runs while *on is set.
func countQueries(db *gorm.DB, on *atomic.Bool, n *atomic.Int64) {
	GinkgoHelper()
	Expect(db.Callback().Query().After("gorm:query").Register("test:count-queries", func(*gorm.DB) {
		if on.Load() {
			n.Add(1)
		}
	})).To(Succeed())
}

var _ = Describe("reading many threads", func() {
	const scope = "gavel://project/acme"
	var (
		store *postgres.Store
		svc   *comments.Service
		gdb   *gorm.DB
	)
	create := func(ctx SpecContext, file string) comments.Comment {
		GinkgoHelper()
		c, err := svc.Create(ctx, comments.CreateRequest{Target: comments.Target{URI: scope + "/files/" + file, ScopeURI: scope, Kind: "file"}, Body: "Check " + file, WorkflowID: "human-review", RequestID: file})
		Expect(err).NotTo(HaveOccurred())
		c, err = svc.Act(ctx, comments.ActionRequest{ID: c.ID, ExpectedVersion: c.Version, Action: "reply", Body: "Reply on " + file})
		Expect(err).NotTo(HaveOccurred())
		return c
	}
	BeforeEach(func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "comment_threads"})
		Expect(database.Migrate(ctx, db.DSN())).To(Succeed())
		gdb = db.Gorm()
		var err error
		store, err = postgres.New(gdb)
		Expect(err).NotTo(HaveOccurred())
		a := access{tenant: "threads"}
		svc, err = comments.New(comments.Options{Store: store, Access: a, Targets: a, Workflows: []comments.Workflow{comments.HumanReview()}})
		Expect(err).NotTo(HaveOccurred())
	})

	It("pages threads with their replies in as many queries for three threads as for one", func(ctx SpecContext) {
		var on atomic.Bool
		var queries atomic.Int64
		countQueries(gdb, &on, &queries)
		queriesFor := func(limit int) (int64, []comments.Comment) {
			queries.Store(0)
			on.Store(true)
			page, err := svc.Page(ctx, comments.Filter{ScopeURI: scope, Limit: limit})
			on.Store(false)
			Expect(err).NotTo(HaveOccurred())
			return queries.Load(), page.Items
		}
		for _, file := range []string{"a.go", "b.go", "c.go"} {
			create(ctx, file)
		}
		one, _ := queriesFor(1)
		three, items := queriesFor(3)
		Expect(three).To(Equal(one))
		replies := []string{}
		for _, c := range items {
			for _, m := range c.Messages {
				replies = append(replies, m.Body)
			}
		}
		Expect(replies).To(ConsistOf("Reply on a.go", "Reply on b.go", "Reply on c.go"))
	})

	It("reads every live thread of a tenant in id batches, with replies", func(ctx SpecContext) {
		files := []string{"a.go", "b.go", "c.go", "d.go", "e.go"}
		ids := map[string]string{}
		for _, file := range files {
			ids[create(ctx, file).ID] = file
		}
		deleted := create(ctx, "deleted.go")
		_, err := svc.Act(ctx, comments.ActionRequest{ID: deleted.ID, ExpectedVersion: deleted.Version, Action: "delete"})
		Expect(err).NotTo(HaveOccurred())
		const batch = 2
		read, batches := map[string]string{}, 0
		for after := ""; ; batches++ {
			threads, err := store.Threads(ctx, "threads", after, batch)
			Expect(err).NotTo(HaveOccurred())
			for _, c := range threads {
				Expect(c.Messages).To(HaveLen(1), c.ID)
				read[c.ID] = c.Messages[0].Body
			}
			if len(threads) < batch {
				break
			}
			after = threads[len(threads)-1].ID
		}
		Expect(batches).To(Equal(len(files) / batch))
		want := map[string]string{}
		for id, file := range ids {
			want[id] = "Reply on " + file
		}
		Expect(read).To(Equal(want))
		other, err := store.Threads(ctx, "another-tenant", "", batch)
		Expect(err).NotTo(HaveOccurred())
		Expect(other).To(BeEmpty())
	})

	It("follows a tenant's events across scopes from its current sequence", func(ctx SpecContext) {
		first := create(ctx, "a.go")
		cursor, err := store.Sequence(ctx, "threads")
		Expect(err).NotTo(HaveOccurred())
		Expect(cursor).To(Equal(int64(2)), "create and reply")
		elsewhere, err := svc.Create(ctx, comments.CreateRequest{Target: comments.Target{URI: "gavel://project/other/files/x.go", ScopeURI: "gavel://project/other", Kind: "file"}, Body: "Elsewhere", WorkflowID: "human-review", RequestID: "elsewhere"})
		Expect(err).NotTo(HaveOccurred())
		_, err = svc.Act(ctx, comments.ActionRequest{ID: first.ID, ExpectedVersion: first.Version, Action: "reply", Body: "Again"})
		Expect(err).NotTo(HaveOccurred())
		events, err := store.TenantEvents(ctx, "threads", cursor, 10)
		Expect(err).NotTo(HaveOccurred())
		named := []string{}
		for _, e := range events {
			named = append(named, e.CommentID)
		}
		Expect(named).To(Equal([]string{elsewhere.ID, first.ID}))
	})

	It("reads every read version of the caller in one map", func(ctx SpecContext) {
		a := create(ctx, "a.go")
		create(ctx, "b.go")
		_, err := svc.MarkRead(ctx, a.ID, a.Version)
		Expect(err).NotTo(HaveOccurred())
		reader := comments.Principal{TenantID: "threads", Actor: comments.Actor{Kind: "user", ID: "reviewer"}}
		reads, err := store.ReadVersions(ctx, reader)
		Expect(err).NotTo(HaveOccurred())
		Expect(reads).To(Equal(map[string]int64{a.ID: a.Version}))
		reader.Actor.ID = "someone-else"
		reads, err = store.ReadVersions(ctx, reader)
		Expect(err).NotTo(HaveOccurred())
		Expect(reads).To(BeEmpty())
	})
})
