package query_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/properties"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// printProfile is a stored exec profile printing rows, with declared columns.
func printProfile(name, rows, columns string) string {
	return "profile: " + name + "\nprovider:\n  type: exec\n  options:\n    command: printf\n    args: ['" + rows + "']\ncolumns: " + columns + "\n"
}

// countedRows is n rows {n: 0…n-1} as JSON.
func countedRows(n int) string {
	rows := make([]string, n)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"idx":%d}`, i)
	}
	return "[" + strings.Join(rows, ",") + "]"
}

// recordsDir is a fixture directory with the profiles the record specs read:
// sent (three messages, one re-sent), called (one callback), none (no row),
// and below/at (99 and 100 counted rows, either side of the default
// threshold).
func recordsDir() string {
	GinkgoHelper()
	GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
	dir := GinkgoT().TempDir()
	columns := "[{name: suid}, {name: status, type: number}]"
	writeFile(filepath.Join(dir, ".profiles", "sent.yaml"), printProfile("sent",
		`[{"suid":"a","status":200,"attempt":1},{"suid":"b","status":202,"attempt":1},{"suid":"a","status":200,"attempt":2}]`, columns))
	writeFile(filepath.Join(dir, ".profiles", "called.yaml"), printProfile("called", `[{"suid":"b","status":200}]`, columns))
	writeFile(filepath.Join(dir, ".profiles", "none.yaml"), printProfile("none", `[]`, columns))
	writeFile(filepath.Join(dir, ".profiles", "below.yaml"), printProfile("below", countedRows(records.DefaultThreshold-1), "[{name: idx, type: number}]"))
	writeFile(filepath.Join(dir, ".profiles", "at.yaml"), printProfile("at", countedRows(records.DefaultThreshold), "[{name: idx, type: number}]"))
	return dir
}

// runFixture runs body as dir/records.fixture.yaml and returns every result.
func runFixture(dir, body string, opts fixtures.RunOptions) []fixtures.FixtureResult {
	GinkgoHelper()
	path := filepath.Join(dir, "records.fixture.yaml")
	writeFile(path, body)
	file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
	Expect(err).NotTo(HaveOccurred())
	opts.WorkDir = dir
	results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, opts)
	Expect(err).NotTo(HaveOccurred())
	return results
}

func statusesOf(results []fixtures.FixtureResult) []task.Status {
	statuses := make([]task.Status, len(results))
	for i, result := range results {
		statuses[i] = result.Status
	}
	return statuses
}

func failures(results []fixtures.FixtureResult) string {
	var text string
	for _, result := range results {
		text += result.Name + ": " + result.Error + result.CELTrace + "\n"
	}
	return text
}

// noStore asserts the run created no record store at all.
func noStore(dir string) {
	GinkgoHelper()
	_, err := os.Stat(filepath.Join(dir, ".gavel", "records"))
	Expect(err).To(MatchError(os.ErrNotExist))
}

// recordAll records every query step's result, whatever its size.
const recordAll = "records: {threshold: 0}\n"

const reconcile = `
  - id: missing
    kind: query
    connection: records
    params: {run: "{{.records.run}}"}
    query: >-
      SELECT s.suid, count(*) AS spans FROM records_send_1 s
      WHERE s.stream_id = {{.params.run}} || ':send_1'
        AND NOT EXISTS (SELECT 1 FROM records_called c WHERE c.stream_id = {{.params.run}} || ':called' AND c.suid = s.suid)
      GROUP BY s.suid
`

var _ = Describe("query kind record store", func() {
	It("keeps concurrent foreach queries in separate streams", func() {
		dir, _ := fixtureDir()
		results := runFixture(dir, `kind: Fixture
