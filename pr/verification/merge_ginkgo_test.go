package verification

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Turning on auto-merge", func() {
	var dir, head, prBody, issueBody string
	var enabled []string

	git := func(args ...string) string {
		GinkgoHelper()
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com"}, args...)...).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		return strings.TrimSpace(string(out))
	}
	commit := func(config string) {
		GinkgoHelper()
		if config != "" {
			Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte(config), 0600)).To(Succeed())
			git("add", ".gavel.yaml")
		}
		git("commit", "-q", "--allow-empty", "-m", "change")
		head = git("rev-parse", "HEAD")
	}
	autoMerge := func(ctx SpecContext) error {
		GinkgoHelper()
		client, err := provider.Resolve(provider.Options{Repo: "acme/widgets", WorkDir: dir, Context: ctx, Token: "test-token"})
		Expect(err).NotTo(HaveOccurred())
		return client.MergePR(ctx, 7, model.MergeInput{Method: "squash", Auto: true})
	}
	configured := func(script string) string {
		return "pr:\n  verification:\n    - inline: |\n        ```bash\n        " + script + "\n        ```\n"
	}

	BeforeEach(func() {
		GinkgoT().Setenv(database.EnvDisable, "off")
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GAVEL_TRUSTED_FIXTURES", "")
		dir, prBody, issueBody, enabled = GinkgoT().TempDir(), "", "", nil
		git("init", "-q")
		git("remote", "add", "origin", "git@github.com:acme/widgets.git")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			data, err := io.ReadAll(r.Body)
			Expect(err).NotTo(HaveOccurred())
			var request struct {
				Query     string
				Variables map[string]any
			}
			Expect(json.Unmarshal(data, &request)).To(Succeed())
			switch {
			case strings.Contains(request.Query, "enablePullRequestAutoMerge"):
				enabled = append(enabled, fmt.Sprint(request.Variables["head"]))
				fmt.Fprint(w, `{"data":{"enablePullRequestAutoMerge":{"pullRequest":{"number":7}}}}`)
			case strings.Contains(request.Query, "closingIssuesReferences"):
				fmt.Fprintf(w, `{"data":{"node":{"closingIssuesReferences":{"nodes":[{"url":"https://github.com/acme/widgets/issues/2","body":%q}],"pageInfo":{"hasNextPage":false}}}}}`, issueBody)
			default:
				fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{"id":"PR_7","number":7,"state":"OPEN","headRefOid":%q,"url":"https://github.com/acme/widgets/pull/7","body":%q}}}}`, head, prBody)
			}
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
	})

	It("runs nothing for a project without pr.verification, whatever the PR declares", func(ctx SpecContext) {
		commit("")
		prBody = "## Verification\n\n```bash\nexit 1\n```"
		Expect(autoMerge(ctx)).To(Succeed())
		Expect(enabled).To(Equal([]string{head}))
	})

	It("turns it on once the project's fixtures pass, and not when one fails", func(ctx SpecContext) {
		commit(configured("true"))
		Expect(autoMerge(ctx)).To(Succeed())
		Expect(enabled).To(Equal([]string{head}))
		commit(configured("exit 3"))
		Expect(autoMerge(ctx)).To(MatchError(ContainSubstring("PR #7 verification: auto-merge verification .gavel.yaml pr.verification[0]")))
		Expect(enabled).To(HaveLen(1))
	})

	DescribeTable("refuses fixtures from the PR's provider until their hash is trusted", func(ctx SpecContext, issue bool) {
		commit(configured("true"))
		fixture := "## Verification\n\n```bash\ntouch ran\n```"
		if issue {
			issueBody = fixture
		} else {
			prBody = fixture
		}
		Expect(autoMerge(ctx)).To(MatchError(ContainSubstring("GAVEL_TRUSTED_FIXTURES")))
		Expect(filepath.Join(dir, "ran")).NotTo(BeAnExistingFile())
		Expect(enabled).To(BeEmpty())
	}, Entry("in its description", false), Entry("in an issue it closes", true))

	It("refuses a checkout that is not exactly the PR's head", func(ctx SpecContext) {
		commit(configured("true"))
		Expect(os.WriteFile(filepath.Join(dir, "stray.txt"), []byte("x"), 0600)).To(Succeed())
		Expect(autoMerge(ctx)).To(MatchError(ContainSubstring("has uncommitted changes")))
		Expect(os.Remove(filepath.Join(dir, "stray.txt"))).To(Succeed())
		head = strings.Repeat("a", 40)
		Expect(autoMerge(ctx)).To(MatchError(ContainSubstring("checked out")))
		Expect(enabled).To(BeEmpty())
	})

	It("does not hold another repository's PR to this project's fixtures", func(ctx SpecContext) {
		commit(configured("exit 3"))
		git("remote", "set-url", "origin", "git@github.com:acme/other.git")
		Expect(autoMerge(ctx)).To(Succeed())
		Expect(enabled).To(HaveLen(1))
	})
})
