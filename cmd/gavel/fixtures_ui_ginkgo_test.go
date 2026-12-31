package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/pullrequest"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func quoteJSON(value string) string {
	data, _ := json.Marshal(value)
	return string(data)
}

var _ = Describe("fixtures UI command", func() {
	It("rejects a retry from a different file before parsing it with the authorized runner", func() {
		previous := uiServer
		DeferCleanup(func() { uiServer = previous })
		uiServer = testui.NewServer()
		dir := GinkgoT().TempDir()
		const file = "selected.fixture.yaml"
		uiServer.SetResults([]parsers.Test{{Children: []parsers.Test{{Framework: parsers.Fixture, File: file}}}})
		doc := "kind: Fixture\nsteps:\n  - {id: verify, kind: exec, script: exit 0}\n"
		Expect(os.WriteFile(filepath.Join(dir, file), []byte(doc), 0600)).To(Succeed())
		opts, _ := fixtureUIRunOptions(fixtureUIRunRequest{
			Runner:  &fixtures.RunnerOptions{Context: pullrequest.WithMutations(context.Background()), Paths: []string{file}, WorkDir: dir},
			Command: &fixtures.RerunBase{Cwd: dir},
		})
		setTestUIRerun(opts, nil)
		for name, reason := range map[string]string{
			"other.fixture.yaml": "outside the original fixture selection",
			"*.fixture.yaml":     "outside the original fixture selection",
			file:                 `no step "publish" to resume from`,
		} {
			body := strings.NewReader(`{"fixture":"` + name + `","from_step":"publish"}`)
			rec := httptest.NewRecorder()
			uiServer.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/rerun", body))
			Expect(rec.Code).To(Equal(http.StatusBadRequest))
			Expect(rec.Body.String()).To(ContainSubstring(reason))
		}
	})

	DescribeTable("preserves the host decision on the initial UI run and retry", func(authorized bool, want string) {
		dir := GinkgoT().TempDir()
		file := filepath.Join(dir, "publish.fixture.yaml")
		doc := "kind: Fixture\nsteps:\n  - {id: publish, kind: pull_request, action: resolve, url: invalid, headSha: '" + strings.Repeat("a", 40) + "', threads: [one]}\n"
		Expect(os.WriteFile(file, []byte(doc), 0600)).To(Succeed())
		ctx := context.Background()
		if authorized {
			ctx = pullrequest.WithMutations(ctx)
		}
		opts, _ := fixtureUIRunOptions(fixtureUIRunRequest{
			Runner: &fixtures.RunnerOptions{Context: ctx, Paths: []string{file}, WorkDir: dir},
		})
		run := func(opts testrunner.RunOptions) []parsers.Test {
			GinkgoHelper()
			results, err := testrunner.Run(opts)
			Expect(err).To(HaveOccurred())
			data, err := json.Marshal(results)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(data)).To(ContainSubstring(want))
			return results.([]parsers.Test)
		}
		tests := run(opts)
		Expect(hasFixtureFile(tests, file, dir)).To(BeTrue())
		req := testui.RerunRequest{Fixture: file, FromStep: "publish"}
		resume, err := resumeFixtureRerun(tests, req, dir)
		Expect(err).NotTo(HaveOccurred())
		rerun := prepareRerunOptions(opts, req, resume, nil)
		rerunCtx, cancel := newStopContext(opts.Context, opts.Timeout)
		defer cancel()
		rerun.Context = rerunCtx
		run(rerun)
	}, Entry("with authorization", true, "expected a canonical PR URL"),
		Entry("without authorization", false, "requires host authorization"))

	It("registers the live and detached UI controls in fixture help", func() {
		for _, name := range []string{"ui", "edit", "addr", "detach", "auto-stop", "idle-timeout"} {
			Expect(fixturesCmd.Flags().Lookup(name)).NotTo(BeNil(), "missing fixtures --%s", name)
		}
		Expect(fixturesHelp(fixturesCmd).ANSI()).To(And(ContainSubstring("gavel fixtures --ui checks.fixture.md"), ContainSubstring("gavel fixtures --ui --edit fixtures")))
	})

	It("routes the direct fixture runner through fixture-only test UI orchestration", func() {
		type capability struct{}
		ctx := context.WithValue(context.Background(), capability{}, true)
		display := &fixtures.DisplayOptions{ShowPassed: true}
		runner := &fixtures.RunnerOptions{
			Context:      ctx,
			Paths:        []string{"verification.md"},
			WorkDir:      "/workspace",
			UpdateGolden: true,
			Display:      display,
		}
		ui := fixtureUIOptions{
			UI:          true,
			Addr:        "127.0.0.1",
			Detach:      true,
			AutoStop:    15 * time.Minute,
			IdleTimeout: 2 * time.Minute,
		}

		opts, detach := fixtureUIRunOptions(fixtureUIRunRequest{Runner: runner, UI: ui})

		Expect(detach).To(BeTrue())
		Expect(opts.UI).To(BeTrue())
		Expect(opts.Addr).To(Equal("127.0.0.1"))
		Expect(opts.Fixtures).To(BeTrue())
		Expect(opts.FixturesOnly).To(BeTrue())
		Expect(opts.FixtureRunner).To(BeIdenticalTo(runner))
		Expect(opts.Context).To(Equal(ctx))
		Expect(opts.WorkDir).To(Equal("/workspace"))
		Expect(opts.SkipHooks).To(BeTrue())
		Expect(opts.AutoStop).To(Equal(15 * time.Minute))
		Expect(opts.IdleTimeout).To(Equal(2 * time.Minute))
	})

	DescribeTable("validates --edit against the other UI flags", func(ui fixtureUIOptions, want string) {
		err := ui.validate()
		if want == "" {
			Expect(err).NotTo(HaveOccurred())
			return
		}
		Expect(err).To(MatchError(ContainSubstring(want)))
	},
		Entry("--ui --edit", fixtureUIOptions{UI: true, Edit: true}, ""),
		Entry("--edit alone", fixtureUIOptions{Edit: true}, "it needs --ui"),
		Entry("--ui --edit --detach", fixtureUIOptions{UI: true, Edit: true, Detach: true}, "cannot be combined with --detach"),
	)

	It("serves the editor over the given paths, or the work dir when none are given", func() {
		roots := func(paths ...string) []string {
			opts, _ := fixtureUIRunOptions(fixtureUIRunRequest{
				Runner: &fixtures.RunnerOptions{Paths: paths, WorkDir: "/workspace"},
				UI:     fixtureUIOptions{UI: true, Edit: true},
			})
			return opts.FixtureEditRoots
		}
		plain, _ := fixtureUIRunOptions(fixtureUIRunRequest{Runner: &fixtures.RunnerOptions{Paths: []string{"a.md"}}, UI: fixtureUIOptions{UI: true}})
		Expect([]any{roots(), roots("fixtures", "a.fixture.md"), plain.FixtureEditRoots}).
			To(Equal([]any{[]string{"/workspace"}, []string{"fixtures", "a.fixture.md"}, []string(nil)}))
	})

	Describe("editor reruns", func() {
		var dir string

		BeforeEach(func() {
			previous := uiServer
			DeferCleanup(func() { uiServer = previous })
			dir, _ = filepath.EvalSymlinks(GinkgoT().TempDir())
			for _, name := range []string{"one", "two"} {
				doc := "kind: Fixture\nsteps:\n  - {id: " + name + ", kind: exec, script: exit 0}\n"
				Expect(os.WriteFile(filepath.Join(dir, name+".fixture.yaml"), []byte(doc), 0o600)).To(Succeed())
			}
			uiServer = testui.NewServer()
			uiServer.SetTaskSource(func() []clickytask.TaskSnapshot { return nil })
			Expect(uiServer.SetFixtureEdit(testui.FixtureEditOptions{Roots: []string{dir}, Schema: fixturesSchemaDocument})).To(Succeed())
			opts, _ := fixtureUIRunOptions(fixtureUIRunRequest{
				Runner:  &fixtures.RunnerOptions{Context: context.Background(), WorkDir: dir},
				UI:      fixtureUIOptions{UI: true, Edit: true},
				Command: &fixtures.RerunBase{Cwd: dir},
			})
			opts.Context = context.Background()
			opts.Dirs.Invocation, opts.Dirs.StateRoot = dir, dir
			setTestUIRerun(opts, nil)
		})

		rerun := func(body string) *httptest.ResponseRecorder {
			rec := httptest.NewRecorder()
			uiServer.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/rerun", strings.NewReader(body)))
			return rec
		}

		It("refuses a rerun that names no file, or a file outside the editor's roots", func() {
			outside := filepath.Join(GinkgoT().TempDir(), "x.fixture.yaml")
			Expect(os.WriteFile(outside, []byte("kind: Fixture\nsteps: []\n"), 0o600)).To(Succeed())
			for body, reason := range map[string]string{
				`{}`:                                     "one fixture file at a time",
				`{"fixture":` + quoteJSON(outside) + `}`: "not a fixture file under the editor's roots",
			} {
				rec := rerun(body)
				Expect([]any{rec.Code, strings.Contains(rec.Body.String(), reason)}).To(Equal([]any{http.StatusBadRequest, true}), body)
			}
		})

		It("publishes completed lint results and finishes the run when saving fails", func() {
			Expect(os.WriteFile(filepath.Join(dir, ".gavel"), []byte("blocked"), 0600)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(dir, "input.json"), []byte("{}"), 0600)).To(Succeed())
			uiServer.SetSavedRun("run-previous", "saved.json")

			rec := rerun(`{"lint":true,"lint_files":["input.json"],"lint_linters":["json"]}`)
			Expect(rec.Code).To(Equal(http.StatusInternalServerError), rec.Body.String())
			Expect(rec.Body.String()).To(ContainSubstring(".gavel"))
			snapshot := uiServer.Snapshot()
			Expect(snapshot.Status.Running).To(BeFalse())
			Expect(snapshot.Metadata.Ended).NotTo(BeZero())
			Expect(snapshot.Error).To(Equal(strings.TrimSpace(rec.Body.String())))
			Expect(snapshot.Lint).To(ContainElement(And(HaveField("Linter", "json"), HaveField("Success", true))))
			Expect(snapshot.Metadata.SavedRun).To(Equal("run-previous"))
		})

		It("saves nested lint scope without replacing the fixture resume run", func() {
			root := filepath.Join(dir, "nested")
			Expect(os.Mkdir(root, 0700)).To(Succeed())
			for _, args := range [][]string{{"init", "-q"}, {"-c", "user.email=t@example.com", "-c", "user.name=Dev", "commit", "--allow-empty", "-m", "initial"}} {
				Expect(exec.Command("git", append([]string{"-C", root}, args...)...).Run()).To(Succeed())
			}
			file := filepath.Join(root, "input.json")
			Expect(os.WriteFile(file, []byte("{}"), 0600)).To(Succeed())
			uiServer.SetGitRoot(dir)
			uiServer.SetResults([]parsers.Test{{Framework: parsers.Fixture, Name: "setup"}})
			uiServer.SetSavedRun("run-fixture", "saved.json")
			rec := rerun(`{"lint":true,"work_dir":` + quoteJSON(root) + `,"lint_files":["input.json"],"lint_linters":["json"]}`)
			Expect(rec.Code).To(Equal(http.StatusAccepted), rec.Body.String())
			Expect(uiServer.Snapshot().Metadata.SavedRun).To(Equal("run-fixture"))
			paths, err := snapshots.LatestRuns(dir)
			Expect(err).NotTo(HaveOccurred())
			Expect(paths).To(HaveLen(1))
			saved, err := snapshots.LoadRunFile(paths[0])
			Expect(err).NotTo(HaveOccurred())
			Expect(saved.Metadata.LintFiles).To(Equal([]string{file}))
			Expect(saved.Metadata.Args["linters"]).To(ConsistOf("json"))
			Expect(saved.Git.Root).To(Equal(root))
			Expect(saved.Git.Start).NotTo(BeNil())
			Expect(saved.Git.End).To(Equal(saved.Git.Start))
		})

		It("runs only the file it names", func() {
			rec := rerun(`{"fixture":` + quoteJSON(filepath.Join(dir, "two.fixture.yaml")) + `}`)
			Expect(rec.Code).To(Equal(http.StatusAccepted), rec.Body.String())
			Expect(uiServer.Snapshot().Metadata.SavedRun).NotTo(BeEmpty())
			Eventually(func() bool { return uiServer.Snapshot().Status.Running }).WithTimeout(2 * time.Minute).Should(BeFalse())
			Eventually(func() []string {
				var files []string
				var walk func([]parsers.Test)
				walk = func(tests []parsers.Test) {
					for _, test := range tests {
						if test.Framework == parsers.Fixture && test.File != "" && !slices.Contains(files, filepath.Base(test.File)) {
							files = append(files, filepath.Base(test.File))
						}
						walk(test.Children)
					}
				}
				walk(uiServer.Snapshot().Tests)
				return files
			}).WithTimeout(2 * time.Minute).Should(Equal([]string{"two.fixture.yaml"}))
		})
	})

	It("keeps a failed fixture run's UI answering /api/tests and /api/rerun until it is stopped", func() {
		workDir := GinkgoT().TempDir()
		path := filepath.Join(workDir, "failing.fixture.md")
		Expect(os.WriteFile(path, []byte("# Failing\n\n```bash\nexit 3\n```\n"), 0o600)).To(Succeed())
		_, runErr := testrunner.Run(testrunner.RunOptions{WorkDir: workDir, FixturesOnly: true, FixtureRunner: &fixtures.RunnerOptions{Paths: []string{path}, WorkDir: workDir}})
		Expect(runErr).To(HaveOccurred())

		server := testui.NewServer()
		// Without its own source the server counts task groups other specs left unfinished as running.
		server.SetTaskSource(func() []clickytask.TaskSnapshot { return nil })
		reran := false
		server.SetRerunFunc(func(testui.RerunRequest, *testui.RerunOutputBuffer) error { reran = true; return nil })
		served := httptest.NewServer(server.Handler())
		DeferCleanup(served.Close)
		held := false

		holdFailedRunUI(server, context.Background(), runErr, func() {
			held = true
			var snapshot testui.Snapshot
			response, err := served.Client().Get(served.URL + "/api/tests")
			Expect(err).ToNot(HaveOccurred())
			defer response.Body.Close()
			Expect(json.NewDecoder(response.Body).Decode(&snapshot)).To(Succeed())
			Expect(snapshot.Error).To(Equal(runErr.Error()))
			Expect(snapshot.Status.Running).To(BeFalse())
			rerun, err := served.Client().Post(served.URL+"/api/rerun", "application/json", strings.NewReader(`{}`))
			Expect(err).ToNot(HaveOccurred())
			Expect(rerun.Body.Close()).To(Succeed())
			Expect(rerun.StatusCode).To(Equal(http.StatusAccepted))
		})

		Expect(held).To(BeTrue())
		Expect(reran).To(BeTrue())
	})
})
