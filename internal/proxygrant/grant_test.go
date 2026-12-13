package proxygrant

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

func TestProxyGrant(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Proxy grant issue")
}

var _ = Describe("The proxy authorization endpoint", func() {
	const issuer = "https://gavel.example.com"
	const audience = "gavel-proxy"
	const serviceToken = "proxy-service-test-token"
	fingerprint := "SHA256:" + base64.RawStdEncoding.EncodeToString(make([]byte, 32))
	body := `{"sshFingerprint": "` + fingerprint + `", "repository": "Example/Widget"}`
	orgID, userID := uuid.New(), uuid.New()
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	wantLimits := limits{
		StorageBytes: 10 << 30, CPUMillicores: 2500, MemoryBytes: 4 << 30,
		ConcurrentJobs: 3, ConcurrentWarms: 1, JobTimeoutSeconds: 120,
		MaxTemplates: 8, MaxTemplateAgeSeconds: 3600,
	}

	var public ed25519.PublicKey
	var issuerAPI handler
	BeforeEach(func() {
		var err error
		public, issuerAPI.key, err = ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		issuerAPI.issuer, issuerAPI.audience, issuerAPI.serviceToken = issuer, audience, serviceToken
		issuerAPI.now = func() time.Time { return now }
		issuerAPI.resolve = func(_ context.Context, req request) (entitlement, error) {
			Expect(req).To(Equal(request{SSHFingerprint: fingerprint, Repository: "example/widget"}))
			return entitlement{
				Org: orgID, User: userID, Permissions: []string{"run", "cache:publish"},
				PolicyVersion: 13, Limits: wantLimits,
			}, nil
		}
	})

	post := func(token, input string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, Path, strings.NewReader(input))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		issuerAPI.ServeHTTP(rec, req)
		return rec
	}

	It("signs a short-lived authorization for the resolved key and exact repository", func() {
		rec := post(serviceToken, body)
		Expect(rec.Code).To(Equal(http.StatusOK))
		Expect(rec.Header().Get("Cache-Control")).To(Equal("no-store"))
		var reply snapshot
		Expect(json.Unmarshal(rec.Body.Bytes(), &reply)).To(Succeed())
		Expect(reply.Grants).To(HaveLen(1))
		actual := &claims{}
		token, err := jwt.ParseWithClaims(reply.Grants[0], actual, func(*jwt.Token) (any, error) {
			return public, nil
		}, jwt.WithValidMethods([]string{"EdDSA"}), jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithTimeFunc(func() time.Time { return now }))
		Expect(err).NotTo(HaveOccurred())
		Expect(token.Header["typ"]).To(Equal(grantType))
		Expect(actual).To(Equal(&claims{
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: userID.String(),
				IssuedAt: jwt.NewNumericDate(now.Local()), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour).Local()), ID: actual.ID,
			},
			Version: 1, Org: orgID.String(), SSHFingerprint: fingerprint,
			Permissions: []string{"run", "cache:publish"}, Repositories: []string{"example/widget"},
			PolicyVersion: 13, Limits: wantLimits,
		}))
		Expect(uuid.Parse(actual.ID)).Error().NotTo(HaveOccurred())
	})

	It("requires the service credential before consulting tenant data", func() {
		issuerAPI.resolve = func(context.Context, request) (entitlement, error) {
			Fail("an unauthenticated request accessed the resolver")
			return entitlement{}, nil
		}
		Expect(post("", body).Code).To(Equal(http.StatusUnauthorized))
		Expect(post("invalid", body).Code).To(Equal(http.StatusUnauthorized))
	})

	It("rejects malformed input, wildcard scopes, and client-supplied authorization data", func() {
		for _, invalid := range []string{
			"{}", body + " {}", strings.Replace(body, "Example/Widget", "example/*", 1),
			strings.Replace(body, "Example/Widget", "example/..", 1),
			strings.Replace(body, "}", `, "org": "someone-else"}`, 1),
		} {
			Expect(post(serviceToken, invalid).Code).To(Equal(http.StatusBadRequest), invalid)
		}
	})

	It("distinguishes an authoritative denial from a source outage", func() {
		issuerAPI.resolve = func(context.Context, request) (entitlement, error) { return entitlement{}, errDenied }
		Expect(post(serviceToken, body).Code).To(Equal(http.StatusForbidden))
		issuerAPI.resolve = func(context.Context, request) (entitlement, error) {
			return entitlement{}, errors.New("source is unavailable")
		}
		Expect(post(serviceToken, body).Code).To(Equal(http.StatusServiceUnavailable))
	})

	It("loads an Ed25519 PKCS#8 signer and starts with a separate service credential", func() {
		keyBytes, err := x509.MarshalPKCS8PrivateKey(issuerAPI.key)
		Expect(err).NotTo(HaveOccurred())
		filename := filepath.Join(GinkgoT().TempDir(), "proxy-private.pem")
		Expect(os.WriteFile(filename, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyBytes}), 0o600)).To(Succeed())
		config := Config{
			Issuer: issuer, Audience: audience, ClerkIssuer: "https://clerk.example.com",
			ServiceToken: strings.Repeat("a", 32), PrivateKeyFile: filename, DB: &gorm.DB{}, Members: &api.Members{},
		}
		issuerHandler, err := New(config)
		Expect(err).NotTo(HaveOccurred())
		req := httptest.NewRequest(http.MethodPost, Path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		issuerHandler.ServeHTTP(rec, req)
		Expect(rec.Code).To(Equal(http.StatusUnauthorized))

		config.ServiceToken = "too-short"
		Expect(New(config)).Error().To(MatchError(ContainSubstring("GAVEL_PROXY_SERVICE_TOKEN")))
	})
})
