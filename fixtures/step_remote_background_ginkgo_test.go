package fixtures

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// watchKind is a background kind that streams a line as it starts, reports
// ready to a wait, and records on the worker's side whether it is running.
type watchKind struct{ running, stopped *atomic.Bool }

func (watchKind) Name() string            { return "remote_watch" }
func (watchKind) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (watchKind) Execute(context.Context, *StepContext) (StepOutcome, error) {
	return StepOutcome{}, fmt.Errorf("watch steps only run in the background")
}

func (k watchKind) Start(_ context.Context, step *StepContext) (BackgroundHandle, error) {
	fmt.Fprintln(step.Stdout(), "watching")
	k.running.Store(true)
	return handleFunc(func(context.Context) FixtureResult {
		k.running.Store(false)
		k.stopped.Store(true)
		return FixtureResult{Status: task.StatusPASS, Stdout: "watched"}
	}), nil
}

func (watchKind) Observe(context.Context, *StepContext, any) (map[string]any, error) {
	return map[string]any{"ready": true}, nil
}

// printKind writes a line to each stream and passes.
type printKind struct{}

func (printKind) Name() string            { return "remote_print" }
func (printKind) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (printKind) Execute(_ context.Context, step *StepContext) (StepOutcome, error) {
	fmt.Fprintln(step.Stdout(), "out-line")
	fmt.Fprintln(step.Stderr(), "err-line")
	return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, nil
}

// dyingRunner runs the worker like inProcessRunner, but its process dies
// right after the worker reported its background step started.
type dyingRunner struct{ *inProcessRunner }

func (t dyingRunner) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	events, output := io.Pipe()
	go func() { _ = RunWorker(WorkerIO{Input: req.Stdin, Output: output, Stdio: true}) }()
	lines := bufio.NewScanner(events)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		fmt.Fprintln(req.Stdout, lines.Text())
		if strings.Contains(lines.Text(), `"kind":"started"`) {
			break
		}
	}
	_ = events.CloseWithError(errors.New("runner process killed"))
	fmt.Fprintln(req.Stderr, "killed")
	return 137, nil
}

// lockedBuffer is a live output stream a test reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

