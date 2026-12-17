package prcreate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	commitpkg "github.com/flanksource/gavel/commit"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const testBase = "origin/main"

// recordingDeps returns Deps whose PR call records the request and whose
// content generator returns fixed content, so no LLM or GitHub call is made.
func recordingDeps(content commitpkg.PRContent, prs *[]model.CreatePRInput, contentInputs *[]commitpkg.PRContentInput) Deps {
	return Deps{Preflight: func(context.Context, provider.Options) error { return nil },
		CreatePR: func(_ provider.Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
			*prs = append(*prs, in)
			return &model.CreatePRResult{Number: len(*prs), URL: "https://example/pr", Title: in.Title, Base: in.Base}, nil
		},
		GenerateContent: func(_ context.Context, in commitpkg.PRContentInput) (commitpkg.PRContent, error) {
			if contentInputs != nil {
				*contentInputs = append(*contentInputs, in)
			}
			return content, nil
		},
	}
}

func failingDeps() Deps {
	return Deps{Preflight: func(context.Context, provider.Options) error { return nil },
		CreatePR: func(provider.Options, model.CreatePRInput) (*model.CreatePRResult, error) {
			Fail("CreatePR must not be called")
			return nil, nil
		},
		GenerateContent: func(context.Context, commitpkg.PRContentInput) (commitpkg.PRContent, error) {
			Fail("GenerateContent must not be called")
			return commitpkg.PRContent{}, nil
		},
	}
}

var _ = Describe("splitBaseRef", func() {
	remotes := []string{"origin", "zim"}
	DescribeTable("targets the configured remote a base ref names, else origin",
		func(in string, want baseTarget) {
			Expect(splitBaseRef(in, remotes)).To(Equal(want))
		},
		Entry("origin remote-tracking", "origin/main", baseTarget{Ref: "origin/main", Remote: "origin", Branch: "main"}),
		Entry("other remote-tracking", "zim/main", baseTarget{Ref: "zim/main", Remote: "zim", Branch: "main"}),
		Entry("full remote ref", "refs/remotes/zim/release/2.3", baseTarget{Ref: "refs/remotes/zim/release/2.3", Remote: "zim", Branch: "release/2.3"}),
		Entry("local branch", "main", baseTarget{Ref: "main", Remote: "origin", Branch: "main"}),
		Entry("full ref", "refs/heads/foo", baseTarget{Ref: "refs/heads/foo", Remote: "origin", Branch: "foo"}),
		Entry("slashed branch of no remote", "feature/foo", baseTarget{Ref: "feature/foo", Remote: "origin", Branch: "feature/foo"}),
	)
	DescribeTable("rejects a remote ref without a branch or of an unknown remote",
		func(in, message string) {
			_, err := splitBaseRef(in, remotes)
			Expect(err).To(MatchError(ContainSubstring(message)))
		},
		Entry("remote HEAD", "zim/HEAD", "names no branch"),
		Entry("unknown remote", "refs/remotes/bot/main", "not configured"),
	)
})

