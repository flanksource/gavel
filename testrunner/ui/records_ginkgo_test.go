package testui_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"

	cdbquery "github.com/flanksource/commons-db/query"
	_ "github.com/flanksource/commons-db/query/providers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// recordedStep records n rows {id} as step sent into a fresh store and
// returns the fixture step node a run shows for it.
func recordedStep(n int) parsers.Test {
	GinkgoHelper()
	return presentedStep(n, nil)
}

// presentedStep is recordedStep whose ref carries presentation, as a step
// whose profile declared it does.
func presentedStep(n int, presentation []cdbquery.ColumnDef) parsers.Test {
	GinkgoHelper()
	store, err := records.Open(records.Location{WorkDir: GinkgoT().TempDir(), Run: "run-ui"})
	Expect(err).ToNot(HaveOccurred())
	DeferCleanup(store.Close)
	sink, err := store.Sink(records.SinkOptions{Step: "sent", Kind: "sent"})
	Expect(err).ToNot(HaveOccurred())
	ctx := context.Background()
	Expect(sink.Open(ctx, []cdbquery.ColumnDef{{Name: "id", Type: cdbquery.ColumnTypeNumber}})).To(Succeed())
	rows := make([]cdbquery.Row, n)
	for i := range rows {
		rows[i] = cdbquery.Row{"id": i}
	}
	Expect(sink.Write(ctx, rows)).To(Succeed())
	Expect(sink.Close(ctx, false)).To(Succeed())
	ref := records.Ref{Store: "run-ui", Path: store.Path(), Kind: "sent", Stream: store.Stream("sent"), RowCount: int64(n), Columns: []string{"id"},
		Presentation: presentation}
	held, err := ref.Map()
	Expect(err).ToNot(HaveOccurred())
	return parsers.Test{Name: "sent", Framework: parsers.Fixture, Detail: map[string]any{"outputs": map[string]any{"records": held}}}
}

var _ = Describe("the record stores mount", func() {
	get := func(server *testui.Server, path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}

	It("pages a recorded step's stream from the store its ref names, listing the mount in the status", func() {
		server := testui.NewServer()
		server.SetResults([]parsers.Test{{Name: "fixture", Children: parsers.Tests{recordedStep(250)}}})
		DeferCleanup(server.CloseTraces) // before the store's temp dir goes
		Expect(get(server, "/api/tests").Code).To(Equal(http.StatusOK), "a snapshot encoded before the store opens")

		path := testui.RecordsMount + "/run-ui/api/v1/profile/" + url.PathEscape("records/sent") +
			"?stream=" + url.QueryEscape("run-ui:sent") + "&limit=50&offset=100&sort=seq&order=asc"
		response := get(server, path)

		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var rows []map[string]any
		Expect(json.Unmarshal(response.Body.Bytes(), &rows)).To(Succeed())
		Expect(rows).To(HaveLen(50))
		Expect(rows[0]).To(HaveKeyWithValue("id", BeEquivalentTo(100)))
		var snapshot testui.Snapshot
		Expect(json.Unmarshal(get(server, "/api/tests").Body.Bytes(), &snapshot)).To(Succeed())
		Expect(snapshot.Status.Records).To(Equal(map[string]testui.RecordStore{"run-ui": {Mount: testui.RecordsMount + "/run-ui"}}))
	})

	It("serves a recorded step's columns as its ref presents them", func() {
		server := testui.NewServer()
		server.SetResults([]parsers.Test{presentedStep(3, []cdbquery.ColumnDef{{Name: "id", Label: "Message number",
			Filter: &cdbquery.ColumnFilterDef{Kind: cdbquery.ColumnFilterKindRange}}})})
		DeferCleanup(server.CloseTraces)

		response := get(server, testui.RecordsMount+"/run-ui/api/openapi.json")

		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(response.Body.String()).To(ContainSubstring("Message number"))
	})

	It("serves recorded transform inputs alongside inline outputs", func() {
		server := testui.NewServer()
		test := recordedStep(3)
		detail := test.Detail.(map[string]any)
		ref := detail["outputs"].(map[string]any)["records"]
		detail["outputs"] = map[string]any{"rows": []string{"processed"}, "rowCount": 1}
		detail["query"] = map[string]any{"sourceRecords": ref, "transform": "string(row.id)"}
		server.SetResults([]parsers.Test{test})
		DeferCleanup(server.CloseTraces)

		path := testui.RecordsMount + "/run-ui/api/v1/profile/" + url.PathEscape("records/sent") +
			"?stream=" + url.QueryEscape("run-ui:sent")
		response := get(server, path)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var rows []map[string]any
		Expect(json.Unmarshal(response.Body.Bytes(), &rows)).To(Succeed())
		Expect(rows).To(HaveLen(3))
	})

	It("refuses to serve a store whose ref presents a column the step did not record", func() {
		server := testui.NewServer()
		server.SetResults([]parsers.Test{presentedStep(1, []cdbquery.ColumnDef{{Name: "latency", Label: "Latency"}})})
		DeferCleanup(server.CloseTraces)

		response := get(server, testui.RecordsMount+"/run-ui/api/openapi.json")

		Expect(response.Code).To(Equal(http.StatusNotFound))
		Expect(response.Body.String()).To(And(ContainSubstring(`step kind "sent"`), ContainSubstring("latency")))
	})

	It("refuses a store no step of the run recorded into", func() {
		server := testui.NewServer()
		server.SetResults([]parsers.Test{recordedStep(1)})

		response := get(server, testui.RecordsMount+"/elsewhere/api/v1/profile/x")

		Expect(response.Code).To(Equal(http.StatusNotFound))
		Expect(response.Body.String()).To(ContainSubstring(`no step of this run recorded into a record store named "elsewhere"`))
	})
})
