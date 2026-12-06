package ui

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	commitpkg "github.com/flanksource/gavel/commit"
	prcreate "github.com/flanksource/gavel/pr/create"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project branch landing", func() {
	var f *projectGitFixture
	var server *Server
	var created []model.CreatePRInput

	BeforeEach(func() {
		f = newProjectGitFixture()
		created = nil
		server = &Server{prDeps: &prcreate.Deps{Preflight: func(context.Context, provider.Options) error { return nil },
			GenerateContent: func(_ context.Context, in commitpkg.PRContentInput) (commitpkg.PRContent, error) {
				return commitpkg.PRContent{Title: "fix: shout the greeting", Body: "Summarises " + in.Commits[0].Message, Branch: "fix/shout"}, nil
			},
			CreatePR: func(_ provider.Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
				created = append(created, in)
				return &model.CreatePRResult{Number: 7, URL: "https://github.com/acme/acme/pull/7", Base: in.Base}, nil
			},
		}}
	})

	merge := func(body map[string]any) (int, map[string]any) {
		GinkgoHelper()
		recorder := serveProjectGit(server, http.MethodPost, "/api/projects/acme/branch/merge", body)
		return recorder.Code, decodeProjectGit[map[string]any](recorder)
	}

	dirtyTarget := func() {
		GinkgoHelper()
		Expect(os.WriteFile(filepath.Join(f.repo, "staged.txt"), []byte("staged\n"), 0o644)).To(Succeed())
		pgGit(f.repo, "add", "staged.txt")
		Expect(os.WriteFile(filepath.Join(f.repo, "staged.txt"), []byte("unstaged\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(f.repo, "untracked.txt"), []byte("untracked\n"), 0o644)).To(Succeed())
	}
	expectTargetEdits := func() {
		GinkgoHelper()
		Expect(pgGit(f.repo, "status", "--porcelain")).To(Equal("AM staged.txt\n?? untracked.txt"))
		Expect(pgGit(f.repo, "show", ":staged.txt")).To(Equal("staged"))
		Expect(os.ReadFile(filepath.Join(f.repo, "staged.txt"))).To(Equal([]byte("unstaged\n")))
		Expect(os.ReadFile(filepath.Join(f.repo, "untracked.txt"))).To(Equal([]byte("untracked\n")))
	}

	It("refuses to merge a branch whose worktree has uncommitted changes", func() {
		code, response := merge(map[string]any{"branch": pgFeature, "mode": "incremental"})

		Expect(code).To(Equal(http.StatusConflict))
		Expect(response["error"]).To(ContainSubstring("uncommitted changes"))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base))
	})

	It("merges a worktree branch commit by commit, then removes its worktree and branch", func() {
		pgGit(f.worktree, "checkout", "--", "b.txt")
		dirtyTarget()

		code, response := merge(map[string]any{"branch": pgFeature, "mode": "incremental"})

		Expect(code).To(Equal(http.StatusOK), "%v", response)
		head := pgGit(f.repo, "rev-parse", "HEAD")
		Expect(response).To(Equal(map[string]any{
			"targetBranch": "main", "landedSha": head, "mode": "incremental", "commits": float64(2),
			"worktreeRemoved": true, "branchDeleted": true,
		}))
		Expect(pgGit(f.repo, "log", "--format=%s", f.base+"..HEAD")).To(Equal("feat: add b\nfeat: add a"))
		Expect(f.worktree).NotTo(BeAnExistingFile())
		Expect(pgGit(f.repo, "branch", "--list", pgFeature)).To(BeEmpty())
		expectTargetEdits()
		Expect(pgGit(f.repo, "stash", "list")).To(BeEmpty())
	})

	It("squashes a branch with the given message and deletes it", func() {
		code, response := merge(map[string]any{"branch": "solo", "mode": "squash", "message": "fix: louder hello"})

		Expect(code).To(Equal(http.StatusOK), "%v", response)
		Expect(response).To(Equal(map[string]any{
			"targetBranch": "main", "landedSha": pgGit(f.repo, "rev-parse", "HEAD"), "mode": "squash", "commits": float64(1),
			"worktreeRemoved": false, "branchDeleted": true,
		}))
		Expect(pgGit(f.repo, "log", "-1", "--format=%B")).To(Equal("fix: louder hello"))
		Expect(pgGit(f.repo, "rev-parse", "HEAD~1")).To(Equal(f.base))
		Expect(pgGit(f.repo, "branch", "--list", "solo")).To(BeEmpty())
	})

	It("generates the squash message from the branch's commits when none is given", func() {
		code, response := merge(map[string]any{"branch": "solo", "mode": "squash"})

		Expect(code).To(Equal(http.StatusOK), "%v", response)
		Expect(pgGit(f.repo, "log", "-1", "--format=%B")).To(Equal("fix: shout the greeting\n\nSummarises fix: shout hello"))
	})

	DescribeTable("aborts a conflicting merge and restores the target's saved edits", func(mode string) {
		pgGit(f.worktree, "checkout", "--", "b.txt")
		before := pgCommit(f.repo, "b.txt", "main version\n", "chore: add main's b")
		Expect(os.WriteFile(filepath.Join(f.repo, "older.txt"), []byte("older stash\n"), 0o644)).To(Succeed())
		pgGit(f.repo, "stash", "push", "--include-untracked", "-m", "existing stash")
		existingStash := pgGit(f.repo, "stash", "list")
		dirtyTarget()

		code, response := merge(map[string]any{"branch": pgFeature, "mode": mode, "message": "feat: land files"})

		Expect(code).To(Equal(http.StatusConflict), "%v", response)
		Expect(response).To(HaveKeyWithValue("aborted", true))
		Expect(response["conflicts"]).To(Equal([]any{"b.txt"}))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(before))
		expectTargetEdits()
		Expect(pgGit(f.repo, "stash", "list")).To(Equal(existingStash))
		Expect(pgGit(f.repo, "branch", "--list", pgFeature)).NotTo(BeEmpty())
		Expect(f.worktree).To(BeADirectory())
	},
		Entry("squash", "squash"),
		Entry("each commit", "incremental"),
	)

	It("restores the target's edits when the squash commit fails", func() {
		dirtyTarget()
		pgGit(f.repo, "config", "commit.gpgsign", "true")
		pgGit(f.repo, "config", "gpg.program", "false")

		code, response := merge(map[string]any{"branch": "solo", "mode": "squash", "message": "fix: louder hello"})

		Expect(code).To(Equal(http.StatusConflict), "%v", response)
		Expect(response).To(HaveKeyWithValue("aborted", true))
		Expect(response["error"]).To(ContainSubstring("git commit:"))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base))
		expectTargetEdits()
		Expect(pgGit(f.repo, "stash", "list")).To(BeEmpty())
	})

	It("keeps the stash and source branch if local edits cannot be restored onto the landed commit", func() {
		Expect(os.WriteFile(filepath.Join(f.repo, "README.md"), []byte("local version\n"), 0o644)).To(Succeed())
		pgGit(f.repo, "add", "README.md")

		code, response := merge(map[string]any{"branch": "solo", "mode": "squash", "message": "fix: louder hello"})

		Expect(code).To(Equal(http.StatusInternalServerError), "%v", response)
		Expect(response).NotTo(HaveKey("aborted"))
		Expect(response["error"]).To(And(ContainSubstring("merged solo onto main"), ContainSubstring("retained")))
		Expect(pgGit(f.repo, "show", "stash:README.md")).To(Equal("local version"))
		Expect(pgGit(f.repo, "show", "HEAD:README.md")).To(Equal("HELLO"))
		Expect(pgGit(f.repo, "branch", "--list", "solo")).NotTo(BeEmpty())
	})

	It("refuses when the main checkout is not on the base branch", func() {
		pgGit(f.repo, "checkout", "-q", "-b", "elsewhere")

		code, response := merge(map[string]any{"branch": "solo", "mode": "squash", "message": "fix: louder hello"})

		Expect(code).To(Equal(http.StatusConflict), "%v", response)
		Expect(response["error"]).To(And(ContainSubstring(`"elsewhere"`), ContainSubstring(`"main"`)))
	})

	It("squashes a branch into a chosen target checked out in a linked worktree, leaving main alone", func() {
		pgGit(f.worktree, "checkout", "--", "b.txt")
		featureBefore := pgGit(f.worktree, "rev-parse", "HEAD")

		code, response := merge(map[string]any{"branch": "solo", "mode": "squash", "message": "fix: louder hello", "target": pgFeature})

		Expect(code).To(Equal(http.StatusOK), "%v", response)
		Expect(response).To(Equal(map[string]any{
			"targetBranch": pgFeature, "landedSha": pgGit(f.worktree, "rev-parse", "HEAD"), "mode": "squash", "commits": float64(1),
			"worktreeRemoved": false, "branchDeleted": true,
		}))
		Expect(pgGit(f.worktree, "rev-parse", "HEAD~1")).To(Equal(featureBefore))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base), "main is not the target")
		Expect(pgGit(f.repo, "branch", "--list", "solo")).To(BeEmpty())
	})

	It("refuses a target that no checkout has checked out", func() {
		pgGit(f.repo, "branch", "parked", f.base)

		code, response := merge(map[string]any{"branch": "solo", "mode": "squash", "message": "fix: louder hello", "target": "parked"})

		Expect(code).To(Equal(http.StatusConflict), "%v", response)
		Expect(response["error"]).To(ContainSubstring(`"parked" is not checked out`))
		Expect(pgGit(f.repo, "branch", "--list", "solo")).NotTo(BeEmpty())
	})

	DescribeTable("rejects a bad request", func(body map[string]any, status int) {
		code, response := merge(body)
		Expect(code).To(Equal(status), "%v", response)
	},
		Entry("unknown mode", map[string]any{"branch": "solo", "mode": "rebase"}, http.StatusBadRequest),
		Entry("unknown branch", map[string]any{"branch": "nope", "mode": "squash"}, http.StatusNotFound),
		Entry("unknown field", map[string]any{"branch": "solo", "mode": "squash", "cleanup": false}, http.StatusBadRequest),
		Entry("target is the branch itself", map[string]any{"branch": "solo", "mode": "squash", "target": "solo"}, http.StatusBadRequest),
		Entry("invalid target name", map[string]any{"branch": "solo", "mode": "squash", "target": "bad..name"}, http.StatusBadRequest),
	)

	It("opens a PR for a branch through prcreate", func() {
		recorder := serveProjectGit(server, http.MethodPost, "/api/projects/acme/branch/pr", map[string]any{"branch": "solo", "draft": true})

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		response := decodeProjectGit[projectBranchPRResponse](recorder)
		Expect(response.Number).To(Equal(7))
		Expect(response.URL).To(Equal("https://github.com/acme/acme/pull/7"))
		Expect(response.TopicBranch).To(HavePrefix("fix/shout-"))
		Expect(created).To(HaveLen(1))
		Expect(created[0]).To(Equal(model.CreatePRInput{
			Title: "fix: shout the greeting", Body: "Summarises fix: shout hello", Head: response.TopicBranch, Base: "main", Draft: true,
		}))
		topicHead := pgGit(f.bare, "rev-parse", "refs/heads/"+response.TopicBranch)
		Expect(pgGit(f.bare, "log", "--format=%s", "main.."+topicHead)).To(Equal("fix: shout hello"))
		Expect(pgGit(f.repo, "rev-parse", "HEAD")).To(Equal(f.base), "opening a PR leaves the checkout alone")
	})

	It("refuses a PR for a branch with nothing past the base", func() {
		pgGit(f.repo, "branch", "empty", f.base)

		recorder := serveProjectGit(server, http.MethodPost, "/api/projects/acme/branch/pr", map[string]any{"branch": "empty"})

		Expect(recorder.Code).To(Equal(http.StatusConflict), recorder.Body.String())
		Expect(created).To(BeEmpty())
	})
})

