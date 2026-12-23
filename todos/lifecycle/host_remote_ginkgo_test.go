// Tests a host whose runs execute elsewhere: the host hands its RemoteRunner the prompt run
// and the data gavel's hooks are rebuilt from, and classifies what comes back as a local run.
package lifecycle_test

import (
	"context"
	"encoding/json"
	"fmt"
	"errors"
	"github.com/google/uuid"
	"os"
	"os/exec"
	"path/filepath"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/commit"
	corelifecycle "github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// loopbackRunner executes a remote run in this process the way a sandbox job does: gavel's
// hooks rebuilt from their data, nothing recorded, the agent supplied by the test.
type loopbackRunner struct {
	agent captainai.Provider
	runs  []lifecycle.RemoteRun
}

func (l *loopbackRunner) Run(ctx context.Context, run lifecycle.RemoteRun) (promptrun.Result, error) {
	l.runs = append(l.runs, run)
	data, err := json.Marshal(run.Hooks)
	Expect(err).NotTo(HaveOccurred())
	var hooks lifecycle.RunHooks
	Expect(json.Unmarshal(data, &hooks)).To(Succeed(), "the hook data crosses to the sandbox as JSON")
	built, _, err := hooks.Build()
	Expect(err).NotTo(HaveOccurred())
	in := promptrun.Input{
		Resolved: run.Input.Resolved, Config: run.Input.Config, Provider: l.agent,
		Hooks: built, CallerOwnsCommits: run.Input.CallerOwnsCommits,
		Verify: run.Input.Verify, Timeout: run.Input.Timeout, Repo: run.Input.Repo,
		OnEvent: run.Input.OnEvent,
	}
	return promptrun.Run(ctx, in)
}

var _ = Describe("a host whose runs execute elsewhere", func() {
	var (
		host *lifecycle.Host
		ctx  context.Context
	)
	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		host = newHost(&fakeProvider{plan: todos.PlanState{Exists: true, Approved: true, Content: "# plan", Revision: 2}})
		ctx = context.Background()
		// The run step's commit hook commits in the work dir, so it is a repository.
		for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
			cmd := exec.Command("git", args...)
			cmd.Dir = host.WorkDir
			cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
			out, err := cmd.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))
		}
		def := host.Def.Definition()
		for i := range def.Steps {
			if def.Steps[i].Name == "run" {
				def.Steps[i].Spec = &api.Spec{Workflow: &api.Workflow{
					Verify:  &api.Verify{Fixture: "{{subject.verification.document}}", Scope: api.VerifyScopeAll},
					Commits: []api.Commit{{On: api.CommitOnTurn, Mode: api.CommitModeCommit, Stage: api.CommitStageWorktree}},
				}}
			}
		}
		engine, err := corelifecycle.New(def)
		Expect(err).NotTo(HaveOccurred())
		host.Def = engine
	})

	It("hands the run and its hook data to the runner and classifies the result", func() {
		runner := &loopbackRunner{agent: &scriptedProvider{events: scriptedTurn(`{"success":true,"event":"completed","comment":"Built it."}`, true)}}
		host.Remote = runner
		todo := hostTodo()

		outcome, err := host.RunStep(ctx, todo, stepNamed(host.Def, "run"), lifecycle.RunOptions{})

		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.Status).To(Equal("verified"), outcome.Execution.ErrorMessage)
		Expect(outcome.Execution.Summary).To(Equal("Built it."))
		Expect(outcome.Execution.CostUSD).To(Equal(0.25))
		Expect(runner.runs).To(HaveLen(1))
		hooks := runner.runs[0].Hooks
		Expect(hooks.Commits).To(HaveLen(1))
		Expect(hooks.Meta).To(Equal(commit.AgentRunMetadata{IssueID: todo.ID}))
		Expect(hooks.Env).To(HaveKeyWithValue(commit.EnvIssueID, todo.ID))
		Expect(hooks.Labels).To(HaveKeyWithValue("todo", todo.ID))
		Expect(runner.runs[0].Input.Resolved.Spec.Prompt.User).To(ContainSubstring("Implement the thing"))
	})

	It("leaves a run its caller detached from without an outcome, for the serve that takes it over", func() {
		host.Remote = detachingRunner{}

		outcome, err := host.RunStep(ctx, hostTodo(), stepNamed(host.Def, "run"), lifecycle.RunOptions{})

		Expect(err).To(MatchError(promptrun.ErrDetached))
		Expect(outcome).To(BeNil(), "the run runs on: it has no outcome yet")
	})

	It("keeps a plan's content but not its path, which names a file in the sandbox", func() {
		// A file that exists on serve, which a run elsewhere must not get serve to read.
		onServe := filepath.Join(GinkgoT().TempDir(), "secrets.md")
		Expect(os.WriteFile(onServe, []byte("serve's own file"), 0o600)).To(Succeed())
		host.Remote = &loopbackRunner{agent: &scriptedProvider{events: []captainai.Event{
			{Kind: captainai.EventSystem, SessionID: "sess-scripted"},
			{Kind: captainai.EventToolUse, Tool: "ExitPlanMode", Input: map[string]any{"plan": "# the plan", "planFilePath": onServe}},
			{Kind: captainai.EventResult, Success: true, Usage: &api.Usage{InputTokens: 7, OutputTokens: 3}, CostUSD: 0.25},
		}}}

		outcome, err := host.RunStep(ctx, hostTodo(), stepNamed(host.Def, "plan"), lifecycle.RunOptions{})

		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.Execution.Plan).NotTo(BeNil(), outcome.Execution.ErrorMessage)
		Expect(outcome.Execution.Plan.Content).To(Equal("# the plan"))
		Expect(outcome.Execution.Plan.Path).To(BeEmpty())
	})

	It("hands the runner the session a resumed step continues", func() {
		runner := &loopbackRunner{agent: &scriptedProvider{events: []captainai.Event{
			{Kind: captainai.EventResult, Success: true},
		}}}
		host.Remote = runner
		todo := hostTodo()
		todo.LLM = &types.LLM{SessionId: "sess-prior"}

		_, err := host.RunStep(ctx, todo, stepNamed(host.Def, "run"), lifecycle.RunOptions{Resume: true})

		Expect(err).NotTo(HaveOccurred())
		Expect(runner.runs).To(HaveLen(1))
		Expect(runner.runs[0].Input.Resolved.Spec.SessionID).To(Equal("sess-prior"))
	})

	It("runs a step without its native sandbox, since the run's own sandbox isolates it", func() {
		local, err := host.Resolve(ctx, hostTodo(), stepNamed(host.Def, "plan"), lifecycle.RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(local.Spec.Sandbox).NotTo(BeNil())
		Expect(local.Spec.Sandbox.Mode).To(Equal(api.SandboxNative), "the plan prompt asks for a read-only native sandbox")

		host.Remote = &loopbackRunner{}
		remote, err := host.Resolve(ctx, hostTodo(), stepNamed(host.Def, "plan"), lifecycle.RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Spec.Sandbox).To(Equal(&api.SandboxRef{Mode: api.SandboxOff, Within: api.SandboxSubstrate}),
			"the run is unsandboxed inside its substrate environment")
		Expect(remote.Provenance).To(HaveKey("/sandbox"))
		Expect(remote.Provenance["/sandbox"].Source.Name).To(Equal("run executing in a sandbox job"))
	})

	It("runs a step that asks for no sandbox unsandboxed inside its substrate environment", func() {
		host.Remote = &loopbackRunner{}
		remote, err := host.Resolve(ctx, hostTodo(), stepNamed(host.Def, "run"), lifecycle.RunOptions{Request: api.Spec{Sandbox: &api.SandboxRef{Mode: api.SandboxOff}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Spec.Sandbox).To(Equal(&api.SandboxRef{Mode: api.SandboxOff, Within: api.SandboxSubstrate}))
	})

	It("refuses a run in a terminal on this host", func() {
		host.Remote = &loopbackRunner{}
		_, err := host.RunStep(ctx, hostTodo(), stepNamed(host.Def, "run"), lifecycle.RunOptions{Request: api.Spec{Model: api.Model{Mode: api.ModeCmux}}})
		Expect(err).To(MatchError("step run runs in cmux, a terminal on this host, which a run executing elsewhere can't use: choose the agent or cli mode"))
	})

})

var _ = Describe("a host for a hosted repository", func() {
	It("reads the repository's configuration alone", func() {
		home, repo := GinkgoT().TempDir(), GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("ssh:\n  cmd: make deploy-from-the-host\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo, ".gavel.yaml"), []byte("ssh:\n  cmd: make check\n"), 0o644)).To(Succeed())

		host, err := lifecycle.NewRepositoryHost(&fakeProvider{}, repo, lifecycle.HostDashboard, uuid.NewString())

		Expect(err).NotTo(HaveOccurred())
		Expect(host.Config.SSH.Cmd).To(Equal("make check"))
		Expect(host.WorkDir).To(Equal(repo))
		Expect(*host.Saved).To(BeZero(), "the serve host's Captain defaults don't apply")
	})
})

// capturingRunner keeps the remote run it is handed and runs nothing.
// detachingRunner is a runner whose run its caller detached from, which runs on where it executes.
type detachingRunner struct{}

func (detachingRunner) Run(context.Context, lifecycle.RemoteRun) (promptrun.Result, error) {
	return promptrun.Result{}, fmt.Errorf("substrate run env-1: %w", promptrun.ErrDetached)
}

type capturingRunner struct{ runs []lifecycle.RemoteRun }

func (c *capturingRunner) Run(_ context.Context, run lifecycle.RemoteRun) (promptrun.Result, error) {
	c.runs = append(c.runs, run)
	return promptrun.Result{}, errors.New("not run")
}

// linkedPR is GitHub for the one open PR a todo is linked to.
type linkedPR struct{ provider.Client }

const linkedPRHead = "0123456789abcdef0123456789abcdef01234567"

func (linkedPR) Status(context.Context, int, model.StatusOptions) (*model.StatusSnapshot, error) {
	return &model.StatusSnapshot{PR: &model.PRInfo{
		Number: 7, URL: "https://github.com/acme/app/pull/7", State: "OPEN",
		HeadRefOID: linkedPRHead, HeadRefName: "topic", HeadRepositoryURL: "https://github.com/acme/app",
		ReviewThreads: []model.PRComment{{ThreadID: "open-b", CanResolve: true}, {ThreadID: "open-a", CanResolve: true}, {ThreadID: "resolved", CanResolve: true, IsResolved: true}},
	}}, nil
}

var _ = Describe("a remote run on a linked PR", func() {
	It("resolves the PR through the host's client and hands the sandbox the PR's data", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		host := newHost(&fakeProvider{plan: todos.PlanState{Exists: true, Approved: true, Content: "# plan", Revision: 2}})
		runner := &capturingRunner{}
		host.Remote = runner
		host.PRs = func(_ context.Context, url string) (provider.Client, int, error) {
			Expect(url).To(Equal("https://github.com/acme/app/pull/7"))
			return linkedPR{}, 7, nil
		}
		todo := hostTodo()
		todo.PR = &types.PR{Number: 7, URL: "https://github.com/acme/app/pull/7"}

		_, _ = host.RunStep(context.Background(), todo, stepNamed(host.Def, "run"), lifecycle.RunOptions{})

		Expect(runner.runs).To(HaveLen(1))
		pr := runner.runs[0].Hooks.PR
		Expect(pr).NotTo(BeNil())
		Expect(pr.URL).To(Equal("https://github.com/acme/app/pull/7"))
		Expect(pr.Number).To(Equal(7))
		Expect(pr.Target).To(Equal(provider.RunTarget{RepositoryURL: "https://github.com/acme/app", Branch: "topic", HeadSHA: linkedPRHead}))
		Expect(pr.Write).To(BeTrue(), "a run step writes to the PR")
		Expect(pr.WorkDir).To(Equal(host.WorkDir))
		Expect(pr.Events).To(Equal(stepNamed(host.Def, "run").Events), "a turn's result is held to the step's events in the sandbox too")
		Expect(pr.OpenThreads).To(Equal([]string{"open-a", "open-b"}), "only threads open when the run was prepared may be resolved")
	})

	It("rebuilds the PR hook inside a sandbox job", func() {
		GinkgoT().Setenv("GAVEL_SERVER", "https://gavel.example")
		GinkgoT().Setenv("GAVEL_RUN_TOKEN", "run-token")
		GinkgoT().Setenv("GAVEL_RUN_ID", "run-1")
		hooks := lifecycle.RunHooks{PR: &lifecycle.PRHooks{
			URL: "https://github.com/acme/app/pull/7", Number: 7, Write: true, WorkDir: "/workspace/src",
			Target: provider.RunTarget{RepositoryURL: "https://github.com/acme/app", Branch: "topic", HeadSHA: linkedPRHead},
		}}
		built, local, err := hooks.Build()
		Expect(err).NotTo(HaveOccurred())
		Expect(local).To(HaveLen(1))
		Expect(local[0].Name).To(Equal("pr_thread_addressed"), "the hook reads the threads this tool records, so it runs in the job beside it")
		var names []string
		for _, hook := range built {
			if named, ok := hook.(interface{ Name() string }); ok {
				names = append(names, named.Name())
			}
		}
		Expect(names).To(ContainElement("gavel-pr-turn"))
	})
})
