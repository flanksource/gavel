package testrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeDispatcher runs the units of each group as one local shard, the shards
// side by side, except those it withholds.
type fakeDispatcher struct {
	withhold []string // Unit.Paths that run elsewhere
	split    bool     // one shard per unit
	slots    int
	onBusy   func()
	err      error

	mu        sync.Mutex
	calls     int
	units     []router.Unit
	previewed []router.Unit
	durations map[string]time.Duration
	uncached  []string
	busy      int
}

func (d *fakeDispatcher) Dispatch(ctx context.Context, units []router.Unit, local func(context.Context, router.Shard) (router.Report, error)) error {
	d.mu.Lock()
	d.calls++
	d.units = append(d.units, units...)
	d.mu.Unlock()
	shards := map[string][]router.Unit{}
	for _, unit := range units {
		if !slices.Contains(d.withhold, unit.Path) {
			shard := unit.Group
			if d.split {
				shard = unit.Key()
			}
			shards[shard] = append(shards[shard], unit)
		}
	}
	errs := make(chan error, len(shards))
	for _, shard := range shards {
		go func() { errs <- d.runLocal(ctx, shard, local) }()
	}
	all := d.err
	for range shards {
		all = errors.Join(all, <-errs)
	}
	return all
}

func (d *fakeDispatcher) Preview(_ context.Context, units []router.Unit) error {
	d.previewed = append(d.previewed, units...)
	return nil
}

func (d *fakeDispatcher) runLocal(ctx context.Context, units []router.Unit, local func(context.Context, router.Shard) (router.Report, error)) error {
	for {
		report, err := local(ctx, router.Shard{ID: 1, Units: units, Target: "local", Slots: max(1, d.slots)})
		d.mu.Lock()
		if errors.Is(err, router.ErrBusy) && d.onBusy != nil {
			d.busy++
			d.onBusy()
			d.mu.Unlock()
			continue
		}
		if d.durations == nil {
			d.durations = map[string]time.Duration{}
		}
		for key, took := range report.Durations {
			d.durations[key] = took
		}
		d.uncached = append(d.uncached, report.Uncached...)
		d.mu.Unlock()
		return err
	}
}

// testNames are the names of the leaf tests by package path, once per run.
func testNames(tests []parsers.Test) map[string][]string {
	names := map[string][]string{}
	var walk func([]parsers.Test)
	walk = func(tests []parsers.Test) {
		for _, test := range tests {
			if len(test.Children) == 0 && test.PackagePath != "" {
				names[test.PackagePath] = append(names[test.PackagePath], test.Name)
			}
			walk(test.Children)
		}
	}
	walk(tests)
	return names
}

