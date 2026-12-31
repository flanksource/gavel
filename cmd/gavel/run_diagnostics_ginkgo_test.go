package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/tracing"
	tracedprocess "github.com/flanksource/commons-db/tracing/process"
	"github.com/flanksource/commons-db/tracing/stacks"
	"github.com/flanksource/gavel/traces"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type fakeDiagnosticsTrace struct {
	stacks []stacks.CheckpointParams
	trees  int
	nodes  []tracedprocess.Node
	err    error
}

func (f *fakeDiagnosticsTrace) CheckpointStacks(_ context.Context, params stacks.CheckpointParams) error {
	f.stacks = append(f.stacks, params)
	return f.err
}

func (f *fakeDiagnosticsTrace) CheckpointTree(context.Context) error {
	f.trees++
	return nil
}

func (f *fakeDiagnosticsTrace) Nodes(context.Context) ([]tracedprocess.Node, error) {
	return f.nodes, nil
}

var _ = Describe("run diagnostics", func() {
	It("prints goroutines, active tasks, and the process tree its trace's records hold", func() {
		var output bytes.Buffer
		reporter := newRunDiagnosticsReporter(runDiagnosticsOptions{
			Output: &output,
			CaptureStack: func(w io.Writer) error {
				_, err := io.WriteString(w, "goroutine fake-stack\n")
				return err
			},
			CaptureTasks: func() []task.TaskSnapshot {
				return []task.TaskSnapshot{
					{Name: "test group", Type: "group", Status: string(task.StatusRunning)},
					{Name: "github.com/acme/pkg TestWidget", Type: "task", Status: string(task.StatusRunning)},
					{Name: "completed task", Type: "task", Status: string(task.StatusSuccess)},
				}
			},
			ProbeTimeout: 100 * time.Millisecond,
		})
		reporter.recordOn(&fakeDiagnosticsTrace{nodes: []tracedprocess.Node{
			{Key: "101@1", PID: 101, Command: "gavel test", Status: "running", IsRoot: true},
			{Key: "202@2", ParentKey: "101@1", PID: 202, PPID: 101, Command: "go test ./pkg", Status: "exited"},
		}})

		reporter.Capture("timeout")

		text := output.String()
		Expect(text).To(ContainSubstring("Gavel diagnostics: timeout"))
		Expect(text).To(ContainSubstring("goroutine fake-stack"))
		Expect(text).To(ContainSubstring("github.com/acme/pkg TestWidget"))
		Expect(text).NotTo(ContainSubstring("completed task"))
		Expect(text).To(ContainSubstring("  - pid=202 ppid=101 status=exited command=go test ./pkg"), "the child indented under its parent")
	})

	quietOptions := func(output io.Writer) runDiagnosticsOptions {
		return runDiagnosticsOptions{
			Output:       output,
			CaptureStack: func(io.Writer) error { return nil },
			CaptureTasks: func() []task.TaskSnapshot { return nil },
			ProbeTimeout: 100 * time.Millisecond,
		}
	}

	It("dumps gavel's goroutines into the run's stacks at each capture, tagged with its reason, and re-observes the tree", func() {
		var output bytes.Buffer
		reporter := newRunDiagnosticsReporter(quietOptions(&output))
		trace := &fakeDiagnosticsTrace{}
		reporter.recordOn(trace)

		reasons := []string{"periodic", "package-timeout:./pkg", "timeout"}
		for _, reason := range reasons {
			reporter.Capture(reason)
		}

		var want []stacks.CheckpointParams
		for _, reason := range reasons {
			want = append(want, stacks.CheckpointParams{PID: os.Getpid(), Transport: stacks.TransportInProcess, Reason: reason})
		}
		Expect(trace.stacks).To(Equal(want))
		Expect(trace.trees).To(Equal(len(reasons)))
		Expect(output.String()).To(ContainSubstring("checkpointed gavel's goroutines into the run's stacks"))
	})

	It("lands a watchdog checkpoint in the run's stacks store", func() {
		host, err := traces.Open(GinkgoT().TempDir(), traces.RunID(time.Now()))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(host.Close(context.Background())).To(Succeed()) })
		trace, err := host.StartProcessTrace(traces.ProcessTraceOptions{RootPID: os.Getpid()})
		Expect(err).NotTo(HaveOccurred())
		var output bytes.Buffer
		reporter := newRunDiagnosticsReporter(quietOptions(&output))
		reporter.recordOn(trace)

		reporter.Capture("periodic")

		var dumped []stacks.Stack
		Expect(tracing.ReadRecords(context.Background(), host.Runtime(), trace.Refs().Stacks, func(record stacks.Stack) error {
			dumped = append(dumped, record)
			return nil
		})).To(Succeed())
		Expect(dumped).To(ContainElement(And(
			HaveField("Reason", "periodic"), HaveField("Transport", stacks.TransportInProcess), HaveField("PID", os.Getpid()),
			HaveField("Frames", ContainElement(HaveField("Func", ContainSubstring("runDiagnosticsReporter")))),
		)))
		Expect(output.String()).To(ContainSubstring(fmt.Sprintf("- pid=%d", os.Getpid())), "the log's tree is the trace's records")
		Expect(trace.Stop(context.Background())).To(Succeed())
	})

	It("still logs, and says why nothing was checkpointed, without a process trace", func() {
		var output bytes.Buffer
		newRunDiagnosticsReporter(quietOptions(&output)).Capture("timeout")
		Expect(output.String()).To(And(
			ContainSubstring("Gavel diagnostics: timeout"),
			ContainSubstring("not checkpointed: the run has no process trace (it needs --ui or --diagnostics)"),
		))
	})

	It("reports a checkpoint that failed without failing the capture", func() {
		var output bytes.Buffer
		reporter := newRunDiagnosticsReporter(quietOptions(&output))
		reporter.recordOn(&fakeDiagnosticsTrace{err: errors.New("store closed")})
		reporter.Capture("periodic")
		Expect(output.String()).To(ContainSubstring("checkpoint failed: store closed"))
	})

	It("does not let a blocked task snapshot delay cancellation", func() {
		var output bytes.Buffer
		blocked := make(chan struct{})
		reporter := newRunDiagnosticsReporter(runDiagnosticsOptions{
			Output:       &output,
			CaptureStack: func(io.Writer) error { return nil },
			CaptureTasks: func() []task.TaskSnapshot {
				<-blocked
				return nil
			},
			ProbeTimeout: 20 * time.Millisecond,
		})

		started := time.Now()
		reporter.Capture("timeout")
		close(blocked)

		Expect(time.Since(started)).To(BeNumerically("<", 200*time.Millisecond))
		Expect(output.String()).To(ContainSubstring("task snapshot timed out"))
	})

	It("skips a periodic capture while the run is not stalled, but still captures the timeout", func() {
		var mu sync.Mutex
		var reasons []string
		ctx, cancel := newMonitoredStopContext(context.Background(), monitoredStopOptions{
			Timeout:  55 * time.Millisecond,
			Interval: 10 * time.Millisecond,
			Stalled:  func(time.Time) bool { return false },
			Report: func(reason string) {
				mu.Lock()
				defer mu.Unlock()
				reasons = append(reasons, reason)
			},
		})
		DeferCleanup(cancel)
		Eventually(ctx.Done(), time.Second).Should(BeClosed())
		mu.Lock()
		defer mu.Unlock()
		Expect(reasons).To(Equal([]string{"timeout"}))
	})

	It("counts a run stalled only after a whole window without task activity or a declared wait", func() {
		window := time.Hour
		started := time.Now()
		later := started.Add(2 * window)
		Expect(runStalled(stallCheck{Now: started, Started: started, Window: window})).To(BeFalse(), "a run younger than the window")
		Expect(runStalled(stallCheck{Now: later, Started: started, Window: window})).To(BeTrue(), "no task activity for over a window")

		done := task.ExpectWait("wait until service ready", later.Add(time.Minute))
		Expect(runStalled(stallCheck{Now: later, Started: started, Window: window})).To(BeFalse(), "a declared wait still before its deadline is expected idle time")
		Expect(runStalled(stallCheck{Now: later.Add(2 * time.Minute), Started: started, Window: window})).To(BeTrue(), "an overdue wait no longer excuses the silence")
		done()
		Expect(runStalled(stallCheck{Now: time.Now(), Started: started.Add(-2 * window), Window: window})).To(BeFalse(), "ending the wait just now was task activity")
	})

	It("reports periodically and once before cancelling at the deadline", func() {
		var mu sync.Mutex
		var reasons []string
		report := func(reason string) {
			mu.Lock()
			defer mu.Unlock()
			reasons = append(reasons, reason)
		}

		ctx, cancel := newMonitoredStopContext(context.Background(), monitoredStopOptions{
			Timeout:  55 * time.Millisecond,
			Interval: 20 * time.Millisecond,
			Report:   report,
		})
		DeferCleanup(cancel)

		Eventually(ctx.Done(), time.Second).Should(BeClosed())
		Expect(ctx.Err()).To(MatchError(context.DeadlineExceeded))

		mu.Lock()
		joined := strings.Join(reasons, ",")
		last := reasons[len(reasons)-1]
		mu.Unlock()
		Expect(joined).To(ContainSubstring("periodic"))
		Expect(last).To(Equal("timeout"))
	})
})