var _ = Describe("preflight", func() {
	var f *repoFixture
	BeforeEach(func() { f = newRepoFixture() })

	It("resolves an existing SHA to its full form and rejects an unknown one", func() {
		target, got, err := preflight(f.repo, Input{SHAs: []string{f.topicSHA[:10]}, Base: testBase})
		Expect(err).NotTo(HaveOccurred())
		Expect(target).To(Equal(baseTarget{Ref: testBase, Remote: "origin", Branch: "main"}))
		Expect(got).To(Equal([]string{f.topicSHA}))

		_, _, err = preflight(f.repo, Input{SHAs: []string{"deadbeef"}, Base: testBase})
		Expect(err).To(MatchError(ContainSubstring(`commit "deadbeef" not found`)))
	})

	It("rejects an empty SHA list", func() {
		_, _, err := preflight(f.repo, Input{Base: testBase})
		Expect(err).To(MatchError(ContainSubstring("at least one SHA")))
	})

	It("rejects a merge commit unless a mainline parent is chosen", func() {
		git(f.repo, "checkout", "-b", "other")
		commitFile(f.repo, "other.txt", "o\n", "chore: other branch")
		git(f.repo, "checkout", "main")
		git(f.repo, "merge", "--no-ff", "-m", "merge: other", "other")
		mergeSHA := git(f.repo, "rev-parse", "HEAD")

		_, _, err := preflight(f.repo, Input{SHAs: []string{mergeSHA}, Base: testBase})
		Expect(err).To(MatchError(ContainSubstring("--mainline")))

		_, _, err = preflight(f.repo, Input{SHAs: []string{mergeSHA}, Base: testBase, Mainline: 1})
		Expect(err).NotTo(HaveOccurred())
	})

	It("refuses while the source repo is mid-rebase", func() {
		gitDir := git(f.repo, "rev-parse", "--absolute-git-dir")
		Expect(os.WriteFile(filepath.Join(gitDir, "REBASE_HEAD"), []byte(f.topicSHA), 0o644)).To(Succeed())
		_, _, err := preflight(f.repo, Input{SHAs: []string{f.topicSHA}, Base: testBase})
		Expect(err).To(MatchError(ContainSubstring("REBASE_HEAD")))
	})
})

