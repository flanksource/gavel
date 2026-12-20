//go:build darwin || linux

package slots

import (
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Go tool slots", func() {
	It("limits tools independently even with a parent lease and reports waiters", func(ctx SpecContext) {
		GinkgoT().Setenv(HeldEnv, "1")
		cache := GinkgoT().TempDir()
		req := ToolRequest{Cache: cache, Tool: "compile", ImportPath: "example/service", Directory: "/src/service", Limits: ToolLimits{Compile: 1, Link: 1}}
		first, err := req.Acquire(ctx)
		Expect(err).NotTo(HaveOccurred())
		link := req
		link.Tool = "link"
		other, err := link.Acquire(ctx)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(other.Close)
		result := make(chan *os.File, 1)
		go func() {
			defer GinkgoRecover()
			next, err := req.Acquire(ctx)
			Expect(err).NotTo(HaveOccurred())
			result <- next
		}()
		Eventually(func() []PoolStatus {
			pools, err := Inspect(cache, req.Limits)
			Expect(err).NotTo(HaveOccurred())
			return pools
		}).Should(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Waiting", HaveLen(1)), HaveField("Held", HaveLen(1)))))
		Expect(first.Close()).To(Succeed())
		var next *os.File
		Eventually(result).Should(Receive(&next))
		Expect(next.Close()).To(Succeed())
		Expect(Inspect(cache, req.Limits)).To(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Waiting", BeEmpty()), HaveField("Held", BeEmpty()))))
	}, SpecTimeout(5*time.Second))

	It("scales admission from pressure without consuming parent slots", func(ctx SpecContext) {
		c, state := testController()
		state.Sample.At = time.Now()
		state.Checked = state.Sample.At
		state.Capacity = 2
		Expect(c.save(state)).To(Succeed())
		req := ToolRequest{Cache: filepath.Dir(filepath.Dir(c.global.dir)), Tool: "compile", Limits: ToolLimits{Compile: 2, Adaptive: true, Ceiling: 4}}
		file, err := req.Acquire(ctx)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(file.Close)
		pools, err := Inspect(req.Cache, req.Limits)
		Expect(err).NotTo(HaveOccurred())
		Expect(pools).To(ContainElement(And(HaveField("Name", "global"), HaveField("Held", BeEmpty()))))
		Expect(pools).To(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Pressure.Effective", 1))))
		Expect(pools).To(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Pressure.Ceiling", 2))))
	})
})