var _ = Describe("run diagnostics goroutines", func() {
	// parked is a dump of two goroutines parked on one first-party stack and
	// one ssh read loop parked in library code.
	const parked = `goroutine 20 [chan receive, 9 minutes]:
runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
	/usr/local/go/src/runtime/proc.go:435 +0xce
github.com/flanksource/gavel/remote/runner.runExecJob({0x1046c3000, 0xc000300000})
	/src/gavel/remote/runner/runjob.go:212 +0x45

goroutine 21 [chan receive, 9 minutes]:
runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
	/usr/local/go/src/runtime/proc.go:435 +0xce
github.com/flanksource/gavel/remote/runner.runExecJob({0x1046c3000, 0xc000300100})
	/src/gavel/remote/runner/runjob.go:212 +0x45

goroutine 30 [IO wait, 9 minutes]:
golang.org/x/crypto/ssh.(*handshakeTransport).readLoop(0xc000420000)
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:238 +0x38
`
	capture := func(reasons ...string) string {
		var output bytes.Buffer
		reporter := newRunDiagnosticsReporter(runDiagnosticsOptions{
			Output:       &output,
			CaptureStack: func(w io.Writer) error { _, err := io.WriteString(w, parked); return err },
			CaptureTasks: func() []task.TaskSnapshot { return nil },
			ProbeTimeout: 100 * time.Millisecond,
		})
		for _, reason := range reasons {
			reporter.Capture(reason)
		}
		return output.String()
	}

	It("prints each first-party stack once with its count and counts the library-only ones", func() {
		text := capture("timeout")
		Expect(text).To(ContainSubstring("goroutines: 3 in 2 stacks; 1 parked in library code (1 stack) not shown\n" +
			"  2× chan receive, 9 minutes\n" +
			"      github.com/flanksource/gavel/remote/runner.runExecJob  runner/runjob.go:212\n"))
		Expect(text).NotTo(ContainSubstring("readLoop"))
	})

	It("leaves out of a later capture the stacks the previous one showed with the same count", func() {
		text := capture("timeout", "package-timeout:./pkg")
		Expect(strings.Count(text, "runner.runExecJob")).To(Equal(1))
		Expect(text).To(MatchRegexp(`goroutines: 3 in 2 stacks; 1 parked in library code \(1 stack\) not shown; 1 stack unchanged since the timeout capture \S+ ago not shown\n`))
	})

	It("keeps every stack in the CI stream's latest capture, which replaces the one before it", func() {
		var log, full bytes.Buffer
		reporter := newRunDiagnosticsReporter(runDiagnosticsOptions{Output: &log})
		for _, reason := range []string{"timeout", "stalled"} {
			full.Reset()
			reporter.writeGoroutines(goroutineCapture{Dump: parked, Reason: reason, Log: &log, Full: &full})
		}
		Expect(strings.Count(log.String(), "runner.runExecJob")).To(Equal(1))
		Expect(full.String()).To(ContainSubstring("runner.runExecJob"))
	})

	It("collapses a parent's exited leaf processes by executable, keeping live ones and a lone exited one", func() {
		var output bytes.Buffer
		printDiagnosticsProcesses(&output, []tracedprocess.Node{
			{Key: "1@1", PID: 1, Command: "gavel test", Status: "running", IsRoot: true},
			{Key: "2@1", ParentKey: "1@1", PID: 2, PPID: 1, Command: "/go/pkg/tool/compile -o a.a", Status: "exited"},
			{Key: "3@1", ParentKey: "1@1", PID: 3, PPID: 1, Command: "/go/pkg/tool/compile -o b.a", Status: "exited"},
			{Key: "4@1", ParentKey: "1@1", PID: 4, PPID: 1, Command: "go test ./pkg", Status: "sleeping"},
			{Key: "5@1", ParentKey: "1@1", PID: 5, PPID: 1, Command: "/go/pkg/tool/link -o pkg.test", Status: "exited"},
		}, nil)
		Expect(output.String()).To(Equal("-- process tree --\n" +
			"- pid=1 ppid=0 status=running command=gavel test\n" +
			"  - pid=4 ppid=1 status=sleeping command=go test ./pkg\n" +
			"  - 2× status=exited command=/go/pkg/tool/compile …\n" +
			"  - pid=5 ppid=1 status=exited command=/go/pkg/tool/link -o pkg.test\n"))
	})
})

