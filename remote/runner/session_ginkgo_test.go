package runner

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runnerapi"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// scriptedRunner is a runner whose __run-job is exec.
type scriptedRunner struct {
	jobRunner
	exec func(ctx context.Context, req runnerapi.ExecRequest) (int, error)
}

func (r *scriptedRunner) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	return r.exec(ctx, req)
}

// scriptedSession is a synced session whose jobs are exec, holding lease.
func scriptedSession(lease *workspaceLease, exec func(ctx context.Context, req runnerapi.ExecRequest) (int, error)) *Session {
	r := &scriptedRunner{exec: exec}
	return &Session{name: "builder", runner: r, workspace: r, lease: lease}
}

// answer is a job that prints events, then ends with code and err.
func answer(events string, code int, err error) func(context.Context, runnerapi.ExecRequest) (int, error) {
	return func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
		if _, err := io.WriteString(req.Stdout, events); err != nil {
			return 0, err
		}
		return code, err
	}
}

func runScripted(ctx context.Context, s *Session) error {
	_, _, err := s.Run(ctx, job.Job{Kind: job.KindTest}, RunJobOptions{Stderr: GinkgoWriter})
	return err
}

// hangingListener accepts connections and never answers on them.
func hangingListener() net.Listener {
	GinkgoHelper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			defer conn.Close() // with the listener
		}
	}()
	return ln
}

var _ = Describe("a session's failures", func() {
	ctx := context.Background()
	openAt := func(edit func(*sshServe) string) func() error {
		return func() error {
			s := newSSHServe()
			root := edit(&s)
			_, err := OpenSession(ctx, s.resolver(root, sshTestVersion), "builder", SessionOptions{Source: JobSource{Root: root}})
			return err
		}
	}

	DescribeTable("are a loss with its stage only when the runner or the connection went away",
		func(fail func() error, stage, message string) {
			err := fail()
			Expect(err).To(MatchError(ContainSubstring(message)))
			var loss *router.LostError
			if stage == "" {
				Expect(errors.As(err, &loss)).To(BeFalse(), "%v", err)
				return
			}
			Expect(errors.As(err, &loss)).To(BeTrue(), "%v", err)
			Expect([]string{loss.Target, loss.Stage}).To(Equal([]string{"builder", stage}))
		},
		Entry("nothing listens", openAt(func(s *sshServe) string {
			ln := hangingListener()
			Expect(ln.Close()).To(Succeed())
			s.runner.SSH.URL = "ssh://" + ln.Addr().String() + "/acme"
			return localRepo()
		}), StageConnect, "connection refused"),
		Entry("the runner refuses the key", openAt(func(s *sshServe) string {
			s.runner.SSH.Identity = newSSHServe().runner.SSH.Identity
			return localRepo()
		}), StageConnect, remote.ErrNotAuthorized.Error()),
		Entry("the identity is unreadable", openAt(func(s *sshServe) string {
			s.runner.SSH.Identity += ".missing"
			return localRepo()
		}), "", "read identity"),
		Entry("the push fails", openAt(func(s *sshServe) string {
			Expect(os.WriteFile(filepath.Join(s.repoDir, "acme.git"), nil, 0o600)).To(Succeed())
			return localRepo()
		}), StageSync, "git push"),
		Entry("there is no commit to snapshot", openAt(func(*sshServe) string {
			dir := GinkgoT().TempDir()
			Expect(exec.Command("git", "init", "-q", dir).Run()).To(Succeed())
			return dir
		}), "", "needs a commit on HEAD"),
		Entry("the exec fails with a job on it", func() error {
			return runScripted(ctx, scriptedSession(nil, answer("", 0, errors.New("broken pipe"))))
		}, StageRun, "broken pipe"),
		Entry("the events break off", func() error {
			return runScripted(ctx, scriptedSession(nil, answer(`{"event":"res`, 137, nil)))
		}, StageRun, "unexpected EOF"),
		Entry("the events are of another protocol", func() error {
			return runScripted(ctx, scriptedSession(nil, answer(`{"event":"later"}`+"\n", 0, nil)))
		}, StageRun, `unknown __run-job event "later"`),
		Entry("the lease ends with a job on it", func() error {
			lease := &workspaceLease{exited: make(chan struct{}), err: errors.New("terminated")}
			return runScripted(ctx, scriptedSession(lease, func(ctx context.Context, _ runnerapi.ExecRequest) (int, error) {
				close(lease.exited)
				<-ctx.Done()
				return 0, context.Cause(ctx)
			}))
		}, StageRun, "the lease of its workspace ended: terminated"),
		Entry("the container dies: the job vanishes first, its lease follows", func() error {
			lease := &workspaceLease{exited: make(chan struct{})}
			time.AfterFunc(100*time.Millisecond, func() { close(lease.exited) })
			return runScripted(ctx, scriptedSession(lease, answer("", 137, nil)))
		}, StageRun, "the lease of its workspace ended"),
		Entry("the runner reports an error", func() error {
			return runScripted(ctx, scriptedSession(nil, answer(`{"event":"error","error":"gavel test exited 2 without a result"}`+"\n", 2, nil)))
		}, "", "runner builder: gavel test exited 2 without a result"),
		Entry("the job exits without a result", func() error {
			return runScripted(ctx, scriptedSession(&workspaceLease{exited: make(chan struct{})}, answer("", 1, nil)))
		}, "", "__run-job exited 1 without a result"),
		Entry("the result cannot be handled here", func() error {
			r := &jobRunner{}
			s := &Session{name: "builder", runner: r, workspace: r}
			_, _, err := s.Run(ctx, job.Job{Kind: job.KindTest}, RunJobOptions{Stderr: GinkgoWriter, OnResult: func(*testui.Snapshot) error { return errors.New("disk full") }})
			return err
		}, "", "handle result: disk full"),
		Entry("the job is invalid", func() error {
			_, _, err := scriptedSession(nil, nil).Run(ctx, job.Job{Kind: "bake"}, RunJobOptions{Stderr: GinkgoWriter})
			return err
		}, "", `job kind "bake"`),
	)

	It("are job.ErrBusy when the runner turns the job away", func() {
		err := runScripted(ctx, scriptedSession(nil, answer(`{"event":"busy"}`+"\n", 0, nil)))
		Expect(err).To(MatchError(job.ErrBusy))
	})

	It("are ctx's error, not a loss, when the caller cancels", func() {
		cancelled, cancel := context.WithCancel(ctx)
		err := runScripted(cancelled, scriptedSession(nil, func(ctx context.Context, _ runnerapi.ExecRequest) (int, error) {
			cancel()
			<-ctx.Done()
			return 0, errors.New("signal: killed")
		}))
		Expect(err).To(MatchError(context.Canceled))
		var loss *router.LostError
		Expect(errors.As(err, &loss)).To(BeFalse())
	})

	It("follow ctx while the runner negotiates, or answers for its load", func() {
		s := newSSHServe()
		s.runner.SSH.URL = "ssh://" + hangingListener().Addr().String() + "/acme"
		short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()
		started := time.Now()
		_, err := Connect(short, s.resolver(localRepo(), sshTestVersion), "builder")
		Expect(err).To(MatchError(context.DeadlineExceeded))

		stuck := make(chan struct{})
		DeferCleanup(func() { close(stuck) })
		r := containerGitRemote(GinkgoT().TempDir())
		r.transport.Exec = execFunc(func(context.Context, runnerapi.ExecRequest) (int, error) { <-stuck; return 0, nil })
		short, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()
		_, err = r.Load(short)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(time.Since(started)).To(BeNumerically("<", 5*time.Second))
	})

	It("do not wait for a job that exits before it reads its stdin", func() {
		s := scriptedSession(nil, func(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
			req.Argv = []string{"sh", "-c", "exit 3"}
			return localExec{}.Exec(ctx, req)
		})
		failed := make(chan error, 1)
		go func() { failed <- runScripted(ctx, s) }()
		Eventually(failed).WithTimeout(10 * time.Second).Should(Receive(MatchError(ContainSubstring("exited 3 without a result"))))
	})
})