var _ = Describe("Create", func() {
	var f *repoFixture
	BeforeEach(func() { f = newRepoFixture() })

	It("opens a PR from one SHA, pushes the topic branch without a worktree", func() {
		var prs []model.CreatePRInput
		content := commitpkg.PRContent{Title: "feat: add feature.txt", Body: "body", Branch: "feat/add-feature"}
		res, err := Create(context.Background(), f.repo, Input{
			SHAs: []string{f.topicSHA}, Base: testBase, Draft: true,
			Deps: recordingDeps(content, &prs, nil),
		})
		Expect(err).NotTo(HaveOccurred())

		Expect(prs).To(HaveLen(1))
		Expect(prs[0]).To(Equal(model.CreatePRInput{
			Title: content.Title, Body: content.Body, Head: res.TopicBranch, Base: "main", Draft: true,
		}))
		Expect(res.TopicBranch).To(HavePrefix("feat/add-feature-"))
		Expect(res.PR.Number).To(Equal(1))
		Expect(res.Content).To(Equal(content))
		Expect(res.TopicHead).To(Equal(git(f.bare, "rev-parse", "refs/heads/"+res.TopicBranch)))

		Expect(f.extraWorktrees()).To(BeEmpty())
	})

	It("cherry-picks multiple SHAs in order and reports TopicHead", func() {
		git(f.repo, "checkout", "feature")
		secondSHA := commitFile(f.repo, "second.txt", "two\n", "feat: add second.txt")
		git(f.repo, "checkout", "main")

		var prs []model.CreatePRInput
		var contentInputs []commitpkg.PRContentInput
		res, err := Create(context.Background(), f.repo, Input{
			SHAs: []string{secondSHA, f.topicSHA}, Base: testBase,
			Deps: recordingDeps(commitpkg.PRContent{Title: "feat: two", Branch: "feat/two"}, &prs, &contentInputs),
		})
		Expect(err).NotTo(HaveOccurred())

		topicRef := "refs/heads/" + res.TopicBranch
		Expect(res.TopicHead).To(Equal(git(f.bare, "rev-parse", topicRef)))
		Expect(git(f.bare, "log", "--reverse", "--format=%s", "main.."+topicRef)).
			To(Equal("feat: add second.txt\nfeat: add feature.txt"))

		Expect(contentInputs).To(HaveLen(1))
		Expect(contentInputs[0].Commits).To(Equal([]commitpkg.PRCommitInput{
			{Message: "feat: add second.txt", Files: []string{"second.txt"}},
			{Message: "feat: add feature.txt", Files: []string{"feature.txt"}},
		}))
		Expect(f.extraWorktrees()).To(BeEmpty())
	})

	It("reports the conflicted files of a commit that does not apply, without a worktree or push", func() {
		commitFile(f.repo, "feature.txt", "conflict\n", "chore: conflicting")
		git(f.repo, "push", "origin", "main")

		_, err := Create(context.Background(), f.repo, Input{SHAs: []string{f.topicSHA}, Base: testBase, Deps: failingDeps()})
		var conflict *ConflictError
		Expect(errors.As(err, &conflict)).To(BeTrue(), "expected *ConflictError, got %v", err)
		Expect([]string{conflict.SHA, conflict.Base, strings.Join(conflict.Files, ",")}).To(Equal([]string{f.topicSHA, testBase, "feature.txt"}))
		Expect(f.extraWorktrees()).To(BeEmpty())
		Expect(git(f.bare, "branch", "--list")).To(Equal("* main"))
	})

	It("pushes to and opens the PR in the remote the base names, leaving origin untouched", func() {
		country := filepath.Join(filepath.Dir(f.bare), "country.git")
		git(filepath.Dir(f.bare), "init", "--bare", "-b", "main", country)
		git(f.repo, "remote", "add", "country", country)
		git(f.repo, "push", "country", "main")
		git(f.repo, "fetch", "country")

		var prs []model.CreatePRInput
		var remotes []string
		deps := recordingDeps(commitpkg.PRContent{Title: "feat: country", Branch: "feat/country"}, &prs, nil)
		createPR := deps.CreatePR
		deps.CreatePR = func(opts provider.Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
			remotes = append(remotes, opts.Remote)
			return createPR(opts, in)
		}
		res, err := Create(context.Background(), f.repo, Input{SHAs: []string{f.topicSHA}, Base: "country/main", Deps: deps})
		Expect(err).NotTo(HaveOccurred())
		Expect(remotes).To(Equal([]string{"country"}))
		Expect(prs[0].Base).To(Equal("main"))
		Expect(git(country, "rev-parse", "refs/heads/"+res.TopicBranch)).To(Equal(res.TopicHead))
		Expect(git(f.bare, "branch", "--list")).To(Equal("* main"))
		Expect(f.extraWorktrees()).To(BeEmpty())
	})

	It("reports an already-landed SHA without keeping a worktree", func() {
		_, err := Create(context.Background(), f.repo, Input{SHAs: []string{f.baseSHA}, Base: testBase, Deps: failingDeps()})
		Expect(err).To(MatchError(ContainSubstring("is already in main; nothing to PR")))
		Expect(f.extraWorktrees()).To(BeEmpty())
	})

	It("gives each rerun a fresh topic branch", func() {
		var prs []model.CreatePRInput
		deps := recordingDeps(commitpkg.PRContent{Title: "feat: x", Branch: "feat/x"}, &prs, nil)
		for range 2 {
			_, err := Create(context.Background(), f.repo, Input{SHAs: []string{f.topicSHA}, Base: testBase, Deps: deps})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(prs).To(HaveLen(2))
		Expect(prs[0].Head).NotTo(Equal(prs[1].Head))
	})

	It("pushes nothing when PR content generation fails", func() {
		deps := failingDeps()
		deps.GenerateContent = func(context.Context, commitpkg.PRContentInput) (commitpkg.PRContent, error) {
			return commitpkg.PRContent{}, commitpkg.ErrLLMUnavailable
		}
		_, err := Create(context.Background(), f.repo, Input{SHAs: []string{f.topicSHA}, Base: testBase, Deps: deps})
		Expect(errors.Is(err, commitpkg.ErrLLMUnavailable)).To(BeTrue(), "got %v", err)
		Expect(git(f.bare, "branch", "--list")).To(Equal("* main"))
	})

	It("rejects missing dependencies before touching git", func() {
		_, err := Create(context.Background(), f.repo, Input{SHAs: []string{f.topicSHA}, Base: testBase})
		Expect(err).To(MatchError(ContainSubstring("Deps.CreatePR is nil")))
		Expect(f.extraWorktrees()).To(BeEmpty())
	})
})