var _ = Describe("remote background and streamed steps", func() {
	var (
		localRoot        string
		runner           *inProcessRunner
		scope            *StepScope
		opts             RunOptions
		running, stopped *atomic.Bool
	)

	BeforeEach(func() {
		running, stopped = &atomic.Bool{}, &atomic.Bool{}
		DeferCleanup(DefaultKinds.Replace(watchKind{running: running, stopped: stopped}))
		DeferCleanup(DefaultKinds.Replace(printKind{}))
		localRoot = GinkgoT().TempDir()
		runner = &inProcessRunner{name: "linux", root: GinkgoT().TempDir()}
		scope = NewStepScope(nil)
		DeferCleanup(func() { _, _ = scope.Teardown(context.Background()) })
		evaluator, err := NewCELEvaluator()
		Expect(err).NotTo(HaveOccurred())
		opts = RunOptions{WorkDir: localRoot, Scope: scope, Runners: runnerSet{"linux": runner}, Evaluator: evaluator}
	})

	remote := func(kind, id string, background bool) FixtureTest {
		spec := &StepSpec{ID: id, Kind: kind, RunsOn: "linux", Background: background}
		if background {
			spec.Wait = &WaitPolicy{Until: "ready == true"}
		}
		return FixtureTest{Name: id, SourceDir: localRoot, Step: spec}
	}

	It("starts a remote background step after its wait, keeps it running for later local steps and lands its verdict at teardown", func() {
		live := &lockedBuffer{}
		started := runStep(withFixtureOutput(context.Background(), live), remote("remote_watch", "watch", true), opts)

		Expect(started.Status).To(Equal(task.StatusPASS), started.Error)
		Expect(started.Metadata).To(HaveKeyWithValue("background", true))
		Expect(started.Metadata["wait"]).To(HaveKeyWithValue("outcome", string(WaitSatisfied)))
		Expect(live.String()).To(Equal("watching\n"))

		useKind(fakeKind{name: "later", execute: func(context.Context, *StepContext) (StepOutcome, error) {
			if !running.Load() {
				return StepOutcome{}, fmt.Errorf("the remote background step is not running")
			}
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}}, nil
		}})
		later := runStep(context.Background(), FixtureTest{Name: "later", Step: &StepSpec{ID: "later", Kind: "later"}}, opts)
		Expect(later.Status).To(Equal(task.StatusPASS), later.Error)

		verdicts, err := scope.Teardown(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(stopped.Load()).To(BeTrue())
		Expect(verdicts).To(HaveLen(1))
		Expect(verdicts[0].Status).To(Equal(task.StatusPASS), verdicts[0].Error)
		Expect(verdicts[0].Stdout).To(Equal("watched"))
		report := verdicts[0].Metadata["runsOn"].(RunsOnReport)
		Expect([]string{report.Runner, report.Syncer}).To(Equal([]string{"linux", "inprocess"}))
		Expect(report.Phases).To(ContainElement(HaveField("Name", "Stopping background worker")))
		Expect(report.Phases).To(ContainElement(HaveField("Name", "Waiting for completion")))
		Expect(runner.calls).To(Equal([]string{"up:" + localRoot, "exec:" + runner.root, "down:" + localRoot}))
	})

	It("publishes teardown phases after the background start has completed", func() {
		test := remote("remote_watch", "watch", true)
		var phases []string
		ctx := WithProgressSink(context.Background(), func(_ context.Context, snapshot ExecutionSnapshot) error {
			node := snapshot.Root.Children[0]
			if node.Result != nil {
				phases = append(phases, node.Result.Metadata["runsOn"].(RunsOnReport).Phase)
			}
			return nil
		})
		opts.Scope = nil
		_, snapshot, err := RunNodes(ctx, []*FixtureNode{{Name: test.Name, Type: TestNode, Test: &test}}, opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(phases).To(ContainElements("Stopping background worker", "Downloading results"))
		Expect(snapshot.Root.Children[0].Result.Metadata["runsOn"].(RunsOnReport).Phase).To(BeEmpty())
	})

	It("fails the background verdict of a remote worker that died before teardown", func() {
		opts.Runners = runnerSet{"linux": dyingRunner{runner}}
		started := runStep(context.Background(), remote("remote_watch", "watch", true), opts)
		Expect(started.Status).To(Equal(task.StatusPASS), started.Error)
		Expect(scope.background).To(HaveLen(1))
		worker := scope.background[0].handle.(stampedBackground).handle.(remoteBackground)
		Eventually(worker.session.done).Should(BeClosed())

		verdicts, err := scope.Teardown(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(verdicts).To(HaveLen(1))
		Expect(verdicts[0].Status).To(Equal(task.StatusERR))
		Expect(verdicts[0].Error).To(ContainSubstring("exited before teardown stopped its background step"))
		Expect(verdicts[0].Error).To(ContainSubstring("exited 137: killed"))
	})

	It("stops the remote background step when a cancelled run tears down", func() {
		ctx, cancel := context.WithCancel(context.Background())
		started := runStep(ctx, remote("remote_watch", "watch", true), opts)
		Expect(started.Status).To(Equal(task.StatusPASS), started.Error)
		cancel()

		results := teardownResults(ctx, scope)
		Expect(stopped.Load()).To(BeTrue())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
	})

	It("streams a remote step's output to its live view once, and keeps its result's output whole", func() {
		live := &lockedBuffer{}
		result := runStep(withFixtureOutput(context.Background(), live), remote("remote_print", "print", false), opts)

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Stdout).To(Equal("out-line\n"))
		Expect(result.Stderr).To(Equal("err-line\n"))
		Expect(live.String()).To(Equal("out-line\nerr-line\n"))
	})
})
