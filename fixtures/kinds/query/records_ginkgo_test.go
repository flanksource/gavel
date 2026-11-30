package query_test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// printProfile is a stored exec profile printing rows, with declared columns.
func printProfile(name, rows, columns string) string {
	return "profile: " + name + "\nprovider:\n  type: exec\n  options:\n    command: printf\n    args: ['" + rows + "']\ncolumns: " + columns + "\n"
}

// recordsDir is a fixture directory with the profiles the record specs read:
// sent (three messages, one re-sent), called (one callback) and none (no row).
func recordsDir() string {
	GinkgoHelper()
	GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
	dir := GinkgoT().TempDir()
	columns := "[{name: suid}, {name: status, type: number}]"
	writeFile(filepath.Join(dir, ".profiles", "sent.yaml"), printProfile("sent",
		`[{"suid":"a","status":200,"attempt":1},{"suid":"b","status":202,"attempt":1},{"suid":"a","status":200,"attempt":2}]`, columns))
	writeFile(filepath.Join(dir, ".profiles", "called.yaml"), printProfile("called", `[{"suid":"b","status":200}]`, columns))
	writeFile(filepath.Join(dir, ".profiles", "none.yaml"), printProfile("none", `[]`, columns))
	return dir
}

// runFixture runs body as dir/records.fixture.yaml and returns every result.
func runFixture(dir, body string, opts fixtures.RunOptions) []fixtures.FixtureResult {
	GinkgoHelper()
	path := filepath.Join(dir, "records.fixture.yaml")
	writeFile(path, body)
	file, err := fixtures.ParseFixtureFile(path)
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
	It("records each step's rows under its sanitised id for a later step to join through connection: records", func() {
		dir := recordsDir()

		results := runFixture(dir, `
kind: Fixture
steps:
  - {id: send-1, kind: query, query: {profile: sent}, limit: 1, cel: "rowCount == 1 && truncated && records.kind == 'send_1' && records.rowCount == 3"}
  - {id: called, kind: query, query: {profile: called}}
  - {id: nothing, kind: query, query: {profile: none}, cel: "records.rowCount == 0"}
`+reconcile+`    cel: "rowCount == 1 && row.suid == 'a' && row.spans == 2"
  - id: empty
    kind: query
    connection: records
    query: SELECT suid, status FROM records_nothing
    cel: rowCount == 0
`, fixtures.RunOptions{RecordsRun: "run-spec"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(filepath.Join(dir, ".gavel", "records", "run-spec-records")).To(BeADirectory())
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
steps:
  - id: polled
    kind: query
    query: {profile: polled}
    wait: {until: "rowCount >= 3", interval: 10ms, timeout: 10s}
  - id: stored
    kind: query
    connection: records
    params: {run: "{{.records.run}}"}
    query: SELECT count(*) AS n FROM records_polled WHERE stream_id = {{.params.run}} || ':polled'
    cel: row.n == 3
`, fixtures.RunOptions{})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
	})

	It("records nothing for record: false, so the fixture opens no store", func() {
		dir := recordsDir()

		results := runFixture(dir, "kind: Fixture\nsteps:\n  - {id: sent, kind: query, record: false, query: {profile: sent}, cel: rowCount == 3}\n", fixtures.RunOptions{})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(results[0].Metadata["outputs"]).ToNot(HaveKey("records"))
		_, err := os.Stat(filepath.Join(dir, ".gavel", "records"))
		Expect(err).To(MatchError(os.ErrNotExist))
	})

	It("reopens a named store, each run its own stream beside the earlier ones", func() {
		dir := recordsDir()
		body := `
kind: Fixture
records: reconcile
steps:
  - {id: send-1, kind: query, query: {profile: sent}}
  - id: runs
    kind: query
    connection: records
    query: SELECT count(DISTINCT stream_id) AS runs, count(*) AS n FROM records_send_1
`
		runFixture(dir, body, fixtures.RunOptions{RecordsRun: "run-first"})

		results := runFixture(dir, body+"    cel: row.runs == 2 && row.n == 6\n", fixtures.RunOptions{RecordsRun: "run-second"})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(filepath.Join(dir, ".gavel", "records", "reconcile")).To(BeADirectory())
	})

	It("fails a step whose rows change a column's type, naming the step, the column and both types", func() {
		dir := recordsDir()
		writeFile(filepath.Join(dir, ".profiles", "mixed.yaml"), printProfile("mixed", `[{"code":200},{"code":"OK"}]`, "[{name: id}]"))

		results := runFixture(dir, "kind: Fixture\nsteps:\n  - {id: mixed, kind: query, query: {profile: mixed}}\n", fixtures.RunOptions{})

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