steps:
  - id: lookup
    kind: query
    foreach: "['a1', 'a3']"
    concurrency: 2
    connection: lab
    records: {threshold: 0}
    params: {guid: "{{.item}}"}
    query: SELECT guid FROM activities WHERE guid = {{.params.guid}}
  - id: check
    kind: query
    connection: lab
    records: {threshold: -1}
    query: SELECT 1 AS checked
    cel: lookup.items[0].rows[0].guid == 'a1' && lookup.items[1].rows[0].guid == 'a3' && lookup.items[0].records.stream != lookup.items[1].records.stream
`, fixtures.RunOptions{})
		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusPASS}), failures(results))
	})

	It("shares an explicit kind across concurrent iterations with independently readable streams", func() {
		dir, _ := fixtureDir()
		results := runFixture(dir, `kind: Fixture
steps:
  - id: seed
    kind: query
    connection: lab
    records: {threshold: 0, kind: activities}
    columns: [{name: guid}]
    query: SELECT guid FROM activities WHERE 0
    cel: rowCount == 0 && records.kind == 'activities'
  - id: lookup
    kind: query
    foreach: "['a1', 'a3', 'absent']"
    concurrency: 3
    connection: lab
    records: {threshold: 0, kind: activities}
    params: {guid: "{{.item}}"}
    query: SELECT guid FROM activities WHERE guid = {{.params.guid}}
  - id: check
    kind: query
    connection: records
    records: {threshold: -1}
    params:
      first: "{{(index .lookup.items 0).records.stream}}"
      second: "{{(index .lookup.items 1).records.stream}}"
      empty: "{{(index .lookup.items 2).records.stream}}"
    query: >-
      SELECT guid, stream_id FROM records_activities
      WHERE stream_id IN ({{.params.first}}, {{.params.second}}, {{.params.empty}})
      ORDER BY guid
    cel: >-
      lookup.items.all(i, i.records.kind == 'activities') &&
      lookup.items[2].rowCount == 0 && rowCount == 2 &&
      rows[0].guid == 'a1' && rows[0].stream_id == lookup.items[0].records.stream &&
      rows[1].guid == 'a3' && rows[1].stream_id == lookup.items[1].records.stream &&
      rows[0].stream_id != rows[1].stream_id
