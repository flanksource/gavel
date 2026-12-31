package pullrequest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/readiness"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type localPR struct {
	remote  string
	head    string
	threads []model.PRComment
	calls   []string
	polls   int
	fail    string
}

func (p *localPR) Status(ctx context.Context, n int, opts model.StatusOptions) (*model.StatusSnapshot, error) {
	head := p.head
	if p.remote != "" {
		var err error
		head, err = gitText(ctx, p.remote, "rev-parse", "refs/heads/topic")
		if err != nil {
			return nil, err
		}
	}
	p.polls++
	check := model.StatusCheck{Name: "test", Status: "COMPLETED", Conclusion: "SUCCESS"}
	if p.polls == 1 {
		check.Status = "IN_PROGRESS"
		check.Conclusion = ""
	}
	return &model.StatusSnapshot{PR: &model.PRInfo{Number: n, URL: prURL, State: "OPEN", HeadRefOID: head, BaseRefOID: p.head,
		HeadRefName: "topic", HeadRepositoryURL: p.remote, MergeState: "CLEAN", Mergeable: "MERGEABLE",
		ReviewThreads: p.threads, StatusCheckRollup: model.StatusChecks{check}}}, nil
}
func (p *localPR) ResolveThread(_ context.Context, _ int, id string) error {
	p.calls = append(p.calls, id)
	if p.fail == id {
		return errors.New("resolution refused")
	}
	for i, t := range p.threads {
		if t.ThreadID == id {
			p.threads[i].IsResolved = true
			return nil
		}
	}
	return fmt.Errorf("unknown thread %s", id)
}
func installPR(p *localPR) {
	DeferCleanup(fixtures.DefaultKinds.Replace(Kind{resolve: func(provider.Options, string) (client, int, error) { return p, 7, nil }}))
}
func run(ctx context.Context, dir, source string, opts fixtures.RunOptions) []fixtures.FixtureResult {
	GinkgoHelper()
	file, err := fixtures.ParseFixtureDocuments(filepath.Join(dir, "pr.fixture.yaml"), []byte(source), fixtures.ParseOptions{})
	Expect(err).NotTo(HaveOccurred())
	opts.WorkDir = dir
	results, _, err := fixtures.RunNodes(ctx, []*fixtures.FixtureNode{file}, opts)
	Expect(err).NotTo(HaveOccurred())
	return results
}

func pass(results []fixtures.FixtureResult) {
	GinkgoHelper()
	for _, res := range results {
		Expect(res.Status).To(Equal(task.StatusPASS), "%s: %s", res.Name, res.Error)
	}
}