var _ = Describe("runTimeoutError", func() {
	timeout := 2*time.Minute + 28*time.Second
	cause := errors.New("failed to execute fixtures: build failed, skipping all fixtures: build command failed: context deadline exceeded")

	It("heads a run that hit --timeout with the timeout, keeping the subsystem's error underneath", func() {
		ctx, cancel := newMonitoredStopContext(context.Background(), monitoredStopOptions{Timeout: time.Millisecond})
		defer cancel()
		<-ctx.Done()
		err := runTimeoutError(ctx, runLimit{Timeout: timeout}, cause)
		Expect(err).To(MatchError("timed out after 2m28s (--timeout)"))
		Expect(errors.Is(err, cause)).To(BeTrue())
		err = runTimeoutError(ctx, runLimit{Timeout: timeout, Waited: "2m1s of it waiting for a free slot on builder"}, cause)
		Expect(err).To(MatchError("timed out after 2m28s (--timeout), 2m1s of it waiting for a free slot on builder"))
	})

	It("leaves an error alone when the run was stopped rather than timed out", func() {
		ctx, cancel := newMonitoredStopContext(context.Background(), monitoredStopOptions{})
		cancel()
		Expect(runTimeoutError(ctx, runLimit{Timeout: timeout}, cause)).To(BeIdenticalTo(cause))
	})

	It("leaves an error alone while the run is still within its deadline", func() {
		ctx, cancel := newMonitoredStopContext(context.Background(), monitoredStopOptions{Timeout: time.Hour})
		defer cancel()
		Expect(runTimeoutError(ctx, runLimit{Timeout: timeout}, cause)).To(BeIdenticalTo(cause))
	})
})