`, fixtures.RunOptions{})
		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
	})

	It("keeps a result one row short of the default threshold as rows, opening no store", func() {
		dir := recordsDir()

		results := runFixture(dir, "kind: Fixture\nsteps:\n  - {id: below, kind: query, query: {profile: below}, cel: \"rowCount == 99 && row.idx == 0\"}\n", fixtures.RunOptions{})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(results[0].Metadata["outputs"]).To(And(Not(HaveKey("records")), HaveKeyWithValue("rows", HaveLen(99))))
		Expect(results[0].Metadata).To(HaveKey(fixtures.ViewMetadataKey))
		noStore(dir)
	})

	It("records a result reaching the default threshold, its report holding the ref alone while a later step reads it lazily", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
steps:
  - {id: at, kind: query, query: {profile: at}}
  - {id: check, kind: query, records: {threshold: -1}, query: {profile: none}, cel: "size(at.rows) == 100 && at.rows[57].idx == 57 && at.records.rowCount == 100"}
`, fixtures.RunOptions{RecordsRun: "run-at"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(results[0].Metadata).ToNot(HaveKey(fixtures.ViewMetadataKey))
		Expect(results[0].Metadata["outputs"]).To(And(
			HaveKeyWithValue("records", And(HaveKeyWithValue("rowCount", BeEquivalentTo(100)), HaveKeyWithValue("stream", "run-at-records:at"),
				HaveKeyWithValue("path", filepath.Join(dir, ".gavel", "records", "run-at-records")))),
			HaveKeyWithValue("columns", ConsistOf("idx")), HaveKeyWithValue("rowCount", BeEquivalentTo(100)),
			Not(HaveKey("rows")), Not(HaveKey("row")), Not(HaveKey("resultSets")), Not(HaveKey("batches"))))
		detail, err := json.Marshal(results[0])
		Expect(err).ToNot(HaveOccurred())
		Expect(string(detail)).ToNot(ContainSubstring(`"idx":57`))
		Expect(len(detail)).To(BeNumerically("<", 4096), "the report carries the ref, not the rows")
	})

	It("records every result under threshold 0, and none under -1", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
records: {threshold: 0}
steps:
  - {id: nothing, kind: query, query: {profile: none}, cel: "records.rowCount == 0"}
  - {id: kept, kind: query, records: {threshold: -1}, query: {profile: at}, cel: "size(rows) == 100 && row.idx == 0"}
`, fixtures.RunOptions{RecordsRun: "run-zero"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(results[0].Metadata["outputs"]).To(HaveKey("records"))
		Expect(results[1].Metadata["outputs"]).To(HaveKeyWithValue("rows", HaveLen(100)))
	})

	It("bounds a limit: 20 step over a 10,000-row source to 20 rows, kept as rows and recording nothing", func() {
		dir := recordsDir()
		writeFile(filepath.Join(dir, ".profiles", "many.yaml"), printProfile("many", countedRows(10_000), "[{name: idx, type: number}]"))

		results := runFixture(dir, "kind: Fixture\nsteps:\n  - {id: preview, kind: query, limit: 20, query: {profile: many}, cel: \"truncated && rowCount == 20 && row.idx == 0\"}\n", fixtures.RunOptions{})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(results[0].Metadata["outputs"]).To(And(Not(HaveKey("records")), HaveKeyWithValue("rows", HaveLen(20))))
		noStore(dir)
	})

	It("records at most limit: rows when the limit is above the threshold", func() {
		dir := recordsDir()
		writeFile(filepath.Join(dir, ".profiles", "many.yaml"), printProfile("many", countedRows(1_000), "[{name: idx, type: number}]"))

		results := runFixture(dir, "kind: Fixture\nsteps:\n  - {id: bounded, kind: query, limit: 150, query: {profile: many}, cel: \"truncated && records.rowCount == 150\"}\n", fixtures.RunOptions{RecordsRun: "run-bounded"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
	})

	It("fails a $cel value whose result is more recorded rows than records.warnRows, naming the step", func() {
		properties.Set(records.WarnRowsProperty, 2)
		DeferCleanup(func() { properties.Set(records.WarnRowsProperty, records.DefaultThreshold*100) })
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
`+recordAll+`steps:
  - {id: sent, kind: query, query: {profile: sent}}
  - {id: preview, kind: query, records: {threshold: -1}, query: {profile: none}, params: {rows: {$cel: "sent.rows"}}}
`, fixtures.RunOptions{RecordsRun: "run-value"})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusERR}), failures(results))
		Expect(results[1].Error).To(And(ContainSubstring(`the 3 recorded rows of step "sent" cannot become a value`), ContainSubstring("limit:")))
	})

	It("gives truncated and rowCount at the top of the outputs in both modes", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
steps:
  - {id: kept, kind: query, query: {profile: sent}, cel: "!truncated && rowCount == 3"}
  - {id: recorded, kind: query, records: {threshold: 0}, query: {profile: sent}, cel: "!truncated && rowCount == 3"}
`, fixtures.RunOptions{RecordsRun: "run-modes"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
	})

	It("fails a rows-mode step's records reference naming the step and its mode", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
steps:
  - {id: callbacks, kind: query, query: {profile: sent}, cel: "!records.truncated"}
`, fixtures.RunOptions{RecordsRun: "run-absent"})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusERR}), failures(results))
		Expect(results[0].Error).To(And(ContainSubstring(`step "callbacks" kept its 3 rows in memory`), ContainSubstring("threshold 100"), ContainSubstring("records: {threshold: 0}")))
		Expect(results[0].Metadata["outputs"]).ToNot(HaveKey("records"))
	})

	It("fails a template reading a rows-mode step's records ref with the same reason", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
steps:
  - {id: callbacks, kind: query, query: {profile: sent}}
  - {id: joined, kind: query, connection: records, params: {stream: "{{.callbacks.records.stream}}"}, query: "SELECT {{.params.stream}} AS s"}
`, fixtures.RunOptions{RecordsRun: "run-absent-template"})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusERR}), failures(results))
		Expect(results[1].Error).To(ContainSubstring(`step "callbacks" kept its 3 rows in memory`))
	})

	It("records each step's rows under its sanitised id for a later step to join through connection: records", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
`+recordAll+`steps:
  - {id: send-1, kind: query, query: {profile: sent}, cel: "records.kind == 'send_1' && records.rowCount == 3"}
  - {id: called, kind: query, query: {profile: called}}
  - {id: nothing, kind: query, query: {profile: none}, cel: "records.rowCount == 0"}
`+reconcile+`    records: {threshold: -1}
    cel: "rowCount == 1 && row.suid == 'a' && row.spans == 2"
  - id: empty
    kind: query
    connection: records
    query: SELECT suid, status FROM records_nothing
    cel: rowCount == 0
`, fixtures.RunOptions{RecordsRun: "run-spec"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(filepath.Join(dir, ".gavel", "records", "run-spec-records")).To(BeADirectory())
	})

	It("ranges a Go template over a recorded step's rows", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
`+recordAll+`steps:
  - {id: sent, kind: query, query: {profile: sent}}
  - id: listed
    kind: query
    records: {threshold: -1}
    connection: records
    params: {suids: "{{ range .sent.rows }}{{ .suid }}{{ end }}"}
    query: SELECT {{.params.suids}} AS suids
    cel: row.suids == 'aba'
`, fixtures.RunOptions{RecordsRun: "run-range"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
	})

	It("warns the reading step once when an expression reads more recorded rows than records.warnRows", func() {
		properties.Set(records.WarnRowsProperty, 2)
		DeferCleanup(func() { properties.Set(records.WarnRowsProperty, records.DefaultThreshold*100) })
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
`+recordAll+`steps:
  - {id: sent, kind: query, query: {profile: sent}}
  - {id: check, kind: query, records: {threshold: -1}, query: {profile: none}, cel: "sent.rows.all(r, r.status >= 200)"}
`, fixtures.RunOptions{RecordsRun: "run-warn"})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusWarning}), failures(results))
		Expect(results[1].Children).To(HaveLen(1))
		Expect(results[1].Children[0].Results.Error).To(And(ContainSubstring(`step "sent"`), ContainSubstring("sent.rows.all(r, r.status >= 200)"), ContainSubstring("connection: records")))
	})

	It("keeps only the rows of a wait:'s last observation", func() {
		dir := recordsDir()
		script := filepath.Join(dir, "poll.sh")
		// Each poll prints one row more than the last: 1, 2, 3, …
		writeFile(script, "echo x >> "+filepath.Join(dir, "polls")+"\nn=$(wc -l < "+filepath.Join(dir, "polls")+")\n"+
			"printf '['; i=0; while [ $i -lt $n ]; do [ $i -gt 0 ] && printf ','; printf '{\"n\":%d}' $i; i=$((i+1)); done; printf ']'\n")
		writeFile(filepath.Join(dir, ".profiles", "polled.yaml"), "profile: polled\nprovider:\n  type: exec\n  options:\n    command: sh\n    args: ['"+script+"']\n")

		results := runFixture(dir, `
kind: Fixture
`+recordAll+`steps:
  - id: polled
    kind: query
    query: {profile: polled}
    wait: {until: "records.rowCount >= 3", interval: 10ms, timeout: 10s}
  - id: stored
    kind: query
    records: {threshold: -1}
    connection: records
    params: {run: "{{.records.run}}"}
    query: SELECT count(*) AS n FROM records_polled WHERE stream_id = {{.params.run}} || ':polled'
    cel: row.n == 3
`, fixtures.RunOptions{})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
	})

	It("records a failed CEL's variables and trace without a recorded step's rows", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
`+recordAll+`steps:
  - {id: sent, kind: query, query: {profile: sent}}
  - {id: check, kind: query, records: {threshold: -1}, query: {profile: none}, cel: "size(sent.rows) == 5"}
`, fixtures.RunOptions{RecordsRun: "run-cel"})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusFAIL}), failures(results))
		vars := results[1].CELVars
		Expect(vars["sent"]).To(And(HaveKey("records"), Not(HaveKey("rows"))))
		Expect(vars["steps"]).To(HaveKeyWithValue("sent", Not(HaveKey("rows"))))
		Expect(results[1].CELTrace).To(And(ContainSubstring("records(sent, 3 rows)"), Not(ContainSubstring(`"suid"`))))
	})

	It("reopens a named store, each run its own stream beside the earlier ones", func() {
		dir := recordsDir()
		body := `
kind: Fixture
records: {name: reconcile, threshold: 0}
steps:
  - {id: send-1, kind: query, query: {profile: sent}}
  - id: runs
    kind: query
    records: {threshold: -1}
    connection: records
    query: SELECT count(DISTINCT stream_id) AS runs, count(*) AS n FROM records_send_1
`
		runFixture(dir, body, fixtures.RunOptions{RecordsRun: "run-first"})

		results := runFixture(dir, body+"    cel: row.runs == 2 && row.n == 6\n", fixtures.RunOptions{RecordsRun: "run-second"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(filepath.Join(dir, ".gavel", "records", "reconcile")).To(BeADirectory())
	})

	It("resumes into the per-run store the reused steps recorded into, as a run of its own", func() {
		dir := recordsDir()
		body := `
kind: Fixture
records: {threshold: 0}
steps:
  - {id: sent, kind: query, query: {profile: sent}}
  - id: check
    kind: query
    records: {threshold: -1}
    connection: records
    query: SELECT count(DISTINCT stream_id) AS runs, count(*) AS n FROM records_sent
    cel: size(sent.rows) == 3 && row.runs == 1 && row.n == 3
`
		first := runFixture(dir, body, fixtures.RunOptions{RecordsRun: "run-first"})
		Expect(statusesOf(first)).To(HaveEach(task.StatusPASS), failures(first))
		raw, err := json.Marshal(first[0].Metadata["outputs"])
		Expect(err).ToNot(HaveOccurred())
		var outputs map[string]any
		Expect(json.Unmarshal(raw, &outputs)).To(Succeed())

		resume := fixtures.Resume{FromStep: "check", Prior: map[string]fixtures.PriorStep{"sent": {Outputs: outputs}}}
		results := runFixture(dir, body, fixtures.RunOptions{RecordsRun: "run-second", Resume: &resume})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(filepath.Join(dir, ".gavel", "records", "run-second-records")).ToNot(BeADirectory())
	})

	It("fails a step whose rows change a column's type, naming the step, the column and both types", func() {
		dir := recordsDir()
		writeFile(filepath.Join(dir, ".profiles", "mixed.yaml"), printProfile("mixed", `[{"code":200},{"code":"OK"}]`, "[{name: id}]"))

		results := runFixture(dir, "kind: Fixture\n"+recordAll+"steps:\n  - {id: mixed, kind: query, query: {profile: mixed}}\n", fixtures.RunOptions{})

		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).ToNot(Equal(task.StatusPASS))
		Expect(results[0].Error).To(And(ContainSubstring("query step mixed"), ContainSubstring(`"code"`), ContainSubstring("string"), ContainSubstring("number")))
	})

	It("refuses a fixture connection named records, which names the record store", func() {
		dir := recordsDir()

		results := runFixture(dir, "kind: Fixture\nconnections: {records: {type: sqlite, url: x.db}}\nsteps:\n  - {id: sent, kind: query, query: {profile: sent}}\n", fixtures.RunOptions{})

		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).ToNot(Equal(task.StatusPASS))
		Expect(results[0].Error).To(ContainSubstring("connections.records"))
	})
})
