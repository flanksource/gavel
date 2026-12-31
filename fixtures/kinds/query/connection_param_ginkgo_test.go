package query_test

import (
	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("a step naming a connection param", func() {
	document := `kind: Fixture
params:
  type: object
  required: [db]
  properties:
    db: {type: string, format: connection, x-connection-types: [sqlite]}
steps:
  - id: count
    kind: query
    connection: params.db
    records: {threshold: -1}
    query: SELECT count(*) AS n FROM activities
    cel: row.n > 0 && connection.name == 'lab'
`

	It("queries the connection the param resolved, with no template", func() {
		dir, _ := fixtureDir()

		results := runFixture(dir, document, fixtures.RunOptions{Params: map[string]any{"db": "lab"}})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusPASS}), failures(results))
	})

	It("runs as if no connection were named when the param is left empty", func() {
		dir, _ := fixtureDir()
		optional := `kind: Fixture
connections: [lab]
params:
  type: object
  properties:
    db: {type: string, format: connection, default: ''}
steps:
  - id: count
    kind: query
    connection: params.db
    records: {threshold: -1}
    query: SELECT count(*) AS n FROM activities
    cel: row.n > 0 && connection.name == 'lab'
`

		results := runFixture(dir, optional, fixtures.RunOptions{Params: map[string]any{"db": ""}})

		Expect(statusesOf(results)).To(Equal([]task.Status{task.StatusPASS, task.StatusPASS}), failures(results))
	})

	It("reads a catalog name that only looks like a path as the name it is", func() {
		dir, _ := fixtureDir()

		result := runYAML(dir, "kind: Fixture\nsteps:\n  - {id: q, kind: query, connection: lab.backup, query: SELECT 1}\n", fixtures.RunOptions{})

		Expect(result.Status).ToNot(Equal(task.StatusPASS))
		Expect(result.Error).To(ContainSubstring("lab.backup"))
	})
})