var _ = Describe("Dispatched tests", func() {
	var root, svc, ran string
	BeforeEach(func() {
		// Go's caches default to the home and cache directories replaced below, and
		// the read-only files of a module cache would keep them from being removed.
		for _, name := range []string{"GOMODCACHE", "GOCACHE"} {
			dir, err := exec.Command("go", "env", name).Output()
			Expect(err).NotTo(HaveOccurred())
			GinkgoT().Setenv(name, strings.TrimSpace(string(dir)))
		}
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		GinkgoT().Setenv("GOFLAGS", "")
		GinkgoT().Setenv(slots.HeldEnv, "")
		ran = filepath.Join(GinkgoT().TempDir(), "ran")
		GinkgoT().Setenv("DISPATCH_RAN", ran)
		root = GinkgoT().TempDir()
		svc = filepath.Join(root, "svc")
	})
	write := func(name, contents string) {
		path := filepath.Join(root, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(contents), 0o600)).To(Succeed())
	}
	// Each test appends its package to $DISPATCH_RAN, so running one twice or in
	// a package sent elsewhere shows however the results are merged.
	addPackage := func(name, body string) {
		write("svc/"+name+"/"+name+"_test.go", fmt.Sprintf(`package %[1]s
import ("os"; "testing")
func Test%[2]s(t *testing.T) {
	file, err := os.OpenFile(os.Getenv("DISPATCH_RAN"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil { t.Fatal(err) }
	defer file.Close()
	if _, err := file.WriteString("%[1]s\n"); err != nil { t.Fatal(err) }
	%[3]s
}
`, name, strings.ToUpper(name), body))
	}
	module := func() {
		out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		write("svc/go.mod", "module example.com/svc\n\ngo 1.22\n")
		addPackage("a", "")
		addPackage("b", `t.Fatal("broken")`)
		addPackage("c", "")
	}
	packagesRun := func() []string {
		data, err := os.ReadFile(ran)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		Expect(err).NotTo(HaveOccurred())
		return strings.Fields(string(data))
	}
	options := func(d router.Dispatcher) RunOptions {
		return RunOptions{WorkDir: svc, Recursive: true, Dispatcher: d, Dirs: workspace.Dirs{Invocation: svc, GitRoot: root, StateRoot: root}}
	}

	It("runs what the dispatcher keeps once, reports it, and never what went elsewhere", func() {
		module()
		dispatcher := &fakeDispatcher{withhold: []string{"svc/c"}}
		opts := options(dispatcher)
		updates := make(chan []parsers.Test, 256)
		opts.Updates = updates
		result, err := Run(opts)
		Expect(err).NotTo(HaveOccurred(), "a failed test is a result, not a dispatch error")

		Expect(packagesRun()).To(ConsistOf("a", "b"))
		Expect(testNames(result.([]parsers.Test))).To(Equal(map[string][]string{"./a": {"TestA"}, "./b": {"TestB"}}))
		Expect(dispatcher.calls).To(Equal(1))
		group := dispatcher.units[0].Group
		Expect(group).NotTo(BeEmpty())
		Expect(dispatcher.units).To(ConsistOf(
			router.Unit{Kind: job.KindTest, Name: "go test", Path: "svc/a", Group: group},
			router.Unit{Kind: job.KindTest, Name: "go test", Path: "svc/b", Group: group},
			router.Unit{Kind: job.KindTest, Name: "go test", Path: "svc/c", Group: group},
		))
		Expect(dispatcher.durations).To(And(HaveLen(2), HaveKey("test|go test|svc/a"), HaveKey("test|go test|svc/b")))
		Expect(dispatcher.uncached).To(Equal([]string{"test|go test|svc/b"}))
		var last []parsers.Test
		for tests := range updates {
			last = tests
		}
		Expect(testNames(last)).NotTo(HaveKey("./c"), "a package run elsewhere is not left pending here")
	})

	It("accepts a run whose every package went elsewhere", func() {
		module()
		result, err := Run(options(&fakeDispatcher{withhold: []string{"svc/a", "svc/b", "svc/c"}}))
		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(BeEmpty())
		Expect(packagesRun()).To(BeEmpty())
	})

	It("shows where a dry run would send the packages, running and preparing nothing", func() {
		module()
		dispatcher := &fakeDispatcher{}
		opts := options(dispatcher)
		opts.DryRun, opts.Prepare = true, true
		opts.Preparation = prepare.NewSession(func(prepare.Step, func(io.Writer) error) error { return errors.New("a dry run prepares nothing") })
		_, err := Run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(dispatcher.previewed).To(HaveLen(3))
		Expect(dispatcher.calls).To(BeZero())
		Expect(packagesRun()).To(BeEmpty())
	})

	It("keeps the local results when dispatching fails", func() {
		module()
		result, err := Run(options(&fakeDispatcher{withhold: []string{"svc/c"}, err: errors.New("builder was lost")}))
		Expect(err).To(MatchError(ContainSubstring("builder was lost")))
		Expect(testNames(result.([]parsers.Test))).To(HaveLen(2))
	})

	It("does not demand that --failed reruns here what went elsewhere", func() {
		module()
		failed := filepath.Join(root, "last.json")
		data, err := json.Marshal(testui.Snapshot{Tests: []parsers.Test{
			{Name: "TestB", Framework: parsers.GoTest, PackagePath: "./b", WorkDir: svc, Failed: true},
			{Name: "TestC", Framework: parsers.GoTest, PackagePath: "./c", WorkDir: svc, Failed: true},
		}})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(failed, data, 0o600)).To(Succeed())
		opts := options(&fakeDispatcher{withhold: []string{"svc/c"}})
		opts.Failed = failed
		_, err = Run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(packagesRun()).To(Equal([]string{"b"}))
	})

	It("still compiles the packages without tests that an unfocused run covers", func() {
		module()
		write("svc/broken/broken.go", "package broken\n\nvar Wrong int = \"text\"\n")
		undispatched, err := Run(options(nil))
		Expect(err).NotTo(HaveOccurred())
		want := testNames(undispatched.([]parsers.Test))
		Expect(want).To(HaveKey("./broken"))
		dispatcher := &fakeDispatcher{}
		dispatched, err := Run(options(dispatcher))
		Expect(err).NotTo(HaveOccurred())
		Expect(testNames(dispatched.([]parsers.Test))).To(Equal(want))
		untested := dispatcher.units[len(dispatcher.units)-1]
		Expect(untested).To(And(HaveField("Path", "svc"), HaveField("Packages", []string{"svc/broken"})))
		Expect(UnitFrameworks(untested)).To(Equal([]Framework{parsers.GoTest}))
		Expect(dispatcher.durations).To(HaveKey(untested.Key()))
		Expect(dispatcher.uncached).To(ContainElement(untested.Key()))
	})

	It("tests exactly the packages a pushed job names", func() {
		module()
		write("svc/a/nested/nested_test.go", "package nested\n\nimport \"testing\"\n\nfunc TestNested(t *testing.T) { t.Fatal(\"not asked for\") }\n")
		write("svc/broken/broken.go", "package broken\n\nvar Wrong int = \"text\"\n")
		write("svc/fine/fine.go", "package fine\n")
		opts := options(nil)
		opts.StartingPaths, opts.Frameworks, opts.ExactPackages = []string{"a", "broken", "fine"}, []string{"go"}, true
		result, err := Run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(packagesRun()).To(Equal([]string{"a"}))
		Expect(testNames(result.([]parsers.Test))).To(And(HaveLen(2), HaveKey("./a"), HaveKey("./broken")))
	})

	DescribeTable("tests a module's root package when a pushed job names it, and nothing below it", func(paths, want []string) {
		module()
		write("svc/root_test.go", "package svc\n\nimport \"testing\"\n\nfunc TestRoot(t *testing.T) {}\n")
		write("svc/nested/go.mod", "module example.com/nested\n\ngo 1.22\n")
		write("svc/nested/nested_test.go", "package nested\n\nimport \"testing\"\n\nfunc TestNested(t *testing.T) { t.Fatal(\"not asked for\") }\n")
		opts := options(nil)
		opts.StartingPaths, opts.Frameworks, opts.ExactPackages = paths, []string{"go"}, true
		result, err := Run(opts)
		Expect(err).NotTo(HaveOccurred())
		var ran []string
		for _, names := range testNames(result.([]parsers.Test)) {
			ran = append(ran, names...)
		}
		Expect(ran).To(ConsistOf(want))
	},
		Entry("alone", []string{"."}, []string{"TestRoot"}),
		Entry("before another", []string{".", "a"}, []string{"TestRoot", "TestA"}),
		Entry("after another", []string{"a", "."}, []string{"TestRoot", "TestA"}),
	)

	It("compiles a module's root package when a pushed job names it", func() {
		module()
		write("svc/main.go", "package main\n\nfunc main() { missing() }\n")
		opts := options(nil)
		opts.StartingPaths, opts.Frameworks, opts.ExactPackages = []string{"."}, []string{"go"}, true
		result, err := Run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(testNames(result.([]parsers.Test))).To(Equal(map[string][]string{".": {"Build Failed"}}))
		Expect(packagesRun()).To(BeEmpty())
	})

	It("leaves fixtures to the machine that pushed the job", func() {
		opts := options(nil)
		opts.Fixtures = true
		Expect(resolveFixtureGlobs(opts)).NotTo(BeEmpty())
		opts.ExactPackages = true
		Expect(resolveFixtureGlobs(opts)).To(BeEmpty())
	})

	It("accepts a pushed job of packages that compile and have no tests", func() {
		module()
		write("svc/fine/fine.go", "package fine\n")
		opts := options(nil)
		opts.StartingPaths, opts.Frameworks, opts.ExactPackages = []string{"fine"}, []string{"go"}, true
		result, err := Run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(BeEmpty())
	})

	DescribeTable("keeps a root the dispatcher cannot place on this machine", func(change func(*RunOptions)) {
		module()
		dispatcher := &fakeDispatcher{}
		opts := options(dispatcher)
		change(&opts)
		_, err := Run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(dispatcher.calls).To(BeZero())
		Expect(packagesRun()).To(ConsistOf("a", "b", "c"))
	},
		Entry("outside the git root", func(opts *RunOptions) { opts.Dirs.GitRoot = GinkgoT().TempDir() }),
		Entry("a test cell, which a unit does not name", func(opts *RunOptions) {
			Expect(os.WriteFile(filepath.Join(svc, ".gavel.yaml"), []byte("test: {matrix: {axes: {MODE: [one]}}}\n"), 0o600)).To(Succeed())
		}),
	)

	It("takes only free slots, and passes on how many it got", func() {
		module()
		Expect(os.WriteFile(filepath.Join(os.Getenv("HOME"), ".gavel.yaml"), []byte("slots: {global: 3}\n"), 0o600)).To(Succeed())
		blocker, err := slots.Acquire(context.Background(), slots.Request{Limits: slots.Limits{Global: 3}, Count: 3, WorkDir: svc, Command: "blocker"})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(blocker.Close)
		dispatcher := &fakeDispatcher{slots: 2, onBusy: func() { Expect(blocker.Close()).To(Succeed()) }}
		result, err := Run(options(dispatcher))
		Expect(err).NotTo(HaveOccurred())
		Expect(dispatcher.busy).To(Equal(1))
		Expect(packagesRun()).To(ConsistOf("a", "b", "c"))
		Expect(result.([]parsers.Test)[0].Command + fmt.Sprint(result)).To(ContainSubstring("-p=2"))
	})

	It("prepares only the packages that run here", func() {
		module()
		o := &TestOrchestrator{RunOptions: options(&fakeDispatcher{withhold: []string{"svc/c"}, split: true}), registry: DefaultRegistry(svc)}
		o.Prepare = true
		var steps []string
		o.Preparation = prepare.NewSession(func(step prepare.Step, _ func(io.Writer) error) error {
			steps = append(steps, step.Name)
			return nil
		})
		_, err := o.Run()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(Equal([]string{"toolchains svc"}), "the shards share one session")
		for pkg, want := range map[string]bool{"./a": true, "./b": true, "./c": false} {
			_, prepared := o.environment(parsers.GoTest, pkg)
			Expect(prepared).To(Equal(want), pkg)
		}
	})

	DescribeTable("runs every test of a package with specs once, in whichever shard it is", func(goPackages []string, frameworks []Framework, split bool) {
		repo, err := filepath.Abs("..")
		Expect(err).NotTo(HaveOccurred())
		dispatcher := &fakeDispatcher{split: split}
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: repo, Dispatcher: dispatcher, Dirs: workspace.Dirs{GitRoot: repo}}, registry: DefaultRegistry(repo),
			dispatched: true, configurationScoped: true}
		const specs, plain, bench = overlayFixture, "./testrunner/runners/testdata/overlayplain", "./testrunner/runners/testdata/overlaybench"
		results, err := o.executePackages(nil, map[Framework][]string{parsers.GoTest: append(goPackages, plain, bench), parsers.Ginkgo: {specs}}, nil)
		Expect(err).NotTo(HaveOccurred())
		units := map[string]router.Unit{}
		for _, unit := range dispatcher.units {
			units["./"+unit.Path] = unit
		}
		Expect(dispatcher.units).To(HaveLen(3))
		Expect(UnitFrameworks(units[specs])).To(Equal(frameworks))
		Expect(units[specs].Group).To(Equal(units[plain].Group))
		Expect(units[bench].Group).NotTo(Equal(units[plain].Group), "benchmarks run in a go test of their own")
		runs := map[string]int{}
		for _, test := range results.All() {
			runs[test.Name]++
		}
		Expect(runs).To(And(HaveKeyWithValue("TestOrdinary", 1), HaveKeyWithValue("reports metadata", 1), HaveKeyWithValue("TestPlain", 1), HaveKeyWithValue("BenchmarkOnly", 1)))
	},
		Entry("found by both frameworks, with others", []string{overlayFixture}, []Framework{parsers.GoTest, parsers.Ginkgo}, false),
		Entry("found by both frameworks, alone", []string{overlayFixture}, []Framework{parsers.GoTest, parsers.Ginkgo}, true),
		Entry("found by Ginkgo, alone", nil, []Framework{parsers.Ginkgo}, true),
	)

	DescribeTable("runs the ordinary tests of a Ginkgo package pushed alone only when told to", func(whole bool, ordinary int) {
		repo, err := filepath.Abs("..")
		Expect(err).NotTo(HaveOccurred())
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: repo, WholeSuites: whole}, registry: DefaultRegistry(repo), configurationScoped: true}
		results, err := o.executePackages(nil, map[Framework][]string{parsers.Ginkgo: {overlayFixture}}, nil)
		Expect(err).NotTo(HaveOccurred())
		runs := map[string]int{}
		for _, test := range results.All() {
			runs[test.Name]++
		}
		Expect(runs["TestOrdinary"]).To(Equal(ordinary))
		Expect(runs["reports metadata"]).To(Equal(1))
	},
		Entry("as part of a whole run", true, 1),
		Entry("as a Ginkgo run", false, 0),
	)

	DescribeTable("compares the files a package is built from on another platform",
		func(files map[string]string, tags []string, want bool) {
			dir := GinkgoT().TempDir()
			for name, contents := range files {
				Expect(os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600)).To(Succeed())
			}
			other := "linux"
			if runtime.GOOS == "linux" {
				other = "darwin"
			}
			Expect(SameFilesOn(dir, other, runtime.GOARCH, tags)).To(Equal(want))
			Expect(SameFilesOn(dir, runtime.GOOS, runtime.GOARCH, tags)).To(BeTrue())
		},
		Entry("portable", map[string]string{"a.go": "package a\n", "a_test.go": "package a\n"}, nil, true),
		Entry("a file name naming an OS", map[string]string{"a.go": "package a\n", "a_linux.go": "package a\n", "a_darwin.go": "package a\n"}, nil, false),
		Entry("a constrained test", map[string]string{"a_test.go": "//go:build darwin\n\npackage a\n"}, nil, false),
		Entry("a constraint that no platform decides", map[string]string{"a_test.go": "//go:build integration\n\npackage a\n"}, nil, true),
		Entry("a constraint behind a tag of the run", map[string]string{"a_test.go": "//go:build integration && darwin\n\npackage a\n"}, []string{"integration"}, false),
	)
})
