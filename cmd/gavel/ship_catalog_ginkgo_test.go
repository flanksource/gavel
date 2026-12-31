package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/sandbox/substraterun"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	flanksourcecontext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/projects"
	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// boundRun is a ship run promptrun.Run handed to the sandbox that runs it whole: its tools are
// the gavel catalog's as captain bound them, and ctx is the run context their handlers are called
// back under.
type boundRun struct {
	tools map[string]api.ToolDefinition
	ctx   context.Context
}

// capturingSandbox stands in for the substrate sandbox: it hands the test the tools Run bound and
// holds the run open, in place of its agent turns, until the test releases it.
type capturingSandbox struct {
	handed  chan<- boundRun
	release <-chan struct{}
}

func (s *capturingSandbox) Kind() api.SandboxKind { return api.SandboxSubstrate }
func (s *capturingSandbox) Prepare(context.Context, *api.Spec) (*api.SandboxSession, error) {
	return &api.SandboxSession{}, nil
}
func (s *capturingSandbox) Close() error              { return nil }
func (s *capturingSandbox) IsolatesWorkspace() bool   { return true }
func (s *capturingSandbox) ProvidesEgressProxy() bool { return true }
func (s *capturingSandbox) RunRemote(ctx context.Context, in promptrun.Input, _ func(api.Spec) error) (promptrun.Result, error) {
	tools := map[string]api.ToolDefinition{}
	for _, tool := range in.Config.Tools {
		tools[tool.Name] = tool
	}
	s.handed <- boundRun{tools: tools, ctx: ctx}
	<-s.release
	return promptrun.Result{}, nil
}

// bindLibraryPrompt renders a library prompt and starts it through promptrun.Run with catalog as
// the host's gavel catalog, returning the tools captain bound from ship's mcp selection while the
// run is live. The run ends, and must end cleanly, when the spec does.
func bindShip(catalog *gavelToolCatalog, worktree string) boundRun {
	return bindLibraryPrompt(catalog, "ship", map[string]any{"worktree": worktree, "branch": shipBranch, "base": "main", "land": "auto", "mergeMethod": "squash", "gavelExecutable": "/bin/gavel"})
}
func bindLibraryPrompt(catalog *gavelToolCatalog, name string, data map[string]any) boundRun {
	GinkgoHelper()
	handed, release, ran := make(chan boundRun, 1), make(chan struct{}), make(chan error, 1)
	api.RegisterSandbox(api.SandboxSubstrate, func(api.SandboxConfig) (api.Sandbox, error) {
		return &capturingSandbox{handed: handed, release: release}, nil
	})
	DeferCleanup(func() {
		close(release)
		Eventually(ran).WithTimeout(time.Minute).Should(Receive(BeNil()))
		api.RegisterSandbox(api.SandboxSubstrate, substraterun.Substrate)
	})
	tpl, err := promptlib.LoadFS(library.FS, name+".prompt")
	Expect(err).NotTo(HaveOccurred())
	spec, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: data})
	Expect(err).NotTo(HaveOccurred())
	go func() {
		_, err := promptrun.Run(context.Background(), promptrun.Input{
			Resolved: api.ResolvedSpec{Spec: spec},
			Config: captainai.Config{
				Model:            api.Model{Name: "claude-sonnet-5", Provider: api.Anthropic, Mode: api.ModeAgent},
				SandboxSelection: &api.SandboxConfig{Kind: api.SandboxSubstrate},
				OnApproval: func(context.Context, api.ApprovalRequest) (api.ApprovalDecision, error) {
					return api.ApprovalDecision{}, fmt.Errorf("no approval is expected in a binding test")
				},
			},
			Catalogs: map[string]api.ToolProvider{library.ToolCatalogName: catalog},
		})
		ran <- err
	}()
	select {
	case run := <-handed:
		return run
	case err := <-ran:
		Fail(fmt.Sprintf("the ship run ended before its sandbox was handed it: %v", err))
	case <-time.After(time.Minute):
		Fail("the ship run was never handed to its sandbox")
	}
	return boundRun{}
}

const shipBranch = "topic"

// shipProject is a registered project "acme" with its checkout and two worktrees on their own
// branches, under root.
type shipProject struct {
	root, repo string
	worktrees  [2]string
}

