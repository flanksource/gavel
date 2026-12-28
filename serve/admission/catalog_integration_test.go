package admission

import (
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DBCatalog", func() {
	It("names repositories as gavel-proxy does and finds an organization's runs only", func(ctx SpecContext) {
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "gavel_workspace_webhook"}).DSN())
		opened, err := database.Open(ctx, database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		db := opened.Gorm()

		org, other := uuid.New(), uuid.New()
		for id, slug := range map[uuid.UUID]string{org: "Acme", other: "other"} {
			Expect(db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, slug, name) VALUES (?, 'https://clerk.example', ?, ?, ?)`,
				id, "org_"+slug, slug, slug).Error).To(Succeed())
		}
		pushed, mirrored, suspended := uuid.New(), uuid.New(), uuid.New()
		Expect(db.Exec(`INSERT INTO github_installations (id, org_id, account_login, account_type) VALUES (11, ?, 'acme', 'Organization')`, org).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO github_installations (id, org_id, account_login, account_type, suspended_at) VALUES (12, ?, 'gone', 'Organization', now())`, org).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO repos (id, org_id, source, name, default_branch) VALUES (?, ?, 'push', 'Widget', 'trunk')`, pushed, org).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO repos (id, org_id, source, name, github_repo_id, installation_id) VALUES (?, ?, 'github', 'Acme/UI', 101, 11)`, mirrored, org).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO repos (id, org_id, source, name, github_repo_id, installation_id) VALUES (?, ?, 'github', 'gone/api', 102, 12)`, suspended, org).Error).To(Succeed())
		connection := uuid.New()
		Expect(db.Exec(`INSERT INTO connections (id, org_id, namespace, name, type, key_id, payload) VALUES (?, ?, '', 'acme', 'gitlab', 'k', '\x00')`, connection, org).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO repos (org_id, source, name, connection_id, remote_url, default_branch) VALUES
			(?, 'gitlab', 'Acme/API', ?, 'https://gitlab.example.com/acme/api.git', 'main'), (?, 'gitlab', 'acme/orphan', NULL, NULL, 'main')`, org, connection, org).Error).To(Succeed())
		run := uuid.New()
		Expect(db.Exec(`INSERT INTO sandbox_runs (id, org_id, repo_id, kind, ref, sha, status, backend) VALUES (?, ?, ?, 'test', 'refs/heads/trunk', ?, 'provisioning', 'kubernetes')`,
			run, org, pushed, testSHA).Error).To(Succeed())

		catalog := DBCatalog{DB: db}
		Expect(catalog.Repository(ctx, org, "acme/widget")).To(Equal(Repository{Name: "acme/widget", DefaultBranch: "trunk"}), "a pushed repository is <org slug>/<name>")
		Expect(catalog.Repository(ctx, org, "acme/ui")).To(Equal(Repository{Name: "acme/ui", DefaultBranch: "main"}))
		Expect(catalog.Repository(ctx, org, "gone/api")).Error().To(MatchError(ErrUnknownRepository), "a suspended installation's repository")
		Expect(catalog.Repository(ctx, org, "acme/api")).To(Equal(Repository{Name: "acme/api", DefaultBranch: "main"}), "a git connection's repository")
		Expect(catalog.Repository(ctx, org, "acme/orphan")).Error().To(MatchError(ErrUnknownRepository), "a repository whose connection was deleted")
		Expect(catalog.Repository(ctx, other, "acme/widget")).Error().To(MatchError(ErrUnknownRepository))
		Expect(catalog.Repository(ctx, uuid.New(), "acme/widget")).Error().To(MatchError(ErrUnknownOrg))

		Expect(catalog.Run(ctx, org, run)).To(Equal(RunSource{Repository: Repository{Name: "acme/widget", DefaultBranch: "trunk"}, Kind: "test", Ref: "refs/heads/trunk", SHA: testSHA}))
		Expect(catalog.Run(ctx, other, run)).Error().To(MatchError(ErrUnknownRun), "another organization's run")
	})
})
