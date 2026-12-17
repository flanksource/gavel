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
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/platform"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/serve/workspaceauth"
	"github.com/flanksource/gavel/serve/workspaceusage"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/redis/go-redis/v9"
	gossh "golang.org/x/crypto/ssh"
)

type workspacePlan float64

func (p *workspacePlan) Budgets(context.Context, uuid.UUID, time.Duration) ([]budget.Status, error) {
	return []budget.Status{{Budget: budget.Budget{Resource: budget.Minutes, Kind: budget.Cumulative, Amount: 10}, Used: float64(*p)}}, nil
}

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
		svc := &workspaceauth.Service{DB: db, Issuer: clerk.URL, Members: api.NewMembers(db, backend, clerk.URL, time.Minute), Access: api.NewAccessTokenVerifier(clerk.URL, "cli", jwks, backend, time.Minute), URL: clerk.URL, Audience: "proxy", ServiceToken: uuid.NewString()}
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
		var policy workspaceauth.BudgetPolicy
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
			if json.NewDecoder(r.Body).Decode(&policy) != nil {
				w.WriteHeader(400)
				return
			}
			_ = json.NewEncoder(w).Encode(workspaceauth.Snapshot{Epoch: "first", Version: policy.Version, Buckets: policy.Limits, AsOf: time.Now().Unix()})
		}))
		DeferCleanup(proxy.Close)
		svc.Client = proxy.Client()
		svc.ProxyURL = proxy.URL
		Expect(svc.Sticky(ctx, sandbox.StickyRequest{Org: scope.OrgID, ID: uuid.New(), Action: "create"})).To(Succeed())
		Expect(sticky.Epoch).To(Equal("first"))
		Expect(sticky.Version).To(Equal(int64(1)))
		deleting := uuid.New()
		Expect(db.Exec("INSERT INTO sticky_sandboxes(id,org_id,name,environment,status,created_by) VALUES(?,?,?,?,'deleting',?)", deleting, scope.OrgID, "retry", "retry", scope.UserID).Error).To(Succeed())
		sandboxes := sandbox.StickySandboxes{DB: db, Proxy: svc}
		sandboxes.Maintain(ctx)
		Expect(sticky.Action).To(Equal("delete"))
		Expect(sticky.ID).To(Equal(deleting))
		_, err = sandboxes.Get(ctx, scope.OrgID, deleting)
		Expect(err).To(MatchError(ContainSubstring("not found")))
		call := func(method, path string, body []byte) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+clerk.AccessToken(time.Now().Add(time.Hour)))
			w := httptest.NewRecorder()
			svc.ServeHTTP(w, req)
			return w
		}
		grant := func(k *uuid.UUID, p workspaceauth.Policy) map[string]string {
			body, err := json.Marshal(workspaceauth.Issue{KeyID: k, RepoID: repo, UserID: *scope.UserID, ExpiresAt: time.Now().Add(time.Hour), Policy: p})
			Expect(err).NotTo(HaveOccurred())
			w := call(http.MethodPost, "/api/workspace/access", body)
			Expect(w.Code).To(Equal(http.StatusOK), w.Body.String())
			var result map[string]string
			Expect(json.Unmarshal(w.Body.Bytes(), &result)).To(Succeed())
			return result
		}
		grant(&key, workspaceauth.Policy{Commands: []string{"pwd"}})
		token := grant(nil, workspaceauth.Policy{Shell: true})
		var claims workspaceauth.Access
		_, err = jwt.ParseWithClaims(token["token"], &claims, func(*jwt.Token) (any, error) { return pub, nil }, jwt.WithAudience("proxy"))
		Expect(err).NotTo(HaveOccurred())
		Expect(claims.Budget.Epoch).To(Equal("first"))
		Expect(claims.Scope).To(Equal("workspace:list workspace:shell"))
		exchange := func(q workspaceauth.Exchange) *httptest.ResponseRecorder {
			body, err := json.Marshal(q)
			Expect(err).NotTo(HaveOccurred())
			req := httptest.NewRequest(http.MethodPost, "/api/proxy/token/exchange", bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+svc.ServiceToken)
			w := httptest.NewRecorder()
			svc.Exchange(w, req)
			return w
		}
		q := workspaceauth.Exchange{Fingerprint: gossh.FingerprintSHA256(f.signer.PublicKey()), Repository: "acme/app", Workspace: "dev", Scope: "workspace:shell"}
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		q.Scope = "workspace:exec:restricted"
		result := exchange(q)
		Expect(result.Code).To(Equal(http.StatusOK), result.Body.String())
		var reply workspaceauth.Reply
		Expect(json.Unmarshal(result.Body.Bytes(), &reply)).To(Succeed())
		q.Fingerprint = ""
		q.Token = reply.Token
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		q.Token = token["token"]
		q.Scope = "workspace:worker"
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		attach := q
		attach.Scope = "workspace:shell"
		attach.Owner = scope.UserID.String()
		attach.WorkspaceID = uuid.NewString()
		attach.Actor = uuid.NewString()
		attach.Ref = "main"
		attached := exchange(attach)
		Expect(attached.Code).To(Equal(http.StatusOK), attached.Body.String())
		Expect(json.Unmarshal(attached.Body.Bytes(), &reply)).To(Succeed())
		cache, err := proxygrant.VerifyWorkspaceGrant(reply.Volumes["cache"], proxygrant.WorkspaceVerifyOptions{Issuer: svc.URL, Audience: svc.Audience, Key: pub})
		Expect(err).NotTo(HaveOccurred())
		Expect(cache.Publish).To(BeEmpty())
		q.Scope = "workspace:shell"
		Expect(exchange(q).Code).To(Equal(http.StatusOK))
		Expect(call(http.MethodDelete, "/api/workspace/access?id="+token["id"], nil).Code).To(Equal(http.StatusNoContent))
		Expect(exchange(q).Code).To(Equal(http.StatusForbidden))
		used := workspacePlan(1.25)
		svc.Plans = &used
		worker := grant(nil, workspaceauth.Policy{Worker: true, Ports: []int{8080}})
		Expect(policy.RunSeconds).To(Equal(int64(75)))
		version := policy.Version
		used = 2
		attach.Token = worker["token"]
		attach.Scope = "workspace:worker"
		attach.Worker = &workspaceauth.Worker{Runner: "gavel-runner", Run: uuid.NewString(), SHA: "0123456789abcdef0123456789abcdef01234567", Sticky: true}
		Expect(exchange(attach).Code).To(Equal(http.StatusForbidden))
		attach.Worker.Sticky = false
		signed := exchange(attach)
		Expect(signed.Code).To(Equal(http.StatusOK), signed.Body.String())
		Expect(json.Unmarshal(signed.Body.Bytes(), &reply)).To(Succeed())
		var workerClaims workspaceauth.Access
		_, err = jwt.ParseWithClaims(reply.Token, &workerClaims, func(*jwt.Token) (any, error) { return pub, nil }, jwt.WithAudience("proxy"))
		Expect(err).NotTo(HaveOccurred())
		Expect(workerClaims.Worker).To(Equal(attach.Worker))
		Expect(workerClaims.Ports).To(Equal([]int{8080}))
		Expect(policy.Version).To(Equal(version))
		Expect(policy.RunSeconds).To(Equal(int64(120)))
		Expect(policy.Limits[0].Amount).To(Equal(int64(600)))
		history := workspaceusage.History{DB: db}
		checkpoint := func(seq int64) redis.XMessage {
			raw, err := json.Marshal(workspaceusage.Event{Organization: scope.OrgID.String(), Sequence: seq, Time: time.Unix(100, 0), Change: workspaceusage.Change{Epoch: "first"}})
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
		late := workspaceusage.Event{Organization: scope.OrgID.String(), Sequence: 5, Time: closed.Add(-time.Minute), Operation: "settle", Change: workspaceusage.Change{Epoch: "first", Amounts: map[string]int64{"seconds": 60, "millicores": 500, "memory_bytes": 1 << 30}}, Storage: 123}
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
		day := closed.Add(-40 * 24 * time.Hour).Truncate(24 * time.Hour)
		Expect(db.Exec("INSERT INTO org_usage_days(org_id,start,core_seconds,gib_seconds,sandbox_core_seconds,sandbox_gib_seconds,run_seconds,runs_started) VALUES(?,?,1000,20,0,0,10,1)", scope.OrgID, day).Error).To(Succeed())
		late.Time = day.Add(12 * time.Hour)
		late.Sequence = 6
		body, err = json.Marshal(late)
		Expect(err).NotTo(HaveOccurred())
		msg := redis.XMessage{Values: map[string]any{"event": string(body), "snapshot": "{}"}}
		Expect(history.Store(ctx, scope.OrgID, []redis.XMessage{msg, msg})).To(Succeed())
		_, err = store.RollClosedHours(ctx, time.Hour)
		Expect(err).NotTo(HaveOccurred())
		Expect(db.Raw("SELECT core_seconds FROM org_usage_days WHERE org_id=? AND start=?", scope.OrgID, day).Scan(&cores).Error).To(Succeed())
		Expect(cores).To(Equal(1030.0))
		Expect(db.Exec("DELETE FROM usage_rollup_progress WHERE name='compute_hours'").Error).To(Succeed())
		late.Sequence = 7
		body, err = json.Marshal(late)
		Expect(err).NotTo(HaveOccurred())
		msg = redis.XMessage{Values: map[string]any{"event": string(body), "snapshot": "{}"}}
		Expect(history.Store(ctx, scope.OrgID, []redis.XMessage{msg, msg})).To(Succeed())
		_, err = store.RollClosedHours(ctx, time.Hour)
		Expect(err).NotTo(HaveOccurred())
		Expect(db.Raw("SELECT core_seconds FROM org_usage_days WHERE org_id=? AND start=?", scope.OrgID, day).Scan(&cores).Error).To(Succeed())
		Expect(cores).To(Equal(1060.0))
	})
})
