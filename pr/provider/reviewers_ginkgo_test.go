// Tests recommending reviewers for a git connection's pull request from a local checkout: its
// required reviewers policies and Git history, excluding its author, refusing stale or foreign input.
package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/pr/blame"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Reviewer recommendations for a git connection's pull request", func() {
	const pulls = "/acme/product/_apis/git/repositories/service/pullrequests"
	var (
		dir, base, head, snapshotHead, repoURL string
		client                                 Client
		policyStatus, policyResponse, forkPull string
		policyHTTP                             int
		mu                                     sync.Mutex
		requests                               []string
	)
	run := func(dir string, args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "%s", out)
		return strings.TrimSpace(string(out))
	}
	write := func(value string) {
		Expect(os.WriteFile(filepath.Join(dir, "source.txt"), []byte(value), 0644)).To(Succeed())
	}
	commit := func(name, email string) string {
		run(dir, "add", "--", "source.txt")
		run(dir, "-c", "user.name="+name, "-c", "user.email="+email, "commit", "-qm", "change")
		return run(dir, "rev-parse", "HEAD")
	}
	pullRequest := func() string {
		return fmt.Sprintf(`{"pullRequestId":27,"title":"Update source","status":"active","sourceRefName":"refs/heads/feature","targetRefName":"refs/heads/main",
			"lastMergeSourceCommit":{"commitId":%q},"lastMergeTargetCommit":{"commitId":%q},%s"createdBy":{"id":"author-id","displayName":"Author","uniqueName":"author@example.com"},
			"repository":{"id":"repo-id","name":"service","project":{"name":"product"}}}`, snapshotHead, base, forkPull)
	}
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		run(dir, "init", "-q", "-b", "feature")
		run(dir, "config", "commit.gpgsign", "false")
		write("one\ntwo\nthree\n")
		commit("Alice", "alice@example.com")
		write("one\nbob\nthree\n")
		commit("Bob", "bob@example.com")
		write("one\nbob\nauthor\n")
		base = commit("Author", "author@example.com")
		write("one\nchanged\nnew\n")
		head = commit("Author", "author@example.com")
		snapshotHead, forkPull = head, ""
		write("uncommitted edits\n")
		requests, policyStatus, policyResponse, policyHTTP = nil, "approved", "", http.StatusOK
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			Expect(r.Method).To(Equal(http.MethodGet))
			mu.Lock()
			requests = append(requests, r.URL.Path)
			mu.Unlock()
			switch path := r.URL.Path; {
			case path == "/acme/_apis/projects":
				fmt.Fprint(w, `{"value":[]}`)
			case path == "/acme/_apis/projects/product":
				fmt.Fprint(w, `{"id":"project-id"}`)
			case path == pulls+"/27":
				fmt.Fprint(w, pullRequest())
			case path == pulls:
				Expect(r.URL.Query().Get("searchCriteria.sourceRefName")).To(Equal("refs/heads/feature"))
				fmt.Fprint(w, `{"value":[`+pullRequest()+`]}`)
			case strings.HasSuffix(path, "/refs"):
				ref, sha := "refs/heads/main", base
				if r.URL.Query().Get("filter") == "heads/feature" {
					ref, sha = "refs/heads/feature", head
				}
				fmt.Fprintf(w, `{"value":[{"name":%q,"objectId":%q}]}`, ref, sha)
			case path == pulls+"/27/reviewers":
				fmt.Fprint(w, `{"value":[{"id":"bob-id","displayName":"Bob","uniqueName":"bob@example.com"},{"id":"team-id","displayName":"Platform team","isContainer":true},
					{"id":"author-id","displayName":"Author","uniqueName":"author@example.com"}]}`)
			case path == "/acme/product/_apis/policy/evaluations":
				Expect(r.URL.Query().Get("artifactId")).To(Equal("vstfs:///CodeReview/CodeReviewId/project-id/27"))
				switch {
				case policyHTTP != http.StatusOK:
					w.WriteHeader(policyHTTP)
					fmt.Fprint(w, `{"message":"Policy read denied"}`)
				case policyResponse != "":
					fmt.Fprint(w, policyResponse)
				default:
					fmt.Fprintf(w, `{"value":[{"status":%q,"configuration":{"id":17,"isEnabled":true,"isBlocking":true,"type":{"id":"fd2167ab-b0be-447a-8ec8-39368250530e","displayName":"Required reviewers"},
						"settings":{"requiredReviewerIds":["bob-id","team-id","author-id"],"filenamePatterns":["/source.txt"]}}}]}`, policyStatus)
				}
			default:
				Fail("unexpected request: " + r.URL.String())
			}
		}))
		DeferCleanup(server.Close)
		repoURL = server.URL + "/acme/product/_git/service"
		run(dir, "remote", "add", "origin", repoURL)
		connection, err := git.FromConnection(dbcontext.New(), models.Connection{Name: "acme", Type: models.ConnectionTypeAzureDevops,
			URL: server.URL + "/acme", Password: "azure-pat", InsecureTLS: true})
		Expect(err).NotTo(HaveOccurred())
		remote, err := connection.Repository(repoURL)
		Expect(err).NotTo(HaveOccurred())
		client = NewConnectionClient(remote, "main")
	})
	options := func() blame.Request {
		return blame.Request{Context: GinkgoT().Context(), Dir: dir, Number: 27, Limit: 5, HistoryLimit: 100}
	}
	recorded := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string{}, requests...)
	}

	It("combines applicable reviewer policies and Git history while excluding the PR author", func() {
		result, err := client.RecommendReviewers(options())
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Provider).To(Equal("azuredevops"))
		Expect(result.Reviewers).To(HaveLen(3))
		Expect(result.Reviewers[0].Email).To(Equal("bob@example.com"))
		Expect(result.Reviewers[0].Lines).To(Equal(1))
		Expect(result.Reviewers[0].Commits).To(Equal(1))
		Expect(result.Reviewers[0].Policies).To(Equal([]blame.Policy{{ID: 17, Name: "Required reviewers", Required: true, Status: "approved", Patterns: []string{"/source.txt"}}}))
		Expect(result.Reviewers[1].ID).To(Equal("team-id"))
		Expect(result.Reviewers[1].Name).To(Equal("Platform team"))
		Expect(result.Reviewers[1].Files).To(BeEmpty())
		Expect(result.Reviewers[2].Email).To(Equal("alice@example.com"))
		Expect(result.Pretty().String()).To(ContainSubstring("Required reviewers"))
		Expect(result.Pretty().String()).NotTo(ContainSubstring("author@example.com"))
		content, err := os.ReadFile(filepath.Join(dir, "source.txt"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(content)).To(Equal("uncommitted edits\n"))
		Expect(run(dir, "rev-parse", "HEAD")).To(Equal(head))
	})

	It("resolves the current branch's PR and preserves limit and email exclusion semantics", func() {
		opts := options()
		opts.Number, opts.Limit, opts.Exclude = 0, 1, []string{"bob@example.com"}
		result, err := client.RecommendReviewers(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Number).To(Equal(27))
		Expect(result.TotalReviewers).To(Equal(2))
		Expect(result.Reviewers).To(HaveLen(1))
		Expect(result.Reviewers[0].ID).To(Equal("team-id"))
	})

	It("does not recommend reviewers from policies Azure says do not apply", func() {
		policyStatus = "notApplicable"
		result, err := client.RecommendReviewers(options())
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Reviewers).To(HaveLen(2))
		Expect(result.Reviewers[0].Email).To(Equal("bob@example.com"))
		Expect(result.Reviewers[0].Policies).To(BeEmpty())
	})

	It("recommends queued human reviewers while preserving the pending evaluation status", func() {
		policyStatus = "queued"
		result, err := client.RecommendReviewers(options())
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Reviewers[0].Policies[0].Status).To(Equal("queued"))
	})

	It("does not silently ignore malformed reviewer settings", func() {
		policyResponse = `{"value":[{"status":"approved","configuration":{"id":17,"isEnabled":true,"isBlocking":false,"type":{"id":"fd2167ab-b0be-447a-8ec8-39368250530e","displayName":"Required reviewers"},"settings":{}}}]}`
		_, err := client.RecommendReviewers(options())
		Expect(err).To(MatchError(ContainSubstring("requiredReviewerIds")))
	})

	It("refuses an unrelated local checkout before reading PR policies", func() {
		run(dir, "remote", "set-url", "origin", strings.Replace(repoURL, "/_git/service", "/_git/other", 1))
		_, err := client.RecommendReviewers(options())
		Expect(err).To(MatchError(ContainSubstring("no git remote points at")))
		Expect(recorded()).NotTo(ContainElement(ContainSubstring("evaluations")))
	})

	It("refuses policy evidence when the source branch has advanced beyond the evaluated PR snapshot", func() {
		snapshotHead = base
		_, err := client.RecommendReviewers(options())
		Expect(err).To(MatchError(ContainSubstring("advanced beyond its merge snapshot")))
		Expect(recorded()).NotTo(ContainElement(ContainSubstring("evaluations")))
	})

	It("keeps optional reviewer policies distinguishable from required policies", func() {
		policyResponse = `{"value":[{"status":"approved","configuration":{"id":18,"isEnabled":true,"isBlocking":false,"type":{"id":"fd2167ab-b0be-447a-8ec8-39368250530e","displayName":"Required reviewers"},"settings":{"requiredReviewerIds":["team-id"]}}}]}`
		result, err := client.RecommendReviewers(options())
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Reviewers[0].ID).To(Equal("team-id"))
		Expect(result.Reviewers[0].Policies).To(Equal([]blame.Policy{{ID: 18, Name: "Required reviewers", Required: false, Status: "approved"}}))
	})

	It("reports policy permission failures instead of returning history-only recommendations", func() {
		policyHTTP = http.StatusForbidden
		_, err := client.RecommendReviewers(options())
		Expect(err).To(MatchError(ContainSubstring("Policy read denied")))
	})

	It("honors the since cutoff for Git evidence while retaining native reviewer policies", func() {
		opts := options()
		opts.Since = time.Date(2100, time.January, 1, 0, 0, 0, 0, time.UTC)
		result, err := client.RecommendReviewers(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Reviewers).To(HaveLen(2))
		for _, reviewer := range result.Reviewers {
			Expect(reviewer.Policies).To(HaveLen(1))
			Expect(reviewer.Commits).To(BeZero())
			Expect(reviewer.Lines).To(BeZero())
		}
		Expect(result.Since).To(Equal(&opts.Since))
	})

	It("fetches a fork head the checkout lacks without moving its refs, FETCH_HEAD, index or working files", func() {
		fork := filepath.Join(GinkgoT().TempDir(), "fork.git")
		run(dir, "clone", "-q", "--bare", dir, fork)
		run(dir, "reset", "-q", "--hard", base)
		run(dir, "checkout", "-q", "-b", "main")
		run(dir, "branch", "-q", "-D", "feature")
		run(dir, "reflog", "expire", "--expire=now", "--all")
		run(dir, "gc", "-q", "--prune=now")
		_, err := exec.Command("git", "-C", dir, "cat-file", "-e", head+"^{commit}").CombinedOutput()
		Expect(err).To(HaveOccurred(), "the checkout lacks the fork's head")
		forkPull = `"forkSource":{"repository":{"id":"fork-id","name":"fork","project":{"name":"product"}}},`
		run(dir, "config", "url."+fork+".insteadOf", strings.Replace(repoURL, "/_git/service", "/_git/fork", 1))
		write("local edits\n")
		refs, index := run(dir, "show-ref"), run(dir, "ls-files", "--stage")

		_, err = client.RecommendReviewers(options())
		Expect(err).NotTo(HaveOccurred())
		Expect(run(dir, "rev-parse", "HEAD")).To(Equal(base))
		Expect(run(dir, "show-ref")).To(Equal(refs))
		Expect(run(dir, "ls-files", "--stage")).To(Equal(index))
		Expect(run(dir, "cat-file", "-t", head)).To(Equal("commit"))
		content, err := os.ReadFile(filepath.Join(dir, "source.txt"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(content)).To(Equal("local edits\n"))
		_, err = os.Stat(filepath.Join(dir, ".git", "FETCH_HEAD"))
		Expect(os.IsNotExist(err)).To(BeTrue())
	})
})

var _ = Describe("Whether two remotes are one repository", func() {
	parse := func(raw, provider string) git.RepoURL {
		parsed, err := git.ParseRepoURL(raw, provider)
		Expect(err).NotTo(HaveOccurred())
		return parsed
	}
	DescribeTable("compares host and path, and an Azure DevOps repository across its HTTPS and SSH hosts",
		func(a, b, provider string, same bool) {
			Expect(sameRepository(parse(a, provider), parse(b, provider))).To(Equal(same))
		},
		Entry("Azure DevOps over HTTPS and SSH", "https://acme@dev.azure.com/acme/product/_git/service", "git@ssh.dev.azure.com:v3/acme/product/service", models.ConnectionTypeAzureDevops, true),
		Entry("another Azure DevOps repository", "https://dev.azure.com/acme/product/_git/service", "git@ssh.dev.azure.com:v3/acme/product/other", models.ConnectionTypeAzureDevops, false),
		Entry("GitLab on another host", "https://gitlab.example.com/acme/api.git", "https://gitlab.com/acme/api.git", models.ConnectionTypeGitlab, false),
	)
})
