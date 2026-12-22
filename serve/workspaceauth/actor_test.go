// Tests of registering a run's Substrate actor with gavel-proxy: the signed grant it is sent, and
// what a refusal says.
package workspaceauth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Registering a run's actor with gavel-proxy", func() {
	var (
		service *Service
		public  ed25519.PublicKey
		grant   proxygrant.WorkspaceGrant
		answer  http.HandlerFunc
	)

	BeforeEach(func() {
		var key ed25519.PrivateKey
		var err error
		public, key, err = ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { answer(w, r) }))
		DeferCleanup(proxy.Close)
		service = &Service{Key: key, ServiceToken: "service-token", URL: "https://gavel.example.com", Audience: "gavel-proxy", ProxyURL: proxy.URL, Client: proxy.Client()}
		grant = proxygrant.WorkspaceGrant{
			Org: uuid.NewString(), Repo: "acme/widget", Run: uuid.NewString(), RunToken: "source-token",
			Profile: proxygrant.ProfileCache, Publish: []string{"go-mod"}, Actor: &proxygrant.WorkspaceActor{UID: uuid.NewString()},
		}
	})

	It("sends the actor's signed cache grant with the service token", func() {
		var method, path, authorization string
		var body struct{ Grants map[string]string }
		var decoded error
		answer = func(w http.ResponseWriter, r *http.Request) {
			method, path, authorization = r.Method, r.URL.Path, r.Header.Get("Authorization")
			decoded = json.NewDecoder(r.Body).Decode(&body)
			w.WriteHeader(http.StatusNoContent)
		}
		Expect(service.RegisterActor(context.Background(), grant)).To(Succeed())
		Expect(decoded).NotTo(HaveOccurred())
		Expect(method + " " + path).To(Equal("POST /internal/actors/" + grant.Actor.UID))
		Expect(authorization).To(Equal("Bearer service-token"))
		Expect(body.Grants).To(HaveLen(1))
		verified, err := proxygrant.VerifyWorkspaceGrant(body.Grants["cache"], proxygrant.WorkspaceVerifyOptions{
			Key: public, Issuer: "https://gavel.example.com", Audience: "gavel-proxy", Now: time.Now(),
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(Equal(grant))
	})

	It("says why gavel-proxy refused", func() {
		answer = func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "is registered to another organization", http.StatusConflict)
		}
		Expect(service.RegisterActor(context.Background(), grant)).To(MatchError(
			"register actor " + grant.Actor.UID + ": gavel-proxy answered 409 Conflict: is registered to another organization"))
	})

	It("doesn't send a grant for no actor", func() {
		answer = func(http.ResponseWriter, *http.Request) { defer GinkgoRecover(); Fail("nothing may be sent") }
		grant.Actor, grant.Pod = nil, &proxygrant.WorkspacePod{Namespace: "gavel", ServiceAccount: "runner"}
		Expect(service.RegisterActor(context.Background(), grant)).To(MatchError("register an actor with gavel-proxy: the grant names no actor"))
	})
})
