package fixtures_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	// Registers the query kind, whose steps name a connection.
	_ "github.com/flanksource/gavel/fixtures/kinds/query"
)

var _ = Describe("FixtureConnectionNeeds", func() {
	const doc = `
kind: Fixture
params:
  type: object
  properties:
    db: {type: string, format: connection, x-connection-types: [sql_server]}
    scale: {type: boolean, default: true}
  allOf:
    - if: {properties: {scale: {const: true}}}
      then:
        properties:
          cluster: {type: string, format: connection, x-connection-types: [kubernetes]}
setup:
  connections:
    kubernetes: {$cel: "params.cluster"}
    aws: connection://cloud/aws-dev
connections:
  audit: connection://audit-db
  scratch: {type: postgres, url: "postgres://localhost/x"}
steps:
  - id: databases
    kind: query
    connection: "{{.params.db}}"
    query: SELECT 1
  - id: literal
    kind: query
    connection: connection://reporting
    query: SELECT 1
`
	parse := func(yaml string) *fixtures.FixtureNode {
		tree, err := fixtures.ParseFixtureDocuments("purge.fixture.yaml", []byte(yaml), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		return tree
	}

	It("ships the connections given as params, the literal refs, and every host connection of a picker left to the form", func() {
		needs, err := fixtures.FixtureConnectionNeeds(parse(doc), map[string]any{"db": "example-dev"})
		Expect(err).NotTo(HaveOccurred())
		Expect(needs).To(Equal(fixtures.ConnectionNeeds{
			Refs:  []string{"connection://audit-db", "connection://cloud/aws-dev", "connection://reporting", "example-dev"},
			Types: []string{"kubernetes"},
		}))
	})

	It("refuses a connection param it cannot scope without a value", func() {
		_, err := fixtures.FixtureConnectionNeeds(parse(`
kind: Fixture
params:
  type: object
  properties:
    db: {type: string, format: connection}
steps:
  - id: q
    kind: query
    connection: "{{.params.db}}"
    query: SELECT 1
`), nil)
		Expect(err).To(MatchError(ContainSubstring("--param db=<connection>")))
	})
})
