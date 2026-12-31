package testui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
)

var _ = Describe("the AI use of the run on the page", func() {
	used := func(input int) []client.AIUsage { return []client.AIUsage{{Model: "a", InputTokens: input}} }
	meterOf := func(input int) *aiuse.Meter {
		meter := &aiuse.Meter{}
		meter.Report("x", used(input))
		return meter
	}

	It("is that of the run which is shown, not of the one before, and survives saving", func() {
		server, first := NewServer(), meterOf(5)
		server.BeginRun("initial")
		server.CountAIUse(first)
		Expect(server.Snapshot().Metadata.AI).To(Equal(used(5)))
		first.Report("x", used(7)) // totals replace earlier ones
		Expect(server.Snapshot().Metadata.AI).To(Equal(used(7)))
		saved := server.Snapshot()

		server.BeginRun("rerun")
		Expect(server.Snapshot().Metadata.AI).To(BeNil())
		first.Report("late", used(1))
		server.CountAIUse(meterOf(3))
		Expect(server.Snapshot().Metadata.AI).To(Equal(used(3)))

		for range 2 {
			server.LoadSnapshot(saved)
			Expect(server.Snapshot().Metadata.AI).To(Equal(used(7)))
		}
	})

	It("tells the page when it changes", func() {
		server, meter := NewServer(), &aiuse.Meter{}
		server.BeginRun("initial")
		server.CountAIUse(meter)
		before := server.revision.Load()
		meter.Report("x", used(5))
		Eventually(server.revision.Load, "3s").Should(BeNumerically(">", before))
		server.BeginRun("rerun") // ends the updates
	})
})

var _ = Describe("links to the traces of remote work", func() {
	const secret = "http://builder.lan:58817/PRIVATEPATH/?storage.view=jobs&jobs.id=7"

	It("are on the live page, and in nothing that is saved or served to others", func() {
		server := NewServer()
		server.BeginRun("initial")
		server.SetRemoteWork([]RemoteWork{{ID: "builder/test", Runner: "builder", Job: "7"}})
		server.SetRemoteTraces(map[string]string{"builder/test": secret})
		page := func() string {
			answer := httptest.NewRecorder()
			server.Handler().ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/api/tests", nil))
			Expect(answer.Code).To(Equal(http.StatusOK))
			return answer.Body.String()
		}
		var got struct {
			Traces map[string]string `json:"remote_traces"`
		}
		Expect(json.Unmarshal([]byte(page()), &got)).To(Succeed())
		Expect(got.Traces).To(Equal(map[string]string{"builder/test": secret}))
		Expect(json.Marshal(server.Snapshot())).NotTo(ContainSubstring("PRIVATEPATH"))
		server.SetReadOnly()
		Expect(page()).NotTo(ContainSubstring("PRIVATEPATH"))
	})
})
