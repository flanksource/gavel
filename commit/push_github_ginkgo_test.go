package commit

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GitHub push auto-merge", func() {
	It("waits for the pushed commit and keeps that SHA on a transient expected head rejection", func(ctx SpecContext) {
		dir, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
		runGit(remote, "init", "--bare")
		runGit(dir, "init", "-b", "topic")
		runGit(dir, "remote", "add", "origin", remote)
		runGit(dir, "commit", "--allow-empty", "-m", "feat: change")
		head, err := headHash(dir)
		Expect(err).NotTo(HaveOccurred())

		var mu sync.Mutex
		var heads []string
		oid := strings.Repeat("a", 40)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			var request struct {
				Query     string
				Variables struct{ Head, Method string }
			}
			Expect(json.NewDecoder(r.Body).Decode(&request)).To(Succeed())
			switch {
			case strings.Contains(request.Query, "enablePullRequestAutoMerge"):
				Expect(request.Variables.Method).To(Equal("REBASE"))
				heads = append(heads, request.Variables.Head)
				if len(heads) == 1 {
					fmt.Fprint(w, `{"errors":[{"message":"Failed to add PR #196: expected head oid does not match the current head oid"}]}`)
					return
				}
				fmt.Fprint(w, `{"data":{"enablePullRequestAutoMerge":{"pullRequest":{"number":196}}}}`)
			case strings.Contains(request.Query, "closingIssuesReferences"):
				fmt.Fprint(w, `{"data":{"node":{"closingIssuesReferences":{"nodes":[],"pageInfo":{"hasNextPage":false}}}}}`)
			default:
				fmt.Fprintf(w, `{"data":{"repository":{"pullRequest":{"id":"PR_196","number":196,"state":"OPEN","headRefOid":%q}}}}`, oid)
				oid = head
			}
		}))
		defer server.Close()
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		GinkgoT().Setenv("GITHUB_TOKEN", "fixture-token")
		deps, err := providerPushDeps(ctx, Options{WorkDir: dir, AutoMerge: true, target: commitTarget{repo: "acme/service"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(deps.gitPush(dir, "HEAD:topic")).To(Succeed())
		runGit(dir, "commit", "--allow-empty", "-m", "unpublished")
		Expect(deps.enableAutoMerge(github.Options{}, &model.CreatePRResult{Number: 196}, "rebase")).To(Succeed())
		mu.Lock()
		defer mu.Unlock()
		Expect(heads).To(Equal([]string{head, head}))
	})
})
