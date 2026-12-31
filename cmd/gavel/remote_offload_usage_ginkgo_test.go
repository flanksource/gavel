package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

type builderConfig struct {
	runner.JobResolver
	builder verify.SSHRunner
}

func (r builderConfig) Config(string) (verify.RemoteRunner, error) {
	return verify.RemoteRunner{SSH: &r.builder}, nil
}

type fakeJobReader struct {
	asked atomic.Int32
	jobs  []client.Job
}

func (r *fakeJobReader) Jobs(context.Context, string) ([]client.Job, error) {
	r.asked.Add(1)
	return r.jobs, nil
}

func (r *fakeJobReader) Close() error { return nil }

var _ = Describe("what remote work uses", func() {
	const secret = "PRIVATEPRIVATEPRIVATEPRIVATE"
	totals := func(input int) []client.AIUsage { return []client.AIUsage{{Model: "a", InputTokens: input}} }
	var server *testui.Server
	var reader *fakeJobReader
	var o *remoteOffload
	var meter *aiuse.Meter
	BeforeEach(func() {
		DeferCleanup(func(pause time.Duration) { jobUsagePause = pause; clicky.ClearGlobalTasks() }, jobUsagePause)
		jobUsagePause = 5 * time.Millisecond
		server, reader, meter = testui.NewServer(), &fakeJobReader{}, &aiuse.Meter{}
		server.BeginRun("initial")
		o = &remoteOffload{ui: server, usage: reader, stateRoot: GinkgoT().TempDir(), ctx: aiuse.With(context.Background(), meter),
			runners: builderConfig{builder: verify.SSHRunner{Proxy: true, API: "https://builder.lan:2224", Dashboard: "http://builder.lan:58817/" + secret + "/"}}}
	})
	begin := func(kind, id string) *remoteStatus {
		step := clicky.StartGroup[remoteJobResult](testui.TestTaskGroupName).StartStep(kind)
		status := o.progress(&remoteJob{runner: "builder", job: job.Job{Kind: kind}}, step.Task(), nil).status
		step.Finish(nil)
		status.phase(remote.Phase{Name: remote.PhaseRunning})
		status.startedJob(id)
		return status
	}
	shown := func() []testui.RemoteWork { return server.Snapshot().Status.RemoteWork }

	It("is read once for all jobs of a builder while they run, and ends with each job's last word", func() {
		reader.jobs = []client.Job{{ID: "1", Usage: &client.Usage{CPUPercent: 120}}, {ID: "2", Usage: &client.Usage{CPUPercent: 340}, Trace: true}, {ID: "of another run"}}
		first, second := begin("test", "1"), begin("lint", "2")
		ends := []func(){o.watchUsage("builder", "1", first), o.watchUsage("builder", "2", second)}
		Expect(o.watches).To(HaveLen(1))
		Eventually(shown).Should(HaveExactElements(HaveField("Usage", Equal(&client.Usage{CPUPercent: 120})), HaveField("Usage", Equal(&client.Usage{CPUPercent: 340}))))

		done := time.Now()
		first.uses(client.Job{ID: "1", Finished: &done, Usage: &client.Usage{CPUSeconds: 7}})
		first.uses(reader.jobs[0]) // was on its way
		Expect(shown()[0].Usage).To(Equal(&client.Usage{CPUSeconds: 7}))
		for _, end := range ends {
			end()
		}
		Expect(o.watches).To(BeEmpty())
		time.Sleep(20 * time.Millisecond)
		asked := reader.asked.Load()
		Consistently(reader.asked.Load, "50ms").Should(Equal(asked))
	})

	It("is not asked for over ssh, where a connection knows its own jobs alone", func() {
		o.runners = builderConfig{builder: verify.SSHRunner{Proxy: true}}
		o.watchUsage("builder", "1", begin("test", "1"))()
		Expect(o.watches).To(BeEmpty())
	})

	It("counts each job's calls to models once, those of work that is placed again too", func() {
		lost, again := begin("test", "1"), begin("test", "2")
		for _, used := range []int{5, 9, 9} { // two events, and the result
			lost.usedAI(totals(used))
		}
		again.usedAI(totals(20))
		again.usedAI(nil) // the result of an older gavel
		Expect(meter.Usage()).To(Equal(totals(29)))
	})

	It("links to the trace on the live page only", func() {
		begin("test", "7").uses(client.Job{ID: "7", Trace: true})
		begin("lint", "8").uses(client.Job{ID: "8"})
		page := httptest.NewRecorder()
		server.Handler().ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/api/tests", nil))
		var got struct {
			Traces map[string]string `json:"remote_traces"`
		}
		Expect(json.Unmarshal(page.Body.Bytes(), &got)).To(Succeed())
		Expect(got.Traces).To(Equal(map[string]string{"builder/test": "http://builder.lan:58817/" + secret + "/?storage.view=jobs&jobs.id=7"}))

		run := server.Snapshot()
		o.attachRemoteRuns(&run)
		persistRunSnapshot(o.stateRoot, &run, time.Now())
		Expect(o.saveRemoteRun(&remoteJob{runner: "builder"}, &run)).To(Succeed())
		saved, err := filepath.Glob(filepath.Join(o.stateRoot, ".gavel", "*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).NotTo(BeEmpty())
		for _, path := range saved {
			data, err := snapshots.ReadFile(path)
			if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
				continue
			}
			Expect(err).NotTo(HaveOccurred())
			Expect(string(data)).NotTo(ContainSubstring(secret), path)
		}
	})

	It("links to nothing without a saved address", func() {
		o.runners = builderConfig{builder: verify.SSHRunner{Proxy: true, API: "https://builder.lan:2224", DashboardPort: 58817}}
		begin("test", "7").uses(client.Job{ID: "7", Trace: true})
		Expect(o.traces).To(BeEmpty())
	})
})

var _ = Describe("the AI use of saved runs", func() {
	It("adds up once where runs are shown together", func() {
		used := func(model string, input int) []client.AIUsage {
			return []client.AIUsage{{Model: model, InputTokens: input}}
		}
		var merged testui.Snapshot
		for _, ai := range [][]client.AIUsage{used("a", 5), used("a", 7), used("b", 1), nil} {
			merged = mergeSnapshots(merged, testui.Snapshot{Metadata: &testui.SnapshotMetadata{AI: ai}})
		}
		Expect(merged.Metadata.AI).To(Equal([]client.AIUsage{{Model: "a", InputTokens: 12}, {Model: "b", InputTokens: 1}}))
	})
})
