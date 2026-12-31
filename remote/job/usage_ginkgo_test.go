package job

import (
	"context"
	"encoding/json"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

var _ = Describe("what a job's models used", func() {
	valid := Job{Protocol: ProtocolVersion, Kind: KindTest, Frameworks: []string{"go"}}
	totals := func(input int) []client.AIUsage { return []client.AIUsage{{Model: "a", InputTokens: input}} }

	It("is told as it changes, all of it before the result", func() {
		var args []string
		s := serveJobWith(Options{SourceDir: GinkgoT().TempDir(), RunCommand: func(ctx context.Context, spec CommandSpec) (int, error) {
			args = spec.Args
			data, err := json.Marshal(testui.Snapshot{Tests: []parsers.Test{{Name: "TestAI", Passed: true}}})
			err = errors.Join(err, WriteUsage(spec.ExtraFiles[2], totals(5)), snapshots.EncodeZstd(spec.ExtraFiles[1], data), spec.ExtraFiles[1].Close(),
				WriteUsage(spec.ExtraFiles[2], totals(9)), spec.ExtraFiles[2].Close(), spec.ExtraFiles[0].Close())
			<-ctx.Done()
			return 0, err
		}}, func() Job { j := valid; j.ReportUsage = true; return j }())
		var got []Event
		for range 4 {
			event := s.next()
			event.Port, event.Token, event.Data = 0, "", nil
			got = append(got, event)
		}
		Expect(got).To(Equal([]Event{{Event: EventUI}, {Event: EventUsage, AI: totals(5)}, {Event: EventUsage, AI: totals(9)}, {Event: EventResult, Encoding: EncodingZstd}}))
		Expect(args).To(ContainElements("--usage-fd", "5"))
		Expect(json.NewEncoder(s.stdin).Encode(Command{Cmd: CmdShutdown})).To(Succeed())
		Eventually(s.exit).Should(Receive(Equal(0)))
	})

	It("is not told to a client that does not ask, which would fail on it", func() {
		child := newFakeChild(&testui.Snapshot{}, 0) // it refuses a third pipe
		s := serveJob(child, valid, GinkgoT().TempDir())
		Expect([]string{s.next().Event, s.next().Event}).To(Equal([]string{EventUI, EventResult}))
		Expect(s.stdin.Close()).To(Succeed())
		Eventually(s.exit).Should(Receive())
		spec, _ := child.recorded()
		Expect(spec.Args).NotTo(ContainElement("--usage-fd"))
	})

	It("is asked for in a way that a gavel from before it ignores", func() {
		asking := valid
		asking.ReportUsage = true
		line, err := json.Marshal(asking)
		Expect(err).NotTo(HaveOccurred())
		plain, err := json.Marshal(valid)
		Expect(err).NotTo(HaveOccurred())
		Expect(plain).NotTo(ContainSubstring("reportUsage"))
		var old struct {
			Protocol   int      `json:"protocol"`
			Kind       string   `json:"kind"`
			Frameworks []string `json:"frameworks"`
		}
		Expect(json.Unmarshal(line, &old)).To(Succeed()) // as Serve reads a job
		Expect([]any{old.Protocol, old.Kind, old.Frameworks}).To(Equal([]any{valid.Protocol, valid.Kind, valid.Frameworks}))
	})
})
