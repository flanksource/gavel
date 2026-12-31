package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/snapshots"
)

var _ = Describe("what a job uses", func() {
	totals := []client.AIUsage{{Model: "a", InputTokens: 5}}

	DescribeTable("comes with its events, if its gavel tells", func(events string, want [][]client.AIUsage) {
		var result bytes.Buffer
		Expect(snapshots.EncodeZstd(&result, []byte(`{"status": {"running": false}}`))).To(Succeed())
		line, err := json.Marshal(job.Event{Event: job.EventResult, Encoding: job.EncodingZstd, Data: result.Bytes()})
		Expect(err).NotTo(HaveOccurred())
		var asked job.Job
		session := scriptedSession(nil, func(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
			commands := json.NewDecoder(req.Stdin)
			Expect(commands.Decode(&asked)).To(Succeed())
			code, err := answer(events+string(line)+"\n", 0, nil)(ctx, req)
			return code, errors.Join(err, commands.Decode(&job.Command{})) // the shutdown
		})
		var got [][]client.AIUsage
		_, _, err = session.Run(context.Background(), job.Job{Kind: job.KindTest}, RunJobOptions{Stderr: GinkgoWriter, OnUsage: func(ai []client.AIUsage) { got = append(got, ai) }})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(want))
		Expect(asked.ReportUsage).To(BeTrue())
	},
		Entry("a new one", `{"event":"usage","ai":[{"model":"a","inputTokens":5}]}`+"\n", [][]client.AIUsage{totals}),
		Entry("one from before it could", "", nil),
	)

	It("comes from the builder with each state of the job, the last one included", func() {
		var got []client.Job
		w := &builderWorkspace{builder: &builder{name: "builder"}}
		output := w.output(RunJobOptions{Stderr: GinkgoWriter, OnBuilderJob: func(now client.Job) { got = append(got, now) }})
		running, ended := client.Job{ID: "7", State: client.StateRunning, Trace: true}, client.Job{ID: "7", State: client.StateSuccess, Usage: &client.Usage{CPUSeconds: 3}, AI: totals}
		relay := func(name string, state client.Job) {
			data, err := json.Marshal(state)
			Expect(err).NotTo(HaveOccurred())
			Expect(output.relay(client.Event{Name: name, Data: data})).To(Succeed())
		}
		relay(client.EventState, running)
		relay(client.EventDone, ended)
		Expect(got).To(Equal([]client.Job{running, ended}))
	})
})
