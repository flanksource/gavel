package fixtures_test

import (
	"context"
	"encoding/json"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/processruntime"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == fixtures.WorkerCommand {
		wio, err := fixtures.WorkerProcessIO()
		if err == nil {
			err = fixtures.RunWorker(wio)
		}
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

var _ = Describe("Fixture runtime isolation", func() {
	It("refuses capped node execution without a worker executable", func() {
		memory := "1GiB"
		_, _, err := fixtures.RunNodes(context.Background(), nil, fixtures.RunOptions{ProcessRuntime: processruntime.Options{Mem: &memory}})
		Expect(err).To(MatchError(ContainSubstring("worker-capable executable")))
	})
	It("keeps node execution in process after explicit cap resets", func() {
		memory, timeout, cpu := "", "", 0.0
		_, snapshot, err := fixtures.RunNodes(context.Background(), nil, fixtures.RunOptions{ProcessRuntime: processruntime.Options{Mem: &memory, Timeout: &timeout, CPU: &cpu}})
		Expect(err).NotTo(HaveOccurred())
		Expect(snapshot).NotTo(BeNil())
	})
	It("preserves isolated node results, progress, and child environment", func() {
		dir := GinkgoT().TempDir()
		tree, err := fixtures.ParseMarkdownDocument("runtime", "| Name | Command | CEL |\n| --- | --- | --- |\n| environment | printenv GAVEL_RUNTIME_TEST | stdout == 'child\\n' |\n", dir, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		timeout := "20s"
		var progress []fixtures.ExecutionSnapshot
		ctx := fixtures.WithProgressSink(context.Background(), func(_ context.Context, snapshot fixtures.ExecutionSnapshot) error {
			progress = append(progress, snapshot)
			return nil
		})
		results, snapshot, err := fixtures.RunNodes(ctx, tree.Children, fixtures.RunOptions{WorkDir: dir, ExecutablePath: executable, ProcessRuntime: processruntime.Options{Timeout: &timeout, Env: map[string]string{"GAVEL_RUNTIME_TEST": "child"}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].IsOK()).To(BeTrue(), results[0].Error)
		Expect(results[0].Test.Name).To(Equal("environment"))
		Expect(snapshot).NotTo(BeNil())
		Expect(progress).NotTo(BeEmpty())
		Expect(os.Getenv("GAVEL_RUNTIME_TEST")).To(BeEmpty())
	})
	DescribeTable("gives a capped worker what started the run", func(events *fixtures.EventBatch, want error) {
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "events.fixture.yaml")
		Expect(os.WriteFile(path, []byte("kind: Fixture\non: {sources: [{id: hook, kind: webhook}]}\nsteps:\n  - {id: a, exec: \"echo {{ .batch.id }}\", cel: \"stdout.contains('b1') && events[0].json.n == 7\"}\n"), 0o600)).To(Succeed())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		timeout := "20s"
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir, ExecutablePath: executable, Events: events, ProcessRuntime: processruntime.Options{Timeout: &timeout}})
		Expect(err).NotTo(HaveOccurred())
		_, err = runner.Run()
		if want == nil {
			Expect(err).NotTo(HaveOccurred())
			return
		}
		Expect(err).To(MatchError(want))
	},
		Entry("its events", &fixtures.EventBatch{ID: "b1", Attempt: 1, Events: []fixtures.TriggerEvent{{ID: "1", Source: "hook", JSON: json.RawMessage(`{"n":7}`)}}}, nil),
		Entry("or that it needs some", nil, fixtures.ErrNeedsEvents),
	)
	It("terminates capped whole-file fixtures and returns a failure", func() {
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "runtime.md")
		Expect(os.WriteFile(path, []byte("| Name | Command |\n| --- | --- |\n| delayed | sleep 30 |\n"), 0o600)).To(Succeed())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		timeout := "300ms"
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir, ExecutablePath: executable, ProcessRuntime: processruntime.Options{Timeout: &timeout}})
		Expect(err).NotTo(HaveOccurred())
		_, err = runner.Run()
		Expect(err).To(MatchError(ContainSubstring("timed out")))
	})
	It("marks a build the run's deadline cut short timed out, and the fixtures it held back not run because of it", func() {
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "deadline.md")
		document := "---\nbuild: sleep 30; true\n---\n\n| Name | Command |\n| --- | --- |\n| first | true |\n| second | true |\n"
		Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		var last fixtures.ExecutionSnapshot
		timeout := "20s"
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir, ExecutablePath: executable, Context: ctx,
			ProcessRuntime: processruntime.Options{Timeout: &timeout},
			ProgressSink:   func(_ context.Context, snapshot fixtures.ExecutionSnapshot) error { last = snapshot; return nil }})
		Expect(err).NotTo(HaveOccurred())
		_, err = runner.Run()
		Expect(err).To(HaveOccurred())

		states := map[string][]string{}
		var walk func(node *fixtures.ExecutionNode)
		walk = func(node *fixtures.ExecutionNode) {
			switch {
			case node.Kind == fixtures.ExecutionKindBuild:
				states["build"] = append(states["build"], string(node.State))
			case node.Name == "first" || node.Name == "second":
				states[node.Name] = append(states[node.Name], string(node.State)+": "+node.Error)
			}
			for _, child := range node.Children {
				walk(child)
			}
		}
		walk(last.Root)
		notRun := string(fixtures.ExecutionCancelled) + ": not run: the run timed out during the fixture build"
		Expect(states).To(Equal(map[string][]string{
			"build":  {string(fixtures.ExecutionTimedOut)},
			"first":  {notRun},
			"second": {notRun},
		}))
	})

	It("preserves setup, build, and saved benchmark reports in a worker", func() {
		dir := GinkgoT().TempDir()
		path := filepath.Join(dir, "benchmark.md")
		document := "---\nsetup:\n  envVars:\n    - name: GAVEL_SETUP_TEST\n      value: setup\nbuild: printenv GAVEL_RUNTIME_TEST > build.env\n---\n\n| Name | Command | CEL |\n| --- | --- | --- |\n| build | cat build.env | stdout == 'child\\n' |\n| setup | printenv GAVEL_SETUP_TEST | stdout == 'setup\\n' |\n"
		Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		timeout := "20s"
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{path}, WorkDir: dir, ExecutablePath: executable, Benchmark: true, ProcessRuntime: processruntime.Options{Timeout: &timeout, Env: map[string]string{"GAVEL_RUNTIME_TEST": "child"}}})
		Expect(err).NotTo(HaveOccurred())
		tree, err := runner.Run()
		Expect(err).NotTo(HaveOccurred())
		Expect(tree.Stats.Passed).To(Equal(2))
		report := runner.BenchmarkReport()
		Expect(report).NotTo(BeNil())
		Expect(report.Path).To(BeAnExistingFile())
		Expect(report.Fixtures).To(HaveLen(2))
		Expect(report.Phases).To(ContainElement(HaveField("Kind", "cleanup")))
	})
})
