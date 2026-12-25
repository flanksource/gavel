package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// dialExecer is a runner whose exec runs `gavel __dial` in this process.
type dialExecer struct{}

func (dialExecer) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if len(req.Argv) != 3 || req.Argv[1] != DialCommand {
		return 0, fmt.Errorf("want <gavel> %s <addr>, got %q", DialCommand, req.Argv)
	}
	if err := RunDialCommand(ctx, req.Argv[2], req.Stdin, req.Stdout); err != nil {
		fmt.Fprintln(req.Stderr, err)
		return 1, nil
	}
	return 0, nil
}

// jobRunner is an exec runner whose `gavel __run-job --stdio` runs job.Serve
// in this process, with a child that writes result and serves its UI on the
// pre-bound listener until it is stopped.
type jobRunner struct {
	selection *job.Selection
	runnerapi.Runner
	result     testui.Snapshot
	synced     string
	released   int
	releaseErr error
	// exec, when set, runs the job in place of job.Serve.
	exec func(context.Context, runnerapi.ExecRequest) (int, error)
	// nodeLinks are the node_modules links Job reports for the workspace.
	nodeLinks []linkeddeps.NodeLink
}

func (r *jobRunner) Name() string      { return "linux" }
func (r *jobRunner) SourceDir() string { return "/workspace/src" }
func (r *jobRunner) GavelPath() string { return "/workspace/bin/gavel" }
func (r *jobRunner) Syncer() string    { return "rsync" }

func (r *jobRunner) Dial(ctx context.Context, port int) (net.Conn, error) {
	return DialOverExec(ctx, dialExecer{}, r.GavelPath(), port)
}

func (r *jobRunner) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if want := []string{r.GavelPath(), RunJobCommand, "--stdio"}; fmt.Sprint(req.Argv) != fmt.Sprint(want) {
		return 0, fmt.Errorf("want %q, got %q", want, req.Argv)
	}
	if r.exec != nil {
		return r.exec(ctx, req)
	}
	return job.Serve(ctx, req.Stdin, job.Options{SourceDir: GinkgoT().TempDir(), GavelPath: r.GavelPath(), Host: "127.0.0.1",
		Events: req.Stdout, Stderr: req.Stderr, RunCommand: fakeJobChild(r.result)}), nil
}

// Job syncs local into the runner's one workspace, counting releases.
func (r *jobRunner) Job(_ context.Context, local string, selection *job.Selection) (JobWorkspace, error) {
	r.synced, r.selection = local, selection
	return JobWorkspace{Runner: r, Release: func(context.Context) error { r.released++; return r.releaseErr }, NodeLinks: r.nodeLinks}, nil
}

var _ = Describe("Job selection", func() {
	DescribeTable("names the targets and the toolchains they run on", func(j job.Job, want *job.Selection, args []string) {
		selection := selectionOf(j)
		Expect(selection).To(Equal(want))
		Expect(selection.Args()).To(Equal(args))
	},
		Entry("a lint", job.Job{Linters: []string{"golangci-lint", "betterleaks"}},
			&job.Selection{Targets: []string{"golangci-lint", "betterleaks"}, Toolchains: []string{"go"}},
			[]string{"--target", "golangci-lint", "--target", "betterleaks", "--toolchain", "go"}),
		Entry("tests of two languages", job.Job{Frameworks: []string{"go test", "ginkgo", "vitest"}},
			&job.Selection{Targets: []string{"go test", "ginkgo", "vitest"}, Toolchains: []string{"go", "node"}},
			[]string{"--target", "go test", "--target", "ginkgo", "--target", "vitest", "--toolchain", "go", "--toolchain", "node"}),
		Entry("a job that lets the runner detect them", job.Job{}, nil, nil),
	)
})

// jobResolver resolves its one runner, or refuses to when there is none.
type jobResolver struct {
	cfg    verify.RemoteRunner
	runner *jobRunner
}

func (f jobResolver) JobRunner(context.Context, string) (JobRunner, error) {
	if f.runner == nil {
		return nil, errors.New("resolved a runner that must not be")
	}
	return f.runner, nil
}

func (f jobResolver) Has(string) bool                            { return true }
func (f jobResolver) Config(string) (verify.RemoteRunner, error) { return f.cfg, nil }
func (f jobResolver) Resolve(context.Context, string) (runnerapi.Runner, error) {
	return nil, errors.New("RunJob resolves job runners only")
}

