package provision

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flanksource/clicky/api"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("a status report", func() {
	const update = "Run gavel remote update beta: it speaks protocol 3, this gavel 4"
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }
	var builder StatusRow
	var report StatusReport
	BeforeEach(func() {
		started := ago(2*time.Minute + time.Second)
		builder = StatusRow{Name: "builder", Kind: "ssh", URL: "ssh://me@builder.lan:2223/acme/app", Proxy: true, API: "https://builder.lan:2224", Authorized: true, Match: MatchVersion,
			Version: "v1.2.2", Commit: "bbb2222", Built: "2026-12-01T10:00:00Z", Protocol: 4, Platform: "linux/amd64", DashboardPort: 58817, Hint: "Run gavel remote update builder",
			Slots: &BuilderSlots{Used: 2, Limit: 2, Queued: 1}, Jobs: []BuilderJob{
				{ID: "7f3a2c91d0e14b55", State: JobRunning, Description: "gavel test " + strings.Repeat("./a/long/package ", 20), Repo: "acme/app", Created: ago(time.Hour), Started: &started},
				{ID: "7f3a2c91ffff4b55", State: JobQueued, Description: "gavel lint", Repo: "acme/app", Created: ago(5 * time.Second), Queue: &JobQueue{Limit: 2}},
			}}
		report = StatusReport{
			{Name: "beta", Kind: "ssh", Match: MatchProtocol, Hint: update},
			builder,
			{Name: "cluster", Kind: "kubernetes", State: StateError, TimedOut: true, Error: "no answer within 10s: remote runner cluster: get pod ci/x: i/o timeout", Hint: "Check that this machine can reach its cluster"},
			{Name: "new", Kind: "ssh", State: StateChecking},
		}
		api.SetTerminalWidth(100)
		DeferCleanup(api.InvalidateTerminalSize)
	})

	It("has a line per runner, and beneath it the jobs, who else has slots, the problem and one way out, in 100 columns", func() {
		text := plain(report.Pretty())
		Expect(strings.Split(text, "\n")).To(Equal([]string{
			"  Status                         Runner   Slots   Queue",
			"✗ Incompatible gavel version     beta",
			"    " + update,
			"✓ Online, gavel version differs  builder  2 of 2  1 waiting",
			"    running    7f3a2c91d  gavel test ./a/long/package ./a/long/package ./a/long/packa…  acme/app  2m",
			"    queued     7f3a2c91f  gavel lint  acme/app  5s, you're next",
			"    1 slot is used by others, by another repository or by a workspace being prepared",
			"✗ No answer                      cluster",
			"    No answer within 10s",
			"    Check that this machine can reach its cluster",
			"… Checking                       new",
		}))
		for line := range strings.SplitSeq(text, "\n") {
			Expect(utf8.RuneCountInString(line)).To(BeNumerically("<=", 100), line)
		}
	})

	It("keeps the build and the addresses for --details, with whole errors and commands", func() {
		Expect(plain(DetailedStatusReport(report).Pretty())).To(And(
			ContainSubstring("\n    gavel      v1.2.2, commit bbb2222, built 2026-12-01T10:00:00Z, protocol 4\n    platform   linux/amd64\n"),
			ContainSubstring("\n    api        https://builder.lan:2224\n    dashboard  For links to it, run gavel remote add builder me@builder.lan --port 2223 with an ssh login that may use sudo there"),
			ContainSubstring(strings.Repeat("./a/long/package ", 20)),
			ContainSubstring("No answer within 10s: remote runner cluster: get pod ci/x: i/o timeout"),
		))
	})

	It("does not say that others have slots when the listed jobs have them all", func() {
		row := builder
		row.Slots = &BuilderSlots{Used: 1, Limit: 2, Queued: 1}
		Expect(row.otherSlots()).To(BeEmpty())
		row.API = ""
		row.Jobs = nil
		Expect(row.otherSlots()).To(Equal("1 slot is in use. Your jobs are only listed for a builder with its API saved"))
	})
})

