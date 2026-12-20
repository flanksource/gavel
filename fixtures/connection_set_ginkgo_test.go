package fixtures_test

import (
	"encoding/json"

	"github.com/goccy/go-yaml"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// declaredConnections is the ConnectionSet a markdown document's front matter
// declares, read off its first test.
func declaredConnections(frontMatter string) (*fixtures.ConnectionSet, error) {
	node, err := fixtures.ParseMarkdownDocument("conns.md", "---\n"+frontMatter+"---\n# Conns\n\n```bash\ntrue\n```\n", ".", fixtures.ParseOptions{})
	if err != nil {
		return nil, err
	}
	var found *fixtures.FixtureTest
	node.Walk(func(n *fixtures.FixtureNode) {
		if found == nil && n.Test != nil {
			found = n.Test
		}
	})
	Expect(found).NotTo(BeNil())
	Expect(found.Metadata).NotTo(HaveKey("connections"))
	Expect(found.Metadata).NotTo(HaveKey("connection"))
	return found.Connections, nil
}

var _ = Describe("ConnectionSet", func() {
	const inlineURL = "postgres://u:p@localhost:5432/scratch"

	DescribeTable("reads the front-matter list and map forms",
		func(frontMatter string, want *fixtures.ConnectionSet) {
			got, err := declaredConnections(frontMatter)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(want))
		},
		Entry("list of defaults", "connections:\n  - connection://pg/main\n  - sqlserver-dev\n",
			&fixtures.ConnectionSet{Defaults: defaultRefs("connection://pg/main", "sqlserver-dev")}),
		Entry("list entries placed with runsOn beside a plain reference",
			"connections:\n  - lab\n  - {connection: connection://pg/box, runsOn: remote}\n  - {connection: warehouse, runsOn: local}\n",
			&fixtures.ConnectionSet{Defaults: []fixtures.ConnectionDefault{
				{Connection: "lab"},
				{Connection: "connection://pg/box", RunsOn: fixtures.ConnectionRunsOnRemote},
				{Connection: "warehouse", RunsOn: "local"},
			}}),
		Entry("map of string refs and inline objects", "connections:\n  warehouse: connection://pg/warehouse\n  scratch: {type: postgres, url: \""+inlineURL+"\"}\n",
			&fixtures.ConnectionSet{Named: map[string]any{
				"warehouse": "connection://pg/warehouse",
				"scratch":   map[string]any{"type": "postgres", "url": inlineURL},
			}}),
		Entry("legacy connection: key as a one-entry default list", "connection: lab\n",
			&fixtures.ConnectionSet{Defaults: defaultRefs("lab")}),
		Entry("map entries placed with runsOn, a reference as {connection: <ref>}",
			"connections:\n  warehouse: {connection: connection://pg/warehouse, runsOn: remote}\n  scratch: {type: postgres, url: \""+inlineURL+"\", runsOn: local}\n",
			&fixtures.ConnectionSet{
				Named: map[string]any{
					"warehouse": "connection://pg/warehouse",
					"scratch":   map[string]any{"type": "postgres", "url": inlineURL},
				},
				RunsOn: map[string]string{"warehouse": fixtures.ConnectionRunsOnRemote, "scratch": "local"},
			}),
	)

	DescribeTable("rejects a malformed declaration, naming the shape it got",
		func(frontMatter, want string) {
			_, err := declaredConnections(frontMatter)
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("scalar", "connections: lab\n", "got string lab"),
		Entry("list entry that is not a string", "connections:\n  - {type: sqlite}\n", "connections[0] must be a connection name"),
		Entry("list entry object without a connection", "connections:\n  - {runsOn: remote}\n", "connections[0] must be a connection name"),
		Entry("list entry object with a key beside connection and runsOn", "connections:\n  - {connection: lab, type: sqlite}\n", `unknown key "type"`),
		Entry("list entry runsOn naming a target", "connections:\n  - {connection: lab, runsOn: linux}\n", "runsOn must be local or remote"),
		Entry("map entry that is a number", "connections:\n  lab: 3\n", "connections.lab must be"),
		Entry("legacy key with an inline object", "connection: {type: sqlite}\n", "declare an inline connection under connections:"),
		Entry("legacy key alongside connections:", "connection: lab\nconnections: [other]\n", "both connection: and connections:"),
		Entry("runsOn naming a target rather than local or remote", "connections:\n  lab: {type: sqlite, runsOn: linux}\n", "connections.lab.runsOn must be local or remote"),
	)

	DescribeTable("round-trips through JSON and YAML in the form it was declared in, runsOn included",
		func(doc string) {
			var set fixtures.ConnectionSet
			Expect(json.Unmarshal([]byte(doc), &set)).To(Succeed())
			encoded, err := json.Marshal(set)
			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(doc))

			asYAML, err := yaml.Marshal(set)
			Expect(err).NotTo(HaveOccurred())
			var again fixtures.ConnectionSet
			Expect(yaml.Unmarshal(asYAML, &again)).To(Succeed())
			Expect(again).To(Equal(set))
		},
		Entry("map form", `{"warehouse":{"connection":"connection://pg/warehouse","runsOn":"remote"},"scratch":{"type":"postgres","url":"`+inlineURL+`"}}`),
		Entry("list form", `["lab",{"connection":"connection://pg/box","runsOn":"remote"},{"connection":{"name":"warehouse","type":"postgres","url":"`+inlineURL+`"},"runsOn":"local"}]`),
	)

	It("carries a YAML fixture document's connections onto each step", func() {
		node, err := fixtures.ParseFixtureDocuments("conns.fixture.yaml", []byte("kind: Fixture\nconnections: [lab]\nsteps:\n  - kind: exec\n    exec: 'true'\n"), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(node.Children).To(HaveLen(1))
		Expect(node.Children[0].Test.Connections).To(Equal(&fixtures.ConnectionSet{Defaults: defaultRefs("lab")}))
	})
})

// defaultRefs is a list form of plain references.
func defaultRefs(refs ...string) []fixtures.ConnectionDefault {
	defaults := make([]fixtures.ConnectionDefault, len(refs))
	for i, ref := range refs {
		defaults[i] = fixtures.ConnectionDefault{Connection: ref}
	}
	return defaults
}
