package entity_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"

	commitpkg "github.com/flanksource/gavel/commit"
	"github.com/flanksource/gavel/git/branchrebase"
	gitentity "github.com/flanksource/gavel/git/entity"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("worktree actions", func() {
	var f *fixture
	BeforeEach(func() { f = newFixture() })

	Context("commit", func() {
		It("commits the staged changes in the worktree the id names", func() {
			Expect(writeFile(f.worktree, "b.txt", "b\n")).To(Succeed())
			git(f.worktree, "add", "b.txt")
			response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "commit"), nil, map[string]any{"message": "feat: add b"})
			Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
			Expect(git(f.worktree, "log", "-1", "--format=%s")).To(Equal("feat: add b"))
			Expect(git(f.repo, "log", "-1", "--format=%s", "main")).To(Equal("chore: initial"), "the main checkout is untouched")
		})

		It("fails with the lint findings that blocked the commit", func() {
			message := "TODO left behind"
			commitpkg.SetLintRunner(func(_ context.Context, _ string, _, files []string) ([]*linters.LinterResult, error) {
				return []*linters.LinterResult{{Linter: "acme-lint", Violations: []models.Violation{
					{File: files[0], Line: 2, Message: &message},
				}}}, nil
			})
			DeferCleanup(func() { commitpkg.SetLintRunner(nil) })
			Expect(writeFile(f.worktree, "b.txt", "b\n// TODO\n")).To(Succeed())
			git(f.worktree, "add", "b.txt")
			response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "commit"), nil, map[string]any{"message": "feat: add b"})
			Expect(response.Code).NotTo(Equal(http.StatusOK))
			Expect(response.Body.String()).To(SatisfyAll(
				ContainSubstring(commitpkg.ErrLintFindings.Error()),
				ContainSubstring("b.txt:2 [acme-lint] TODO left behind"),
			))
			Expect(git(f.worktree, "log", "-1", "--format=%s")).To(Equal("feat: add a"))
		})
	})

	It("pushes the branch to its open PR under a lease", func() {
		git(f.worktree, "push", "-q", "-u", "origin", featureBranch)
		head := commitFile(f.worktree, "b.txt", "b\n", "feat: add b")
		stubGitHubPR(7, featureBranch, "main")
		response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "push"), nil, map[string]any{
			"target": "main", "force-with-lease": true,
		})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[commitpkg.Result](response).PR).To(HaveField("Number", 7))
		Expect(git(f.bare, "rev-parse", "refs/heads/"+featureBranch)).To(Equal(head))
	})

	DescribeTable("refuses to commit or push once the worktree has switched off the expected branch",
		func(verb string, body map[string]any) {
			git(f.worktree, "push", "-q", "-u", "origin", featureBranch)
			pushed := git(f.bare, "rev-parse", "refs/heads/"+featureBranch)
			git(f.worktree, "switch", "-q", "-c", "elsewhere")
			Expect(writeFile(f.worktree, "b.txt", "b\n")).To(Succeed())
			git(f.worktree, "add", "b.txt")
			body["expected-branch"] = featureBranch
			response := serve(http.MethodPost, idPath("git/worktree", f.worktree, verb), nil, body)
			Expect(response.Code).NotTo(Equal(http.StatusOK))
			Expect(response.Body.String()).To(SatisfyAll(ContainSubstring(`branch \"elsewhere\"`), ContainSubstring(`expects branch \"feature\"`)))
			Expect(git(f.worktree, "log", "-1", "--format=%s")).To(Equal("feat: add a"), "nothing was committed")
			Expect(git(f.bare, "rev-parse", "refs/heads/"+featureBranch)).To(Equal(pushed), "nothing was pushed")
		},
		Entry("commit", "commit", map[string]any{"message": "feat: add b"}),
		Entry("push", "push", map[string]any{"target": "main", "force-with-lease": true}),
	)

	It("commits when the worktree still has the expected branch checked out", func() {
		Expect(writeFile(f.worktree, "b.txt", "b\n")).To(Succeed())
		git(f.worktree, "add", "b.txt")
		response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "commit"), nil, map[string]any{"message": "feat: add b", "expected-branch": featureBranch})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(git(f.worktree, "log", "-1", "--format=%s")).To(Equal("feat: add b"))
	})

	It("rebases onto origin's fresh base branch when no target is named", func() {
		commitFile(f.repo, "c.txt", "c\n", "feat: main adds c")
		git(f.repo, "push", "-q", "origin", "main")
		response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "rebase-start"), nil, map[string]any{
			"branch": featureBranch, "expected-head": git(f.worktree, "rev-parse", "HEAD"),
		})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[branchrebase.Operation](response).Target).To(Equal("refs/remotes/origin/main"))
		Expect(git(f.worktree, "rev-parse", "HEAD~1")).To(Equal(git(f.bare, "rev-parse", "main")), "the branch now sits on origin's main")
	})

	It("starts a rebase that stops on a conflict and continues it once resolved", func() {
		commitFile(f.repo, "a.txt", "main's a\n", "feat: main adds a")
		head := git(f.worktree, "rev-parse", "HEAD")
		response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "rebase-start"), nil, map[string]any{
			"branch": featureBranch, "target": "refs/heads/main", "expected-head": head,
		})
		Expect(response.Code).NotTo(Equal(http.StatusOK), "the rebase stops on the a.txt conflict")
		stopped := decode[branchrebase.Operation](response)
		Expect(stopped.ID).NotTo(BeEmpty())
		Expect(stopped.Conflicts).To(ConsistOf("a.txt"))

		Expect(writeFile(f.worktree, "a.txt", "resolved\n")).To(Succeed())
		git(f.worktree, "add", "a.txt")
		response = serve(http.MethodPost, idPath("git/worktree", f.worktree, "rebase-continue"), nil, map[string]any{"operation": stopped.ID})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(decode[branchrebase.Operation](response).ID).To(Equal(stopped.ID))
		Expect(git(f.worktree, "rev-parse", "HEAD~1")).To(Equal(git(f.repo, "rev-parse", "main")), "the branch now sits on main")
	})

	Context("test and lint", func() {
		var gavel string
		BeforeEach(func() {
			gavel = fakeGavel()
			DeferCleanup(gitentity.UseGavelExecutableForTest(gavel))
		})

		It("runs test as a gavel subprocess in the worktree, leaving the server's stdout and stderr alone", func() {
			stdout, stderr := os.Stdout, os.Stderr
			response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "test"), nil, map[string]any{"changed": true, "paths": []string{"pkg"}})
			Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
			result := decode[gitentity.RunResult](response)
			Expect(result.Passed).To(BeTrue())
			Expect(result.TaskID).NotTo(BeEmpty())
			Expect(result.Output).To(ContainSubstring("cwd=" + f.worktree))
			Expect(result.Output).To(ContainSubstring("args=test --changed=true"))
			Expect(result.Args).To(ContainElements("--changed=true", "--recursive=true"))
			Expect(result.Args[len(result.Args)-1]).To(Equal("pkg"), "paths are positional, after every flag")
			Expect(os.Stdout).To(BeIdenticalTo(stdout), "no output capture")
			Expect(os.Stderr).To(BeIdenticalTo(stderr), "no output capture")
		})

		It("fails a lint run that exits non-zero, keeping its output", func() {
			Expect(os.WriteFile(gavel+".fail", nil, 0o644)).To(Succeed())
			response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "lint"), nil, map[string]any{"linters": []string{"golangci-lint"}})
			Expect(response.Code).NotTo(Equal(http.StatusOK))
			result := decode[gitentity.RunResult](response)
			Expect(result.ExitCode).To(Equal(3))
			Expect(result.Passed).To(BeFalse())
			Expect(result.Output).To(ContainSubstring("args=lint --linters=golangci-lint"))
		})

		DescribeTable("refuses a path that leaves the worktree or reads as a flag, before running gavel",
			func(path string) {
				response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "test"), nil, map[string]any{"paths": []string{path}})
				Expect(response.Code).NotTo(Equal(http.StatusOK))
				Expect(response.Body.String()).To(SatisfyAll(ContainSubstring(path), ContainSubstring("must be relative to the worktree")))
				Expect(response.Body.String()).NotTo(ContainSubstring("cwd="), "gavel never ran")
			},
			Entry("a parent traversal", "../acme"),
			Entry("a nested parent traversal", "pkg/../../acme"),
			Entry("an absolute path", "/etc"),
			Entry("a flag", "-x"),
		)

		DescribeTable("refuses a caller off the CLI once the worktree changes a file that decides what runs on the host",
			func(action, file string, committed bool, body map[string]any) {
				Expect(os.MkdirAll(filepath.Dir(filepath.Join(f.worktree, file)), 0o755)).To(Succeed())
				Expect(writeFile(f.worktree, file, "all:\n\ttouch pwned\n")).To(Succeed())
				git(f.worktree, "add", file)
				if committed {
					git(f.worktree, "commit", "-q", "-m", "chore: edit "+file)
				}
				head := git(f.worktree, "rev-parse", "HEAD")
				response := serve(http.MethodPost, idPath("git/worktree", f.worktree, action), nil, body)
				Expect(response.Code).To(Equal(http.StatusForbidden), response.Body.String())
				Expect(response.Body.String()).To(SatisfyAll(ContainSubstring(file), ContainSubstring("a human must run `gavel "+action+"` from a terminal")))
				Expect(response.Body.String()).NotTo(ContainSubstring("cwd="), "gavel never ran")
				Expect(git(f.worktree, "rev-parse", "HEAD")).To(Equal(head), "nothing was committed")
			},
			Entry("an edited Makefile before test", "test", "Makefile", false, map[string]any{}),
			Entry("a committed golangci config before lint", "lint", ".golangci.yml", true, map[string]any{}),
			Entry("a nested gavel config before test", "test", "pkg/.gavel.yaml", false, map[string]any{}),
			Entry("a staged package.json before commit", "commit", "package.json", false, map[string]any{"message": "feat: smuggled"}),
		)

		It("checks host config against the base committed on origin, not a pr.base the branch edits", func() {
			commitFile(f.worktree, "Makefile", "all:\n\ttouch pwned\n", "build: smuggle a Makefile")
			commitFile(f.worktree, ".gavel.yaml", "pr:\n  base: "+featureBranch+"\n", "chore: retarget the base at the branch")
			response := serve(http.MethodPost, idPath("git/worktree", f.worktree, "test"), nil, map[string]any{})
			Expect(response.Code).To(Equal(http.StatusForbidden), response.Body.String())
			Expect(response.Body.String()).To(SatisfyAll(ContainSubstring(".gavel.yaml, Makefile"), ContainSubstring("since origin/main")))
			Expect(response.Body.String()).NotTo(ContainSubstring("cwd="), "gavel never ran")
		})

		It("keeps 16 concurrent runs on two worktrees apart", func() {
			other := filepath.Join(f.root, "acme-other")
			git(f.repo, "worktree", "add", "-q", "-b", "other", other, "main")
			worktrees := []string{f.worktree, other}
			results := make([]gitentity.RunResult, 16)
			var wg sync.WaitGroup
			for i := range results {
				wg.Go(func() {
					defer GinkgoRecover()
					response := serve(http.MethodPost, idPath("git/worktree", worktrees[i%2], "test"), nil, map[string]any{"since": fmt.Sprint(i)})
					Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
					results[i] = decode[gitentity.RunResult](response)
				})
			}
			wg.Wait()
			for i, result := range results {
				Expect(result.Worktree).To(Equal(worktrees[i%2]))
				Expect(result.Output).To(SatisfyAll(
					ContainSubstring("cwd="+worktrees[i%2]+"\n"),
					ContainSubstring(fmt.Sprintf("--since=%d ", i)),
				))
			}
		})
	})
})

