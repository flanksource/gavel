package proxygrant

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/sshkeys"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
)

var _ = Describe("Proxy entitlements in the hosted database", func() {
	It("requires organization membership and live budgets, and only trusts a publisher's designated repository", func(ctx SpecContext) {
		dsn := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_proxy_grants"}).DSN()
		GinkgoT().Setenv(database.EnvDSN, dsn)
		opened, err := database.Open(ctx, database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
		db := opened.Gorm()

		const clerkUserID = "user_ada"
		clerk := clerktest.New(GinkgoT(), "cli", clerktest.User{ID: clerkUserID, Name: "Ada"})
		membership := clerktest.Membership{OrgID: "org_a", OrgSlug: "alpha", Role: "org:member"}
		clerk.Memberships = []clerktest.Membership{membership}
		members := api.NewMembers(db, api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}, clerk.URL, 0)
		scope, err := members.ForAccessToken(ctx, clerkUserID, membership.OrgSlug)
		Expect(err).NotTo(HaveOccurred())
		fingerprint, keyID := addTestKey(ctx, sshkeys.Store{DB: db}, *scope.UserID)

		provider := store{db: db, members: members, issuer: clerk.URL}
		widget := request{SSHFingerprint: fingerprint, Repository: "alpha/widget"}
		Expect(provider.entitlement(ctx, widget)).Error().To(MatchError(errDenied))

		repoID := uuid.New()
		Expect(db.Exec(`INSERT INTO repos (id, org_id, source, name) VALUES (?, ?, 'push', 'widget')`, repoID, scope.OrgID).Error).To(Succeed())
		Expect(provider.entitlement(ctx, widget)).Error().To(MatchError(errDenied))
		Expect(db.Exec(`
			INSERT INTO org_proxy_policies (org_id, concurrent_jobs, concurrent_warms, job_timeout_seconds, max_templates, max_template_age_seconds, allow_cache_publish)
			VALUES (?, 3, 1, 120, 8, 3600, true)`, scope.OrgID).Error).To(Succeed())
		budgets := budget.Store{DB: db}
		for resource, amount := range map[budget.Resource]float64{budget.CPU: 2.5, budget.Memory: 4} {
			Expect(budgets.Set(ctx, scope.OrgID, nil, budget.Budget{Resource: resource, Kind: budget.Concurrent, Amount: amount})).Error().NotTo(HaveOccurred())
		}
		Expect(provider.entitlement(ctx, widget)).Error().To(MatchError(errDenied))
		Expect(budgets.Set(ctx, scope.OrgID, nil, budget.Budget{Resource: budget.Storage, Kind: budget.Concurrent, Amount: 10})).Error().NotTo(HaveOccurred())

		before, err := provider.entitlement(ctx, widget)
		Expect(err).NotTo(HaveOccurred())
		Expect(before.Org).To(Equal(scope.OrgID))
		Expect(before.User).To(Equal(*scope.UserID))
		Expect(before.Permissions).To(ConsistOf("workspace:create", "workspace:exec", "cache:read"))
		Expect(before.Limits).To(Equal(limits{
			StorageBytes: 10 << 30, CPUMillicores: 2500, MemoryBytes: 4 << 30, ConcurrentJobs: 3, ConcurrentWarms: 1,
			JobTimeoutSeconds: 120, MaxTemplates: 8, MaxTemplateAgeSeconds: 3600,
		}))

		Expect(db.Exec(`INSERT INTO proxy_publisher_keys (repo_id, key_id) VALUES (?, ?)`, repoID, keyID).Error).To(Succeed())
		publisher, err := provider.entitlement(ctx, widget)
		Expect(err).NotTo(HaveOccurred())
		Expect(publisher.PolicyVersion).To(BeNumerically(">", before.PolicyVersion))
		Expect(publisher.Permissions).To(ConsistOf("workspace:create", "workspace:exec", "cache:read", "cache:publish", "template:warm"))
		Expect(db.Exec(`INSERT INTO repos (org_id, source, name) VALUES (?, 'push', 'other')`, scope.OrgID).Error).To(Succeed())
		otherRepo, err := provider.entitlement(ctx, request{SSHFingerprint: fingerprint, Repository: "alpha/other"})
		Expect(err).NotTo(HaveOccurred())
		Expect(otherRepo.Permissions).To(Equal(before.Permissions))

		Expect(budgets.Set(ctx, scope.OrgID, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 1})).Error().NotTo(HaveOccurred())
		limited, err := provider.entitlement(ctx, widget)
		Expect(err).NotTo(HaveOccurred())
		Expect(limited.PolicyVersion).To(BeNumerically(">", publisher.PolicyVersion))
		Expect(limited.Limits.CPUMillicores).To(BeEquivalentTo(1000))

		Expect(db.Exec(`DELETE FROM proxy_publisher_keys WHERE repo_id = ? AND key_id = ?`, repoID, keyID).Error).To(Succeed())
		revoked, err := provider.entitlement(ctx, widget)
		Expect(err).NotTo(HaveOccurred())
		Expect(revoked.PolicyVersion).To(BeNumerically(">", limited.PolicyVersion))
		Expect(revoked.Permissions).To(Equal(before.Permissions))

		const installationID = 42
		Expect(db.Exec(`INSERT INTO github_installations (id, org_id, account_login, account_type) VALUES (?, ?, 'example', 'Organization')`,
			installationID, scope.OrgID).Error).To(Succeed())
		Expect(db.Exec(`INSERT INTO repos (org_id, source, name, installation_id) VALUES (?, 'github', 'example/GitHub-Repo', ?)`,
			scope.OrgID, installationID).Error).To(Succeed())
		githubRepo := request{SSHFingerprint: fingerprint, Repository: "example/github-repo"}
		github, err := provider.entitlement(ctx, githubRepo)
		Expect(err).NotTo(HaveOccurred())
		Expect(github.Org).To(Equal(scope.OrgID))
		Expect(db.Exec(`UPDATE github_installations SET suspended_at = now() WHERE id = ?`, installationID).Error).To(Succeed())
		Expect(provider.entitlement(ctx, githubRepo)).Error().To(MatchError(errDenied))

		clerk.Memberships = nil
		Expect(provider.entitlement(ctx, widget)).Error().To(MatchError(errDenied))
		clerk.Memberships = []clerktest.Membership{membership}
		Expect(sshkeys.Store{DB: db}.Delete(ctx, *scope.UserID, keyID)).To(Succeed())
		Expect(provider.entitlement(ctx, widget)).Error().To(MatchError(errDenied))
	})
})

func addTestKey(ctx context.Context, keys sshkeys.Store, userID uuid.UUID) (string, uuid.UUID) {
	public, _, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	key, err := gossh.NewPublicKey(public)
	Expect(err).NotTo(HaveOccurred())
	registered, err := keys.Add(ctx, userID, "test", string(gossh.MarshalAuthorizedKey(key)))
	Expect(err).NotTo(HaveOccurred())
	return registered.Fingerprint, registered.ID
}
