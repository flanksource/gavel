package csicontroller

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

const (
	testIssuer   = "https://gavel.example.com"
	testAudience = "gavel-proxy"
	// testOrgSlug and testRepoName make the pushed repository acme/widget, as grants name it.
	testOrgSlug  = "acme"
	testRepoName = "widget"
	testRepo     = testOrgSlug + "/" + testRepoName
)

var testTokenKey = []byte("run-token-key-for-the-csi-controller-tests")

// fixture is a migrated database holding one organization with one pushed repository, and the key
// workspace grants are signed with.
type fixture struct {
	db        *gorm.DB
	org, repo uuid.UUID
	private   ed25519.PrivateKey
	public    ed25519.PublicKey
}

// newFixture leases and migrates a database for the current container. Call it in a BeforeAll.
func newFixture(name string) fixture {
	dsn := dbtest.ForGinkgo(dbtest.Options{Name: name}).DSN()
	GinkgoT().Setenv(database.EnvDSN, dsn)
	opened, err := database.Open(context.Background(), database.WithMigrations())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })
	f := fixture{db: opened.Gorm(), org: uuid.New(), repo: uuid.New()}
	f.public, f.private, err = ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	Expect(f.db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, slug, name) VALUES (?, 'https://clerk.example', ?, ?, 'Acme')`,
		f.org, f.org.String(), testOrgSlug).Error).To(Succeed())
	Expect(f.db.Exec(`INSERT INTO repos (id, org_id, source, name, default_branch) VALUES (?, ?, 'push', ?, 'main')`,
		f.repo, f.org, testRepoName).Error).To(Succeed())
	return f
}

func (f fixture) signer() Signer {
	return Signer{Key: f.private, Issuer: testIssuer, Audience: testAudience, TokenKey: testTokenKey}
}

func (f fixture) verify(raw string) (proxygrant.WorkspaceGrant, error) {
	return proxygrant.VerifyWorkspaceGrant(raw, proxygrant.WorkspaceVerifyOptions{Key: f.public, Issuer: testIssuer, Audience: testAudience})
}
