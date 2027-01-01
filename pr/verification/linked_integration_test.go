package verification

import (
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Linked TODO fixtures", func() {
	It("collects saved verification and body sections only from linked TODOs", func(ctx SpecContext) {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_pr_verification"}).DSN())
		GinkgoT().Setenv(database.EnvDisable, "")
		GinkgoT().Setenv(database.LegacyEnvDisable, "")
		db, err := database.Shared(ctx, database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		repo, err := native.NewRepository(db.Gorm())
		Expect(err).NotTo(HaveOccurred())
		ws, err := repo.CreateWorkspace(ctx, native.CreateWorkspaceInput{RepoKey: "github.com/acme/widgets"})
		Expect(err).NotTo(HaveOccurred())
		pr := &types.PR{Number: 12, URL: "https://github.com/acme/widgets/pull/12"}
		issue, err := repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: ws.ID, Title: "Verify output", PR: pr, Body: "## Verification\n\n" + markdown, Verification: structured})
		Expect(err).NotTo(HaveOccurred())
		_, err = repo.CreateIssue(ctx, native.CreateIssueInput{WorkspaceID: ws.ID, Title: "Other task", Verification: markdown})
		Expect(err).NotTo(HaveOccurred())
		docs, err := linked(ctx, pr.URL)
		Expect(err).NotTo(HaveOccurred())
		source := "TODO " + issue.ID.String()
		Expect(docs).To(ConsistOf(Document{Source: source, Body: markdown}, Document{Source: source, Body: structured}))
	})
})