// syncingRunner is a runner whose Job is job, counting the connection's Close.
type syncingRunner struct {
	jobRunner
	job    func(ctx context.Context) (runnerapi.Runner, func(context.Context) error, error)
	closes atomic.Int32
}

func (r *syncingRunner) Job(ctx context.Context, _ JobSource) (runnerapi.Runner, func(context.Context) error, error) {
	return r.job(ctx)
}

func (r *syncingRunner) Close() error { r.closes.Add(1); return nil }

var _ = Describe("closing a session", func() {
	ctx := context.Background()
	var r *syncingRunner
	var s *Session
	var syncing chan struct{}
	var synced chan error
	var released atomic.Int32
	// syncUntil starts a Sync that takes its lease, once ctx or until has ended.
	syncUntil := func(until <-chan struct{}) {
		GinkgoHelper()
		r.job = func(ctx context.Context) (runnerapi.Runner, func(context.Context) error, error) {
			close(syncing)
			select {
			case <-ctx.Done():
			case <-until:
			}
			return r, func(context.Context) error { released.Add(1); return nil }, nil
		}
		go func() { synced <- s.Sync(ctx, JobSource{Root: "/work/app"}) }()
		Eventually(syncing).Should(BeClosed())
	}

	BeforeEach(func() {
		r = &syncingRunner{}
		s = &Session{name: "builder", runner: r}
		syncing, synced = make(chan struct{}), make(chan error, 1)
		released.Store(0)
	})

	It("cancels a sync in flight, releases what it took and refuses another", func() {
		syncUntil(nil)
		Expect(s.Close(ctx)).To(Succeed())
		Expect([]int32{released.Load(), r.closes.Load()}).To(Equal([]int32{1, 1}))
		Expect(<-synced).To(MatchError(errSessionClosed))

		Expect(s.Sync(ctx, JobSource{})).To(MatchError(errSessionClosed))
		Expect(runScripted(ctx, s)).To(MatchError(errSessionClosed))
		Expect(s.Close(ctx)).To(Succeed())
		Expect([]int32{released.Load(), r.closes.Load()}).To(Equal([]int32{1, 1}))
	})

	It("waits for a sync that does not stop only until its deadline, and still has its lease released", func() {
		stuck := make(chan struct{})
		r.job = func(context.Context) (runnerapi.Runner, func(context.Context) error, error) {
			close(syncing)
			<-stuck
			return r, func(context.Context) error { released.Add(1); return nil }, nil
		}
		go func() { synced <- s.Sync(ctx, JobSource{}) }()
		Eventually(syncing).Should(BeClosed())
		short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		started := time.Now()
		Expect(s.Close(short)).To(MatchError(context.DeadlineExceeded))
		Expect(time.Since(started)).To(BeNumerically("<", 5*time.Second))
		Expect([]int32{released.Load(), r.closes.Load()}).To(Equal([]int32{0, 1}))

		close(stuck)
		Expect(<-synced).To(MatchError(errSessionClosed))
		Expect(released.Load()).To(Equal(int32(1)))
	})

	It("releases a finished sync's workspace though its context was cancelled", func() {
		done := make(chan struct{})
		close(done)
		syncUntil(done)
		Expect(<-synced).To(Succeed())
		Expect(s.Sync(ctx, JobSource{})).To(MatchError(ContainSubstring("synced already")))
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		Expect(s.Close(cancelled)).To(Succeed())
		Expect(released.Load()).To(Equal(int32(1)))
	})
})

