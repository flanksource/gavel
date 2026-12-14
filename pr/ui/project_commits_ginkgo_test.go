package ui

import (
	"net/http"

	"github.com/flanksource/gavel/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project commits", func() {
	It("lists only a selected branch's commits even without a worktree", func() {
		f := newProjectGitFixture()
		recorder := serveProjectGit(&Server{}, http.MethodGet, "/api/projects/acme/commits?branch=solo", nil)
		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		commits := decodeProjectGit[[]projectCommit](recorder)
		Expect(commits).To(HaveLen(1))
		Expect(commits[0].Hash).To(Equal(f.soloHead))
		Expect(commits[0].Refs).To(ContainElement(projectCommitRef{Name: "solo", Kind: refKindBranch}))
	})

	DescribeTable("commitHeader rejoins the parsed conventional header",
		func(commit models.Commit, want string) {
			Expect(commitHeader(commit)).To(Equal(want))
		},
		Entry("a plain subject", models.Commit{Subject: "bump deps"}, "bump deps"),
		Entry("a type", models.Commit{CommitType: "fix", Subject: "retry the fetch"}, "fix: retry the fetch"),
		Entry("a type and scope", models.Commit{CommitType: "feat", Scope: "ui", Subject: "add commits"}, "feat(ui): add commits"),
		Entry("a reference", models.Commit{CommitType: "fix", Subject: "retry", Reference: "42"}, "fix: retry #42"),
	)

	DescribeTable("projectCommitLimit",
		func(raw string, want int, valid bool) {
			got, err := projectCommitLimit(raw)
			Expect([]any{got, err == nil}).To(Equal([]any{want, valid}))
		},
		Entry("defaults when unset", "", defaultProjectCommitLimit, true),
		Entry("takes a value in range", "120", 120, true),
		Entry("takes the cap", "500", maxProjectCommitLimit, true),
		Entry("refuses zero", "0", 0, false),
		Entry("refuses over the cap", "501", 0, false),
		Entry("refuses a non-number", "ten", 0, false),
	)

	DescribeTable("parseDecorations reads git log --decorate=full refs",
		func(line string, want []projectCommitRef) {
			Expect(parseDecorations(line)).To(Equal(want))
		},
		Entry("no refs", "", nil),
		Entry("HEAD on a branch, a tag and a remote branch", "HEAD -> refs/heads/main, tag: refs/tags/v1.2.0, refs/remotes/origin/main", []projectCommitRef{
			{Name: "main", Kind: refKindBranch, Current: true},
			{Name: "v1.2.0", Kind: refKindTag},
			{Name: "origin/main", Kind: refKindRemote},
		}),
		Entry("a detached HEAD and another branch", "HEAD, refs/heads/feat/x", []projectCommitRef{
			{Name: "HEAD", Kind: refKindHead},
			{Name: "feat/x", Kind: refKindBranch},
		}),
		Entry("a ref outside heads, remotes and tags", "refs/stash", []projectCommitRef{{Name: "stash", Kind: refKindOther}}),
	)

	It("decorates each commit with the branches, remote branches and tags on it", func() {
		f := newProjectGitFixture()
		pgGit(f.repo, "tag", "v1.0.0", f.base)

		recorder := serveProjectGit(&Server{}, http.MethodGet, "/api/projects/acme/commits", nil)

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		commits := decodeProjectGit[[]projectCommit](recorder)
		Expect(commits).To(HaveLen(1))
		Expect(commits[0].Refs).To(ConsistOf(
			projectCommitRef{Name: "main", Kind: refKindBranch, Current: true},
			projectCommitRef{Name: "v1.0.0", Kind: refKindTag},
			projectCommitRef{Name: "origin/main", Kind: refKindRemote},
		))
	})
})
