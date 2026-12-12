package records_test

import (
	"context"
	"encoding/json"

	cdbquery "github.com/flanksource/commons-db/query"
	_ "github.com/flanksource/commons-db/query/providers"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gomplate/v4"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures/records"
)

// recordedRows records n rows {n, even} as step sent and returns its lazy rows.
func recordedRows(n int) *records.Rows {
	GinkgoHelper()
	store, err := records.Open(records.Location{WorkDir: GinkgoT().TempDir(), Run: "run-rows"})
	Expect(err).ToNot(HaveOccurred())
	DeferCleanup(store.Close)
	sink, err := store.Sink(records.SinkOptions{Step: "sent", Kind: "sent"})
	Expect(err).ToNot(HaveOccurred())
	ctx := context.Background()
	Expect(sink.Open(ctx, []cdbquery.ColumnDef{{Name: "n", Type: cdbquery.ColumnTypeNumber}, {Name: "even", Type: cdbquery.ColumnTypeBoolean}})).To(Succeed())
	page := make([]cdbquery.Row, 0, n)
	for i := range n {
		page = append(page, cdbquery.Row{"n": i, "even": i%2 == 0})
	}
	Expect(sink.Write(ctx, page)).To(Succeed())
	Expect(sink.Close(ctx, false)).To(Succeed())
	rows, err := store.Rows("sent", records.Ref{Store: "run-rows", Path: store.Path(), Kind: "sent", Stream: store.Stream("sent"),
		RowCount: int64(n), Columns: []string{"n", "even"}})
	Expect(err).ToNot(HaveOccurred())
	return rows
}

func eval(expression string, rows *records.Rows) any {
	GinkgoHelper()
	out, err := gomplate.RunExpression(map[string]any{"sent": map[string]any{"rows": rows}}, gomplate.Template{Expression: expression})
	Expect(err).ToNot(HaveOccurred())
	return out
}

var _ = Describe("a recorded step's lazy rows", func() {
	const total = 1200 // more than one page of reads

	It("answers size() from the recorded count without reading a row", func() {
		rows := recordedRows(total)

		Expect(eval("size(sent.rows)", rows)).To(BeEquivalentTo(total))
		Expect(rows.Reads()).To(BeZero())
	})

	It("reads one row for an index", func() {
		rows := recordedRows(total)

		Expect(eval("sent.rows[701].n", rows)).To(BeEquivalentTo(701))
		Expect(rows.Reads()).To(BeEquivalentTo(1))
	})

	It("streams all over every page in one pass, and exists stops at the page holding its match", func() {
		rows := recordedRows(total)

		Expect(eval("sent.rows.all(r, r.n >= 0)", rows)).To(BeTrue())
		Expect(rows.Reads()).To(BeEquivalentTo(total))
		Expect(eval("sent.rows.filter(r, r.even).size()", rows)).To(BeEquivalentTo(total / 2))

		fresh := recordedRows(total)
		Expect(eval("sent.rows.exists(r, r.n == 3)", fresh)).To(BeTrue())
		Expect(fresh.Reads()).To(BeNumerically("<", total), "exists read the first page, not the stream")
	})

	It("ranges in a Go template over its iter.Seq", func() {
		rows := recordedRows(3)

		out, err := gomplate.RunTemplate(map[string]any{"rows": rows.TemplateValue()},
			gomplate.Template{Template: "{{ range .rows }}{{ .n }},{{ end }}"})

		Expect(err).ToNot(HaveOccurred())
		Expect(out).To(Equal("0,1,2,"))
	})

	It("becomes a list of its rows, with a warning, when an expression's result is the rows themselves", func() {
		rows := recordedRows(3)

		Expect(eval("sent.rows", rows)).To(Equal([]any{
			map[string]any{"n": float64(0), "even": true}, map[string]any{"n": float64(1), "even": false}, map[string]any{"n": float64(2), "even": true},
		}))
		Expect(rows.Err()).ToNot(HaveOccurred())
		Expect(rows.TakeWarnings()).To(ConsistOf(ContainSubstring(`the 3 recorded rows of step "sent" were materialized`)))
	})

	It("refuses to become a value past records.warnRows, failing loudly instead of yielding its ref", func() {
		properties.Set(records.WarnRowsProperty, 2)
		DeferCleanup(func() { properties.Set(records.WarnRowsProperty, records.DefaultThreshold*100) })
		rows := recordedRows(3)

		Expect(eval("sent.rows", rows)).To(BeEmpty())
		Expect(rows.Err()).To(MatchError(And(ContainSubstring(`the 3 recorded rows of step "sent" cannot become a value`), ContainSubstring("limit:"))))
		Expect(rows.Reads()).To(BeZero())
	})

	It("marshals as its ref, never its rows", func() {
		rows := recordedRows(3)

		raw, err := json.Marshal(map[string]any{"rows": rows})

		Expect(err).ToNot(HaveOccurred())
		Expect(string(raw)).To(And(ContainSubstring(`"stream":"run-rows:sent"`), ContainSubstring(`"rowCount":3`), Not(ContainSubstring(`"even"`+":"))))
		Expect(rows.Reads()).To(BeZero())
	})

	It("warns once per expression reading past the limit", func() {
		rows := recordedRows(3)

		rows.NoteReads("sent.rows.all(r, r.n >= 0)", 3, 2)
		rows.NoteReads("sent.rows.all(r, r.n >= 0)", 3, 2)
		rows.NoteReads("size(sent.rows) > 0", 1, 2)

		warnings := rows.TakeWarnings()
		Expect(warnings).To(HaveLen(1))
		Expect(warnings[0]).To(And(ContainSubstring(`step "sent"`), ContainSubstring("sent.rows.all(r, r.n >= 0)"), ContainSubstring("connection: records")))
		Expect(rows.TakeWarnings()).To(BeEmpty())
	})

	It("refuses a ref into another store than the one it reads", func() {
		store, err := records.Open(records.Location{WorkDir: GinkgoT().TempDir(), Run: "run-other"})
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(store.Close)

		_, err = store.Rows("sent", records.Ref{Path: "/elsewhere", Kind: "sent", Stream: "run-x:sent"})

		Expect(err).To(MatchError(ContainSubstring("/elsewhere")))
	})
})
