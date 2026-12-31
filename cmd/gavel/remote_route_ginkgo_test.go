package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeSession is a runner with free slots whose jobs pass every package they
// name and find nothing with every linter it has.
type fakeSession struct {
	root    string
	lacks   []string          // linters
	onRun   func(n int) error // the nth job, from 1
	onSync  func(runner.JobSource)
	os      string           // "" is this machine's
	uses    []client.AIUsage // by every job, as its events and its result say
	started chan struct{}    // closed by the first job
	// jobSlots makes it a builder whose every job takes that many slots.
	jobSlots int
	once     sync.Once
	mu       sync.Mutex
	jobs     []job.Job
	syncs    int
	prepare  *job.Preparation
	closed   int
}

func (s *fakeSession) Load(context.Context) (serve.RunnerStatus, error) {
	goos := s.os
	if goos == "" {
		goos = runtime.GOOS
	}
	return serve.RunnerStatus{OS: goos, Arch: runtime.GOARCH, Slots: &slots.Availability{Limit: 8, Free: 8}, JobSlots: s.jobSlots}, nil
}

func (s *fakeSession) Sync(_ context.Context, source runner.JobSource) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.onSync != nil {
		s.onSync(source)
	}
	s.syncs++
	s.prepare = source.Prepare
	if source.Snapshot == nil || source.Root != s.root {
		return fmt.Errorf("synced %+v", source)
	}
	return nil
}

func (s *fakeSession) Close(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed++
	return nil
}

func (s *fakeSession) Run(_ context.Context, j job.Job, opts runner.RunJobOptions) (*testui.Snapshot, int, error) {
	s.mu.Lock()
	s.jobs = append(s.jobs, j)
	n := len(s.jobs)
	s.mu.Unlock()
	s.once.Do(func() { close(s.started) })
	opts.OnPhase(remote.Phase{Name: remote.PhaseRunning})
	if s.jobSlots > 0 {
		opts.OnJob(testui.BuilderJob{Runner: "builder", Job: fmt.Sprintf("job%d", n), Kind: j.Kind})
	}
	if s.uses != nil {
		opts.OnUsage(s.uses)
	}
	if s.onRun != nil {
		if err := s.onRun(n); err != nil {
			return nil, 0, err
		}
	}
	const checkout = "/srv/pool-1/src"
	snapshot := &testui.Snapshot{Git: &testui.SnapshotGit{Root: checkout}, Metadata: &testui.SnapshotMetadata{Started: time.Now(), AI: s.uses}}
	if j.Kind == job.KindTest {
		for _, path := range j.Paths {
			snapshot.Tests = append(snapshot.Tests, parsers.Test{Name: "Test" + path, PackagePath: "./" + path, WorkDir: checkout, Framework: parsers.GoTest, Passed: true, Duration: time.Second})
		}
	}
	for _, name := range j.Linters {
		if slices.Contains(s.lacks, name) {
			snapshot.Lint = append(snapshot.Lint, &linters.LinterResult{Linter: name, Skipped: true, Error: name + " is not installed"})
			continue
		}
		snapshot.Lint = append(snapshot.Lint, &linters.LinterResult{Linter: name, Success: true, WorkDir: checkout, Duration: time.Second},
			&linters.LinterResult{Linter: name, Success: true, WorkDir: checkout + "/nested"})
	}
	return snapshot, 0, nil
}

