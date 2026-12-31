package provision

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

const (
	secretPath  = "PRIVATEPRIVATEPRIVATEPRIVATE"
	dashboard   = "http://100.64.0.7:58817/" + secretPath + "/"
	masked      = "http://100.64.0.7:58817/[masked]/"
	statusCall  = "sudo -n gavel-proxy status --dashboard --json"
	oldCall     = "sudo -n gavel-proxy status --json"
	statusReply = `{"dashboardURL": "` + dashboard + `"}`
)

var _ = Describe("a builder's dashboard", func() {
	var f *provisionFixture
	var saved verify.RemoteRunner
	BeforeEach(func() {
		f = newProvisionFixture(linuxSudoProbe)
		saved = verify.RemoteRunner{SSH: &verify.SSHRunner{URL: builderURL, KnownHosts: "~/.gavel/known_hosts", Proxy: true, API: "https://builder.lan:2224"}, Env: verify.RemoteEnv{Forward: []string{"CI"}}}
		f.store.home = map[string]verify.RemoteRunner{"builder": saved}
		f.handshaker.info = remote.RunnerInfo{Version: "v1.2.3", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64", Proxy: &remote.ProxyInfo{APIPort: 2224}}
		f.runner.replies["systemctl show "+systemUnit] = builderPreflight
		f.runner.replies["--help"], f.runner.replies["-y"] = proxyHelp, proxyUpdated
		f.runner.replies[statusCall] = statusReply
	})
	update := func() (any, error) {
		return f.p.Update(ctx(), UpdateOptions{ManageOptions: ManageOptions{Name: "builder", Runner: saved, SSHPort: 22}})
	}
	add := func() (any, error) {
		return f.p.Add(ctx(), AddOptions{Name: "builder", Target: Target{User: "me", Host: "builder.lan"}, Port: 2223})
	}

	DescribeTable("is asked for on the host and saved, and shown nowhere", func(run func() (any, error)) {
		result, err := run()
		Expect(err).NotTo(HaveOccurred())
		want := *saved.SSH
		want.Dashboard = dashboard
		Expect(f.store.upserted).To(Equal(map[string]verify.RemoteRunner{"builder": {SSH: &want, Env: saved.Env}}))
		Expect(json.Marshal(result)).NotTo(ContainSubstring(secretPath))
		Expect(fmt.Sprintf("%+v", result)).NotTo(ContainSubstring(secretPath))
	},
		Entry("by update", func() (any, error) { return update() }),
		Entry("by add", func() (any, error) { return add() }),
	)

	It("is read from the whole status of a gavel-proxy that does not know --dashboard", func() {
		f.runner.errs = map[string]error{statusCall: errors.New("exit status 1: Error: unknown flag: --dashboard")}
		f.runner.replies[oldCall] = statusReply
		_, err := update()
		Expect(err).NotTo(HaveOccurred())
		Expect(f.store.upserted["builder"].SSH.Dashboard).To(Equal(dashboard))
	})

	DescribeTable("is left out where it cannot be had, which fails nothing", func(arrange func()) {
		arrange()
		for _, run := range []func() (any, error){update, add} {
			result, err := run()
			Expect(err).NotTo(HaveOccurred())
			Expect(f.store.upserted).To(BeEmpty())
			Expect(json.Marshal(result)).NotTo(ContainSubstring(secretPath))
		}
	},
		Entry("without sudo", func() { f.runner.errs = map[string]error{statusCall: errors.New("sudo: a password is required")} }),
		Entry("when none is served", func() { f.runner.replies[statusCall] = `{"builder": {"state": "active"}}` }),
		Entry("when only its host reaches it", func() {
			f.runner.replies[statusCall] = `{"dashboardURL": "http://127.0.0.1:58817/` + secretPath + `/"}`
		}),
		Entry("when the answer is no address", func() { f.runner.replies[statusCall] = `{"dashboardURL": "` + secretPath + `"}` }),
		Entry("when the answer is no JSON", func() { f.runner.replies[statusCall] = "dashboard " + dashboard }),
	)

	It("keeps the saved one when it cannot be asked for", func() {
		saved.SSH.Dashboard = dashboard
		f.runner.errs = map[string]error{statusCall: errors.New("sudo: a password is required")}
		_, err := add()
		Expect(err).NotTo(HaveOccurred())
		Expect(f.store.upserted).To(BeEmpty())
	})

	row := func(address string) StatusRow {
		GinkgoHelper()
		saved.SSH.Dashboard, saved.SSH.DashboardPort = address, 58817
		rows, err := f.p.Status(ctx(), StatusOptions{Runners: map[string]verify.RemoteRunner{"builder": saved},
			Builder: func(context.Context, string) (BuilderReading, error) {
				return BuilderReading{Jobs: []BuilderJob{{ID: "job/7", State: JobRunning, Trace: true}, {ID: "old", State: JobRunning}}}, nil
			}})
		Expect(err).NotTo(HaveOccurred())
		return rows[0]
	}

	It("links to nothing until its address is saved, not even with the port, and says how to get that", func() {
		got := row("")
		Expect([]any{got.Dashboard, got.Jobs[0].TraceURL}).To(Equal([]any{PrivateURL(""), PrivateURL("")}))
		Expect(json.Marshal(got)).NotTo(ContainSubstring("http://"))
		Expect(plain(DetailedStatusReport{got}.Pretty())).To(And(Not(ContainSubstring("http://")),
			ContainSubstring("dashboard  For links to it, run gavel remote add builder me@builder.lan --port 2223 with an ssh login that may use sudo there")))
	})

	It("links to the recording of a job that has one, masked in all output", func() {
		got := row(dashboard)
		Expect(string(got.Jobs[0].TraceURL)).To(Equal(dashboard + "?storage.view=jobs&jobs.id=job%2F7"))
		Expect(got.Jobs[1].TraceURL).To(BeEmpty())
		Expect(got.DashboardHint()).To(BeEmpty())
		encoded, err := json.Marshal(got)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(encoded)).To(And(ContainSubstring(`"dashboard":"`+masked+`"`), Not(ContainSubstring(secretPath))))
		Expect(plain(DetailedStatusReport{got}.Pretty())).To(And(ContainSubstring("dashboard  "+masked), Not(ContainSubstring(secretPath))))
		Expect(fmt.Sprintf("%v %+v %#v", got, got, got)).NotTo(ContainSubstring(secretPath))
	})
})