var _ = Describe("project git OpenAPI", func() {
	It("requires and describes the dirty branch count in summary responses", func() {
		schema := projectGitOpenAPISchemas()["ProjectGitSummaries"].(map[string]any)["items"].(map[string]any)

		Expect(schema["required"]).To(ContainElement("uncommittedBranches"))
		Expect(schema["properties"].(map[string]any)["uncommittedBranches"]).To(HaveKeyWithValue("type", "integer"))
	})

	It("documents the git summary, branch review and landing routes", func() {
		paths := projectsOpenAPI()["paths"].(map[string]any)
		for path, method := range map[string]string{
			"/api/projects/git-summary":               "get",
			"/api/projects/{name}/git":                "get",
			"/api/projects/{name}/branch/files":       "get",
			"/api/projects/{name}/branch/diff":        "get",
			"/api/projects/{name}/branch/merge":       "post",
			"/api/projects/{name}/branch/pr":          "post",
			"/api/projects/{name}/branch/cherry-pick": "get",
		} {
			Expect(paths).To(HaveKey(path))
			Expect(paths[path]).To(HaveKey(method), path)
		}
		statusOp := paths["/api/projects/{name}/status"].(map[string]any)["get"].(map[string]any)
		names := []string{}
		for _, param := range statusOp["parameters"].([]any) {
			names = append(names, param.(map[string]any)["name"].(string))
		}
		Expect(strings.Join(names, ",")).To(ContainSubstring("worktree"))
	})
})
