package entity_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/route"
	"github.com/flanksource/clicky/rpc"
	gitentity "github.com/flanksource/gavel/git/entity"
	"github.com/flanksource/gavel/projects"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

func TestGitEntity(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "git entity")
}

// root and handler are the process tree the worktree and branch entities are
// generated into once, and /api/v1 served from it as the dashboard serves it.
var (
	root    *cobra.Command
	handler http.Handler
)

var _ = BeforeSuite(func() {
	gitentity.Register()
	root = &cobra.Command{Use: "gavel"}
	clicky.GenerateCLI(root)
	server := rpc.NewSwaggerServer(&rpc.ServeConfig{
		Title: "gavel", SkipHealth: true,
		Executor: &rpc.ExecutorConfig{Enabled: true, PathPrefix: "/api/v1"},
		Include:  func(op *rpc.RPCOperation) bool { return op.Clicky != nil && op.Clicky.Entity != "" },
	}, root, nil)
	router := route.NewRouter(nil)
	server.RegisterExecutionRoutes(router)
	router.MountGenerated("GET /api/v1/openapi.json", http.HandlerFunc(server.HandleOpenAPIJSON))
	handler = router
})

const featureBranch = "feature"

// fixture is a registered project "acme" with a bare origin and a linked
// worktree on featureBranch one commit ahead of main.
type fixture struct {
	root, repo, worktree, bare string
}

func git(dir string, args ...string) string {
	GinkgoHelper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %s:\n%s", strings.Join(args, " "), out)
	return strings.TrimSpace(string(out))
}

func writeFile(dir, name, content string) error {
	return os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
}

func commitFile(dir, name, content, message string) string {
	GinkgoHelper()
	Expect(writeFile(dir, name, content)).To(Succeed())
	git(dir, "add", name)
	git(dir, "commit", "-q", "-m", message)
	return git(dir, "rev-parse", "HEAD")
}

func newFixture() *fixture {
	GinkgoHelper()
	GinkgoT().Setenv("HOME", GinkgoT().TempDir())
	GinkgoT().Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	GinkgoT().Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	GinkgoT().Setenv("GIT_AUTHOR_NAME", "test")
	GinkgoT().Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	GinkgoT().Setenv("GIT_COMMITTER_NAME", "test")
	GinkgoT().Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	dir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	// The bare origin's path names github.com/acme/widgets, so gavel's forge
	// resolution reads it as that GitHub repository while git pushes locally.
	f := &fixture{root: dir, repo: filepath.Join(dir, "acme"), worktree: filepath.Join(dir, "acme-feature"), bare: filepath.Join(dir, "github.com", "acme", "widgets.git")}
	Expect(os.MkdirAll(filepath.Dir(f.bare), 0o755)).To(Succeed())
	git(dir, "init", "-q", "--bare", "-b", "main", f.bare)
	git(dir, "init", "-q", "-b", "main", f.repo)
	git(f.repo, "remote", "add", "origin", f.bare)
	base := commitFile(f.repo, "README.md", "hello\n", "chore: initial")
	git(f.repo, "push", "-q", "-u", "origin", "main")
	git(f.repo, "worktree", "add", "-q", "-b", featureBranch, f.worktree, base)
	commitFile(f.worktree, "a.txt", "a\n", "feat: add a")

	catalog := filepath.Join(GinkgoT().TempDir(), "projects.json")
	DeferCleanup(projects.UseFileForTest(catalog))
	_, err = projects.NewFile(catalog).Create(context.Background(), projects.Project{Name: "acme", Dir: f.repo})
	Expect(err).NotTo(HaveOccurred())
	return f
}

// serve calls the /api/v1 surface the way the dashboard and a remote client do.
func serve(method, path string, query url.Values, body any) *httptest.ResponseRecorder {
	GinkgoHelper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		Expect(err).NotTo(HaveOccurred())
		reader = bytes.NewReader(encoded)
	}
	target := path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	request := httptest.NewRequest(method, target, reader)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func decode[T any](recorder *httptest.ResponseRecorder) T {
	GinkgoHelper()
	var out T
	Expect(json.Unmarshal(recorder.Body.Bytes(), &out)).To(Succeed(), recorder.Body.String())
	return out
}

// idPath is an entity operation's path for an id that is itself a path.
func idPath(entity, id string, verb ...string) string {
	return strings.Join(append([]string{"/api/v1", entity, url.PathEscape(id)}, verb...), "/")
}
