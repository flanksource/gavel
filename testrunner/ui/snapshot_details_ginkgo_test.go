package testui_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// queryDetail is a query step's detail whose outputs hold n rows.
func queryDetail(n int) json.RawMessage {
	GinkgoHelper()
	rows := make([]any, n)
	for i := range rows {
		rows[i] = map[string]any{"id": i, "ref": strings.Repeat("x", 80)}
	}
	raw, err := json.Marshal(map[string]any{
		"step": map[string]any{"id": "lint", "kind": "query"}, "outputs": map[string]any{"rows": rows, "rowCount": n},
	})
	Expect(err).NotTo(HaveOccurred())
	return raw
}

func snapshotOf(handler http.Handler, target string) testui.Snapshot {
	GinkgoHelper()
	response := get(handler, target)
	Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
	var snapshot testui.Snapshot
	Expect(json.Unmarshal(response.Body.Bytes(), &snapshot)).To(Succeed())
	return snapshot
}

var _ = Describe("deferred step details", func() {
	const deferred = "/api/tests?details=deferred"
	var (
		server *testui.Server
		large  json.RawMessage
	)

	BeforeEach(func() {
		large = queryDetail(2000)
		server = testui.NewServer()
		server.SetResults([]parsers.Test{{Name: "purge", Framework: parsers.Fixture, Children: parsers.Tests{
			{Name: "lint", Framework: parsers.Fixture, Passed: true, Detail: large,
				Attempts: []parsers.TestAttempt{{Failed: true, Detail: queryDetail(1000)}}},
			{Name: "small", Framework: parsers.Fixture, Passed: true, Detail: queryDetail(1)},
		}}})
	})

	It("leaves a large value out of the snapshot and serves the whole detail by its id", func() {
		steps := snapshotOf(server.Handler(), deferred).Tests[0].Children

		Expect(steps[0].Detail).To(Equal(map[string]any{"step": map[string]any{"id": "lint", "kind": "query"}}))
		Expect(steps[0].DetailDeferred).To(HaveField("Bytes", len(large)))
		response := get(server.Handler(), testui.DetailsMount+steps[0].DetailDeferred.ID)
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(MatchJSON(string(large)))

		attempt := steps[0].Attempts[0]
		Expect(attempt.Detail).NotTo(HaveKey("outputs"))
		Expect(get(server.Handler(), testui.DetailsMount+attempt.DetailDeferred.ID).Body.String()).To(MatchJSON(string(queryDetail(1000))))
	})

	It("keeps a small detail whole", func() {
		small := snapshotOf(server.Handler(), deferred).Tests[0].Children[1]

		Expect(small.DetailDeferred).To(BeNil())
		Expect(small.Detail).To(HaveKey("outputs"))
	})

	It("sends every detail whole to a client that does not ask to defer them", func() {
		snapshotOf(server.Handler(), deferred)
		step := snapshotOf(server.Handler(), "/api/tests").Tests[0].Children[0]

		Expect(step.DetailDeferred).To(BeNil())
		Expect(step.Detail).To(HaveKey("outputs"))
	})

	It("keeps a detail's id while other steps change, and drops it once the step's detail does", func() {
		id := snapshotOf(server.Handler(), deferred).Tests[0].Children[0].DetailDeferred.ID
		server.SetResults([]parsers.Test{{Name: "lint", Framework: parsers.Fixture, Detail: large}, {Name: "new"}})
		Expect(snapshotOf(server.Handler(), deferred).Tests[0].DetailDeferred.ID).To(Equal(id))

		server.SetResults([]parsers.Test{{Name: "lint", Framework: parsers.Fixture, Detail: queryDetail(1500)}})
		Expect(get(server.Handler(), testui.DetailsMount+id).Code).To(Equal(http.StatusOK), "a page still showing the last frame can read it")
		snapshotOf(server.Handler(), deferred)
		Expect(get(server.Handler(), testui.DetailsMount+id).Code).To(Equal(http.StatusNotFound))
	})

	It("serves a deferred detail of a read-only run, before any snapshot was read", func() {
		id := snapshotOf(server.Handler(), deferred).Tests[0].Children[0].DetailDeferred.ID
		reopened := testui.NewServer()
		reopened.SetResults([]parsers.Test{{Name: "lint", Framework: parsers.Fixture, Detail: large}})
		reopened.SetReadOnly()

		Expect(get(reopened.Handler(), testui.DetailsMount+id).Code).To(Equal(http.StatusOK))
	})

	It("defers them on the stream too", func() {
		server.MarkDone()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		recorder := httptest.NewRecorder()
		server.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/tests/stream?details=deferred", nil).WithContext(ctx))

		Expect(recorder.Body.String()).To(ContainSubstring(`"detail_deferred"`))
		Expect(recorder.Body.Len()).To(BeNumerically("<", 10_000))
	})

	It("rejects a details mode it does not know", func() {
		response := get(server.Handler(), "/api/tests?details=none")
		Expect(response.Code).To(Equal(http.StatusBadRequest))
		Expect(response.Body.String()).To(ContainSubstring(fmt.Sprintf("%q", "none")))
	})
})