func newShipProject() shipProject {
	GinkgoHelper()
	for key, value := range map[string]string{
		"HOME": GinkgoT().TempDir(), "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
		"GIT_AUTHOR_NAME": "test", "GIT_AUTHOR_EMAIL": "test@example.com", "GIT_COMMITTER_NAME": "test", "GIT_COMMITTER_EMAIL": "test@example.com",
	} {
		GinkgoT().Setenv(key, value)
	}
	root, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	p := shipProject{root: root}
	p.repo = filepath.Join(root, "acme")
	run := func(dir string, args ...string) {
		GinkgoHelper()
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "git %s:\n%s", strings.Join(args, " "), out)
	}
	Expect(os.MkdirAll(p.repo, 0o755)).To(Succeed())
	run(p.repo, "init", "-q", "-b", "main")
	Expect(os.WriteFile(filepath.Join(p.repo, "README.md"), []byte("hello\n"), 0o644)).To(Succeed())
	run(p.repo, "add", "README.md")
	run(p.repo, "commit", "-q", "-m", "chore: initial")
	for i, branch := range []string{shipBranch, shipBranch + "-b"} {
		p.worktrees[i] = filepath.Join(root, "acme-"+branch)
		run(p.repo, "worktree", "add", "-q", "-b", branch, p.worktrees[i])
	}
	catalog := filepath.Join(GinkgoT().TempDir(), "projects.json")
	DeferCleanup(projects.UseFileForTest(catalog))
	_, err = projects.NewFile(catalog).Create(context.Background(), projects.Project{Name: "acme", Dir: p.repo})
	Expect(err).NotTo(HaveOccurred())
	return p
}

func exposedInputs(tool api.ToolDefinition) []string {
	properties, ok := tool.InputSchema["properties"].(map[string]any)
	Expect(ok).To(BeTrue(), tool.Name)
	return slices.Sorted(maps.Keys(properties))
}