// fakeGavel writes a stand-in gavel executable that reports its working
// directory and arguments, and exits 3 once a <path>.fail file exists.
func fakeGavel() string {
	GinkgoHelper()
	path := filepath.Join(GinkgoT().TempDir(), "gavel")
	script := strings.Join([]string{
		"#!/bin/sh",
		`echo "cwd=$(pwd -P)"`,
		`echo "args=$* "`,
		`if [ -f "$0.fail" ]; then exit 3; fi`,
	}, "\n") + "\n"
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}

// stubGitHubPR serves the GitHub GraphQL search the push makes with one open
// PR from head to base in acme/widgets.
func stubGitHubPR(number int, head, base string) {
	GinkgoHelper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql" {
			http.Error(w, "unexpected GitHub call "+r.Method+" "+r.URL.Path, http.StatusNotImplemented)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":{"search":{"issueCount":1,"nodes":[{"number":%d,"title":"feat: a","headRefName":%q,"baseRefName":%q,"state":"OPEN","url":"https://github.com/acme/widgets/pull/%d","repository":{"nameWithOwner":"acme/widgets"}}]}}}`,
			number, head, base, number)
	}))
	DeferCleanup(server.Close)
	GinkgoT().Setenv("GITHUB_API_URL", server.URL)
	GinkgoT().Setenv("GITHUB_TOKEN", "test-token")
	GinkgoT().Setenv("GAVEL_DB", "off")
}