var _ = Describe("remote.router", func() {
	var root string
	var builder *fakeSession
	BeforeEach(func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		GinkgoT().Setenv(slots.HeldEnv, "")
		// One slot here, so that work has a reason to leave.
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {global: 1}\n"), 0o600)).To(Succeed())
		root = GinkgoT().TempDir()
		for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "-q", "--allow-empty", "-m", "base"}} {
			out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))
		}
		builder = &fakeSession{root: root, started: make(chan struct{})}
		clicky.ClearGlobalTasks()
		extraTests.reset()
		DeferCleanup(func() { clicky.ClearGlobalTasks(); extraTests.reset(); exitCode = 0 })
	})
	config := func(rules ...verify.RemoteRule) verify.RemoteConfig {
		return verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"builder": {SSH: &verify.SSHRunner{URL: "ssh://builder.lan:2222/acme/app"}}},
			Router: &verify.RemoteRouter{Runners: []string{"builder"}, MinGain: "0s"}, Rules: rules}
	}
	planned := func(change func(*offloadRequest)) *remoteOffload {
		req := offloadRequest{Config: config(), GitRoot: root, StateRoot: root, WorkDir: root, Cache: GinkgoT().TempDir(), Frameworks: []string{"go test", "ginkgo"}, Linters: []string{"ruff", "eslint"},
			TestJob: job.Job{Tags: []string{"integration"}, Paths: []string{"."}, Cell: "", Shard: "1/2"}, LintJob: job.Job{Timeout: "5m"}}
		if change != nil {
			change(&req)
		}
		o, err := planOffload(req)
		Expect(err).NotTo(HaveOccurred())
		if o != nil {
			o.connect = func(context.Context, string) (runnerSession, error) { return builder, nil }
		}
		return o
	}
	packages := func(count int) []router.Unit {
		var units []router.Unit
		for i := range count {
			units = append(units, router.Unit{Kind: job.KindTest, Name: "go test", Path: fmt.Sprintf("pkg%02d", i), Group: "go"})
		}
		return units
	}
	// here runs shards on this machine, once the runner has work, and notes their units.
	here := func(ran *[]string) func(context.Context, router.Shard) (router.Report, error) {
		var mu sync.Mutex
		return func(_ context.Context, shard router.Shard) (router.Report, error) {
			select {
			case <-builder.started:
			case <-time.After(10 * time.Second):
				return router.Report{}, errors.New("nothing was sent to the runner")
			}
			mu.Lock()
			defer mu.Unlock()
			for _, unit := range shard.Units {
				*ran = append(*ran, unit.Path)
			}
			return router.Report{}, nil
		}
	}
	merge := func(o *remoteOffload) ([]parsers.Test, []*linters.LinterResult, error) {
		var result any = []parsers.Test{}
		var summary parsers.TestSummary
		var lint []*linters.LinterResult
		err := o.mergeFinal(offloadMerge{Result: &result, Summary: &summary, Lint: &lint})
		return result.([]parsers.Test), lint, err
	}
	remotePaths := func(tests []parsers.Test) []string {
		var paths []string
		for _, leaf := range collectLeaves(tests, func(parsers.Test) bool { return true }) {
			paths = append(paths, strings.TrimPrefix(leaf.PackagePath, "./"))
		}
		return paths
	}

	It("runs every package once across both machines and merges the runner's shards under one node and one saved run", func() {
		o := planned(nil)
		Expect(o.start(context.Background(), nil)).To(Succeed())
		var local []string
		units := packages(24)
		Expect(o.dispatcher().Dispatch(context.Background(), units, here(&local))).To(Succeed())
		tests, _, err := merge(o)
		Expect(err).NotTo(HaveOccurred())

		var want []string
		for _, unit := range units {
			want = append(want, unit.Path)
		}
		Expect(tests).To(HaveExactElements(HaveField("Name", "remote:builder")))
		Expect(append(remotePaths(tests), local...)).To(ConsistOf(want))
		Expect(tests[0].Children[0].WorkDir).To(Equal(root), "paths are this checkout's")
		Expect([]int{builder.syncs, builder.closed}).To(Equal([]int{1, 1}))
		for _, j := range builder.jobs {
			Expect(j).To(And(HaveField("Packages", true), HaveField("Shard", ""), HaveField("Tags", []string{"integration"}),
				HaveField("Frameworks", []string{"go test"}), HaveField("Slots", BeNumerically(">", 0))))
		}
		saved, err := filepath.Glob(filepath.Join(root, ".gavel", "run-*remote-builder*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(HaveLen(1))
		snapshot := testui.Snapshot{Metadata: &testui.SnapshotMetadata{}}
		o.attachRemoteRuns(&snapshot)
		Expect(snapshot.Metadata.Routes).To(ContainElement(And(HaveField("Target", "builder"), HaveField("Outcome", router.RouteDone))))
	})

	It("gives each job of a builder the slots of one, prepares it once for all of them, and saves their IDs", func() {
		builder.jobSlots = 4
		o := planned(nil)
		Expect(o.start(context.Background(), nil)).To(Succeed())
		var local []string
		Expect(o.dispatcher().Dispatch(context.Background(), packages(24), here(&local))).To(Succeed())
		_, _, err := merge(o)
		Expect(err).NotTo(HaveOccurred())
		Expect(builder.jobs).To(And(Not(BeEmpty()), HaveEach(HaveField("Slots", 4))))
		Expect(builder.prepare).To(Equal(&job.Preparation{Tests: true, Frameworks: []string{"go test", "ginkgo"}, Paths: []string{"."}, Lint: true, Linters: []string{"ruff", "eslint"}}))

		run := testui.Snapshot{Metadata: &testui.SnapshotMetadata{}}
		o.attachRemoteRuns(&run)
		Expect(run.Metadata.BuilderJobs).To(HaveLen(len(builder.jobs)))
		saved, err := snapshots.LoadRuns(root)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(HaveLen(1))
		Expect(saved[0].Snapshot.Metadata.BuilderJobs).To(ConsistOf(run.Metadata.BuilderJobs))

		api := verify.RemoteRunner{SSH: &verify.SSHRunner{Proxy: true, API: "https://builder.example:2224"}}
		two := map[string]verify.RemoteRunner{"builder": api, "other": api, "plain": {SSH: &verify.SSHRunner{}}}
		Expect(builderOfJob("job1", two, root)).To(Equal("builder"))
		_, err = builderOfJob("nope", two, root)
		Expect(err).To(MatchError("no saved run started job nope: name its builder with --runner (builder, other)"))
		_, err = builderOfJob("job1", map[string]verify.RemoteRunner{"plain": two["plain"]}, root)
		Expect(err).To(MatchError(ContainSubstring("over ssh a job ends with the command that started it")))
	})

	It("shows live what the runner does and which tests it has", func() {
		server := testui.NewServer()
		server.BeginRun("initial")
		var syncing, running testui.Snapshot
		builder.jobSlots = 8
		builder.onSync = func(source runner.JobSource) {
			source.OnPhase(remote.Phase{Name: remote.PhaseQueue, Queue: &workspace.Queue{Limit: 2}})
			syncing = server.Snapshot()
		}
		builder.onRun = func(n int) error {
			if n == 1 {
				running = server.Snapshot()
			}
			return nil
		}
		o := planned(nil)
		Expect(o.start(context.Background(), server)).To(Succeed())
		localTasks := clicky.StartGroup[struct{}](testui.TestTaskGroupName).StartStep("go test")
		var local []string
		Expect(o.dispatcher().Dispatch(context.Background(), packages(24), here(&local))).To(Succeed())
		localTasks.Finish(nil)

		Expect(syncing.Status.RemoteWork).To(HaveExactElements(And(HaveField("ID", "builder"), HaveField("Kind", job.KindTest), HaveField("State", testui.RemoteQueued),
			HaveField("Message", "Waiting for builder: 2 of 2 slots busy, you're next"))))
		Expect(running.Status.RemoteWork).To(HaveExactElements(And(HaveField("ID", "builder/shard-1"), HaveField("State", testui.RemoteRunning), HaveField("Job", "job1"))))
		route := running.Metadata.Routes[running.Status.RemoteWork[0].Route-1]
		Expect(route).To(And(HaveField("Target", "builder"), HaveField("Outcome", router.RouteRunning), HaveField("Reason", Not(BeEmpty()))))
		Expect(running.Metadata.BuilderJobs).To(ConsistOf(testui.BuilderJob{Runner: "builder", Job: "job1", Kind: job.KindTest}))
		Expect(running.Tests).To(HaveExactElements(And(HaveField("Name", testui.TestTaskGroupName), HaveField("Children", ConsistOf(
			HaveField("Name", "builder · connect"), HaveField("Name", "builder · prepare"),
			And(HaveField("Name", fmt.Sprintf("builder · %d packages", len(route.Units))), HaveField("Message", "Running on builder")),
			HaveField("Name", "go test"))))), "the groups of this machine and of the runner are one")
		Expect(server.Snapshot().Status.RemoteWork).To(And(HaveLen(len(builder.jobs)), HaveEach(HaveField("State", testui.RemoteDone))))
	})

	It("finishes the run here when the runner is lost with work on it", func() {
		builder.onRun = func(n int) error {
			if n == 1 {
				return nil
			}
			return &router.LostError{Target: "builder", Stage: "run", Err: errors.New("connection reset")}
		}
		o := planned(nil)
		Expect(o.start(context.Background(), nil)).To(Succeed())
		var local []string
		Expect(o.dispatcher().Dispatch(context.Background(), packages(24), here(&local))).To(Succeed())
		later := router.Unit{Kind: job.KindTest, Name: "go test", Path: "later", Group: "go"}
		Expect(o.dispatcher().Dispatch(context.Background(), []router.Unit{later}, here(&local))).To(Succeed())
		sent := len(builder.jobs)
		tests, _, err := merge(o)
		Expect(err).NotTo(HaveOccurred())
		all := append(remotePaths(tests), local...)
		Expect(all).To(HaveLen(25))
		slices.Sort(all)
		Expect(slices.Compact(all)).To(HaveLen(25), "nothing ran twice")
		Expect(local).To(ContainElement("later"))
		Expect(builder.jobs).To(HaveLen(sent), "a lost runner is not tried again")
		Expect(exitCode).To(BeZero())
		Expect(extraTests.merge(nil)).To(HaveExactElements(HaveField("Children", HaveLen(len(tests[0].Children)))), "the lost shard leaves nothing pending")
	})

	It("counts what the models of each shard used once, those of a lost one included", func() {
		uses := func(input int) []client.AIUsage { return []client.AIUsage{{Model: "a", InputTokens: input}} }
		builder.uses = uses(10)
		builder.onRun = func(n int) error {
			if n < 3 {
				return nil
			}
			return &router.LostError{Target: "builder", Stage: "run", Err: errors.New("connection reset")}
		}
		o, meter := planned(nil), &aiuse.Meter{}
		Expect(o.start(aiuse.With(context.Background(), meter), nil)).To(Succeed())
		var local []string
		Expect(o.dispatcher().Dispatch(context.Background(), packages(48), here(&local))).To(Succeed())
		_, _, err := merge(o)
		Expect(err).NotTo(HaveOccurred())
		Expect(len(builder.jobs)).To(BeNumerically(">=", 3))
		Expect(meter.Usage()).To(Equal(uses(10 * len(builder.jobs))))
		saved, err := snapshots.LoadRuns(root)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(HaveLen(1))
		Expect(saved[0].Snapshot.Metadata.AI).To(Equal(uses(20)), "of the two shards that it has the results of")
	})

	It("lints here with what the runner lacks, and drops results of nested roots it was not asked for", func() {
		builder.lacks = []string{"ruff"}
		o := planned(func(req *offloadRequest) {
			req.Config = config(verify.RemoteRule{Runners: []string{"builder", verify.LocalRunner}, Linters: []string{"ruff", "eslint"}})
		})
		Expect(o.start(context.Background(), nil)).To(Succeed())
		units := []router.Unit{{Kind: job.KindLint, Name: "ruff", Path: ".", Group: "lint ."}, {Kind: job.KindLint, Name: "eslint", Path: ".", Group: "lint ."}}
		// The runner is known to be faster, so both go there first.
		takes := func(target string, took time.Duration, units ...router.Unit) {
			report := router.Report{Durations: map[string]time.Duration{}}
			for _, unit := range units {
				report.Durations[unit.Key()] = took
			}
			o.router.history.Record(target, units, report)
		}
		takes("builder", time.Second, append(units, o.router.runners["builder"].openUnit())...)
		takes(verify.LocalRunner, time.Minute, units...)
		var local []string
		err := o.dispatcher().Dispatch(context.Background(), units, func(_ context.Context, shard router.Shard) (router.Report, error) {
			for _, unit := range shard.Units {
				local = append(local, unit.Name)
			}
			return router.Report{}, nil
		})
		Expect(err).NotTo(HaveOccurred())
		_, lint, err := merge(o)
		Expect(err).NotTo(HaveOccurred())
		names := local
		for _, result := range lint {
			Expect(result.WorkDir).To(Equal(root))
			names = append(names, result.Linter)
		}
		Expect(names).To(ConsistOf("ruff", "eslint"))
		Expect(local).To(Equal([]string{"ruff"}))
	})

	It("fails when no dispatched test ran anywhere", func() {
		o := planned(nil)
		o.router.tests, o.ctx = true, context.Background()
		_, _, err := merge(o)
		Expect(err).To(MatchError(testrunner.ErrNoTestsExecuted))
	})

	DescribeTable("leaves the router out", func(change func(*offloadRequest)) {
		Expect(planned(change)).To(BeNil())
	},
		Entry("when tests and linters must stay here", func(req *offloadRequest) { req.LocalTests, req.LocalLint = "coverage", "--fix" }),
		Entry("outside a git repository, where there is nothing to send", func(req *offloadRequest) { req.GitRoot = "" }),
		Entry("when no job could carry the arguments or changed files", func(req *offloadRequest) {
			req.TestJob.ExtraArgs, req.Changed = []string{"-run=A,B"}, []string{"docs/a,b.md"}
		}),
		Entry("when its condition is false", func(req *offloadRequest) { req.Config.Router.When = "false" }),
		Entry("when rules pin everything here", func(req *offloadRequest) {
			req.Config.Rules = []verify.RemoteRule{{Runner: verify.LocalRunner, Frameworks: []string{"go", "ginkgo"}, Linters: []string{"ruff", "eslint"}}}
		}),
	)

	DescribeTable("routes whole packages, not runs limited to files", func(path string, here bool) {
		Expect(os.Mkdir(filepath.Join(root, "pkg"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "pkg", "a_test.go"), nil, 0o600)).To(Succeed())
		reason := unroutedTests(testrunner.RunOptions{WorkDir: root, StartingPaths: []string{path}})
		Expect(reason != "").To(Equal(here), reason)
	},
		Entry("a directory", "pkg", false),
		Entry("a pattern", "./pkg/...", false),
		Entry("the whole repository", "./...", false),
		Entry("a file", "pkg/a_test.go", true),
	)

	It("runs a selection with paths of another repository here, unless a runner alone was asked for", func() {
		opts := testrunner.RunOptions{WorkDir: root, StartingPaths: []string{GinkgoT().TempDir()}, Frameworks: []string{"go"}, Context: context.Background()}
		opts.Dirs.GitRoot = root
		out, err := exec.Command("git", "init", "-q", opts.StartingPaths[0]).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		Expect(os.WriteFile(filepath.Join(opts.StartingPaths[0], "a_test.go"), []byte("package a\n"), 0o600)).To(Succeed())
		o, err := planTestOffload(opts, config())
		Expect(err).NotTo(HaveOccurred())
		Expect(o).To(BeNil())
		opts.Remote = "builder"
		_, err = planTestOffload(opts, config())
		Expect(err).To(MatchError(ContainSubstring("is outside " + root + "; pass --no-remote")))
	})

	DescribeTable("keeps linters here when a runner would not know of a flag", func(fields map[string]bool, want string) {
		Expect(unroutedLint(LintOptions{OptionFields: fields})).To(Equal(want))
	},
		Entry("none", map[string]bool{"linters": true, "timeout": true, "baseline": true}, ""),
		Entry("rules to leave out", map[string]bool{"exclude": true, "no-lint-cache": true}, "a runner does not get --exclude, --no-lint-cache"),
	)

	It("keeps tests here under --test-timeout", func() {
		Expect(unroutedTests(testrunner.RunOptions{WorkDir: root, TestTimeout: time.Minute})).To(ContainSubstring("--test-timeout"))
	})

	It("does not wait at the end for a runner it is still connecting to", func() {
		o := planned(nil)
		connecting := make(chan struct{})
		o.connect = func(ctx context.Context, _ string) (runnerSession, error) {
			close(connecting)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		Expect(o.start(context.Background(), nil)).To(Succeed())
		go func() { _, _ = o.router.runners["builder"].Load(context.Background()) }()
		Eventually(connecting).Should(BeClosed())
		started := time.Now()
		o.close()
		Expect(time.Since(started)).To(BeNumerically("<", 5*time.Second))
	})

	It("sends --no-matrix along, as the runner reads the same matrix", func() {
		o := planned(func(req *offloadRequest) { req.TestJob.NoMatrix = true })
		Expect(o.router.shardJob(router.Shard{Slots: 1, Units: packages(1)}, nil)).To(HaveField("NoMatrix", true))
	})

	It("sends the source as it was when the run started", func() {
		file := filepath.Join(root, "a.txt")
		Expect(os.WriteFile(file, []byte("before\n"), 0o600)).To(Succeed())
		o := planned(nil)
		Expect(o.start(context.Background(), nil)).To(Succeed())
		Expect(os.WriteFile(file, []byte("after\n"), 0o600)).To(Succeed())
		snapshot, err := o.snapshot(context.Background())
		Expect(err).NotTo(HaveOccurred())
		sent, err := exec.Command("git", "-C", root, "show", snapshot.SHA+":a.txt").Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(sent)).To(Equal("before\n"))
	})

	It("leaves the exit code to the results that count, not the runner's own", func() {
		o := planned(nil)
		Expect(o.start(context.Background(), nil)).To(Succeed())
		known := &linters.LinterResult{Linter: "eslint", WorkDir: root, Violations: []models.Violation{{File: "a.ts"}}}
		o.router.shards = []*routedShard{{runner: "builder", kind: job.KindLint, result: remoteJobResult{exitCode: 1, snapshot: &testui.Snapshot{Lint: []*linters.LinterResult{known}, Metadata: &testui.SnapshotMetadata{Started: time.Now()}}}}}
		_, lint, err := merge(o)
		Expect(err).NotTo(HaveOccurred())
		Expect(lint).To(HaveLen(1))
		Expect(exitCode).To(BeZero(), "--baseline may leave none of them new")
	})

	It("keeps a failure that names no package, which says more than that the package is missing", func() {
		units := []router.Unit{{Kind: job.KindTest, Name: "vitest", Path: "web"}}
		Expect(missingTests(nil, units, root)).To(MatchError(ContainSubstring("no result for web")))
		Expect(missingTests([]parsers.Test{{Name: "vitest", Failed: true, Message: "timed out"}}, units, root)).To(Succeed())
	})

	DescribeTable("gives a unit the candidates its frameworks share, a rule's first", func(rules []verify.RemoteRule, unit string, want []string, pinned bool) {
		o := planned(func(req *offloadRequest) { req.Config = config(rules...) })
		placed := router.Unit{Kind: job.KindTest, Name: unit, Path: "pkg"}
		Expect(o.router.place(&placed)).To(Succeed())
		Expect(placed.Candidates).To(Equal(want))
		Expect(placed.Pinned).To(Equal(pinned))
	},
		Entry("the pool", nil, "go test", []string{"local", "builder"}, false),
		Entry("packages that are only compiled go where go test does", nil, "go build", []string{"local", "builder"}, false),
		Entry("a rule for one of two frameworks", []verify.RemoteRule{{Runner: verify.LocalRunner, Frameworks: []string{"ginkgo"}}}, "go test+ginkgo", []string{"local"}, true),
		Entry("a framework no rule names", []verify.RemoteRule{{Runner: verify.LocalRunner, Frameworks: []string{"ginkgo"}}}, "go test", []string{"local", "builder"}, false),
	)

	It("keeps a Go package built from other files on the runner's platform here", func() {
		Expect(os.Mkdir(filepath.Join(root, "plain"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "plain", "a_test.go"), []byte("package plain\n"), 0o600)).To(Succeed())
		Expect(os.Mkdir(filepath.Join(root, "tied"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "tied", "a_"+runtime.GOOS+"_test.go"), []byte("package tied\n"), 0o600)).To(Succeed())
		r := planned(nil).router
		other := router.Load{OS: "plan9", Arch: runtime.GOARCH}
		suits := func(name, path string, load router.Load) bool {
			return r.suitsUnit(router.Unit{Kind: job.KindTest, Name: name, Path: path}, load)
		}
		Expect([]bool{suits("go test", "plain", other), suits("go test", "tied", other), suits("vitest", "tied", other),
			suits("go test", "tied", router.Load{OS: runtime.GOOS, Arch: runtime.GOARCH})}).To(Equal([]bool{true, false, true, true}))
	})

	DescribeTable("limits a lint shard to the selected paths in its project root", func(selected []string, root string, want []string) {
		Expect(pathsWithin(selected, root)).To(Equal(want))
	},
		Entry("a whole repository", nil, ".", nil),
		Entry("a nested root", nil, "web", []string{"web"}),
		Entry("files in it", []string{"web/a.ts", "api/b.go"}, "web", []string{"web/a.ts"}),
		Entry("a folder above it", []string{"apps"}, "apps/web", []string{"apps/web"}),
		Entry("a sibling with the same prefix", []string{"website/a.ts"}, "web", []string{"web"}),
	)

	It("fails a shard that says nothing of a package that has tests", func() {
		tests := []parsers.Test{{Name: "TestA", PackagePath: "./a", WorkDir: "/r/svc", Passed: true}}
		units := []router.Unit{{Path: "svc/a"}, {Path: "svc", Packages: []string{"svc/untested"}}}
		Expect(missingTests(tests, units, "/r")).To(Succeed())
		Expect(missingTests(tests, append(units, router.Unit{Path: "svc/b"}), "/r")).To(MatchError(ContainSubstring("svc/b")))
	})
})