var _ = Describe("__dial relay", func() {
	It("reaches a port on the runner through its exec", func() {
		ui := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "hello from the runner") }))
		DeferCleanup(ui.Close)
		port := ui.Listener.Addr().(*net.TCPAddr).Port
		client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return DialOverExec(ctx, dialExecer{}, "/opt/gavel", port)
		}}}

		res, err := client.Get("http://runner.invalid/")
		Expect(err).NotTo(HaveOccurred())
		body, err := io.ReadAll(res.Body)
		Expect([]any{err, res.Body.Close(), string(body)}).To(Equal([]any{nil, nil, "hello from the runner"}))
	})

	It("fails the dial with the relay's error when nothing listens", func() {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		Expect(err).NotTo(HaveOccurred())
		port := ln.Addr().(*net.TCPAddr).Port
		Expect(ln.Close()).To(Succeed())

		_, err = DialOverExec(context.Background(), dialExecer{}, "/opt/gavel", port)
		Expect(err).To(MatchError(ContainSubstring(fmt.Sprintf("dial runner port %d", port))))
		Expect(err).To(MatchError(ContainSubstring("exited 1: __dial 127.0.0.1:")))
	})

	DescribeTable("refuses an address off the runner's loopback before dialing", func(addr string) {
		var out bytes.Buffer
		err := RunDialCommand(context.Background(), addr, strings.NewReader(""), &out)
		Expect(err).To(MatchError(ContainSubstring("loopback only")))
		Expect(out.Len()).To(BeZero(), "nothing is relayed")
	},
		Entry("another host", "example.com:80"),
		Entry("a LAN address", "10.0.0.1:22"),
		Entry("the wildcard address", "0.0.0.0:22"),
		Entry("no port", "127.0.0.1"),
	)
})

