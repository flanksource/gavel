package workspacesource

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func git(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

var _ = Describe("The node plugin's workspace endpoints", Ordered, func() {
	var (
		f             fixture
		server        *httptest.Server
		first, second string
		bare          string
	)

	BeforeAll(func() {
		f = newFixture("gavel_csi_endpoints")
		sources := &sandbox.Sources{DataDir: GinkgoT().TempDir(), Connection: func(_ context.Context, repo sandbox.Repo) (*commonsgit.Repository, error) {
			return commonsgit.NewRepository(commonsgit.RepositoryOptions{URL: repo.RemoteURL, ProviderType: models.ConnectionTypeGitlab})
		}}
		work := GinkgoT().TempDir()
		git(work, "init", "-q", "-b", "main")
		Expect(os.WriteFile(filepath.Join(work, "go.sum"), []byte("first\n"), 0o644)).To(Succeed())
		git(work, "add", "go.sum")
		git(work, "commit", "-q", "-m", "first")
		first = git(work, "rev-parse", "HEAD")
		Expect(os.WriteFile(filepath.Join(work, "go.sum"), []byte("second\n"), 0o644)).To(Succeed())
		git(work, "commit", "-q", "-am", "second")
		second = git(work, "rev-parse", "HEAD")
		bare = sources.LocalGitDir(sandbox.Repo{ID: f.repo, Org: f.org, Source: "push"})
		Expect(os.MkdirAll(filepath.Dir(bare), 0o755)).To(Succeed())
		git(work, "clone", "-q", "--bare", work, bare)

		endpoints := &Endpoints{
			DB: f.db, Sources: sources, TokenKey: testTokenKey,
			Verify: proxygrant.WorkspaceVerifyOptions{Key: f.public, Issuer: testIssuer, Audience: testAudience},
		}
		server = httptest.NewServer(endpoints.Handler())
		DeferCleanup(server.Close)
	})

	sign := func(grant proxygrant.WorkspaceGrant) string {
		grant.Org, grant.Repo, grant.Profile = f.org.String(), testRepo, proxygrant.ProfileWorkspace
		grant.Actor = &proxygrant.WorkspaceActor{UID: uuid.NewString()}
		raw, err := proxygrant.SignWorkspaceGrant(proxygrant.WorkspaceGrantOptions{Key: f.private, Issuer: testIssuer, Audience: testAudience, Grant: grant})
		Expect(err).NotTo(HaveOccurred())
		return raw
	}

	// fetchSource fetches the source bearer authorizes, answering its status and, for a bundle,
	// the one ref it carries and the go.sum checked out from it.
	fetchSource := func(bearer string) (int, string, string) {
		req, err := http.NewRequest(http.MethodGet, server.URL+SourcePath, nil)
		Expect(err).NotTo(HaveOccurred())
		req.Header.Set("Authorization", "Bearer "+bearer)
		resp, err := http.DefaultClient.Do(req)
		Expect(err).NotTo(HaveOccurred())
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		Expect(err).NotTo(HaveOccurred())
		if resp.StatusCode != http.StatusOK {
			return resp.StatusCode, string(body), ""
		}
		Expect(resp.Header.Get("Content-Type")).To(Equal("application/x-git-bundle"))
		dir := GinkgoT().TempDir()
		bundle := filepath.Join(dir, "source.bundle")
		Expect(os.WriteFile(bundle, body, 0o644)).To(Succeed())
		heads := git(dir, "bundle", "list-heads", bundle)
		// As gavel-proxy's node plugin checks a workspace out of its bundle.
		checkout := filepath.Join(dir, "src")
		git(dir, "init", "-q", checkout)
		git(checkout, "fetch", "-q", "--no-tags", bundle, "+"+sandbox.WorkspaceRef+":"+sandbox.WorkspaceRef)
		git(checkout, "checkout", "-q", "--detach", strings.Fields(heads)[0])
		sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
		Expect(err).NotTo(HaveOccurred())
		return resp.StatusCode, heads, string(sum)
	}

	It("serves a ref grant's ref as a bundle of its whole tree at the one workspace ref", func() {
		code, heads, sum := fetchSource(sign(proxygrant.WorkspaceGrant{Ref: "main"}))
		Expect([]any{code, heads, sum}).To(Equal([]any{http.StatusOK, second + " " + sandbox.WorkspaceRef, "second\n"}))
	})

	It("serves a run grant's snapshot commit once its source-scoped run token is verified for that run", func(ctx SpecContext) {
		run := uuid.New()
		Expect(f.db.Exec(`INSERT INTO sandbox_runs (id, org_id, repo_id, kind, status, backend, spec) VALUES (?, ?, ?, 'test', 'running', 'substrate', ?)`,
			run, f.org, f.repo, `{"kind":"test","repoId":"`+f.repo.String()+`","ref":"main","sha":"`+first+`"}`).Error).To(Succeed())
		token, err := sandbox.SignSourceToken(sandbox.RunTokenOptions{Key: testTokenKey, Run: run, Org: f.org, Expires: time.Now().Add(time.Hour)})
		Expect(err).NotTo(HaveOccurred())

		code, heads, sum := fetchSource(sign(proxygrant.WorkspaceGrant{Run: run.String(), RunToken: token}))
		Expect([]any{code, heads, sum}).To(Equal([]any{http.StatusOK, first + " " + sandbox.WorkspaceRef, "first\n"}))

		otherRun, err := sandbox.SignSourceToken(sandbox.RunTokenOptions{Key: testTokenKey, Run: uuid.New(), Org: f.org, Expires: time.Now().Add(time.Hour)})
		Expect(err).NotTo(HaveOccurred())
		code, body, _ := fetchSource(sign(proxygrant.WorkspaceGrant{Run: run.String(), RunToken: otherRun}))
		Expect(code).To(Equal(http.StatusForbidden), body)
	})

	It("serves a git connection's repository from its remote", func() {
		connection := uuid.New()
		Expect(f.db.Exec(`INSERT INTO connections (id, org_id, namespace, name, type, key_id, payload) VALUES (?, ?, '', 'acme', 'gitlab', 'k', '\x00')`,
			connection, f.org).Error).To(Succeed())
		Expect(f.db.Exec(`INSERT INTO repos (org_id, source, name, connection_id, remote_url) VALUES (?, 'gitlab', 'Acme/Gadget', ?, ?)`,
			f.org, connection, "file://"+bare).Error).To(Succeed())
		raw, err := proxygrant.SignWorkspaceGrant(proxygrant.WorkspaceGrantOptions{Key: f.private, Issuer: testIssuer, Audience: testAudience, Grant: proxygrant.WorkspaceGrant{
			Org: f.org.String(), Repo: "acme/gadget", Ref: "main", Profile: proxygrant.ProfileCache, Actor: &proxygrant.WorkspaceActor{UID: uuid.NewString()},
		}})
		Expect(err).NotTo(HaveOccurred())
		code, heads, sum := fetchSource(raw)
		Expect([]any{code, heads, sum}).To(Equal([]any{http.StatusOK, second + " " + sandbox.WorkspaceRef, "second\n"}))
	})

	It("refuses a grant signed with another key, and a repository the organization lacks", func() {
		code, _, _ := fetchSource("not-a-grant")
		Expect(code).To(Equal(http.StatusUnauthorized))

		grant := proxygrant.WorkspaceGrant{Org: f.org.String(), Repo: "acme/other", Ref: "main", Profile: proxygrant.ProfileWorkspace,
			Actor: &proxygrant.WorkspaceActor{UID: uuid.NewString()}}
		raw, err := proxygrant.SignWorkspaceGrant(proxygrant.WorkspaceGrantOptions{Key: f.private, Issuer: testIssuer, Audience: testAudience, Grant: grant})
		Expect(err).NotTo(HaveOccurred())
		code, body, _ := fetchSource(raw)
		Expect(code).To(Equal(http.StatusNotFound), body)
	})

})
