package testrunner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	commonsCtx "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Test runner slots", func() {
	var root string
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		GinkgoT().Setenv("GOFLAGS", "")
		GinkgoT().Setenv("GOENV", "off")
		GinkgoT().Setenv(slots.HeldEnv, "")
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {global: 1}\n"), 0o600)).To(Succeed())
		limitContainer(0, nil)
	})
	It("batches an unfocused run into one ./... go test with slots enabled", func() {
		Expect(os.Mkdir(filepath.Join(root, "plain"), 0o700)).To(Succeed())
		Expect(os.Mkdir(filepath.Join(root, "specs"), 0o700)).To(Succeed())
		Expect(os.Mkdir(filepath.Join(root, "more"), 0o700)).To(Succeed())
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root, Recursive: true}}
		plans, err := o.planGoBatches(map[Framework][]string{parsers.GoTest: {"./plain", "./more"}, parsers.Ginkgo: {"./specs"}}, nil, true)
		Expect(err).NotTo(HaveOccurred())
		Expect(plans).To(HaveLen(1))
		Expect(plans[0].targets).To(Equal([]string{"./..."}))
		Expect(plans[0].ginkgo).To(Equal([]string{"./specs"}))
		Expect(plans[0].runtime.Slots).To(Equal(slots.Limits{Global: 1}))
		Expect(goBatchParallelism(plans[0])).To(Equal(runtime.GOMAXPROCS(0)), "one slot per parallel test binary, not per package")
	})
	DescribeTable("runs a batch with -p set to the granted slots",
		func(args []string, wantParallel, granted int, expectedP string) {
			o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root}}
			opts, err := o.configuredTestOptions(parsers.GoTest, args)
			Expect(err).NotTo(HaveOccurred())
			plan := goBatchPlan{framework: parsers.GoTest, packages: []string{"./a", "./b", "./c"}, targets: []string{"./..."}, opts: opts}
			Expect(goBatchParallelism(plan)).To(Equal(wantParallel))
			process, err := o.buildGoBatchCommand(plan, granted)
			Expect(err).NotTo(HaveOccurred())
			var parallelism []string
			for _, arg := range process.Args {
				if arg == "-p" || strings.HasPrefix(arg, "-p=") {
					parallelism = append(parallelism, arg)
				}
			}
			Expect(parallelism).To(Equal([]string{expectedP}))
			Expect(slices.Index(process.Args, "./...")).To(BeNumerically(">", slices.Index(process.Args, expectedP)), "packages follow go test's own flags: %v", process.Args)
		},
		Entry("go's default -p", nil, runtime.GOMAXPROCS(0), runtime.GOMAXPROCS(0), fmt.Sprintf("-p=%d", runtime.GOMAXPROCS(0))),
		Entry("downgraded to free slots", nil, runtime.GOMAXPROCS(0), 1, "-p=1"),
		Entry("user -p=N replaced", []string{"-p=8"}, 8, 2, "-p=2"),
		Entry("user -p N replaced", []string{"-p", "6", "-race"}, 6, 4, "-p=4"),
	)
	DescribeTable("limits Go batches by both GOFLAGS and available slots", func(limit, expected int) {
		GinkgoT().Setenv("GOFLAGS", "-trimpath -p=2")
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root}}
		plan := goBatchPlan{targets: []string{"."}}
		plan.opts.Cwd = root
		plan.runtime.Slots.Global = limit
		lease, parallel, err := o.acquireGoBatchSlots(commonsCtx.NewContext(context.Background()), plan)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		Expect(lease.Count()).To(Equal(expected))
		process, err := o.buildGoBatchCommand(plan, parallel)
		Expect(err).NotTo(HaveOccurred())
		Expect(process.Args).To(ContainElement(fmt.Sprintf("-p=%d", expected)))
	},
		Entry("more slots than -p", 4, 2),
		Entry("fewer slots than -p", 1, 1),
	)
	DescribeTable("runs a nested batch on the slots its parent was granted", func(limits slots.Limits, granted, wanted, expected int) {
		GinkgoT().Setenv(slots.HeldEnv, "1")
		GinkgoT().Setenv(slots.CountEnv, fmt.Sprint(granted))
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root}}
		plan := goBatchPlan{targets: []string{"."}}
		plan.opts.Cwd, plan.opts.Parallel, plan.runtime.Slots = root, wanted, limits
		lease, parallel, err := o.acquireGoBatchSlots(commonsCtx.NewContext(context.Background()), plan)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lease.Close)
		Expect(lease.Count()).To(BeZero(), "the parent's slots are not taken twice")
		process, err := o.buildGoBatchCommand(plan, parallel)
		Expect(err).NotTo(HaveOccurred())
		Expect(process.Args).To(ContainElement(fmt.Sprintf("-p=%d", expected)))
	},
		Entry("fewer than wanted", slots.Limits{Global: 8}, 3, 6, 3),
		Entry("more than wanted", slots.Limits{Global: 8}, 6, 2, 2),
		Entry("where slots are not configured", slots.Limits{}, 3, 6, 3),
	)
	It("uses the batch environment and honors explicit test flags first", func() {
		GinkgoT().Setenv("GOFLAGS", "-p=1")
		plan := goBatchPlan{}
		plan.runtime.Env = map[string]string{"GOFLAGS": "-p=8 --p=3"}
		Expect(goBatchParallelism(plan)).To(Equal(3))
		plan.opts.Parallel = 5
		Expect(goBatchParallelism(plan)).To(Equal(5))
	})
	It("reads persistent GOFLAGS when unset", func() {
		config := filepath.Join(root, "goenv")
		Expect(os.WriteFile(config, []byte("GOFLAGS=-p=7\n"), 0o600)).To(Succeed())
		GinkgoT().Setenv("GOENV", config)
		Expect(goBatchParallelism(goBatchPlan{})).To(Equal(7))
	})
	It("rejects invalid parallelism in GOFLAGS", func() {
		GinkgoT().Setenv("GOFLAGS", "-p=0")
		_, err := goBatchParallelism(goBatchPlan{})
		Expect(err).To(MatchError(ContainSubstring("GOFLAGS")))
	})
	It("rejects a non-numeric -p", func() {
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root}}
		_, err := o.configuredTestOptions(parsers.GoTest, []string{"-p=many"})
		Expect(err).To(MatchError(ContainSubstring("-p=many: expected a positive number")))
	})
	It("waits before arming the Go package's timeout", func() {
		Expect(os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/slots\n\ngo 1.22\n"), 0o600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "sample_test.go"), []byte("package sample\nimport \"testing\"\nfunc TestAdmitted(t *testing.T) {}\n"), 0o600)).To(Succeed())
		warm := exec.Command("go", "test", "-run=^$", ".")
		warm.Dir = root
		output, err := warm.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
		lease, err := slots.Acquire(context.Background(), slots.Request{Limits: slots.Limits{Global: 1}, WorkDir: root, Command: "blocker"})
		Expect(err).NotTo(HaveOccurred())
		defer lease.Close()
		released := make(chan error, 1)
		time.AfterFunc(2300*time.Millisecond, func() { released <- lease.Close() })
		started := time.Now()
		result, err := Run(RunOptions{WorkDir: root, StartingPaths: []string{"."}, Frameworks: []string{"go"}, TestTimeout: 2 * time.Second})
		Expect(err).NotTo(HaveOccurred())
		Expect(<-released).To(Succeed())
		Expect(time.Since(started)).To(BeNumerically(">=", 2300*time.Millisecond))
		Expect(parsers.Tests(result.([]parsers.Test)).Sum().Failed).To(BeZero())
	})
})
