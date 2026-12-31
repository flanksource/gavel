package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeChild is a RunCommand standing in for `gavel test|lint --result-fd 4`:
// it records its spec, writes result (when set) zstd-compressed to fd 4, then
// keeps "serving its UI" until its context is cancelled.
type fakeChild struct {
	result   *testui.Snapshot
	exitCode int
	mu       sync.Mutex
	spec     CommandSpec
	failed   []byte // the --failed file's content while the child ran
	stopped  chan struct{}
}

func newFakeChild(result *testui.Snapshot, exitCode int) *fakeChild {
	return &fakeChild{result: result, exitCode: exitCode, stopped: make(chan struct{})}
}

func (c *fakeChild) run(ctx context.Context, spec CommandSpec) (int, error) {
	defer close(c.stopped)
	c.mu.Lock()
	c.spec = spec
	for _, arg := range spec.Args {
		if path, ok := strings.CutPrefix(arg, "--failed="); ok {
			c.failed, _ = os.ReadFile(path)
		}
	}
	c.mu.Unlock()
	if len(spec.ExtraFiles) != 2 {
		return 0, fmt.Errorf("want the UI listener and the result pipe, got %d extra files", len(spec.ExtraFiles))
	}
	var writeErr error
	if c.result != nil {
		data, err := json.Marshal(c.result)
		writeErr = errors.Join(err, snapshots.EncodeZstd(spec.ExtraFiles[1], data))
	}
	if err := errors.Join(writeErr, CloseFiles(spec.ExtraFiles)); err != nil || c.result == nil {
		return c.exitCode, err
	}
	<-ctx.Done()
	return c.exitCode, nil
}

func (c *fakeChild) recorded() (CommandSpec, []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.spec, c.failed
}

// stdioJob is a client of Serve over in-memory pipes, as `gavel __run-job
// --stdio` is driven over a runner's exec stdio.
type stdioJob struct {
	stdin  *io.PipeWriter
	events *json.Decoder
	exit   chan int
}

func serveJob(child *fakeChild, job Job, sourceDir string) stdioJob {
	return serveJobWith(Options{SourceDir: sourceDir, RunCommand: child.run}, job)
}

func serveJobWith(opts Options, job Job) stdioJob {
	stdinR, stdinW := io.Pipe()
	eventsR, eventsW := io.Pipe()
	s := stdioJob{stdin: stdinW, events: json.NewDecoder(eventsR), exit: make(chan int, 1)}
	opts.GavelPath, opts.Host, opts.Events, opts.Stderr = "/opt/gavel/bin/gavel", "127.0.0.1", eventsW, GinkgoWriter
	go func() {
		defer GinkgoRecover()
		s.exit <- Serve(context.Background(), stdinR, opts)
		Expect(eventsW.Close()).To(Succeed())
	}()
	line, err := json.Marshal(job)
	Expect(err).NotTo(HaveOccurred())
	go func() { _, _ = stdinW.Write(append(line, '\n')) }()
	return s
}

func (s stdioJob) next() Event {
	var event Event
	Expect(s.events.Decode(&event)).To(Succeed())
	return event
}

