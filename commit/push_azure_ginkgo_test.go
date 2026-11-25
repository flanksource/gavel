// Tests a push to an Azure DevOps or GitLab origin: Azure DevOps's preflight runs before anything
// changes and a new PR it opens gets auto-complete on the head pushed; GitLab refuses auto-merge first.
package commit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// azurePushTransport answers every request with handler, never reaching the network.
type azurePushTransport struct {
	handler http.HandlerFunc
	next    http.RoundTripper
}

// Unwrap and Rewrap let a client that configures TLS on the transport keep answering with handler.
func (transport azurePushTransport) Unwrap() http.RoundTripper { return transport.next }

func (transport azurePushTransport) Rewrap(next http.RoundTripper) http.RoundTripper {
	return azurePushTransport{handler: transport.handler, next: next}
}

func (transport azurePushTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	transport.handler(recorder, r)
	return recorder.Result(), nil
}

func mockAzurePush(handler http.HandlerFunc) {
	GinkgoT().Setenv("AZURE_DEVOPS_EXT_PAT", "fixture-pat")
	previous := http.DefaultTransport
	http.DefaultTransport = azurePushTransport{handler: handler, next: previous}
	DeferCleanup(func() { http.DefaultTransport = previous })
}

var _ = Describe("Azure commit push validation", func() {
	It("surfaces Azure preflight errors before changing staged files or HEAD", func() {
		mockAzurePush(func(w http.ResponseWriter, r *http.Request) {
			Expect(r.Method).To(Equal(http.MethodGet))
			w.WriteHeader(http.StatusForbidden)
		})
		repo := GinkgoT().TempDir()
		runGit(repo, "init", "-b", "feature")
		runGit(repo, "commit", "--allow-empty", "-m", "root")
		runGit(repo, "remote", "add", "origin", "https://dev.azure.com/acme/product/_git/service")
		Expect(os.WriteFile(filepath.Join(repo, "feature.txt"), []byte("feature"), 0600)).To(Succeed())
		runGit(repo, "add", "feature.txt")
		before, err := exec.Command("git", "-C", repo, "status", "--porcelain=v1").Output()
		Expect(err).NotTo(HaveOccurred())
		_, err = Run(context.Background(), Options{WorkDir: repo, Push: true, AutoMerge: true, Stage: StageStaged, Message: "feat: feature"})
		Expect(err).To(MatchError(ContainSubstring("HTTP 403")))
		Expect(os.ReadFile(filepath.Join(repo, "feature.txt"))).To(Equal([]byte("feature")))
		after, err := exec.Command("git", "-C", repo, "status", "--porcelain=v1").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(after).To(Equal(before))
		head, err := exec.Command("git", "-C", repo, "log", "-1", "--format=%s").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(head)).To(Equal("root\n"))
	})

	It("enables auto-complete on the newly created PR in the selected Azure remote, on the head it pushed", func(ctx SpecContext) {
		const pulls = "/acme/product/_apis/git/repositories/service/pullrequests"
		const actor = "342bacfe-06de-43fc-83a4-b9732983482c"
		var requests []string
		var pushed string
		pull := func() string {
			return `{"pullRequestId":27,"status":"active","title":"feat: change","sourceRefName":"refs/heads/feature","targetRefName":"refs/heads/main",
				"lastMergeSourceCommit":{"commitId":"` + pushed + `"},"repository":{"id":"repo-id","name":"service","project":{"id":"project-id","name":"product"}}}`
		}
		mockAzurePush(func(w http.ResponseWriter, r *http.Request) {
			request := r.Method + " " + r.URL.Path
			requests = append(requests, request)
			switch request {
			case "GET /acme/_apis/projects":
				fmt.Fprint(w, `{"value":[]}`)
			case "GET " + pulls:
				fmt.Fprint(w, `{"value":[]}`)
			case "POST " + pulls, "GET " + pulls + "/27":
				fmt.Fprint(w, pull())
			case "GET /acme/_apis/connectionData":
				fmt.Fprintf(w, `{"authenticatedUser":{"id":%q}}`, actor)
			case "PATCH " + pulls + "/27":
				var payload map[string]any
				Expect(json.NewDecoder(r.Body).Decode(&payload)).To(Succeed())
				Expect(payload).To(Equal(map[string]any{
					"autoCompleteSetBy": map[string]any{"id": actor},
					"completionOptions": map[string]any{"mergeStrategy": "squash", "bypassPolicy": false, "deleteSourceBranch": false},
				}))
				fmt.Fprintf(w, `{"pullRequestId":27,"status":"active","autoCompleteSetBy":{"id":%q}}`, actor)
			default:
				Fail("unexpected request: " + request)
			}
		})
		repo := GinkgoT().TempDir()
		runGit(repo, "init", "-b", "main")
		runGit(repo, "commit", "--allow-empty", "-m", "root")
		runGit(repo, "remote", "add", "origin", "https://github.com/acme/service.git")
		runGit(repo, "remote", "add", "zim", "https://dev.azure.com/acme/product/_git/service")
		runGit(repo, "update-ref", "refs/remotes/zim/main", "HEAD")
		runGit(repo, "checkout", "-b", "feature")
		runGit(repo, "commit", "--allow-empty", "-m", "feat: change")
		out, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
		Expect(err).NotTo(HaveOccurred())
		pushed = strings.TrimSpace(string(out))
		opts := Options{WorkDir: repo, Push: true, Target: "zim/main:feature", AutoMerge: true, MergeType: "squash"}
		Expect(opts.resolveTarget()).To(Succeed())
		deps, err := providerPushDeps(ctx, opts)
		Expect(err).NotTo(HaveOccurred())
		deps.rebaseOnto = func(_, _ string) error { return nil }
		deps.gitPush = func(_, _ string) error { return nil }
		deps.generatePRPrompt = func(context.Context, PRContentInput) (PRContent, error) {
			return PRContent{Title: "feat: change"}, nil
		}
		Expect(pushWithDeps(ctx, opts, &Result{}, deps)).To(Succeed())
		Expect(requests).To(Equal([]string{
			"GET /acme/_apis/projects", "GET " + pulls, "POST " + pulls,
			"GET /acme/_apis/connectionData", "GET " + pulls + "/27", "PATCH " + pulls + "/27",
		}))
	})
})