var _ = Describe("PR step execution", func() {
	It("associates a native check with its run and rejects stale artifact evidence without a comment", func() {
		in := readiness.Input{Snapshot: &model.StatusSnapshot{PR: &model.PRInfo{HeadRefOID: "head", StatusCheckRollup: model.StatusChecks{
			{Name: "Gavel / Test", DetailsURL: "https://github.com/acme/example/actions/runs/123/artifacts/456"},
		}}}}
		Expect(populateEvidence(&in, github.Options{Repo: "acme/example"})).To(Succeed())
		Expect(in.Snapshot.PR.StatusCheckRollup[0].RunID).To(Equal(int64(123)))
		Expect(in.Evidence.Stale).To(Equal([]string{"Gavel / Test"}))
	})

	It("refuses evidence belonging to a different run before downloading the zip", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/repos/acme/example/actions/artifacts/456" {
				http.Error(w, "unexpected archive request", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"id":456,"workflow_run":{"id":122,"head_sha":"head"}}`))
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		in := readiness.Input{Snapshot: &model.StatusSnapshot{PR: &model.PRInfo{HeadRefOID: "head", Comments: []model.PRComment{
			{Author: "github-actions", IsIssueComment: true, Body: "<!-- sticky-comment:gavel-test --> [View full results](https://github.com/acme/example/actions/runs/123/artifacts/456)"},
		}}, Runs: map[int64]*model.WorkflowRun{123: {Status: "completed", HeadSHA: "head"}}}}
		Expect(populateEvidence(&in, github.Options{Repo: "acme/example", Token: "test-token"})).To(MatchError(ContainSubstring("expected run 123")))
	})

	It("ignores examples in review threads and reports from unrelated authors", func() {
		const body = "<!-- sticky-comment:gavel-test --> [View full results](https://github.com/acme/example/actions/runs/123/artifacts/456)"
		in := readiness.Input{Snapshot: &model.StatusSnapshot{PR: &model.PRInfo{Comments: []model.PRComment{
			{Author: "github-actions", IsReviewThread: true, Body: body}, {Author: "someone", Body: body},
			{Author: "github-actions", Body: "quoted example: " + body},
		}}}}
		Expect(populateEvidence(&in, github.Options{Repo: "acme/example"})).To(Succeed())
		Expect(in.Evidence.Stale).To(BeEmpty())
	})

	It("counts error violations without failing warning-only linters", func() {
		var e readiness.Evidence
		Expect(readArtifact(&e, []byte(`{"lint":[{"success":true,"violations":[{"severity":"error"}]},{"success":true,"violations":[{"severity":"warning"}]}]}`))).To(Succeed())
		Expect(e.Lint).To(Equal(readiness.Lint{Failed: 1, Violations: 2, Linters: 2}))
	})

	It("preserves partial failures and refuses to accept incomplete evidence", func() {
		var e readiness.Evidence
		Expect(readArtifact(&e, []byte(`{"error":"interrupted","tests":[{"name":"test","failed":true}]}`))).To(Succeed())
		Expect(e.Tests.Failures).To(Equal([]string{"test"}))
		var partial readiness.Evidence
		Expect(readArtifact(&partial, []byte(`{"error":"interrupted","tests":[{"name":"test","passed":true}]}`))).To(Succeed())
		p := &localPR{head: "head", polls: 1}
		snapshot, err := p.Status(context.Background(), 7, model.StatusOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(readiness.Evaluate(readiness.Input{Snapshot: snapshot, Evidence: partial}).PR.Readiness).To(Equal("actionable"))
		Expect(readArtifact(&e, []byte(`{"error":"crash"}`))).To(MatchError(ContainSubstring("crash")))
	})

	It("never downloads stale artifacts or credits them as passing tests", func() {
		in := readiness.Input{Snapshot: &model.StatusSnapshot{PR: &model.PRInfo{HeadRefOID: "head", Comments: []model.PRComment{
			{Author: "github-actions", IsIssueComment: true, Body: "<!-- sticky-comment:gavel-test --> [View full results](https://github.com/acme/example/actions/runs/123/artifacts/456)"},
		}}}}
		Expect(populateEvidence(&in, github.Options{Repo: "acme/example"})).To(Succeed())
		Expect(in.Evidence.Stale).To(Equal([]string{"gavel-test"}))
	})

	It("fails a wait immediately if the PR moves to another revision", func(ctx SpecContext) {
		p := &localPR{head: strings.Repeat("a", 40)}
		installPR(p)
		results := run(ctx, GinkgoT().TempDir(), "kind: Fixture\nsteps:\n  - kind: pull_request\n    url: "+prURL+"\n    headSha: "+strings.Repeat("b", 40)+"\n    wait: {until: pr.ready, failWhen: pr.blocked, timeout: 2s}", fixtures.RunOptions{})
		Expect(results[0].Error).To(ContainSubstring("PR head does not match"))
		Expect(p.polls).To(Equal(1))
	})
	It("polls once per observation and reuses typed outputs after resume", func(ctx SpecContext) {
		p := &localPR{head: strings.Repeat("a", 40)}
		installPR(p)
		doc := `kind: Fixture
params:
  type: object
  required: [pr]
  properties:
    pr:
      type: object
      required: [url]
      properties: {url: {type: string}}
steps:
  - id: status
    kind: pull_request
    url: {$cel: params.pr.url}
    wait: {until: pr.ready, interval: 1ms, timeout: 2s}
    cel: pr.ready && tests.failed == 0 && lint.violations == 0
  - id: verify
    kind: pull_request
    url: {$cel: steps.status.pr.url}
    headSha: {$cel: steps.status.git.sha}
    cel: pr.ready && git.sha == steps.status.git.sha
`
		opts := fixtures.RunOptions{Params: map[string]any{"pr": map[string]any{"url": prURL}}}
		dir := GinkgoT().TempDir()
		results := run(ctx, dir, doc, opts)
		pass(results)
		Expect(p.polls).To(Equal(3))
		opts.Resume = &fixtures.Resume{FromStep: "verify", Prior: map[string]fixtures.PriorStep{"status": {Outputs: results[1].Metadata["outputs"].(map[string]any)}}}
		pass(run(ctx, dir, doc, opts))
		Expect(p.polls).To(Equal(4))
	})
	DescribeTable("runs the same status in JSON and Markdown", func(source string) {
		p := &localPR{head: strings.Repeat("a", 40), polls: 1}
		installPR(p)
		dir := GinkgoT().TempDir()
		if strings.HasPrefix(source, "{") {
			pass(run(context.Background(), dir, source, fixtures.RunOptions{}))
		} else {
			file, err := fixtures.ParseMarkdownContentWithTree("test.md", source, dir, nil, fixtures.ParseOptions{})
			Expect(err).NotTo(HaveOccurred())
			results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: dir})
			Expect(err).NotTo(HaveOccurred())
			pass(results)
		}
		Expect(p.polls).To(Equal(2))
	}, Entry("JSON", `{"kind":"Fixture","steps":[{"kind":"pull_request","url":"`+prURL+`","cel":"pr.ready"}]}`),
		Entry("Markdown", "\x60\x60\x60yaml pull_request\nurl: "+prURL+"\ncel: pr.ready\n\x60\x60\x60"))

	It("refuses mutations without host authorization", func(ctx SpecContext) {
		results := run(ctx, GinkgoT().TempDir(), "kind: Fixture\nsteps: [{kind: pull_request, action: commit, files: [a]}]", fixtures.RunOptions{})
		Expect(results[0].Error).To(ContainSubstring("authorization"))
	})
	It("preflights all threads and retries only unfinished work after partial failure", func(ctx SpecContext) {
		p := &localPR{head: "head", threads: []model.PRComment{{ThreadID: "one", CanResolve: true}, {ThreadID: "two", CanResolve: true}}, fail: "two"}
		r := request{client: p, number: 7, config: config{URL: prURL, HeadSHA: "head", Threads: []string{"one", "unknown"}}}
		_, err := r.resolveThreads(ctx)
		Expect(err).To(HaveOccurred())
		Expect(p.calls).To(BeEmpty())
		r.Threads = []string{"one", "two"}
		_, err = r.resolveThreads(ctx)
		Expect(err).To(MatchError(ContainSubstring("resolution refused")))
		p.fail = ""
		_, err = r.resolveThreads(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(p.calls).To(Equal([]string{"one", "two", "two"}))
	})
	It("counts artifact leaves, linter errors and violations", func() {
		var e readiness.Evidence
		Expect(readArtifact(&e, []byte(`{"tests":[{"name":"suite","children":[{"name":"test","failed":true}]}],"lint":[{"linter":"test","error":"failed","violations":[{}]}]}`))).To(Succeed())
		Expect(e.Tests.Failures).To(Equal([]string{"test"}))
		Expect(e.Lint).To(Equal(readiness.Lint{Failed: 1, Violations: 1, Linters: 1}))
	})
})

var _ = Describe("publication", func() {
	It("commits only selected files, pushes once, then resolves and verifies the published revision", func(ctx SpecContext) {
		dir, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
		git := func(args ...string) string {
			GinkgoHelper()
			s, err := gitText(ctx, dir, args...)
			Expect(err).NotTo(HaveOccurred())
			return s
		}
		write := func(name string) { Expect(os.WriteFile(filepath.Join(dir, name), []byte(name), 0600)).To(Succeed()) }
		git("init", "-b", "topic")
		git("config", "user.name", "Fixture")
		git("config", "user.email", "fixture@example.org")
		git("config", "commit.gpgsign", "false")
		git("commit", "--allow-empty", "-m", "chore: initialize")
		git("init", "--bare", remote)
		git("push", remote, "HEAD:refs/heads/topic")
		p := &localPR{head: git("rev-parse", "HEAD"), remote: remote, threads: []model.PRComment{{ThreadID: "one", CanResolve: true}}}
		installPR(p)
		write("unrelated")
		git("add", "unrelated")
		write("change")
		write("other")
		doc := `kind: Fixture
params:
  type: object
  required: [files]
  properties:
    files: {type: array, items: {type: string}}
steps:
  - id: commit
    kind: pull_request
    action: commit
    message: "fix: selected file"
    files: {$cel: params.files}
  - id: push
    kind: pull_request
    action: push
    url: ` + prURL + `
    headSha: "` + p.head + `"
    cel: git.sha == steps.commit.git.sha
  - id: resolve
    kind: pull_request
    action: resolve
    url: ` + prURL + `
    headSha: {$cel: steps.push.git.sha}
    threads: [one]
  - id: status
    kind: pull_request
    url: ` + prURL + `
    headSha: {$cel: steps.push.git.sha}
    cel: pr.ready && git.sha == steps.push.git.sha
`
		opts := fixtures.RunOptions{Params: map[string]any{"files": []any{"change"}}}
		for range 2 {
			results := run(WithMutations(ctx), dir, doc, opts)
			pass(results)
			Expect(results).To(HaveLen(5))
		}
		Expect(git("rev-list", "--count", "HEAD")).To(Equal("2"))
		Expect(git("ls-tree", "--name-only", "HEAD")).To(Equal("change"))
		Expect(git("diff", "--cached", "--name-only")).To(Equal("unrelated"))
		Expect(git("ls-files", "--others")).To(ContainSubstring("other"))
		Expect(p.calls).To(Equal([]string{"one"}))
		published := git("rev-parse", "HEAD")
		rebase := request{dir: dir, config: config{HeadSHA: published}}
		Expect(rebase.verifyRebase(ctx, p.head, p.head)).To(MatchError(ContainSubstring("drops or changes")))
		Expect(rebase.verifyRebase(ctx, published, p.head)).To(Succeed())
		r := request{client: p, number: 7, dir: dir, config: config{URL: prURL, HeadSHA: p.head}}
		git("switch", "-c", "other-branch")
		_, err := r.push(ctx)
		Expect(err).To(MatchError(ContainSubstring("expected PR branch")))
		git("switch", "topic")
		git("commit", "--allow-empty", "-m", "chore: another revision")
		_, err = r.push(ctx)
		Expect(err).To(MatchError(ContainSubstring("advanced")))
	})
})
