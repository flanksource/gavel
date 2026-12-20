package query_test

import (
	"encoding/json"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/query"
)

// ownerProfile is a stored profile whose owner column is computed by CEL, so
// commons-db cannot infer the backend field a filter on it selects.
const ownerProfile = `profile: owners
query: SELECT guid, size, policy FROM activities ORDER BY guid
columns:
  - {name: guid}
  - {name: owner, cel: "string(row.policy)"}
`

var _ = Describe("query step columns and filters", func() {
	It("declares a text query's columns, in their order and with their labels", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: sizes
    kind: query
    connection: lab
    query: SELECT guid, size FROM activities ORDER BY guid
    columns:
      - {name: size, label: Size in KB, type: number}
      - {name: guid, label: Activity}
    cel: columns == ['size', 'guid'] && rowCount == 3
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		view, err := json.Marshal(viewOf(result))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(view)).To(And(ContainSubstring("Size in KB"), ContainSubstring("Activity")))
	})

	It("replaces an inline profile body's columns with the step's", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: sizes
    kind: query
    connection: lab
    query:
      query: SELECT guid, size FROM activities ORDER BY guid
      columns: [{name: guid}, {name: size}]
    columns: [{name: size}]
    cel: columns == ['size']
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	It("binds a stored profile's computed column to the field a filter.<column> param selects", func() {
		dir, _ := fixtureDir()
		writeFile(filepath.Join(dir, ".profiles", "owners.yaml"), ownerProfile)
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: owned
    kind: query
    connection: lab
    query: {profile: owners}
    filters:
      owner: {field: policy, kind: terms}
    params: {filter.owner: P2}
    cel: rowCount == 1 && row.guid == 'a3' && row.owner == 'P2'
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	It("fails a filter on a column the profile does not declare, naming the ones it does", func() {
		dir, _ := fixtureDir()
		writeFile(filepath.Join(dir, ".profiles", "owners.yaml"), ownerProfile)
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: owned
    kind: query
    connection: lab
    query: {profile: owners}
    filters:
      latency: {kind: range}
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(And(ContainSubstring(`"latency"`), ContainSubstring("guid, owner")))
	})

	It("fails a filter on a query that declares no columns, before it runs", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: sizes
    kind: query
    connection: lab
    query: SELECT guid, size FROM activities
    filters:
      size: {kind: range}
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("declare it under columns"))
	})

	It("records the step's column presentation on its ref, without the source's addressing", func() {
		dir := recordsDir()

		results := runFixture(dir, recordAll+`kind: Fixture
steps:
  - id: sent
    kind: query
    query: {profile: sent}
    columns:
      - {name: suid, label: Unique id}
      - {name: code, type: number, source: status, label: HTTP status}
    filters:
      code: {field: status, kind: terms, options: ["200", "202"]}
`, fixtures.RunOptions{})

		Expect(statusesOf(results)).To(HaveEach(task.StatusPASS), failures(results))
		Expect(results[0].Metadata["outputs"]).To(HaveKeyWithValue("records", HaveKeyWithValue("presentation", Equal([]any{
			map[string]any{"name": "suid", "label": "Unique id"},
			map[string]any{"name": "code", "type": "number", "label": "HTTP status", "filter": map[string]any{"kind": "terms", "options": []any{"200", "202"}}},
		}))))
	})

	It("types columns and filters with commons-db's profile column schema", func() {
		var stepSchema struct {
			Properties struct {
				Columns struct {
					Items struct {
						Properties map[string]any `json:"properties"`
					} `json:"items"`
				} `json:"columns"`
				Filters struct {
					AdditionalProperties struct {
						Properties map[string]any `json:"properties"`
					} `json:"additionalProperties"`
				} `json:"filters"`
			} `json:"properties"`
		}
		Expect(json.Unmarshal(query.Kind{}.Schema(), &stepSchema)).To(Succeed())
		Expect(stepSchema.Properties.Columns.Items.Properties).To(HaveKey("filter"))
		Expect(stepSchema.Properties.Filters.AdditionalProperties.Properties).To(And(HaveKey("field"), HaveKey("kind"), HaveKey("options")))
	})

	It("refuses a filter kind commons-db does not know when the fixture is parsed", func() {
		path := filepath.Join(GinkgoT().TempDir(), "bogus.fixture.yaml")
		writeFile(path, `
kind: Fixture
steps:
  - id: sizes
    kind: query
    connection: lab
    query: SELECT guid, size FROM activities
    columns: [{name: size, type: number}]
    filters:
      size: {kind: bogus}
`)

		_, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})

		Expect(err).To(MatchError(And(ContainSubstring("config does not match the query schema"), ContainSubstring("/filters/size/kind"))))
	})

	It("fails a filter whose control cannot behave as written, before it runs", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: sizes
    kind: query
    connection: lab
    query: SELECT guid, size FROM activities
    columns: [{name: guid}, {name: size, type: number}]
    filters:
      size: {kind: range, limit: 5}
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring(`column "size" filter limit requires`))
	})
})
