package serve

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/serve/csicontroller"
	"github.com/flanksource/gavel/serve/workspacessh"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/bcrypt"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

var _ = Describe("Hosted workspace SSH", func() {
	It("uses independent key and token grants for one user and never accepts a workspace password for Git", func() {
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
		svc := &workspacessh.Service{DB: db, Issuer: clerk.URL, Members: api.NewMembers(db, backend, clerk.URL, time.Minute), Access: api.NewAccessTokenVerifier(clerk.URL, "cli", jwks, backend, time.Minute), Timeout: time.Minute}
		scope, err := svc.Members.ForAccessToken(ctx, clerk.User.ID, "acme")
		Expect(err).NotTo(HaveOccurred())
		f := newRunFixture()
		repo, key, ws := uuid.New(), uuid.New(), uuid.New()
		Expect(db.Exec("INSERT INTO repos(id,org_id,source,name,default_branch) VALUES (?,?,'push','app','main')", repo, scope.OrgID).Error).To(Succeed())
		Expect(db.Exec("INSERT INTO user_ssh_keys(id,user_id,fingerprint,public_key) VALUES (?,?,?,?)", key, scope.UserID, gossh.FingerprintSHA256(f.signer.PublicKey()), string(gossh.MarshalAuthorizedKey(f.signer.PublicKey()))).Error).To(Succeed())
		Expect(db.Exec("INSERT INTO ssh_workspaces(id,org_id,repo_id,user_id,name,ref,sha,state) VALUES (?,?,?,?,'dev','main','abc','ready')", ws, scope.OrgID, repo, scope.UserID).Error).To(Succeed())
		server := prepareWorkspaceActor(ctx, svc, scope.OrgID, repo, ws)
		actor := "ws-" + ws.String()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), Authorizer: &recordingAuthorizer{user: *scope.UserID, key: f.signer.PublicKey()}, Workspace: svc, Version: "1.0.0"})
		hostKeys, err := knownhosts.New(f.knownHosts)
		Expect(err).NotTo(HaveOccurred())
		dial := func(user string, auth gossh.AuthMethod) (*gossh.Client, error) {
			return gossh.Dial("tcp", f.addr, &gossh.ClientConfig{User: user, Auth: []gossh.AuthMethod{auth}, HostKeyCallback: hostKeys, Timeout: 5 * time.Second})
		}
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
		var digest string
		Expect(db.Raw("SELECT digest FROM workspace_access WHERE id=?", token["id"]).Scan(&digest).Error).To(Succeed())
		Expect(bcrypt.Cost([]byte(digest))).To(Equal(bcrypt.DefaultCost))
		other := grant(nil, workspacessh.Policy{})
		swapped := strings.Replace(token["token"], token["id"], other["id"], 1)
		Expect(dial("ws", gossh.Password(swapped))).Error().To(HaveOccurred())
		password := gossh.Password(token["token"])
		Expect(dial("git", password)).Error().To(HaveOccurred())
		for _, auth := range []gossh.AuthMethod{gossh.PublicKeys(f.signer), password} {
			client, err := dial("ws", auth)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(client.Close)
			info, err := remote.ClientHandshake(client)
			Expect(err).NotTo(HaveOccurred())
			Expect(info.WorkspaceSSH).To(BeTrue())
			session, err := client.NewSession()
			Expect(err).NotTo(HaveOccurred())
			out, err := session.Output("workspace-v1 " + base64.RawURLEncoding.EncodeToString([]byte(`{"Op":"list"}`)))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(out)).To(ContainSubstring("ws-" + ws.String()))
		}
		client, err := dial("ws-"+ws.String(), gossh.PublicKeys(f.signer))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(client.Close)
		session, err := client.NewSession()
		Expect(err).NotTo(HaveOccurred())
		Expect(session.RequestPty("xterm", 24, 80, gossh.TerminalModes{})).To(Succeed())
		Expect(session.Shell()).To(Succeed())
		Expect(session.Wait()).To(HaveOccurred())
		Expect(server.Suspensions("ate-env", actor)).To(BeZero())
		exec, err := client.NewSession()
		Expect(err).NotTo(HaveOccurred())
		out, err := exec.CombinedOutput("pwd")
		Expect(err).NotTo(HaveOccurred(), string(out))
		Expect(string(out)).To(HaveSuffix("/workspace/src\n"))
		Expect(server.Suspensions("ate-env", actor)).To(Equal(1))
		Expect(call(http.MethodDelete, "/api/workspace/access?id="+token["id"], nil).Code).To(Equal(204))
		Expect(dial("ws", password)).Error().To(HaveOccurred())
	})
})

func prepareWorkspaceActor(ctx context.Context, svc *workspacessh.Service, org, repo, ws uuid.UUID) *substratetest.Server {
	GinkgoHelper()
	db := svc.DB
	server := substratetest.Start(GinkgoTB())
	server.AddTemplate("ate-env", "runner", substrate.Size{CPUMillicores: 1000, MemoryBytes: 1 << 30})
	server.Placement = substrate.Actor{State: "running", AssignedNode: "node-a"}
	control, err := substrate.Dial(server.Options())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(control.Close)
	svc.Templates = &sandbox.OrgTemplates{DB: db, Client: control, Base: "runner", Atespace: "ate-env", Gavel: "beta", ExternalVolumes: sandbox.WorkspaceVolumes}
	svc.Admission = &sandbox.Admission{Budgets: budget.Store{DB: db}, RunLifetime: time.Hour, Wait: time.Minute, Recheck: time.Second}
	template, err := svc.Templates.Resolve(ctx, org)
	Expect(err).NotTo(HaveOccurred())
	actor := "ws-" + ws.String()
	_, err = control.Create(ctx, substrate.Environment{ID: actor, Template: template.Name, BeforeResume: func(ctx context.Context, uid string) error {
		registry := csicontroller.Registry{DB: db}
		if err := registry.Register(ctx, uid, sandbox.WorkspaceSpec{Org: org, RepoID: repo, Ref: "abc", Interactive: true}); err != nil {
			return err
		}
		for _, profile := range []string{"workspace", "cache"} {
			id := uid + "-" + profile
			if err := registry.CreateVolume(ctx, csicontroller.Volume{ID: id, ActorUID: uuid.MustParse(uid), Name: profile, Profile: profile}); err != nil {
				return err
			}
			if err := registry.Publish(ctx, id, "node-a"); err != nil {
				return err
			}
		}
		if err := db.Exec("UPDATE workspace_volumes SET shell='bash' WHERE actor_uid=? AND profile='workspace'", uid).Error; err != nil {
			return err
		}
		return db.Exec("UPDATE ssh_workspaces SET actor_uid=? WHERE id=?", uid, ws).Error
	}})
	Expect(err).NotTo(HaveOccurred())
	guest, ok := server.Environment("ate-env", actor)
	Expect(ok).To(BeTrue())
	Expect(os.MkdirAll(filepath.Join(guest.Dir, sandbox.WorkspaceCheckout), 0755)).To(Succeed())
	return server
}
