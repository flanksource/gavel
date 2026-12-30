package lint

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// rootedLinter is a linter of its own process that runs once at each directory
// with a project.mark, noting the directory and files.
type rootedLinter struct {
	entityLinter
	ran []string
}

func (l *rootedLinter) Name() string                    { return "fake-rooted" }
func (l *rootedLinter) InProcess() bool                 { return false }
func (l *rootedLinter) RequiresExecutable() bool        { return false }
func (l *rootedLinter) DefaultIncludes() []string       { return []string{"**/*.txt"} }
func (l *rootedLinter) ProjectRootMarkers() []string    { return []string{"project.mark"} }
func (l *rootedLinter) SetOptions(o linters.RunOptions) { l.opts = &o }
func (l *rootedLinter) Run(commonsContext.Context, *clicky.Task) ([]models.Violation, error) {
	l.ran = append(l.ran, filepath.Base(l.opts.WorkDir)+" "+strings.Join(l.opts.Files, ","))
	time.Sleep(time.Millisecond)
	return nil, nil
}

// installedLinter only runs in projects that have a bin/tool.
type installedLinter struct{ rootedLinter }

func (l *installedLinter) RequiresExecutable() bool { return true }
func (l *installedLinter) ExecutableCandidates(projectRoot string) []string {
	return []string{filepath.Join(projectRoot, "bin", "tool"), "fake-rooted-is-not-installed"}
}

// fakeDispatcher runs each unit here in a shard of its own, but for the paths
// and linters it withholds.
type fakeDispatcher struct {
	withhold  []string
	err       error
	units     []router.Unit
	previewed []router.Unit
	reports   []router.Report
}

func (d *fakeDispatcher) Dispatch(ctx context.Context, units []router.Unit, local func(context.Context, router.Shard) (router.Report, error)) error {
	d.units = append(d.units, units...)
	for _, unit := range units {
		if slices.Contains(d.withhold, unit.Path) || slices.Contains(d.withhold, unit.Name) {
			continue
		}
		report, err := local(ctx, router.Shard{ID: 1, Units: []router.Unit{unit}, Target: "local", Slots: 1})
		if err != nil {
			return err
		}
		d.reports = append(d.reports, report)
	}
	return d.err
}

func (d *fakeDispatcher) Preview(_ context.Context, units []router.Unit) error {
	d.previewed = append(d.previewed, units...)
	return nil
}