var _ = Describe("Serve", func() {
	canned := testui.Snapshot{Tests: []parsers.Test{{Name: "TestOffloaded", Package: "example.com/acme", Failed: true}}}

	It("runs the job in the source, delivers the result while the child runs and stops it on shutdown", func() {
		child := newFakeChild(&canned, 3)
		src := GinkgoT().TempDir()
		failed := []byte(`{"tests":[{"name":"TestAdd","failed":true}]}`)
		s := serveJob(child, Job{Protocol: ProtocolVersion, Kind: KindTest, Frameworks: []string{"go"}, Tags: []string{"integration"}, Timeout: "5m",
			Paths: []string{"pkg/sub"}, PassThrough: []string{"-run", "TestAdd"}, Focus: "TestA,dd", ExtraArgs: []string{"-race"}, Bench: ".",
			Failed: failed, Env: map[string]string{"NPM_TOKEN": "secret"}}, src)

		ui := s.next()
		Expect([]any{ui.Event, ui.Port > 0, len(ui.Token)}).To(Equal([]any{EventUI, true, 64}))
		result := s.next()
		Expect(result.Event).To(Equal(EventResult))
		snapshot, err := DecodeResult(result)
		Expect(err).NotTo(HaveOccurred())
		Expect(snapshot.Tests).To(Equal(canned.Tests))
		Expect(child.stopped).NotTo(BeClosed(), "the result arrives before the child is stopped")

		Expect(json.NewEncoder(s.stdin).Encode(Command{Cmd: CmdShutdown})).To(Succeed())
		Eventually(s.exit).Should(Receive(Equal(3)))
		spec, failedFile := child.recorded()
		Expect(spec.Dir).To(Equal(src))
		Expect(spec.Args).To(Equal([]string{"/opt/gavel/bin/gavel", "test",
			"--work-dir", src, "--no-remote",
			"--ui", "--ui-listener-fd", "3", "--result-fd", "4", "--no-progress", "--prepare",
			"--skip-hooks", "--framework=go", "--tags=integration", "--timeout=5m",
			"--focus=TestA,dd", "--extra-args=-race", "--bench=.", "--failed=" + filepath.Join(filepath.Dir(failedPath(spec.Args)), "failed.json"),
			"pkg/sub", "--", "-run", "TestAdd",
		}))
		Expect(failedFile).To(Equal(failed))
		Expect(spec.Env).To(ContainElements("NPM_TOKEN=secret", "GAVEL_UI_TOKEN="+ui.Token))
		Expect(filepath.Dir(failedPath(spec.Args))).NotTo(BeADirectory(), "the job directory is removed after the run")
	})

	It("stops the child when the client closes stdin after the result", func() {
		child := newFakeChild(&canned, 0)
		s := serveJob(child, Job{Protocol: ProtocolVersion, Kind: KindLint, Linters: []string{"golangci-lint"}}, GinkgoT().TempDir())
		Expect(s.next().Event).To(Equal(EventUI))
		Expect(s.next().Event).To(Equal(EventResult))
		Expect(s.stdin.Close()).To(Succeed())
		Eventually(s.exit).Should(Receive(Equal(0)))
		Expect(child.stopped).To(BeClosed())
	})

	DescribeTable("tells the child which lease it prepares for, whatever the runner itself inherited",
		func(leased, prepared bool) {
			dir := GinkgoT().TempDir()
			GinkgoT().Setenv("HOME", GinkgoT().TempDir())
			src, lease, source := filepath.Join(dir, "src"), "", ""
			Expect(os.Mkdir(src, 0o755)).To(Succeed())
			switch {
			case leased:
				lease, source = filepath.Join(dir, prepare.LeaseDirName), src
				Expect(os.Mkdir(lease, 0o755)).To(Succeed())
			case prepared:
				var err error
				lease, err = prepare.NewHomeLease()
				Expect(err).NotTo(HaveOccurred())
				source = src
			}
			child := newFakeChild(nil, 0)
			GinkgoT().Setenv(prepare.LeaseEnv, "/elsewhere")
			GinkgoT().Setenv(prepare.LeaseSourceEnv, "/elsewhere/src")
			s := serveJob(child, Job{Protocol: ProtocolVersion, Kind: KindTest, Prepared: prepared}, src)
			Expect(s.next().Event).To(Equal(EventUI))
			Expect(s.next().Event).To(Equal(EventError))
			spec, _ := child.recorded()
			got := map[string]string{}
			for _, entry := range spec.Env { // the last entry of a name wins
				name, value, _ := strings.Cut(entry, "=")
				got[name] = value
			}
			Expect([]string{got[prepare.LeaseEnv], got[prepare.LeaseSourceEnv]}).To(Equal([]string{lease, source}))
		},
		Entry("a leased worktree", true, false),
		Entry("a copy of a prepared workspace", false, true),
		Entry("any other workspace", false, false),
	)

	It("refuses a job whose workspace was not prepared as it says, rather than prepare again", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		s := serveJob(newFakeChild(nil, 0), Job{Protocol: ProtocolVersion, Kind: KindTest, Prepared: true}, GinkgoT().TempDir())
		event := s.next()
		Expect([]string{event.Event, event.Error}).To(ConsistOf(EventError, ContainSubstring("the job says its workspace is prepared")))
	})

	DescribeTable("ends a job that cannot deliver a result with an error event",
		func(child *fakeChild, job Job, wantExit int, want string) {
			s := serveJob(child, job, GinkgoT().TempDir())
			event := s.next()
			if event.Event == EventUI {
				event = s.next()
			}
			Expect([]string{event.Event, event.Error}).To(Equal([]string{EventError, want}))
			Eventually(s.exit).Should(Receive(Equal(wantExit)))
		},
		Entry("a child that exits without a result", newFakeChild(nil, 2), Job{Protocol: ProtocolVersion, Kind: KindTest, Frameworks: []string{"go"}},
			2, "gavel test exited 2 without a result"),
		Entry("a job of another protocol", newFakeChild(nil, 0), Job{Protocol: 3, Kind: KindTest},
			1, "the job speaks protocol 3 but this runner's gavel speaks protocol 4 — run: gavel remote update <runner>"),
		Entry("an environment only an https push carries", newFakeChild(nil, 0), Job{Protocol: ProtocolVersion, Kind: KindTest, EnvNames: []string{"NPM_TOKEN"}},
			1, "job lists envNames [NPM_TOKEN], which only an https push carries: send the values as env"),
	)

	DescribeTable("explains a job that ended without the client getting its result",
		func(delivery resultDelivery, want string) {
			Expect(delivery.failure(KindTest, 2)).To(MatchError(want))
		},
		Entry("the child wrote no result", resultDelivery{}, "gavel test exited 2 without a result"),
		Entry("the client went away before the result was sent", resultDelivery{produced: true, sendErr: io.EOF, clientGone: true},
			"gavel test exited 2; result not delivered: client gone"),
		Entry("sending the result failed", resultDelivery{produced: true, sendErr: errors.New("broken pipe")},
			"gavel test exited 2; result not delivered: broken pipe"),
	)
})

func failedPath(args []string) string {
	for _, arg := range args {
		if path, ok := strings.CutPrefix(arg, "--failed="); ok {
			return path
		}
	}
	Fail("no --failed argument")
	return ""
}