var _ = Describe("RunJob", func() {
	canned := testui.Snapshot{Tests: []parsers.Test{{Name: "TestOnRunner", Package: "example.com/acme", Passed: true}}}

	It("syncs an exec runner's job workspace, runs the job, relays its UI to a local URL and releases the workspace", func() {
		r := &jobRunner{result: canned}
		var phases []string
		var uiBody, uiURL string
		snapshot, code, err := RunJob(context.Background(), jobResolver{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, runner: r},
			"linux", job.Job{Kind: job.KindTest, Frameworks: []string{"go"}, Env: map[string]string{"NPM_TOKEN": "x"}},
			RunJobOptions{GitRoot: "/work/app", Stderr: GinkgoWriter,
				OnPhase: func(p remote.Phase) { phases = append(phases, p.Name) },
				OnUI: func(ui UI) {
					uiURL = ui.URL
					res, err := ui.Client.Get(ui.URL)
					Expect(err).NotTo(HaveOccurred())
					body, err := io.ReadAll(res.Body)
					Expect([]any{err, res.Body.Close()}).To(Equal([]any{nil, nil}))
					uiBody = string(body)
				}})
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{snapshot.Tests, code, r.synced, uiBody, r.released}).To(Equal([]any{canned.Tests, 2, "/work/app", "live UI", 1}))
		Expect(uiURL).To(HavePrefix("http://127.0.0.1:"), "the UI is a local relay, not the runner's port")
		_, err = http.Get(uiURL)
		Expect(err).To(HaveOccurred(), "the relay closes with the job")
		Expect(phases).To(Equal([]string{remote.PhaseConnect, PhaseSync, remote.PhaseRunning, remote.PhaseResult, remote.PhaseShutdown}))
	})

	It("keeps a finished job's result when releasing its workspace fails, warning on the job's stderr", func() {
		r := &jobRunner{result: canned, releaseErr: errors.New("worktree remove: busy")}
		var stderr bytes.Buffer
		snapshot, code, err := RunJob(context.Background(), jobResolver{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, runner: r},
			"linux", job.Job{Kind: job.KindTest, Frameworks: []string{"go"}}, RunJobOptions{GitRoot: "/work/app", Stderr: &stderr})
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{snapshot.Tests, code, r.released}).To(Equal([]any{canned.Tests, 2, 1}))
		Expect(stderr.String()).To(ContainSubstring("warning: runner linux: release the job workspace: worktree remove: busy"))
	})

	It("sends an https runner's job as a push without resolving the runner", func() {
		_, _, err := RunJob(context.Background(), jobResolver{cfg: verify.RemoteRunner{HTTPS: &verify.HTTPSRunner{URL: "https://user@ci.example/gavel"}}},
			"hosted", job.Job{Kind: job.KindTest}, RunJobOptions{GitRoot: GinkgoT().TempDir(), Stderr: GinkgoWriter})
		Expect(err).To(MatchError("runner hosted: HTTPS URL must name a repository and use Git credentials"))
	})

	Describe("a run with a deadline", func() {
		runTimeout := 10 * time.Minute
		// stalled runs the job like an ssh session cut by its context: it reads
		// the job, sends no result, and fails with the transport's error.
		stalled := func(sent *job.Job, hang bool) func(context.Context, runnerapi.ExecRequest) (int, error) {
			return func(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
				if err := json.NewDecoder(req.Stdin).Decode(sent); err != nil {
					return 0, err
				}
				if hang {
					<-ctx.Done()
				}
				return 0, errors.New("wait: remote command exited without exit status or exit signal")
			}
		}
		run := func(ctx context.Context, exec func(context.Context, runnerapi.ExecRequest) (int, error)) error {
			_, _, err := RunJob(ctx, jobResolver{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, runner: &jobRunner{exec: exec}},
				"linux", job.Job{Kind: job.KindTest, Frameworks: []string{"go"}, Timeout: runTimeout.String()},
				RunJobOptions{GitRoot: "/work/app", Stderr: GinkgoWriter})
			return err
		}

		It("gives the job the run's remaining time less the result grace, so the runner times out first and still reports", func() {
			ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
			defer cancel()
			var sent job.Job
			Expect(run(ctx, stalled(&sent, false))).To(HaveOccurred(), "the stalled runner sends no result")
			timeout, err := time.ParseDuration(sent.Timeout)
			Expect(err).NotTo(HaveOccurred())
			Expect(timeout).To(BeNumerically("~", runTimeout-JobResultGrace, 5*time.Second))
		})

		It("keeps the job's own timeout when the run's deadline leaves less than the result grace", func() {
			ctx, cancel := context.WithTimeout(context.Background(), JobResultGrace/2)
			defer cancel()
			var sent job.Job
			Expect(run(ctx, stalled(&sent, false))).To(HaveOccurred())
			Expect(sent.Timeout).To(Equal(runTimeout.String()))
		})

		It("names a local deadline that passes before the job's result a timeout, not the transport's error", func() {
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			var sent job.Job
			err := run(ctx, stalled(&sent, true))
			Expect(err).To(MatchError("runner linux: timed out waiting for the job's result (job timeout 10m0s): context deadline exceeded"))
			Expect(errors.Is(err, context.DeadlineExceeded)).To(BeTrue())
		})

		It("names a stopped run as stopped", func() {
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(50*time.Millisecond, cancel)
			var sent job.Job
			err := run(ctx, stalled(&sent, true))
			Expect(err).To(MatchError("runner linux: stopped before the job sent its result: context canceled"))
		})
	})

	It("sends the workspace's node_modules links with the job", func() {
		links := []linkeddeps.NodeLink{{Dir: "ui", Package: "@acme/kit", Target: "../kit/packages/ui"}}
		var sent job.Job
		r := &jobRunner{nodeLinks: links, exec: func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
			return 0, json.NewDecoder(req.Stdin).Decode(&sent)
		}}
		_, _, err := RunJob(context.Background(), jobResolver{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, runner: r},
			"linux", job.Job{Kind: job.KindTest, Frameworks: []string{"go"}}, RunJobOptions{GitRoot: "/work/app", Stderr: GinkgoWriter})
		Expect(err).To(HaveOccurred(), "the stub reads the job and sends no result")
		Expect(sent.NodeLinks).To(Equal(links))
	})

	It("refuses an invalid job before syncing", func() {
		r := &jobRunner{result: canned}
		_, _, err := RunJob(context.Background(), jobResolver{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, runner: r},
			"linux", job.Job{Kind: job.KindLint, Frameworks: []string{"go"}}, RunJobOptions{GitRoot: "/work/app", Stderr: GinkgoWriter})
		Expect(err).To(MatchError("runner linux: lint job lists frameworks [go]: send them as a test job"))
		Expect(r.synced).To(BeEmpty(), "an invalid job is refused before the sync")
	})
})
