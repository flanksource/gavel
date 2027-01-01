// Tests that persisting a todo's body, edit or comment through the provider the CLI uses
// claims the uploaded attachments it links, so they stop expiring as orphans.
package runtime

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/artifacts"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

type claimedAttachment struct {
	Ref       string
	OwnerKind string
	OwnerID   string
	Orphan    bool
}

var _ = Describe("claiming linked todo attachments", Ordered, func() {
	var (
		ctx      context.Context
		db       *gorm.DB
		store    *artifact.Store
		provider *Provider
	)

	BeforeAll(func() {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_todo_attachment_claims"}).DSN())
		GinkgoT().Setenv(database.EnvDisable, "")
		GinkgoT().Setenv(database.LegacyEnvDSN, "")
		GinkgoT().Setenv(database.LegacyEnvDisable, "")
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		opened, err := database.Open(context.Background(), database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		db = opened.Gorm()
		store, err = artifacts.Open(artifacts.Options{DB: db, Blobs: blob.Local(GinkgoT().TempDir())})
		Expect(err).NotTo(HaveOccurred())
		ctx = artifact.WithStore(context.Background(), store)
		provider, err = New(ctx, db, WorkspaceOptions{Name: "attachments", RootPath: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
	})

	upload := func() string {
		GinkgoHelper()
		ref := uuid.NewString() + ".png"
		expires := time.Now().Add(24 * time.Hour)
		_, err := store.Save(ctx, artifact.SaveRequest{Kind: artifacts.KindTodoAttachment, Ref: ref,
			Body: strings.NewReader("png bytes"), ExpiresAt: &expires})
		Expect(err).NotTo(HaveOccurred())
		return ref
	}
	link := func(ref string) string { return "![screen](" + todos.AttachmentURLPrefix + ref + ")" }
	claimed := func(refs ...string) []claimedAttachment {
		GinkgoHelper()
		var rows []claimedAttachment
		Expect(db.Raw(`SELECT ref, COALESCE(owner_kind, '') AS owner_kind, COALESCE(owner_id, '') AS owner_id,
			expires_at IS NOT NULL AS orphan FROM artifacts WHERE ref IN ? ORDER BY ref`, refs).Scan(&rows).Error).To(Succeed())
		return rows
	}

	It("claims the attachments a created body, an edited body and a comment link", func() {
		inBody, inEdit, inComment, unlinked := upload(), upload(), upload(), upload()
		pasted := uuid.NewString() + ".png"

		todo, err := provider.Create(ctx, todos.CreateRequest{Title: "Fix the layout",
			Body: link(inBody) + "\n" + link(pasted)})
		Expect(err).NotTo(HaveOccurred(), "an id this organization never stored does not fail the save")
		edited := link(inBody) + "\n" + link(inEdit)
		Expect(provider.Edit(ctx, todo, todos.EditRequest{Body: &edited})).To(Succeed())
		Expect(provider.Comment(ctx, todo, todos.CommentRequest{Body: "Still broken " + link(inComment)})).To(Succeed())

		owned := func(ref string) claimedAttachment {
			return claimedAttachment{Ref: ref, OwnerKind: "todo", OwnerID: todo.ID}
		}
		want := []claimedAttachment{owned(inBody), owned(inEdit), owned(inComment), {Ref: unlinked, Orphan: true}}
		Expect(claimed(inBody, inEdit, inComment, unlinked, pasted)).To(ConsistOf(want))
	})

	It("claims without an artifact store on the context, as a todo command saves", func() {
		ref := upload()
		todo, err := provider.Create(context.Background(), todos.CreateRequest{Title: "From the CLI", Body: link(ref)})
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed(ref)).To(Equal([]claimedAttachment{{Ref: ref, OwnerKind: "todo", OwnerID: todo.ID}}))
	})

	It("leaves an upload an orphan when the claim's transaction rolls back", func() {
		ref := upload()
		rollback := errors.New("the save failed")
		Expect(db.Transaction(func(tx *gorm.DB) error {
			Expect(artifacts.ClaimExisting(tx, artifacts.ClaimRequest{Org: tenant.LocalOrgID, Kind: artifacts.KindTodoAttachment,
				Refs: []string{ref}, OwnerKind: "todo", OwnerID: "1"})).To(Succeed())
			return rollback
		})).To(MatchError(rollback))
		Expect(claimed(ref)).To(Equal([]claimedAttachment{{Ref: ref, Orphan: true}}))
	})
})