var _ = Describe("what a job uses", func() {
	started := time.Now().Add(-2 * time.Minute)
	jobs := []BuilderJob{{ID: "7f3a2c91", State: JobRunning, Description: "gavel test git", Repo: "acme/app", Started: &started, TraceURL: PrivateURL(dashboard).Job("7f3a2c91"),
		Usage: &client.Usage{CPUPercent: 340.4, CPUSeconds: 754.25, MemoryBytes: 2254857830, MemoryPeakBytes: 3650722202},
		AI: []client.AIUsage{{Model: "claude-sonnet-5", InputTokens: 100000, OutputTokens: 9000, CacheReadTokens: 10000, CacheWriteTokens: 500, CostUSD: 0.4213},
			{Model: "local", InputTokens: 500}}}}

	It("is on the job's line, and in full with --details", func() {
		report := StatusReport{{Name: "builder", Kind: "ssh", Match: MatchOK, Authorized: true, Slots: &BuilderSlots{Used: 1, Limit: 2}, Jobs: jobs}}
		Expect(strings.Split(plain(report.Pretty()), "\n")[2]).To(Equal("    running    7f3a2c91  gavel test git  acme/app  2m, 340% CPU, 2.1 GiB, 120k tokens"))
		Expect(plain(DetailedStatusReport(report).Pretty())).To(ContainSubstring(strings.Join([]string{"",
			"               cpu 340% now, 12m34.3s in all",
			"               memory 2.1 GiB now, 3.4 GiB at most",
			"               claude-sonnet-5 100,000 input tokens, 9,000 output tokens, 10,000 cache read tokens, 500 cache write tokens, $0.4213",
			"               local 500 input tokens",
			"               trace " + masked + "?storage.view=jobs&jobs.id=7f3a2c91", ""}, "\n")))
	})

	DescribeTable("says nothing of what is unknown", func(j BuilderJob) {
		Expect(append(j.using(), j.usageDetails()...)).To(BeEmpty())
	}, Entry("from an older builder", BuilderJob{}), Entry("just started", BuilderJob{Usage: &client.Usage{}}))

	DescribeTable("counts tokens shortly", func(n int, want string) { Expect(shortCount(n)).To(Equal(want)) },
		Entry(nil, 950, "950"), Entry(nil, 1000, "1k"), Entry(nil, 1250, "1.2k"), Entry(nil, 119_600, "120k"), Entry(nil, 999_600, "1M"), Entry(nil, 1_340_000, "1.3M"))
})
