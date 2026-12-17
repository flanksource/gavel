package proxygrant

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http/httptest"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Workspace grants", func() {
	const issuer, audience = "https://gavel.example.com", "gavel-proxy"
	issued := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	grant := WorkspaceGrant{
		Org: uuid.NewString(), Repo: "acme/widget", Ref: "main", Profile: ProfileCache,
		Publish: []string{"go-mod"}, Actor: &WorkspaceActor{UID: uuid.NewString()},
	}
	var public ed25519.PublicKey
	var private ed25519.PrivateKey
	BeforeEach(func() {
		var err error
		public, private, err = ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
	})
	sign := func(g WorkspaceGrant) (string, error) {
		return SignWorkspaceGrant(WorkspaceGrantOptions{Key: private, Issuer: issuer, Audience: audience, Now: issued, Grant: g})
	}
	verifyAt := func(raw string, key ed25519.PublicKey, at time.Time) (WorkspaceGrant, error) {
		return VerifyWorkspaceGrant(raw, WorkspaceVerifyOptions{Key: key, Issuer: issuer, Audience: audience, Now: at})
	}

	It("verifies what it signs for the hour after it was issued, and no longer", func() {
		raw, err := sign(grant)
		Expect(err).NotTo(HaveOccurred())
		Expect(verifyAt(raw, public, issued.Add(59*time.Minute))).To(Equal(grant))
		Expect(verifyAt(raw, public, issued.Add(61*time.Minute))).Error().To(MatchError(ContainSubstring("expired")))
	})

	It("refuses a grant signed with another key", func() {
		raw, err := sign(grant)
		Expect(err).NotTo(HaveOccurred())
		other, _, err := ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		Expect(verifyAt(raw, other, issued)).Error().To(HaveOccurred())
	})

	DescribeTable("refuses to sign what gavel-proxy would refuse",
		func(change func(*WorkspaceGrant), want string) {
			g := grant
			change(&g)
			Expect(sign(g)).Error().To(MatchError(ContainSubstring(want)))
		},
		Entry("a run without its token", func(g *WorkspaceGrant) { g.Ref, g.Run = "", uuid.NewString() }, "run token"),
		Entry("both a ref and a run", func(g *WorkspaceGrant) { g.Run, g.RunToken = uuid.NewString(), "token" }, "exactly one of ref and run"),
		Entry("publish from a workspace volume", func(g *WorkspaceGrant) { g.Profile = ProfileWorkspace }, "publish requires profile cache"),
		Entry("no consumer", func(g *WorkspaceGrant) { g.Actor = nil }, "exactly one of pod and actor"),
		Entry("an uppercase repository", func(g *WorkspaceGrant) { g.Repo = "Acme/Widget" }, "lowercase"),
	)

	It("authorizes only the proxy service's bearer token", func() {
		for token, want := range map[string]bool{"Bearer service-token": true, "Bearer other": false, "service-token": false, "": false} {
			r := httptest.NewRequest("POST", "/", nil)
			r.Header.Set("Authorization", token)
			Expect(ServiceAuthorized(r, "service-token")).To(Equal(want), token)
		}
	})
})
