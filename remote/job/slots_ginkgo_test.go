package job

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// runningChild is a RunCommand that has no result yet: it runs until it is stopped.
type runningChild struct {
	started chan CommandSpec
	stopped chan struct{}
}

func newRunningChild() *runningChild {
	return &runningChild{started: make(chan CommandSpec, 1), stopped: make(chan struct{})}
}

func (c *runningChild) run(ctx context.Context, spec CommandSpec) (int, error) {
	c.started <- spec
	<-ctx.Done()
	close(c.stopped)
	return 143, CloseFiles(spec.ExtraFiles)
}

var _ = Describe("a job whose client goes away", func() {
	testJob := Job{Protocol: ProtocolVersion, Kind: KindTest, Frameworks: []string{"go"}}

	DescribeTable("stops the child before it has a result",
		func(leave func(*io.PipeWriter) error, want string) {
			child := newRunningChild()
			s := serveJobWith(Options{SourceDir: GinkgoT().TempDir(), RunCommand: child.run}, testJob)
			Expect(s.next().Event).To(Equal(EventUI))
			Eventually(child.started).Should(Receive())
			Consistently(child.stopped, "200ms").ShouldNot(BeClosed(), "an open stdin keeps the job running")

			Expect(leave(s.stdin)).To(Succeed())
			Eventually(child.stopped).Should(BeClosed())
			Expect(s.next()).To(Equal(Event{Event: EventError, Error: "gavel test exited 143 without a result: " + want}))
			Eventually(s.exit).Should(Receive(Equal(143)))
		},
		Entry("closed stdin", (*io.PipeWriter).Close, "client gone"),
		Entry("a broken stdin", func(w *io.PipeWriter) error { return w.CloseWithError(errors.New("connection reset")) },
			"read the client's commands: connection reset"),
		Entry("an early shutdown", func(w *io.PipeWriter) error { return json.NewEncoder(w).Encode(Command{Cmd: CmdShutdown}) },
			"the client sent shutdown"),
	)
})

var _ = Describe("a job with pushed slots", func() {
	var cache, source string
	BeforeEach(func() {
		cache, source = GinkgoT().TempDir(), GinkgoT().TempDir()
		GinkgoT().Setenv(slots.HeldEnv, "")
	})

	pushed := func(count int) Job { return Job{Protocol: ProtocolVersion, Kind: KindTest, Slots: count} }
	take := func(ctx context.Context, request slots.Request) (*slots.Lease, error) {
		request.CacheDir = cache
		return slots.TryAcquire(ctx, request)
	}
	runner := func(global int, run func(context.Context, CommandSpec) (int, error)) Options {
		return Options{SourceDir: source, RunCommand: run, AcquireSlots: take,
			SlotLimits: func() (slots.Limits, error) { return slots.Limits{Global: global}, nil }}
	}
	free := func(global int) int {
		found, err := slots.Available(context.Background(), slots.Request{Limits: slots.Limits{Global: global}, CacheDir: cache})
		Expect(err).NotTo(HaveOccurred())
		return found.Free
	}

	It("answers busy and starts nothing when no slot is free", func() {
		blocker, err := take(context.Background(), slots.Request{Limits: slots.Limits{Global: 2}, Count: 2})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(blocker.Close)
		child := newRunningChild()
		s := serveJobWith(runner(2, child.run), pushed(1))
		Expect(s.next()).To(Equal(Event{Event: EventBusy}))
		Eventually(s.exit).Should(Receive(Equal(0)))
		Expect(s.events.Decode(&Event{})).To(MatchError(io.EOF), "busy is the only event")
		Expect(child.started).NotTo(Receive())
	})

	It("runs the child on the slots it was granted and frees them when the client goes away", func() {
		child := newRunningChild()
		s := serveJobWith(runner(3, child.run), pushed(2))
		Expect(s.next().Event).To(Equal(EventUI))
		var spec CommandSpec
		Eventually(child.started).Should(Receive(&spec))
		Expect(spec.Env).To(ContainElements("GAVEL_SLOT_HELD=1", "GAVEL_SLOT_COUNT=2"))
		Expect(free(3)).To(Equal(1), "held while the child runs")
		Expect(s.stdin.Close()).To(Succeed())
		Expect(s.next().Event).To(Equal(EventError))
		Eventually(s.exit).Should(Receive(Equal(143)))
		Expect(free(3)).To(Equal(3))
	})

	DescribeTable("frees the slots when the child ends", func(result *testui.Snapshot, code int, last string) {
		child := newFakeChild(result, code)
		s := serveJobWith(runner(1, child.run), pushed(4))
		Expect(s.next().Event).To(Equal(EventUI))
		Expect(s.next().Event).To(Equal(last))
		if last == EventResult {
			Expect(free(1)).To(BeZero(), "the child still serves its UI")
			Expect(json.NewEncoder(s.stdin).Encode(Command{Cmd: CmdShutdown})).To(Succeed())
		}
		Eventually(s.exit).Should(Receive(Equal(code)))
		Expect(free(1)).To(Equal(1))
	},
		Entry("with a result", &testui.Snapshot{Tests: []parsers.Test{{Name: "TestPushed", Passed: true}}}, 0, EventResult),
		Entry("without one", nil, 2, EventError),
	)

	It("caps a runner without configured slots at its CPUs", func() {
		cpus, err := slots.EffectiveCPUs()
		Expect(err).NotTo(HaveOccurred())
		child := newRunningChild()
		s := serveJobWith(runner(0, child.run), pushed(cpus+5))
		Expect(s.next().Event).To(Equal(EventUI))
		Eventually(child.started).Should(Receive())
		second := serveJobWith(runner(0, child.run), pushed(1))
		Expect(second.next()).To(Equal(Event{Event: EventBusy}))
		Eventually(second.exit).Should(Receive(Equal(0)))
		Expect(s.stdin.Close()).To(Succeed())
		Expect(s.next().Event).To(Equal(EventError))
		Eventually(s.exit).Should(Receive())
	})

	It("takes the slots a builder admitted a prepared job with, whose sandbox hides the limits", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", home)
		_, err := prepare.NewHomeLease()
		Expect(err).NotTo(HaveOccurred())
		child, job := newRunningChild(), pushed(6)
		job.Prepared = true
		s := serveJobWith(Options{SourceDir: source, RunCommand: child.run, SlotLimits: func() (slots.Limits, error) {
			return slots.Limits{}, errors.New("no cgroup v2 mount for /")
		}}, job)
		Expect(s.next()).To(HaveField("Event", EventUI))
		var spec CommandSpec
		Eventually(child.started).Should(Receive(&spec))
		Expect(spec.Env).To(ContainElements("GAVEL_SLOT_HELD=1", "GAVEL_SLOT_COUNT=6"))
		Expect(s.stdin.Close()).To(Succeed())
		Expect(s.next().Event).To(Equal(EventError))
		Eventually(s.exit).Should(Receive())
	})

	It("refuses the job when the runner's limits cannot be read", func() {
		opts := runner(1, newRunningChild().run)
		opts.SlotLimits = func() (slots.Limits, error) { return slots.Limits{}, errors.New("bad .gavel.yaml") }
		s := serveJobWith(opts, pushed(1))
		Expect(s.next()).To(Equal(Event{Event: EventError, Error: "slot limits: bad .gavel.yaml"}))
		Eventually(s.exit).Should(Receive(Equal(1)))
	})
})