var _ = Describe("a runner that does not answer", func() {
	It("is given up at its deadline, while the others are reported at once", func() {
		f := newProvisionFixture(linuxSudoProbe)
		first := make(chan StatusRow, 2)
		began := time.Now()
		rows, err := f.p.Status(ctx(), StatusOptions{Timeout: 200 * time.Millisecond, OnRow: func(row StatusRow) { first <- row },
			Runners: map[string]verify.RemoteRunner{"builder": {SSH: &verify.SSHRunner{URL: builderURL}}, "pods": {Kubernetes: &verify.KubernetesRunner{Image: "x"}}},
			Container: func(ctx context.Context, _ string) StatusRow {
				<-ctx.Done()
				return StatusRow{State: StateError, Error: "get pod: " + ctx.Err().Error()}
			}})
		Expect(err).NotTo(HaveOccurred())
		Expect(time.Since(began)).To(BeNumerically("<", 5*time.Second))
		Expect((<-first).Name).To(Equal("builder"))
		Expect(rows[1]).To(Equal(StatusRow{Name: "pods", Kind: "kubernetes", State: StateError, TimedOut: true,
			Error: "no answer within 200ms: get pod: context deadline exceeded", Hint: "Check that this machine can reach its cluster"}))
	})
})

var _ = Describe("Monitor", func() {
	var f *provisionFixture
	var opts StatusOptions
	var readings chan struct{}
	var released chan struct{}
	var readError error
	quick := MonitorTiming{Builder: 20 * time.Millisecond, Handshake: time.Hour, Healthy: time.Hour, Broken: time.Hour, Config: time.Hour, Stale: time.Hour}
	monitor := func() *Monitor {
		m := NewMonitor(f.p, func() (StatusOptions, error) { return opts, readError }, func() error { released <- struct{}{}; return nil })
		m.timing = quick
		return m
	}
	handshakes := func() int { f.handshaker.mu.Lock(); defer f.handshaker.mu.Unlock(); return len(f.handshaker.runners) }

	BeforeEach(func() {
		f, readings, released, readError = newProvisionFixture(linuxSudoProbe), make(chan struct{}, 1000), make(chan struct{}, 10), nil
		f.handshaker.info = remote.RunnerInfo{Version: "v1.2.3", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64", Proxy: &remote.ProxyInfo{}}
		opts = StatusOptions{Runners: map[string]verify.RemoteRunner{"builder": {SSH: &verify.SSHRunner{URL: builderURL, Proxy: true}}},
			Builder: func(context.Context, string) (BuilderReading, error) {
				readings <- struct{}{}
				return BuilderReading{Slots: BuilderSlots{Limit: 2, Used: 1}}, nil
			}}
	})

	It("shares its checks between watchers, reads a connected builder without another handshake, and stops with the last of them", func() {
		m := monitor()
		Expect(readings).To(BeEmpty())
		_, leave := m.Watch()
		_, leaveToo := m.Watch()
		for range 5 {
			Eventually(readings).Should(Receive())
		}
		Expect(handshakes()).To(Equal(1))
		Expect(m.Report().Rows[0].Slots).To(Equal(&BuilderSlots{Limit: 2, Used: 1}))
		leave()
		leave()
		Consistently(released, "50ms").ShouldNot(Receive())
		leaveToo()
		Eventually(released).Should(Receive())
		for len(readings) > 0 {
			<-readings
		}
		Consistently(readings, "100ms").ShouldNot(Receive())
	})

	It("never has two checks of a runner, and shows the others while one takes long", func() {
		slow := make(chan struct{})
		calls := make(chan struct{}, 10)
		opts.Runners["pods"] = verify.RemoteRunner{Kubernetes: &verify.KubernetesRunner{Image: "x"}}
		opts.Container = func(context.Context, string) StatusRow {
			calls <- struct{}{}
			<-slow
			return StatusRow{State: StateAbsent}
		}
		m := monitor()
		m.timing.Healthy = time.Millisecond
		_, leave := m.Watch()
		DeferCleanup(leave)
		states := func() []string {
			var out []string
			for _, row := range m.Report().Rows {
				out = append(out, row.Name+" "+row.Health().Level)
			}
			return out
		}
		Eventually(states).Should(Equal([]string{"builder ok", "pods checking"}))
		Eventually(calls).Should(Receive())
		Consistently(calls, "100ms").ShouldNot(Receive())
		close(slow)
		Eventually(states).Should(Equal([]string{"builder ok", "pods ok"}))
	})

	It("reports a config it cannot read, and answers one question once every runner has answered", func() {
		report, err := monitor().Checked(ctx())
		Expect(err).NotTo(HaveOccurred())
		Expect(report.Rows).To(ConsistOf(HaveField("Match", MatchOK)))

		readError = errors.New("read .gavel.yaml: bad")
		report, err = monitor().Checked(ctx())
		Expect([]any{err, report.Err}).To(Equal([]any{nil, readError}))
	})
})