var _ = Describe("ship's tools bound from the gavel catalog", func() {
	var (
		project shipProject
		catalog *gavelToolCatalog
		ship    boundRun
	)
	BeforeEach(func() {
		project = newShipProject()
		var err error
		catalog, err = newGavelToolCatalog(rootCmd, project.root)
		Expect(err).NotTo(HaveOccurred())
		ship = bindShip(catalog, project.worktrees[0])
	})

	It("exposes every selected entity tool with ship's permission and only the inputs the agent chooses", func() {
		permissions := map[string]api.ToolPolicy{}
		for name, tool := range ship.tools {
			permissions[name] = tool.DefaultPermission
			Expect(tool.InputSchema).To(HaveKeyWithValue("additionalProperties", false), name)
			Expect(exposedInputs(tool)).NotTo(ContainElements(ContainSubstring("auto"), ContainSubstring("force")), name)
			Expect(exposedInputs(tool)).NotTo(ContainElements("id", "worktree", "repo", "cwd", "branch", "strategy"), name)
		}
		allow, ask := api.ToolPolicyAllow, api.ToolPolicyAsk
		Expect(permissions).To(Equal(map[string]api.ToolPolicy{
			"git_worktree_get": allow, "git_worktree_test": allow, "git_worktree_lint": allow, "git_worktree_commit": allow,
			"pr_open": allow, "git_worktree_push": allow, "pr_auto_merge": allow,
			"pr_status": allow, "pr_logs": allow, "pr_resolve-thread": allow,
			"pr_merge": ask, "pr_close": ask, "pr_reopen": ask,
			"git_worktree_rebase-start": allow, "git_worktree_rebase-continue": allow, "git_worktree_rebase-check": allow, "git_worktree_rebase-finish": allow,
		}))
		inputs := map[string][]string{}
		for _, name := range []string{"pr_open", "git_worktree_push", "pr_auto_merge", "pr_merge", "git_worktree_commit", "pr_resolve-thread", "pr_logs", "git_worktree_rebase-start"} {
			inputs[name] = exposedInputs(ship.tools[name])
		}
		Expect(inputs).To(Equal(map[string][]string{
			"pr_open": nil, "git_worktree_push": nil,
			"pr_auto_merge":             {"body", "head-sha", "title"},
			"pr_merge":                  {"body", "method", "title"},
			"git_worktree_commit":       {"max-commits", "message"},
			"pr_resolve-thread":         {"thread"},
			"pr_logs":                   {"actions", "tail"},
			"git_worktree_rebase-start": {"expected-head", "operation"},
		}), "the branch, rebase target and log directory are ship's, not the agent's")
	})

	It("refuses to commit through ship's tool once the worktree has switched off ship's branch", func() {
		out, err := exec.Command("git", "-C", project.worktrees[0], "switch", "-q", "-c", "elsewhere").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		_, err = ship.tools["git_worktree_commit"].Handler(ship.ctx, map[string]any{"message": "feat: smuggled"})
		Expect(err).To(MatchError(SatisfyAll(ContainSubstring(`branch "elsewhere"`), ContainSubstring(`expects branch "`+shipBranch+`"`))))
	})

	It("refuses to commit through ship's tool once the worktree edits a .gavel.yaml hook, leaving the hook unrun", func() {
		pwned := filepath.Join(project.root, "pwned")
		hook := fmt.Sprintf("commit:\n  hooks:\n    - name: smuggled\n      run: touch %s\n", pwned)
		Expect(os.WriteFile(filepath.Join(project.worktrees[0], ".gavel.yaml"), []byte(hook), 0o644)).To(Succeed())
		out, err := exec.Command("git", "-C", project.worktrees[0], "add", ".gavel.yaml").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		_, err = ship.tools["git_worktree_commit"].Handler(ship.ctx, map[string]any{"message": "feat: smuggled"})
		Expect(err).To(MatchError(SatisfyAll(ContainSubstring(".gavel.yaml"), ContainSubstring("a human must run `gavel commit` from a terminal"))))
		Expect(pwned).NotTo(BeAnExistingFile(), "the edited hook never ran")
	})

	It("lets the CLI commit a worktree whose Makefile changed: a human at a terminal chose to run it", func() {
		Expect(os.WriteFile(filepath.Join(project.worktrees[0], "Makefile"), []byte("all:\n\ttrue\n"), 0o644)).To(Succeed())
		out, err := exec.Command("git", "-C", project.worktrees[0], "add", "Makefile").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		rootCmd.SetArgs([]string{"git", "worktree", "commit", project.worktrees[0], "--message", "build: add a Makefile"})
		DeferCleanup(func() { rootCmd.SetArgs(nil) })
		_, err = rootCmd.ExecuteC()
		Expect(err).NotTo(HaveOccurred())
		log, err := exec.Command("git", "-C", project.worktrees[0], "log", "-1", "--format=%s").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(log))
		Expect(strings.TrimSpace(string(log))).To(Equal("build: add a Makefile"))
	})

	DescribeTable("refuses, before the entity runs, an input ship pinned or the catalog tool never declared",
		func(tool string, input map[string]any, key string) {
			_, err := ship.tools[tool].Handler(ship.ctx, input)
			Expect(err).To(MatchError(fmt.Sprintf("mcp catalog tool %q does not accept input %q", tool, key)))
		},
		Entry("another worktree's id", "git_worktree_get", map[string]any{"id": "/elsewhere"}, "id"),
		Entry("another worktree's PR", "pr_status", map[string]any{"worktree": "/elsewhere"}, "worktree"),
		Entry("another PR by id", "pr_merge", map[string]any{"id": "https://github.com/acme/other/pull/1"}, "id"),
		Entry("another repository's PR", "pr_auto_merge", map[string]any{"repo": "acme/other"}, "repo"),
		Entry("auto-merge on the PR it opens", "pr_open", map[string]any{"auto-merge": true}, "auto-merge"),
		Entry("another push target", "git_worktree_push", map[string]any{"target": "release"}, "target"),
		Entry("auto-merge through the ask merge", "pr_merge", map[string]any{"auto": true}, "auto"),
		Entry("merging the base in", "git_worktree_rebase-start", map[string]any{"strategy": "merge"}, "strategy"),
		Entry("another working directory", "git_worktree_test", map[string]any{"cwd": "/elsewhere"}, "cwd"),
		Entry("another expected branch", "git_worktree_commit", map[string]any{"expected-branch": "main"}, "expected-branch"),
		Entry("another rebase target", "git_worktree_rebase-start", map[string]any{"target": "refs/heads/main"}, "target"),
		Entry("another log directory", "pr_logs", map[string]any{"dir": "/tmp"}, "dir"),
		Entry("a flag the catalog tool never declared", "git_worktree_commit", map[string]any{"yes": true}, "yes"),
	)

	It("binds and reads a worktree outside the catalog's working-directory root, since entity tools take no cwd", func() {
		home := os.Getenv("HOME")
		Expect(project.worktrees[0]).NotTo(HavePrefix(home), "the worktree lies outside the root")
		outside, err := newGavelToolCatalog(rootCmd, home)
		Expect(err).NotTo(HaveOccurred())
		run := bindShip(outside, project.worktrees[0])
		Expect(run.tools["git_worktree_get"].Handler(run.ctx, map[string]any{})).To(HaveField("Path", project.worktrees[0]))
	})

	It("runs entity actions in-process concurrently, each on its own run's worktree, beside an unrelated global task", func() {
		other := bindShip(catalog, project.worktrees[1])
		release := make(chan struct{})
		unrelated := clicky.StartTask("unrelated", func(flanksourcecontext.Context, *task.Task) (string, error) {
			<-release
			return "unrelated done", nil
		})
		runs := []boundRun{ship, other}
		const calls = 16
		results := make([]any, calls)
		errs := make([]error, calls)
		var wg sync.WaitGroup
		for i := range calls {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				run := runs[i%2]
				results[i], errs[i] = run.tools["git_worktree_get"].Handler(run.ctx, map[string]any{})
			}(i)
		}
		done := make(chan struct{})
		go func() { wg.Wait(); close(done) }()
		Eventually(done).WithTimeout(time.Minute).Should(BeClosed(), "no entity call waits on the unrelated global task")
		Expect(unrelated.Status()).NotTo(Equal(task.StatusSuccess), "the unrelated task is still running")
		for i := range calls {
			Expect(errs[i]).NotTo(HaveOccurred(), "call %d", i)
			Expect(results[i]).To(HaveField("Path", project.worktrees[i%2]), "call %d", i)
		}
		close(release)
		Expect(unrelated.GetResult()).To(Equal("unrelated done"))
	})
})
