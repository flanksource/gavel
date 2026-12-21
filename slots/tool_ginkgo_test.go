//go:build darwin || linux

package slots

import (
	"context"
	"errors"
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
			pools, err := Inspect(cache, Limits{Go: req.Limits})
			Expect(err).NotTo(HaveOccurred())
			return pools
		}).Should(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Waiting", HaveLen(1)), HaveField("Held", HaveLen(1)))))
		Expect(first.Close()).To(Succeed())
		var next *os.File
		Eventually(result).Should(Receive(&next))
		Expect(next.Close()).To(Succeed())
		Expect(Inspect(cache, Limits{Go: req.Limits})).To(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Waiting", BeEmpty()), HaveField("Held", BeEmpty()))))
	}, SpecTimeout(5*time.Second))

	Describe("when adaptation is unavailable", func() {
		var cache string
		var probes int
		var req ToolRequest
		failing := func(global pool) *controller {
			c := newController(global)
			c.sample = func(context.Context) (pressureSample, error) {
				probes++
				return pressureSample{}, errors.New("kern.bootsessionuuid: operation not permitted")
			}
			return c
		}
		acquire := func(ctx context.Context, control func(pool) *controller) {
			file, err := req.acquire(ctx, control)
			Expect(err).NotTo(HaveOccurred())
			Expect(file.Close()).To(Succeed())
		}
		backoff := func() DaemonBackoff {
			b, err := readDaemonBackoff(cache)
			Expect(err).NotTo(HaveOccurred())
			return b
		}
		BeforeEach(func() {
			cache, probes = GinkgoT().TempDir(), 0
			req = ToolRequest{Cache: cache, Tool: "compile", Limits: ToolLimits{Compile: 1, Adaptive: true, Ceiling: 4}}
			Expect(os.MkdirAll(filepath.Join(cache, "slots"), 0o700)).To(Succeed())
		})

		It("builds at the static limit and skips the probe until the persisted backoff expires", func(ctx SpecContext) {
			start := time.Now()
			acquire(ctx, failing)
			Expect(probes).To(Equal(1))
			b := backoff()
			Expect(b.Failures).To(Equal(1))
			Expect(b.Error).To(Equal("kern.bootsessionuuid: operation not permitted"))
			Expect(b.Until).To(BeTemporally("~", start.Add(30*time.Second), 5*time.Second))

			acquire(ctx, failing)
			Expect(probes).To(Equal(1))
		})

		It("retries after the window and doubles it", func(ctx SpecContext) {
			Expect(writeJSONFile(daemonBackoffPath(cache), DaemonBackoff{Failures: 1, Until: time.Now().Add(-time.Second)})).To(Succeed())
			start := time.Now()
			acquire(ctx, failing)
			Expect(probes).To(Equal(1))
			Expect(backoff().Failures).To(Equal(2))
			Expect(backoff().Until).To(BeTemporally("~", start.Add(time.Minute), 5*time.Second))
		})

		It("clears the backoff once the probe recovers", func(ctx SpecContext) {
			Expect(writeJSONFile(daemonBackoffPath(cache), DaemonBackoff{Failures: 3, Until: time.Now().Add(-time.Second)})).To(Succeed())
			at := time.Now()
			acquire(ctx, func(global pool) *controller {
				c := newController(global)
				c.now = func() time.Time { return at }
				Expect(os.MkdirAll(global.dir, 0o700)).To(Succeed())
				Expect(c.save(adaptiveState{Ceiling: 4, Capacity: 4, Ready: true, Checked: at, Sample: pressureSample{Boot: "boot", At: at}})).To(Succeed())
				return c
			})
			Expect(daemonBackoffPath(cache)).NotTo(BeAnExistingFile())
		})

		It("doubles the window up to its cap", func() {
			Expect([]time.Duration{daemonBackoffDelay(1), daemonBackoffDelay(2), daemonBackoffDelay(3), daemonBackoffDelay(20)}).
				To(Equal([]time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 30 * time.Minute}))
		})
	})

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
		pools, err := Inspect(req.Cache, Limits{Go: req.Limits})
		Expect(err).NotTo(HaveOccurred())
		Expect(pools).To(ContainElement(And(HaveField("Name", "global"), HaveField("Held", BeEmpty()))))
		Expect(pools).To(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Pressure.Effective", 1))))
		Expect(pools).To(ContainElement(And(HaveField("Name", "go/compile"), HaveField("Pressure.Ceiling", 2))))
	})
})
