package form_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/clicky/schemaform"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/fixtures/kinds/form"
)

// profileDir is a fixture directory holding the exec profile `p`, which
// prints two rows and reads no connection.
func profileDir(profile string) string {
	GinkgoHelper()
	GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
	dir := GinkgoT().TempDir()
	Expect(os.MkdirAll(filepath.Join(dir, ".profiles"), 0o700)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, ".profiles", "p.yaml"), []byte(profile), 0o600)).To(Succeed())
	return dir
}

func readExample(path string) string {
	GinkgoHelper()
	body, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	return string(body)
}

const execRowsProfile = `profile: p
provider:
  type: exec
  options:
    command: printf
    args: ['[{"name":"a","title":"Alpha"},{"name":"b","title":"Bravo"}]']
`

// profileLookupDocument is a fixture with no connections whose `table` param
// takes its options from x-query.
func profileLookupDocument(xquery string) string {
	return "kind: Fixture\nname: lookup\nparams:\n  type: object\n  required: [table]\n  properties:\n    table:\n      type: string\n      x-query: " + xquery +
		"\nsteps:\n  - id: inspect\n    kind: record\n"
}

// listedWhileAsked runs document in dir and returns what the terminal lookup
// listed for the form's one x-query property under each query while the params
// form was open.
func listedWhileAsked(dir, document string, queries ...string) []schemaform.LookupResult {
	GinkgoHelper()
	var listed []schemaform.LookupResult
	var listErr error
	prompter := &fakePrompter{answer: func(ctx context.Context, p prompt.Prompt) (prompt.Answer, error) {
		var schema struct {
			Properties map[string]struct {
				Default string                `json:"default"`
				Lookup  schemaform.LookupSpec `json:"x-clicky-lookup"`
			} `json:"properties"`
		}
		if listErr = json.Unmarshal(p.Schema, &schema); listErr != nil {
			return prompt.Answer{Cancelled: true}, nil
		}
		var spec schemaform.LookupSpec
		values := map[string]any{}
		for name, property := range schema.Properties {
			if property.Default != "" {
				values[name] = property.Default
			}
			if property.Lookup.URL != "" {
				spec = property.Lookup
			}
		}
		for _, query := range queries {
			result, err := form.TerminalLookup(dir, dbconn.Options{})(ctx, schemaform.LookupRequest{Spec: spec, Query: query, Values: values})
			if listErr = err; err != nil {
				break
			}
			listed = append(listed, result)
		}
		return prompt.Answer{Cancelled: true}, nil
	}}
	path := filepath.Join(dir, "lookup.fixture.yaml")
	Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
	file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
	Expect(err).NotTo(HaveOccurred())
	_, _, err = fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: dir, Prompter: prompter})
	Expect(err).NotTo(HaveOccurred())
	Expect(listErr).NotTo(HaveOccurred())
	return listed
}

var _ = Describe("x-query with a stored profile", func() {
	var ran []string
	BeforeEach(func() {
		ran = nil
		DeferCleanup(fixtures.DefaultKinds.Replace(recordKind{ran: &ran}))
	})

	It("lists a connection-less exec profile's rows, narrowed by the search text on value or label", func() {
		dir := profileDir(execRowsProfile)
		alpha, bravo := schemaform.Option{Value: "a", Label: "Alpha"}, schemaform.Option{Value: "b", Label: "Bravo"}

		listed := listedWhileAsked(dir, profileLookupDocument(`{profile: p, columns: {value: name, label: title}}`), "", "ALP", "b", "zz")

		options := make([][]schemaform.Option, len(listed))
		for i, result := range listed {
			options[i] = result.Options
		}
		Expect(options).To(Equal([][]schemaform.Option{{alpha, bravo}, {alpha}, {bravo}, {}}))
	})

	It("filters profile rows by a sibling before searching labels", func() {
		dir := profileDir(execRowsProfile)
		doc := profileLookupDocument(`{profile: p, filterBy: name, columns: {value: name, label: title}}`)
		doc = strings.Replace(doc, "    table:", "    name: {type: string, default: b}\n    table:", 1)
		listed := listedWhileAsked(dir, doc, "", "alp")
		Expect(listed).To(HaveLen(2))
		Expect(listed[0].Options).To(Equal([]schemaform.Option{{Value: "b", Label: "Bravo"}}))
		Expect(listed[1].Options).To(BeEmpty())
	})

	It("ships an exec-backed picker example that needs no connection", func() {
		examples := filepath.Join("..", "..", "..", "examples")
		dir := profileDir(readExample(filepath.Join(examples, ".profiles", "exec-environments.yaml")))
		document := readExample(filepath.Join(examples, "exec-profile-lookup.fixture.yaml"))

		listed := listedWhileAsked(dir, document, "stag")

		Expect(listed[0].Options).To(Equal([]schemaform.Option{{Value: "staging", Label: "Staging"}}))
		file, err := fixtures.ParseFixtureFile(filepath.Join(dir, "lookup.fixture.yaml"), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file},
			fixtures.RunOptions{WorkDir: dir, Prompter: answering(map[string]any{"environment": "staging"}, false)})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(2), "the params form, then the query step")
		Expect(results[1].Error).To(BeEmpty(), results[1].CELTrace)
	})

	It("binds the x-query params to the profile's templated options", func() {
		dir := profileDir(strings.Replace(execRowsProfile, `'[{"name":"a","title":"Alpha"},{"name":"b","title":"Bravo"}]'`, `'[{"name":"{{.params.pick}}"}]'`, 1) +
			"params: [{name: pick, type: string}]\n")

		listed := listedWhileAsked(dir, profileLookupDocument(`{profile: p, params: {pick: zed}}`), "")

		Expect(listed[0].Options).To(Equal([]schemaform.Option{{Value: "zed", Label: "zed"}}))
	})

	It("runs a SQL profile on the connection the x-query names, reading its provider from it", func() {
		dir, _ := lookupFixture()
		Expect(os.MkdirAll(filepath.Join(dir, ".profiles"), 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, ".profiles", "tables.yaml"), []byte("profile: tables\nquery: select name as value from tables order by name\n"), 0o600)).To(Succeed())

		listed := listedWhileAsked(dir, profileLookupDocument(`{connection: lab, profile: tables}`), "ORD")

		Expect(listed[0].Options).To(Equal([]schemaform.Option{{Value: "orders", Label: "orders"}}))
	})

	DescribeTable("fails the form on an x-query it cannot bind",
		func(xquery, message string) {
			dir := profileDir(execRowsProfile)
			results := runDocumentIn(dir, profileLookupDocument(xquery))
			Expect(results[0].Error).To(ContainSubstring(message))
		},
		Entry("sql and profile together", `{profile: p, sql: "select 1"}`, "x-query.sql and x-query.profile are mutually exclusive"),
		Entry("neither sql nor profile", `{columns: {value: name}}`, "x-query.sql is required unless x-query.profile names a stored profile"),
		Entry("a profile nothing defines", `{profile: nope}`, `schema property table: x-query.profile: resolve profile "nope": profile "nope" not found`),
		Entry("params without a profile", `{sql: "select 1", params: {a: b}}`, "x-query.params needs x-query.profile"),
		Entry("a params key that shadows the search text", `{profile: p, params: {q: x}}`, "x-query.params.q is the search text"),
	)
})
