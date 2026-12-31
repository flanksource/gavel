package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/flanksource/clicky/sse"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("remote runners", func() {
	created := time.Date(2026, 12, 31, 8, 0, 0, 0, time.UTC)
	runners := map[string]verify.RemoteRunner{
		"builder": {SSH: &verify.SSHRunner{URL: "ssh://me@builder.lan:2223", Proxy: true, API: "https://builder.lan:2224", DashboardPort: 58817, Dashboard: "http://100.64.0.7:58817/PRIVATE/"}},
		"pods":    {Kubernetes: &verify.KubernetesRunner{Image: "x"}},
	}
	var slow, released chan struct{}
	server := func() *Server {
		p := &provision.Provisioner{LocalVersion: "v1.2.3", Handshake: func(context.Context, verify.RemoteRunner) (remote.RunnerInfo, error) {
			return remote.RunnerInfo{Version: "v1.2.2", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64", Proxy: &remote.ProxyInfo{APIPort: 2224}}, nil
		}}
		s := &Server{}
		s.SetRunnerMonitor(provision.NewMonitor(p, func() (provision.StatusOptions, error) {
			return provision.StatusOptions{Runners: runners,
				Container: func(context.Context, string) provision.StatusRow {
					<-slow
					return provision.StatusRow{State: provision.StateError, Error: "get pod: Authorization: Bearer hunter2"}
				},
				Builder: func(context.Context, string) (provision.BuilderReading, error) {
					return provision.BuilderReading{Slots: provision.BuilderSlots{Used: 2, Limit: 2, Queued: 1}, Jobs: []provision.BuilderJob{
						{ID: "job7", State: provision.JobQueued, Description: "gavel lint", Command: "gavel __run-job --stdio", Repo: "acme/app", Created: created, Queue: &provision.JobQueue{Limit: 2}, Trace: true,
							Usage: &client.Usage{CPUPercent: 340, CPUSeconds: 754.2, MemoryBytes: 2 << 30}, AI: []client.AIUsage{{Model: "claude-sonnet-5", InputTokens: 100, OutputTokens: 9}}}}}, nil
				}}, nil
		}, func() error { released <- struct{}{}; return nil }))
		return s
	}
	const builderJSON = `{"name": "builder", "kind": "ssh", "url": "ssh://me@builder.lan:2223", "platform": "linux/amd64", "health": "ok", "summary": "Online, gavel version differs",
		"hint": "Run gavel remote update builder to give it this gavel's version, v1.2.3", "version": "v1.2.2", "protocol": 4, "proxy": true, "api": "https://builder.lan:2224",
		"dashboardUrl": "http://100.64.0.7:58817/PRIVATE/", "slots": {"used": 2, "limit": 2, "queued": 1},
		"jobs": [{"id": "job7", "state": "queued", "description": "gavel lint", "repo": "acme/app", "created": "2026-12-31T08:00:00Z", "queue": {"ahead": 0, "limit": 2},
			"usage": {"cpuPercent": 340, "cpuSeconds": 754.2, "memoryBytes": 2147483648}, "ai": [{"model": "claude-sonnet-5", "inputTokens": 100, "outputTokens": 9}],
			"traceUrl": "http://100.64.0.7:58817/PRIVATE/?storage.view=jobs&jobs.id=job7"}]}`
	rows := func(body []byte) string {
		var report struct {
			CheckedAt time.Time       `json:"checkedAt"`
			Runners   json.RawMessage `json:"runners"`
		}
		Expect(json.Unmarshal(body, &report)).To(Succeed())
		Expect(report.CheckedAt).To(BeTemporally("~", time.Now(), time.Minute))
		return string(report.Runners)
	}

	BeforeEach(func() { slow, released = make(chan struct{}), make(chan struct{}, 10) })

	It("answers once every runner is checked, without credentials, and then stops checking", func() {
		close(slow)
		answer := httptest.NewRecorder()
		server().handleRunners(answer, httptest.NewRequest(http.MethodGet, "/api/runners", nil))
		Expect(answer.Code).To(Equal(http.StatusOK))
		Expect(rows(answer.Body.Bytes())).To(MatchJSON(`[` + builderJSON + `, {"name": "pods", "kind": "kubernetes", "health": "error", "summary": "Check failed", "error": "get pod: [masked]"}]`))
		Eventually(released).Should(Receive())
	})

	It("streams each runner as it answers, the others as checking, until the client leaves", func() {
		s := server()
		web := httptest.NewServer(http.HandlerFunc(s.handleRunnersStream))
		DeferCleanup(web.Close)
		DeferCleanup(func() { close(slow) })
		ctx, leave := context.WithCancel(context.Background())
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, web.URL, nil)
		Expect(err).NotTo(HaveOccurred())
		response, err := http.DefaultClient.Do(request)
		Expect(err).NotTo(HaveOccurred())
		defer response.Body.Close()
		found := errors.New("found")
		Expect(sse.Read(response.Body, func(event sse.Event) error {
			if !strings.Contains(event.Data, `"slots"`) {
				return nil
			}
			Expect(rows([]byte(event.Data))).To(MatchJSON(`[` + builderJSON + `, {"name": "pods", "kind": "kubernetes", "health": "checking", "summary": "Checking"}]`))
			return found
		})).To(MatchError(found))
		leave()
	})

	It("links to no dashboard whose address is not saved, whatever its port, and says how to get it", func() {
		row := newRunnerRow(provision.StatusRow{Name: "builder", Match: provision.MatchOK, Authorized: true, URL: "ssh://me@builder.lan:2223", Proxy: true, Jobs: []provision.BuilderJob{{ID: "job7", Trace: true}}})
		Expect([]any{row.DashboardURL, row.Jobs[0].TraceURL}).To(Equal([]any{"", ""}))
		Expect(row.DashboardHint).To(ContainSubstring("gavel remote add builder"))
	})

	It("says so on a dashboard without a monitor", func() {
		answer := httptest.NewRecorder()
		(&Server{}).handleRunners(answer, httptest.NewRequest(http.MethodGet, "/api/runners", nil))
		Expect(answer.Code).To(Equal(http.StatusServiceUnavailable))
	})
})
