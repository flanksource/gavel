package testrunner

import (
	"errors"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func limitContainer(memory uint64, err error) {
	original := containerMemory
	containerMemory = func() (uint64, error) { return memory, err }
	DeferCleanup(func() { containerMemory = original })
}

var _ = Describe("Go parallelism in a container with a memory limit", func() {
	var root string
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		GinkgoT().Setenv("GOFLAGS", "")
		GinkgoT().Setenv("GOENV", "off")
	})

	DescribeTable("fits go test's -p to the memory", func(memory uint64, env map[string]string, args []string, want string) {
		limitContainer(memory, nil)
		o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: root}}
		opts, err := o.configuredTestOptions(parsers.GoTest, args)
		Expect(err).NotTo(HaveOccurred())
		plan := goBatchPlan{targets: []string{"./..."}, opts: opts}
		plan.runtime.Env = env
		process, err := o.buildGoBatchCommand(plan, 0)
		Expect(err).NotTo(HaveOccurred())
		var parallelism []string
		for _, arg := range process.Args {
			if strings.HasPrefix(arg, "-p=") {
				parallelism = append(parallelism, arg)
			}
		}
		Expect(strings.Join(parallelism, " ")).To(Equal(want))
	},
		Entry("8 GiB holds two processes", uint64(8<<30), map[string]string{"GOMAXPROCS": "4"}, nil, "-p=2"),
		Entry("less than one process still runs one", uint64(1<<30), map[string]string{"GOMAXPROCS": "4"}, nil, "-p=1"),
		Entry("enough memory leaves -p to Go", uint64(16<<30), map[string]string{"GOMAXPROCS": "4"}, nil, ""),
		Entry("no limit leaves -p to Go", uint64(0), map[string]string{"GOMAXPROCS": "4"}, nil, ""),
		Entry("a lower GOMAXPROCS leaves -p to Go", uint64(8<<30), map[string]string{"GOMAXPROCS": "1"}, nil, ""),
		Entry("an explicit -p wins", uint64(8<<30), map[string]string{"GOMAXPROCS": "4"}, []string{"-p=3"}, "-p=3"),
		Entry("a -p in GOFLAGS wins", uint64(8<<30), map[string]string{"GOMAXPROCS": "4", "GOFLAGS": "-p=3"}, nil, "-p=3"),
	)

	DescribeTable("asks for as many slots as it will use", func(memory uint64, err error, want int) {
		limitContainer(memory, err)
		plan := goBatchPlan{}
		plan.runtime.Env = map[string]string{"GOMAXPROCS": "4"}
		Expect(goBatchParallelism(plan)).To(Equal(want))
	},
		Entry("within the memory limit", uint64(8<<30), nil, 2),
		Entry("at Go's default when the limit cannot be read", uint64(0), errors.New("no cgroup v2 mount"), 4),
	)
})
