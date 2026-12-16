package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"time"

	"crypto/ed25519"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/platform"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/serve/workspacessh"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/redis/go-redis/v9"
	gossh "golang.org/x/crypto/ssh"
)

var _ = Describe("Hosted workspace SSH", func() {
	It("exchanges only registered key scopes and signs live balances on revocable bearer grants", func() {
		ctx := context.Background()
		GinkgoT().Setenv(database.EnvDSN, dbtest.ForGinkgo(dbtest.Options{Name: "workspace_access"}).DSN())
		opened, err := database.Open(ctx, database.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(opened.Close)
		db := opened.Gorm()
		clerk := clerktest.New(GinkgoT(), "cli", clerktest.User{ID: "user_shell", Name: "Example", Email: "user@example.com"})
		clerk.Memberships = []clerktest.Membership{{OrgID: "org_shell", OrgSlug: "acme", OrgName: "Acme", Role: "org:admin"}}
		backend := api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}
		jwks := api.NewJWKSCache(clerk.URL+"/.well-known/jwks.json", clerk.Client(), time.Minute)
		svc := &workspacessh.Service{DB: db, Issuer: clerk.URL, Members: api.NewMembers(db, backend, clerk.URL, time.Minute), Access: api.NewAccessTokenVerifier(clerk.URL, "cli", jwks, backend, time.Minute), URL: clerk.URL, Audience: "proxy", ServiceToken: uuid.NewString()}
		scope, err := svc.Members.ForAccessToken(ctx, clerk.User.ID, "acme")
		Expect(err).NotTo(HaveOccurred())
		f := newRunFixture()
		repo, key := uuid.New(), uuid.New()
		Expect(db.Exec("INSERT INTO repos(id,org_id,source,name,default_branch) VALUES (?,?,'push','app','main')", repo, scope.OrgID).Error).To(Succeed())
		Expect(db.Exec("INSERT INTO user_ssh_keys(id,user_id,fingerprint,public_key) VALUES (?,?,?,?)", key, scope.UserID, gossh.FingerprintSHA256(f.signer.PublicKey()), string(gossh.MarshalAuthorizedKey(f.signer.PublicKey()))).Error).To(Succeed())
		pub, priv, err := ed25519.GenerateKey(nil)
		Expect(err).NotTo(HaveOccurred())
		svc.Key = priv
		var sticky sandbox.StickyRequest
		proxy := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+svc.ServiceToken {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if r.URL.Path == "/internal/sticky" {
				if json.NewDecoder(r.Body).Decode(&sticky) != nil {
					w.WriteHeader(400)
					return
				}
				w.WriteHeader(204)
				return
			}
			_ = json.NewEncoder(w).Encode(workspacessh.Snapshot{Epoch: "first", Version: 1, Buckets: []workspacessh.Limit{}, AsOf: time.Now().Unix()})
		}))
		DeferCleanup(proxy.Close)
		svc.Client = proxy.Client()
		svc.ProxyURL = proxy.URL
		Expect(svc.Sticky(ctx, sandbox.StickyRequest{Org: scope.OrgID, ID: uuid.New(), Action: "create"})).To(Succeed())
		Expect(sticky.Epoch).To(Equal("first"))
		Expect(sticky.Version).To(Equal(int64(1)))
		call := func(method, path string, body []byte) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+clerk.AccessToken(time.Now().Add(time.Hour)))
			w := httptest.NewRecorder()
			svc.ServeHTTP(w, req)
			return w
		}
		grant := func(k *uuid.UUID, p workspacessh.Policy) map[string]string {
			body, err := json.Marshal(workspacessh.Issue{KeyID: k, RepoID: repo, UserID: *scope.UserID, ExpiresAt: time.Now().Add(time.Hour), Policy: p})
			Expect(err).NotTo(HaveOccurred())
			w := call(http.MethodPost, "/api/workspace/access", body)
			Expect(w.Code).To(Equal(http.StatusOK), w.Body.String())
			var result map[string]string
			Expect(json.Unmarshal(w.Body.Bytes(), &result)).To(Succeed())
			return result
		}
		grant(&key, workspacessh.Policy{Commands: []string{"pwd"}})
		token := grant(nil, workspacessh.Policy{Shell: true})
		var claims workspacessh.Access
		_, err = jwt.ParseWithClaims(token["token"], &claims, func(*jwt.Token) (any, error) { return pub, nil }, jwt.WithAudience("proxy"))
		Expect(err).NotTo(HaveOccurred())
		Expect(claims.Budget.Epoch).To(Equal("first"))
		Expect(claims.Scope).To(Equal("workspace:list workspace:shell"))
		exchange := func(q workspacessh.Exchange) *httptest.ResponseRecorder {
			body, err := json.Marshal(q)
			Expect(err).NotTo(HaveOccurred())
			req := httptest.NewRequest(http.MethodPost, "/api/proxy/token/exchange", bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+svc.ServiceToken)
			w := httptest.NewRecorder()
			svc.Exchange(w, req)
			return w
		}
		q := workspacessh.Exchange{Fingerprint: gossh.FingerprintSHA256(f.signer.PublicKey()), Repository: "acme/app", Workspace: "dev", Scope: "workspace:shell"}
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		q.Scope = "workspace:exec:restricted"
		result := exchange(q)
		Expect(result.Code).To(Equal(http.StatusOK), result.Body.String())
		var reply workspacessh.Reply
		Expect(json.Unmarshal(result.Body.Bytes(), &reply)).To(Succeed())
		q.Fingerprint = ""
		q.Token = reply.Token
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		q.Token = token["token"]
		q.Scope = "workspace:shell"
		Expect(exchange(q).Code).To(Equal(http.StatusOK))
		Expect(call(http.MethodDelete, "/api/workspace/access?id="+token["id"], nil).Code).To(Equal(http.StatusNoContent))
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		history := workspacessh.History{DB: db}
		checkpoint := func(seq int64) redis.XMessage {
			raw, err := json.Marshal(workspacessh.Event{Organization: scope.OrgID.String(), Sequence: seq, Time: time.Unix(100, 0), Change: workspacessh.Change{Epoch: "first"}})
			Expect(err).NotTo(HaveOccurred())
			return redis.XMessage{Values: map[string]any{"event": string(raw), "snapshot": "{}"}}
		}
		Expect(history.Store(ctx, scope.OrgID, []redis.XMessage{checkpoint(1), checkpoint(3)})).To(HaveOccurred())
		Expect(history.Store(ctx, scope.OrgID, []redis.XMessage{checkpoint(1), checkpoint(1), checkpoint(2)})).To(Succeed())
		dir := GinkgoT().TempDir()
		run, cancel := context.WithCancel(ctx)
		cmd := exec.CommandContext(run, "redis-server", "--port", "0", "--unixsocket", "db.sock", "--save", "", "--appendonly", "no")
		cmd.Dir = dir
		Expect(cmd.Start()).To(Succeed())
		DeferCleanup(func() { cancel(); _ = cmd.Wait() })
		history.Redis = redis.NewClient(&redis.Options{Network: "unix", Addr: filepath.Join(dir, "db.sock")})
		DeferCleanup(history.Redis.Close)
		history.Consumer = uuid.NewString()
		Eventually(func() error { return history.Redis.Ping(ctx).Err() }, 5*time.Second).Should(Succeed())
		stream := "gavel:{" + scope.OrgID.String() + "}:checkpoints"
		for _, seq := range []int64{2, 3, 4} {
			Expect(history.Redis.XAdd(ctx, &redis.XAddArgs{Stream: stream, Values: checkpoint(seq).Values}).Err()).To(Succeed())
		}
		Expect(history.Drain(ctx, scope.OrgID)).To(Succeed())
		Expect(history.Redis.XLen(ctx, stream).Result()).To(BeZero())
		var seq int64
		Expect(db.Raw("SELECT sequence FROM proxy_usage_checkpoints WHERE org_id=?", scope.OrgID).Scan(&seq).Error).To(Succeed())
		Expect(seq).To(Equal(int64(4)))
		closed := time.Now().UTC().Truncate(time.Hour).Add(-3 * time.Hour)
		Expect(db.Exec("INSERT INTO usage_rollup_progress(name,at) VALUES ('compute_hours',?) ON CONFLICT(name) DO UPDATE SET at=excluded.at", closed).Error).To(Succeed())
		late := workspacessh.Event{Organization: scope.OrgID.String(), Sequence: 5, Time: closed.Add(-time.Minute), Operation: "settle", Change: workspacessh.Change{Epoch: "first", Amounts: map[string]int64{"seconds": 60, "millicores": 500, "memory_bytes": 1 << 30}}, Storage: 123}
		body, err := json.Marshal(late)
		Expect(err).NotTo(HaveOccurred())
		Expect(history.Store(ctx, scope.OrgID, []redis.XMessage{{Values: map[string]any{"event": string(body), "snapshot": "{}"}}})).To(Succeed())
		store := platform.Store{DB: db}
		usage, err := store.OrgUsage(ctx, scope.OrgID, closed.Add(-time.Hour), time.Hour)
		Expect(err).NotTo(HaveOccurred())
		Expect(usage.Compute.CoreSeconds).To(Equal(30.0))
		Expect(usage.Compute.GiBSeconds).To(Equal(60.0))
		Expect(usage.StorageBytes).To(Equal(int64(123)))
		_, err = store.RollClosedHours(ctx, time.Hour)
		Expect(err).NotTo(HaveOccurred())
		var cores float64
		Expect(db.Raw("SELECT core_seconds FROM org_usage_hours WHERE org_id=? AND start=?", scope.OrgID, closed.Add(-time.Hour)).Scan(&cores).Error).To(Succeed())
		Expect(cores).To(Equal(30.0))
	})
})
