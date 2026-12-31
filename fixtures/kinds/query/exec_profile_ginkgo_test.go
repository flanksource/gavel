package query_test

import (
	"path/filepath"

	"github.com/flanksource/clicky/task"
	cdbexec "github.com/flanksource/commons-db/query/providers/exec"
	"github.com/flanksource/commons/properties"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// execProfile is a stored profile whose provider prints two rows and needs no connection.
const execProfile = `profile: p
provider:
  type: exec
  options:
    command: printf
    args: ['[{"name":"a"},{"name":"b"}]']
`

const execRows = `
kind: Fixture
steps:
  - id: rows
    kind: query
    query: {profile: p}
    cel: rowCount == 2 && rows[0].name == 'a' && rows[1].name == 'b' && size(connection) == 0
`

// siteProfile prints $SITE as a row.
const siteProfile = `profile: site
provider:
  type: exec
  options:
    command: sh
    args: [-c, 'printf "{\"site\":\"%s\"}" "$SITE"']
`

var _ = Describe("query kind with a connection-less stored profile", func() {
	It("runs an exec profile in a fixture that declares no connections", func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		writeFile(filepath.Join(dir, ".profiles", "p.yaml"), execProfile)

		result := runYAML(dir, execRows, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	It("forwards exec diagnostics and retains recorded rows when the command fails", func() {
		dir := recordsDir()
		writeFile(filepath.Join(dir, ".profiles", "bad-stream.yaml"), `
profile: bad-stream
provider:
  type: exec
  options:
    command: sh
    format: ndjson
    args:
      - -c
      - |
        printf '%s\n' '::progress::1/2' 'diagnostic' >&2
        printf '%s\n' '{"id":"accepted"}'
        exit 3
`)
		results := runFixture(dir, `
kind: Fixture
steps:
  - id: emit
    kind: query
    query: {profile: bad-stream}
    records: {threshold: 0}
    continueOnError: true
  - id: check
    kind: query
    connection: records
    query: SELECT id FROM records_emit
    cel: emit.truncated && emit.rowCount == 1 && row.id == 'accepted'
`, fixtures.RunOptions{})
		Expect(results).To(HaveLen(2))
		Expect(results[0].Status).To(Equal(task.StatusERR), results[0].Error)
		Expect(results[0].Error).To(ContainSubstring("exit code 3"))
		Expect(results[0].Log).To(ContainSubstring("::progress::1/2"))
		Expect(results[0].Stderr).To(ContainSubstring("diagnostic"))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
	})

	It("applies the transform to rows retained when the command fails", func() {
		dir := recordsDir()
		writeFile(filepath.Join(dir, ".profiles", "bad-transform.yaml"), `
profile: bad-transform
provider:
  type: exec
  options:
    command: sh
    format: ndjson
    args:
      - -c
      - |
        printf '%s\n' '{"id":"accepted"}'
        exit 3
`)
		results := runFixture(dir, `
kind: Fixture
steps:
  - id: emit
    kind: query
    query: {profile: bad-transform}
    records: {threshold: 0}
    transform: "{'id': row.id + '!'}"
    continueOnError: true
  - id: check
    kind: query
    connection: records
    query: SELECT 1 AS n
    cel: emit.rowCount == 1 && emit.rows[0].id == 'accepted!'
`, fixtures.RunOptions{})
		Expect(results).To(HaveLen(2))
		Expect(results[0].Status).To(Equal(task.StatusERR), results[0].Error)
		Expect(results[0].Error).To(ContainSubstring("exit code 3"))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
	})

	It("refuses an exec profile when the host opts out with -P query.exec.enabled=false", func() {
		properties.Set(cdbexec.EnabledProperty, "false")
		DeferCleanup(properties.Set, cdbexec.EnabledProperty, "true")
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		writeFile(filepath.Join(dir, ".profiles", "p.yaml"), execProfile)

		result := runYAML(dir, execRows, fixtures.RunOptions{})

		Expect(result.Status).ToNot(Equal(task.StatusPASS))
		Expect(result.Error).To(ContainSubstring(cdbexec.EnabledProperty))
	})

	It("does not hand a non-SQL provider the fixture's declared default connection", func() {
		dir, _ := fixtureDir()
		writeFile(filepath.Join(dir, ".profiles", "p.yaml"), execProfile)

		result := runYAML(dir, "connections: [lab]\n"+execRows, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	Describe("on a step with connections", func() {
		// site prints $SITE, set to field of the connection hub.
		site := func(field, query string) fixtures.FixtureResult {
			GinkgoHelper()
			dir, _ := fixtureDir()
			writeFile(filepath.Join(dir, ".connections", "hub.yaml"), `apiVersion: mission-control.flanksource.com/v1
kind: Connection
metadata: {name: hub}
spec: {type: http, url: {value: "https://hub.example.com"}, username: {value: ada}, password: {value: hunter2-example}}
`)
			writeFile(filepath.Join(dir, ".profiles", "site.yaml"), siteProfile)
			return runYAML(dir, `
kind: Fixture
steps:
  - id: site
    kind: query
    connections: [{connection: "connection://hub", env: {SITE: `+field+`}}]
    query: `+query+`
    cel: rows[0].site == 'https://hub.example.com'
`, fixtures.RunOptions{})
		}

		It("gives the command their variables, and lets it print one that is no secret", func() {
			result := site("url", "{profile: site}")
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
			Expect(result.Metadata).To(HaveKey("connections"))
		})

		It("gives it the file's connections too, and the step's own win", func() {
			dir, _ := fixtureDir()
			for _, name := range []string{"hub", "other"} {
				writeFile(filepath.Join(dir, ".connections", name+".yaml"), "apiVersion: mission-control.flanksource.com/v1\nkind: Connection\n"+
					"metadata: {name: "+name+"}\nspec: {type: http, url: {value: \"https://"+name+".example.com\"}}\n")
			}
			writeFile(filepath.Join(dir, ".profiles", "site.yaml"), siteProfile)
			results := runFixture(dir, `
kind: Fixture
setup: {connections: [{connection: "connection://hub", env: {SITE: url}}]}
steps:
  - {id: file, kind: query, query: {profile: site}, cel: "rows[0].site == 'https://hub.example.com'"}
  - {id: own, kind: query, query: {profile: site}, connections: [{connection: "connection://other", env: {SITE: url}}], cel: "rows[0].site == 'https://other.example.com'"}
`, fixtures.RunOptions{})
			Expect(results).To(HaveLen(2))
			for _, result := range results {
				Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
			}
		})

		It("refuses rows holding a credential", func() {
			result := site("password", "{profile: site}")
			Expect(result.Status).To(Equal(task.StatusERR))
			Expect(result.Error).To(And(ContainSubstring("redacted"), Not(ContainSubstring("hunter2"))))
		})

		It("refuses them for a query that runs no command", func() {
			result := site("url", "{query: SELECT 1, provider: {type: sqlite, connection: \"connection://lab\"}}")
			Expect(result.Status).To(Equal(task.StatusERR))
			Expect(result.Error).To(ContainSubstring("connections: a sqlite query runs no command to give them to"))
		})
	})

	It("still needs a connection for SQL text", func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())

		result := runYAML(GinkgoT().TempDir(), "kind: Fixture\nsteps:\n  - {id: sql, kind: query, query: SELECT 1}\n", fixtures.RunOptions{})

		Expect(result.Status).ToNot(Equal(task.StatusPASS))
		Expect(result.Error).To(ContainSubstring("no default connection"))
	})

	It("routes a filter. param to the profile's column filter instead of declaring it as a param", func() {
		dir, _ := fixtureDir()
		writeFile(filepath.Join(dir, ".profiles", "by-policy.yaml"), `profile: by-policy
query: SELECT guid, policy FROM activities ORDER BY guid
columns: [{name: guid, type: string}, {name: policy, type: string}]
`)

		result := runYAML(dir, `
kind: Fixture
steps:
  - id: p2
    kind: query
    connection: connection://lab
    query: {profile: by-policy, params: {filter.policy: P2}}
    cel: rowCount == 1 && row.guid == 'a3'
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})
})

// nullableRowsProfile prints the rows a SQL detector returns when a joined
// label is NULL, beside a bigint that must not turn into a float.
const nullableRowsProfile = `profile: nullable
provider:
  type: exec
  options:
    command: printf
    args: ['[{"ref":"C0000249","bytes":10946006},{"ref":null,"bytes":12000000}]']
`

var _ = Describe("query kind rows with a NULL label and a bigint", func() {
	It("renders the NULL as empty text, the bigint as an integer, and compares it against a double", func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		writeFile(filepath.Join(dir, ".profiles", "nullable.yaml"), nullableRowsProfile)

		result := runYAML(dir, `
kind: Fixture
steps:
  - id: lint
    kind: query
    query: {profile: nullable}
    cel: row.bytes == 10946006 && row.bytes > 0.5 && rows[1].bytes / 1000 == 12000
    findings:
      severity: warning
      rule: large-activity
      message: "[{{.row.ref}}] {{.row.bytes}} bytes of XMLData"
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusWarning), result.Error+result.CELTrace)
		Expect(result.CELTrace).To(BeEmpty())
		messages := []string{}
		for _, violation := range findingsOf(result) {
			messages = append(messages, *violation.Message)
		}
		Expect(messages).To(Equal([]string{"[C0000249] 10946006 bytes of XMLData", "[] 12000000 bytes of XMLData"}))
	})
})