var _ = Describe("Dispatched linters", func() {
	var (
		root   string
		rooted *rootedLinter
		inside *entityLinter
		opts   Options
	)
	BeforeEach(func() {
		clicky.ClearGlobalTasks()
		DeferCleanup(clicky.ClearGlobalTasks)
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		root = GinkgoT().TempDir()
		Expect(os.Mkdir(filepath.Join(root, ".git"), 0o755)).To(Succeed())
		writeLintFixture(root, map[string]string{
			"web/project.mark": "", "web/a.txt": "a\n", "web/sub/.gavel.yaml": "lint: {timeout: 1m}\n", "web/sub/b.txt": "b\n",
			"api/project.mark": "", "api/c.txt": "c\n",
		})
		rooted, inside = &rootedLinter{}, &entityLinter{finding: "entities/x"}
		registry := linters.NewRegistry()
		registry.Register(rooted)
		registry.Register(inside)
		opts = Options{WorkDir: root, Registry: registry, Linters: []string{rooted.Name(), inside.Name()}, Timeout: "5s",
			Dirs: workspace.Dirs{Invocation: root, GitRoot: root, StateRoot: root}}
	})
	names := func(results []*linters.LinterResult) []string {
		var names []string
		for _, result := range results {
			names = append(names, result.Linter+" "+filepath.Base(result.WorkDir))
		}
		return names
	}

	It("runs what the dispatcher keeps, a root's config partitions as one unit, and in-process linters without asking", func() {
		dispatcher := &fakeDispatcher{withhold: []string{"api"}}
		opts.Dispatcher = dispatcher
		var last [2]int
		opts.Progress = func(done, total int) error { last = [2]int{done, total}; return nil }
		results, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())

		Expect(dispatcher.units).To(ConsistOf(
			router.Unit{Kind: job.KindLint, Name: rooted.Name(), Path: "web", Group: "lint web"},
			router.Unit{Kind: job.KindLint, Name: rooted.Name(), Path: "api", Group: "lint api"},
		))
		Expect(rooted.ran).To(ConsistOf("web a.txt", "web sub/b.txt"))
		Expect(inside.runs).To(Equal(1))
		Expect(names(results)).To(ConsistOf("fake-rooted web", "fake-rooted web", "fake-entities "+filepath.Base(root)))
		Expect(last).To(Equal([2]int{3, 3}), "the runs that went elsewhere are not counted here")
		Expect(dispatcher.reports).To(HaveExactElements(HaveField("Durations", And(HaveLen(1), HaveKeyWithValue("lint|fake-rooted|web", BeNumerically(">", 0))))))
	})

	It("lints the projects below a root the linter cannot run at, as without a dispatcher", func() {
		writeLintFixture(root, map[string]string{"web/inner/project.mark": "", "web/inner/d.txt": "d\n", "web/inner/bin/tool": "#!/bin/sh\n"})
		Expect(os.Chmod(filepath.Join(root, "web/inner/bin/tool"), 0o755)).To(Succeed())
		lint := func(dispatcher router.Dispatcher) ([]string, []string) {
			installed := &installedLinter{}
			opts.Registry = linters.NewRegistry()
			opts.Registry.Register(installed)
			opts.Linters, opts.Dispatcher = []string{installed.Name()}, dispatcher
			results, err := Run(context.Background(), opts)
			Expect(err).NotTo(HaveOccurred())
			return installed.ran, names(results)
		}
		wantRan, wantResults := lint(nil)
		Expect(wantRan).To(Equal([]string{"inner "}))
		ran, results := lint(&fakeDispatcher{})
		Expect(ran).To(Equal(wantRan))
		Expect(results).To(Equal(wantResults))
	})

	It("shows where a dry run would send the linters, running none", func() {
		dispatcher := &fakeDispatcher{}
		opts.Dispatcher = dispatcher
		Expect(DryRun(opts)).To(Succeed())
		Expect(dispatcher.previewed).To(HaveLen(2))
		Expect(dispatcher.units).To(BeEmpty())
		Expect(rooted.ran).To(BeEmpty())
	})

	It("keeps the local results when dispatching fails", func() {
		opts.Dispatcher = &fakeDispatcher{withhold: []string{"api"}, err: errors.New("builder was lost")}
		results, err := Run(context.Background(), opts)
		Expect(err).To(MatchError(ContainSubstring("builder was lost")))
		Expect(results).To(HaveLen(3))
	})

	DescribeTable("runs every linter here", func(change func(*Options)) {
		dispatcher := &fakeDispatcher{}
		opts.Dispatcher = dispatcher
		change(&opts)
		_, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(dispatcher.units).To(BeEmpty())
		Expect(rooted.ran).To(HaveLen(3))
	},
		Entry("when they fix files", func(opts *Options) { opts.Fix = true }),
		Entry("outside the repository units are relative to", func(opts *Options) { opts.Dirs.GitRoot = GinkgoT().TempDir() }),
	)

	It("prepares only the linters that run here", func() {
		writeLintFixture(root, map[string]string{
			"report.sh": "#!/bin/sh\necho '[]'\n",
			".gavel.yaml": `lint:
  linters:
    here: {command: [./report.sh], includes: ["**/*.txt"], prepare: [{name: prepare-here, run: "true"}]}
    there: {command: [./report.sh], includes: ["**/*.txt"], prepare: [{name: prepare-there, run: "true"}]}
`,
		})
		var steps []string
		opts.Registry, opts.Linters, opts.Prepare = nil, []string{"here", "there"}, true
		opts.Preparation = prepare.NewSession(func(step prepare.Step, _ func(io.Writer) error) error {
			steps = append(steps, step.Name)
			return nil
		})
		opts.Dispatcher = &fakeDispatcher{withhold: []string{"there"}}
		_, err := Run(context.Background(), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(And(ContainElement("prepare-here"), Not(ContainElement("prepare-there"))))
	})
})
