package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// gitRun runs git in dir with a fixed identity and returns its trimmed output.
func gitRun(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

// preparedWorkspace is a workspace whose src is a checkout of the first of two commits, as the
// workspace webhook's CSI volume and gavel-prepare leave it, and returns it and both commits.
func preparedWorkspace() (string, string, string) {
	workspace := GinkgoT().TempDir()
	src := filepath.Join(workspace, "src")
	Expect(os.MkdirAll(src, 0o755)).To(Succeed())
	gitRun(src, "init", "-q", "-b", "main")
	Expect(os.WriteFile(filepath.Join(src, "README.md"), []byte("first"), 0o644)).To(Succeed())
	gitRun(src, "add", ".")
	gitRun(src, "commit", "-q", "-m", "first")
	first := gitRun(src, "rev-parse", "HEAD")
	Expect(os.WriteFile(filepath.Join(src, "README.md"), []byte("second"), 0o644)).To(Succeed())
	gitRun(src, "commit", "-q", "-am", "second")
	second := gitRun(src, "rev-parse", "HEAD")
	gitRun(src, "checkout", "-q", "--detach", first)
	return workspace, first, second
}

var _ = Describe("gavel runner exec in a prepared workspace", func() {
	var run uuid.UUID
	var api *fakeRunAPI
	var server *httptest.Server
	var fetched []string

	BeforeEach(func() {
		run, fetched = uuid.New(), nil
		api = &fakeRunAPI{token: "run-token"}
		handler := api.handler(run)
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fetched = append(fetched, r.URL.Path)
			handler.ServeHTTP(w, r)
		}))
		DeferCleanup(server.Close)
	})

	execRunner := func(workspace string, env map[string]string, command func(context.Context, string, string, []string, io.Writer) (int, error)) (int, error) {
		base := runnerEnv(server.URL, "run-token", run)
		return runnerExec(context.Background(), runnerOptions{
			Run: run.String(), Workspace: workspace, Command: command, Output: io.Discard,
			Getenv: func(key string) string {
				if value, ok := env[key]; ok {
					return value
				}
				return base(key)
			},
		})
	}
	prepared := map[string]string{"GAVEL_WORKSPACE_PREPARED": "1"}

	It("runs the job in the mounted checkout at the spec's commit without fetching its source", func() {
		workspace, first, _ := preparedWorkspace()
		api.spec = sandbox.RunSpec{Kind: "test", Ref: "refs/heads/main", SHA: first}
		var ranIn string
		code, err := execRunner(workspace, prepared, func(_ context.Context, dir, _ string, _ []string, _ io.Writer) (int, error) {
			ranIn = dir
			return 3, nil
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(3))
		Expect(ranIn).To(Equal(filepath.Join(workspace, "src")))
		Expect(fetched).To(Equal([]string{"/api/runs/" + run.String() + "/spec"}), "the source is the mount's, not the run API's")
		Expect(filepath.Join(workspace, "src", "README.md")).To(BeAnExistingFile(), "the prepared checkout is kept")
	})

	It("fails loudly when the mounted checkout is at another commit", func() {
		workspace, first, second := preparedWorkspace()
		api.spec = sandbox.RunSpec{Kind: "test", SHA: second}
		_, err := execRunner(workspace, prepared, func(context.Context, string, string, []string, io.Writer) (int, error) {
			Fail("the job ran in a checkout of the wrong commit")
			return 0, nil
		})
		Expect(err).To(MatchError(ContainSubstring("prepared workspace " + filepath.Join(workspace, "src") + " is at " + first + ", not run " + run.String() + "'s commit " + second)))
	})

	DescribeTable("refuses a prepared workspace it can't verify",
		func(setup func(workspace string) (sandbox.RunSpec, map[string]string), want string) {
			workspace, first, _ := preparedWorkspace()
			spec, env := setup(workspace)
			if spec.SHA == "sha" {
				spec.SHA = first
			}
			api.spec = spec
			_, err := execRunner(workspace, env, func(context.Context, string, string, []string, io.Writer) (int, error) {
				Fail("the job ran in an unverified workspace")
				return 0, nil
			})
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("a run without a commit", func(string) (sandbox.RunSpec, map[string]string) {
			return sandbox.RunSpec{Kind: "test", Ref: "refs/heads/main"}, prepared
		}, "names no commit to verify the prepared workspace against"),
		Entry("a mount that isn't a checkout", func(workspace string) (sandbox.RunSpec, map[string]string) {
			src := filepath.Join(workspace, "src")
			Expect(safefs.SafeRemove(filepath.Join(src, ".git"), safefs.RemoveContext{AllowedRoot: src})).To(Succeed())
			return sandbox.RunSpec{Kind: "test", SHA: "sha"}, prepared
		}, "is not the top of a git checkout"),
		Entry("an unknown flag value", func(string) (sandbox.RunSpec, map[string]string) {
			return sandbox.RunSpec{Kind: "test", SHA: "sha"}, map[string]string{"GAVEL_WORKSPACE_PREPARED": "true"}
		}, `GAVEL_WORKSPACE_PREPARED must be 1 or unset, got "true"`),
	)
})
