package workspaceauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGrants(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "Workspace grants") }

var _ = It("requires an explicit scope and preserves zero remaining budget", func() {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	now := time.Now()
	a := Access{RegisteredClaims: jwt.RegisteredClaims{Subject: uuid.NewString(), ID: uuid.NewString(), Issuer: "issuer", Audience: jwt.ClaimStrings{"proxy"}, IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute))}, OrgID: uuid.New(), RepoID: uuid.New(), Credential: uuid.New(), Repository: "acme/widget", Scope: "workspace:shell", Version: 1, Budget: Snapshot{Epoch: uuid.NewString(), Version: 1, Buckets: []Limit{{Unit: "seconds", Remaining: 0}}}}
	issue := func() string {
		t := jwt.NewWithClaims(jwt.SigningMethodEdDSA, a)
		t.Header["typ"] = bearerType
		t.Header["kid"] = keyID(pub)
		raw, err := t.SignedString(key)
		Expect(err).NotTo(HaveOccurred())
		return raw
	}
	raw := issue()
	verified, err := verify(raw, bearerType, pub, "issuer", "proxy")
	Expect(err).NotTo(HaveOccurred())
	Expect(verified.Budget).To(Equal(a.Budget))
	_, err = verify(raw, keyType, pub, "issuer", "proxy")
	Expect(err).To(HaveOccurred())
	_, err = verify(raw, bearerType, pub, "issuer", "builder")
	Expect(err).To(HaveOccurred())
	a.Scope = " "
	_, err = verify(issue(), bearerType, pub, "issuer", "proxy")
	Expect(err).To(HaveOccurred())
})