var _ = Describe("a workspace lease", func() {
	hung := func(stopped chan struct{}) *workspaceLease {
		GinkgoHelper()
		_, stdin, err := os.Pipe()
		Expect(err).NotTo(HaveOccurred())
		return &workspaceLease{runner: "linux", stdin: stdin, stop: func() { close(stopped) }, exited: make(chan struct{})}
	}

	It("that does not end is stopped at the caller's deadline", func() {
		stopped := make(chan struct{})
		short, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		started := time.Now()
		Expect(hung(stopped).release(short)).To(MatchError(context.DeadlineExceeded))
		Expect(time.Since(started)).To(BeNumerically("<", 5*time.Second))
		Expect(stopped).To(BeClosed())
	})

	It("gets the time to end though the caller was cancelled", func() {
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		lease := hung(make(chan struct{}))
		time.AfterFunc(50*time.Millisecond, func() { close(lease.exited) })
		Expect(lease.release(cancelled)).To(Succeed())
	})
})

var _ = Describe("a runner's load", func() {
	ctx := context.Background()

	It("is read from a container's own gavel without its CPU sample", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", home)
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots:\n  global: 4\n"), 0o600)).To(Succeed())
		GinkgoT().Setenv("GAVEL_SLOT_HELD", "")
		load, err := containerGitRemote(filepath.Join(GinkgoT().TempDir(), "unsynced")).Load(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{load.Slots.Limit, load.Slots.Free, load.CPUPercent, load.UsageError}).To(Equal([]any{4, 4, (*float64)(nil), ""}))
	})

	DescribeTable("is a loss when the runner cannot tell it", func(reply, stderr string, code int, want string) {
		r := containerGitRemote(GinkgoT().TempDir())
		r.transport.Exec = execFunc(func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
			_, err := io.WriteString(req.Stdout, reply)
			_, stderrErr := io.WriteString(req.Stderr, stderr)
			return code, errors.Join(err, stderrErr)
		})
		resolver := loadResolver{r}
		s, err := Connect(ctx, resolver, "linux")
		Expect(err).NotTo(HaveOccurred())
		_, err = s.Load(ctx)
		var loss *router.LostError
		Expect(errors.As(err, &loss)).To(BeTrue(), "%v", err)
		Expect(loss.Stage).To(Equal(StageConnect))
		Expect(err).To(MatchError(ContainSubstring(want)))
	},
		Entry("a gavel that predates status --slots", "", `gavel __workspace: flag "--slots" needs a value or is unknown (want --base, --main)`, 1, "too old to report them: run gavel remote update linux"),
		Entry("limits it cannot read", `{"os":"linux","slotsError":"parse ~/.gavel.yaml"}`, "", 0, "could not count them: parse ~/.gavel.yaml"),
	)
})

// loadResolver resolves its one runner.
type loadResolver struct{ runner *Remote }

func (r loadResolver) JobRunner(context.Context, string) (JobRunner, error) { return r.runner, nil }
func (loadResolver) Has(string) bool                                        { return true }
func (r loadResolver) Config(string) (verify.RemoteRunner, error)           { return r.runner.cfg, nil }
func (loadResolver) Resolve(context.Context, string) (runnerapi.Runner, error) {
	return nil, errors.New("a session resolves job runners only")
}