var _ = Describe("GitLab commit push validation", func() {
	It("refuses auto-merge before changing staged files or HEAD", func() {
		GinkgoT().Setenv("GITLAB_TOKEN", "glpat-env")
		repo := GinkgoT().TempDir()
		runGit(repo, "init", "-b", "feature")
		runGit(repo, "commit", "--allow-empty", "-m", "root")
		runGit(repo, "remote", "add", "origin", "git@gitlab.com:acme/service.git")
		Expect(os.WriteFile(filepath.Join(repo, "feature.txt"), []byte("feature"), 0600)).To(Succeed())
		runGit(repo, "add", "feature.txt")
		before, err := exec.Command("git", "-C", repo, "status", "--porcelain=v1").Output()
		Expect(err).NotTo(HaveOccurred())
		_, err = Run(context.Background(), Options{WorkDir: repo, Push: true, AutoMerge: true, Stage: StageStaged, Message: "feat: feature"})
		Expect(err).To(MatchError(ContainSubstring("--auto-merge is not supported for GitLab")))
		Expect(os.ReadFile(filepath.Join(repo, "feature.txt"))).To(Equal([]byte("feature")))
		after, err := exec.Command("git", "-C", repo, "status", "--porcelain=v1").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(after).To(Equal(before))
		head, err := exec.Command("git", "-C", repo, "log", "-1", "--format=%s").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(head)).To(Equal("root\n"))
	})
})
