// Tests the artifact store and its expiry against a migrated database: content too large to
// store inline round-trips through the blob store, and only gavel's expired kinds are removed.
package artifacts_test

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/artifacts"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("artifact store", Ordered, func() {
	var (
		ctx   = context.Background()
		db    *gorm.DB
		blobs blob.Store
		store *artifact.Store
	)

	BeforeAll(func() {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(databasetest.Migrated("gavel_artifacts")).DSN())
		GinkgoT().Setenv(database.EnvDisable, "")
		opened, err := database.Open(ctx)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		db = opened.Gorm()
		blobs = blob.Local(GinkgoT().TempDir())
		store, err = artifacts.Open(artifacts.Options{DB: db, Blobs: blobs})
		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps large content in the blob store and reports it gone when the blob is", func() {
		body := strings.Repeat("artifact ", 10_000)
		saved, err := store.Save(ctx, artifact.SaveRequest{Kind: artifacts.KindTodoAttachment, Ref: "big.txt", Body: strings.NewReader(body)})
		Expect(err).NotTo(HaveOccurred())
		_, rc, err := store.Open(ctx, saved.ID)
		Expect(err).NotTo(HaveOccurred())
		read, err := io.ReadAll(rc)
		Expect(err).NotTo(HaveOccurred())
		Expect(rc.Close()).To(Succeed())
		Expect(string(read)).To(Equal(body))

		Expect(blobs.Delete(ctx, saved.Path)).To(Succeed())
		_, _, err = store.Open(ctx, saved.ID)
		Expect(err).To(MatchError(artifact.ErrGone))
	})

	It("expires gavel's kinds in every organization, changing nothing on a dry run", func() {
		other := uuid.New()
		Expect(db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'test', ?, 'Other')`, other, other.String()).Error).To(Succeed())
		now := time.Now()
		past, future := now.Add(-time.Hour), now.Add(time.Hour)
		save := func(org uuid.UUID, kind, ref string, expires *time.Time) {
			GinkgoHelper()
			_, err := store.Save(tenant.WithScope(ctx, tenant.Scope{OrgID: org}),
				artifact.SaveRequest{Kind: kind, Ref: ref, Body: strings.NewReader(ref), ExpiresAt: expires})
			Expect(err).NotTo(HaveOccurred())
		}
		save(tenant.LocalOrgID, artifacts.KindTodoAttachment, "orphan", &past)
		save(other, artifacts.KindGitHubArchive, "zip", &past)
		save(other, artifacts.KindGitHubJobLog, "log", &future)
		save(other, artifacts.KindTodoAttachment, "kept", nil)
		save(other, "someone-elses", "foreign", &past)

		want := artifact.ExpireReport{Deleted: 2, Bytes: int64(len("orphan") + len("zip"))}
		Expect(artifacts.Expire(ctx, store, artifacts.ExpireOptions{Now: now, DryRun: true})).To(Equal(want))
		Expect(artifacts.Expire(ctx, store, artifacts.ExpireOptions{Now: now})).To(Equal(want))
		var refs []string
		Expect(db.Raw(`SELECT ref FROM artifacts WHERE ref <> 'big.txt' ORDER BY ref`).Scan(&refs).Error).To(Succeed())
		Expect(refs).To(Equal([]string{"foreign", "kept", "log"}))
	})
})
