//go:build darwin

package slots

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/gofrs/flock"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Slots daemon on macOS", func() {
	var cache string
	BeforeEach(func() {
		cache = GinkgoT().TempDir()
		DeferCleanup(func() {
			if running, pid, err := daemonOwner(cache); err == nil && running && pid != os.Getpid() {
				_ = syscall.Kill(pid, syscall.SIGTERM)
			}
		})
	})

	It("starts on first sample, serves later clients, and restarts after it dies", func(ctx SpecContext) {
		c := newController(pool{name: "global", dir: filepath.Join(cache, "slots", "global"), limit: 2})
		Expect(os.MkdirAll(c.global.dir, 0o700)).To(Succeed())
		Expect(c.refresh(ctx)).To(Succeed())
		state, err := readPressureState(c.global.dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.ProbeError).To(BeEmpty())
		Expect(state.Sample.Boot).NotTo(BeEmpty())
		first, err := daemonPID(cache)
		Expect(err).NotTo(HaveOccurred())
		Expect(first).NotTo(Equal(os.Getpid()))

		sample, err := c.sample(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(sample.Boot).To(Equal(state.Sample.Boot))
		Expect(daemonPID(cache)).To(Equal(first))

		Expect(syscall.Kill(first, syscall.SIGTERM)).To(Succeed())
		Eventually(func() error { return syscall.Kill(first, 0) }).Should(HaveOccurred())
		sample, err = c.sample(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(sample.Boot).To(Equal(state.Sample.Boot))
		Expect(daemonPID(cache)).NotTo(Equal(first))
	})

	It("identifies a daemon from its lock when the socket is unreachable", func(ctx SpecContext) {
		Expect(os.MkdirAll(filepath.Join(cache, "slots"), 0o700)).To(Succeed())
		lock := flock.New(DaemonLock(cache))
		Expect(lock.Lock()).To(Succeed())
		DeferCleanup(lock.Close)
		Expect(os.WriteFile(DaemonLock(cache), []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600)).To(Succeed())
		exe, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())

		state, err := DaemonStatus(ctx, cache)
		Expect(err).NotTo(HaveOccurred())
		Expect(state).To(And(
			HaveField("Running", true), HaveField("PID", os.Getpid()), HaveField("Command", HavePrefix(exe)),
			HaveField("Reachable", false), HaveField("ConnectError", ContainSubstring("no such file or directory")),
			HaveField("Host", BeNil()),
		))

		Expect(lock.Unlock()).To(Succeed())
		Expect(DaemonStatus(ctx, cache)).To(And(HaveField("Running", false), HaveField("PID", 0), HaveField("ConnectError", BeEmpty())))
	})

	It("reports, starts and stops the daemon, and start clears a probe backoff", func(ctx SpecContext) {
		paths := DaemonState{Socket: DaemonSocket(cache), Log: daemonLog(cache)}
		Expect(DaemonStatus(ctx, cache)).To(Equal(paths))

		err := recordDaemonFailure(cache, "operation not permitted", time.Now())
		Expect(err).NotTo(HaveOccurred())
		state, err := DaemonStatus(ctx, cache)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Backoff).To(HaveValue(HaveField("Failures", 1)))

		before := time.Now().UTC().Add(-time.Second)
		state, err = StartDaemon(ctx, cache)
		Expect(err).NotTo(HaveOccurred())
		pid, err := daemonPID(cache)
		Expect(err).NotTo(HaveOccurred())
		exe, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		Expect(state).To(And(
			HaveField("Running", true), HaveField("PID", pid), HaveField("Backoff", BeNil()),
			HaveField("Reachable", true), HaveField("ConnectError", BeEmpty()), HaveField("Command", HavePrefix(exe)),
			HaveField("ProbeError", BeEmpty()), HaveField("Started", BeTemporally(">", before)),
			HaveField("Host", HaveValue(HaveField("CPULoad", BeNumerically(">", 0)))),
		))
		requests := state.Requests

		at := time.Now()
		c := newController(pool{name: "global", dir: filepath.Join(cache, "slots", "global"), limit: 4})
		Expect(os.MkdirAll(c.global.dir, 0o700)).To(Succeed())
		Expect(c.save(adaptiveState{Ceiling: 4, Capacity: 3, Ready: true, Checked: at, Pressure: "cpu-pressure", SwapOut: 2048,
			Sample: pressureSample{Boot: "boot", At: at}})).To(Succeed())
		state, err = StartDaemon(ctx, cache)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.PID).To(Equal(pid))
		Expect(state.Requests).To(BeNumerically(">", requests))
		Expect(state.Pressure).To(HaveValue(And(
			HaveField("Ceiling", 4), HaveField("Effective", 3), HaveField("Reason", "cpu-pressure"), HaveField("SwapOut", 2048.0),
		)))

		state, err = StopDaemon(ctx, cache)
		Expect(err).NotTo(HaveOccurred())
		Expect(state).To(And(HaveField("Running", false), HaveField("PID", 0), HaveField("Host", BeNil()), HaveField("Pressure", Not(BeNil()))))
		Eventually(func() error { return syscall.Kill(pid, 0) }).Should(HaveOccurred())
		Expect(StopDaemon(ctx, cache)).To(HaveField("Running", false))
	})
})
