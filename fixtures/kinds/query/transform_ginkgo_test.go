package query_test

import (
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/properties"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// readFiles is each path's content.
func readFiles(paths ...string) []string {
	GinkgoHelper()
	bodies := make([]string, len(paths))
	for i, path := range paths {
		body, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		bodies[i] = string(body)
	}
	return bodies
}

var _ = Describe("query step transform", func() {
	It("writes one file per recorded row, its output replaced by the written paths", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: export
    kind: query
    connection: lab
    records: {threshold: 0}
    query: SELECT guid, policy FROM activities ORDER BY guid
    transform: write('out/' + row.guid + '.txt', row.policy)
    cel: rowCount == 3 && row == rows[0]
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		paths := []any{filepath.Join(dir, "out", "a1.txt"), filepath.Join(dir, "out", "a2.txt"), filepath.Join(dir, "out", "a3.txt")}
		Expect(result.Metadata["outputs"]).To(Equal(map[string]any{
			"rows": paths, "rowCount": 3, "row": paths[0], "columns": []any{}, "resultSets": []any{paths}, "truncated": false,
			"connection": map[string]any{"name": "lab", "type": "sqlite", "database": filepath.Join(dir, "data.db")},
			"findings":   nil, "findingCount": 0,
		}))
		Expect(readFiles(filepath.Join(dir, "out", "a1.txt"), filepath.Join(dir, "out", "a2.txt"), filepath.Join(dir, "out", "a3.txt"))).
			To(Equal([]string{"P1", "P1", "P2"}))
		Expect(result.Metadata[fixtures.QueryMetadataKey]).To(And(
			HaveKeyWithValue("transform", "write('out/' + row.guid + '.txt', row.policy)"),
			HaveKeyWithValue("sourceRecords", And(HaveKeyWithValue("kind", "export"), HaveKeyWithValue("rowCount", BeEquivalentTo(3)))),
		))
	})

	It("writes bytes from a rows-mode result, creating every parent directory", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: export
    kind: query
    connection: lab
    query: SELECT guid, policy FROM activities WHERE guid = 'a3'
    transform: write('a/b/c/' + row.guid, bytes(row.policy + '!'))
    cel: rows == [outputs.row]
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		Expect(readFiles(filepath.Join(dir, "a", "b", "c", "a3"))).To(Equal([]string{"P2!"}))
	})

	It("makes the rows of a map-returning transform the step's rows, with their keys as columns", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: ids
    kind: query
    connection: lab
    query: SELECT guid, size FROM activities ORDER BY guid
    transform: "{'id': row.guid, 'kb': row.size}"
    cel: columns == ['id', 'kb'] && rows.map(r, r.id) == ['a1', 'a2', 'a3'] && rows.map(r, r.kb) == [10, 20, 30]
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})

	It("evaluates findings over the transformed rows", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: ids
    kind: query
    connection: lab
    query: SELECT guid FROM activities ORDER BY guid
    transform: "{'id': row.guid + '-x'}"
    findings: "rows.filter(r, r.id == 'a2-x').map(r, {'severity': 'error', 'message': r.id})"
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusFAIL))
		Expect(findingsOf(result)).To(HaveLen(1))
		Expect(*findingsOf(result)[0].Message).To(Equal("a2-x"))
	})

	It("fails a write of null content, naming the path", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: export
    kind: query
    connection: lab
    query: SELECT guid, NULL AS body FROM activities ORDER BY guid
    transform: write('out/' + row.guid, row.body)
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(And(ContainSubstring("transform row 0"), ContainSubstring(filepath.Join(dir, "out", "a1")), ContainSubstring("null")))
	})

	It("fails a transform that yields null for a row, naming the row", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: export
    kind: query
    connection: lab
    query: SELECT guid FROM activities ORDER BY guid
    transform: "row.guid == 'a2' ? null : row.guid"
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("transform row 1"))
	})

	It("keeps write out of the step's cel", func() {
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: sizes
    kind: query
    connection: lab
    query: SELECT guid FROM activities
    cel: write('nope', 'x') != ''
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusERR))
		Expect(result.Error).To(ContainSubstring("write"))
		Expect(filepath.Join(dir, "nope")).NotTo(BeAnExistingFile())
	})

	It("streams a recorded result past records.warnRows without a warning or materializing it", func() {
		properties.Set(records.WarnRowsProperty, 1)
		DeferCleanup(func() { properties.Set(records.WarnRowsProperty, records.DefaultThreshold*100) })
		dir, _ := fixtureDir()
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: export
    kind: query
    connection: lab
    records: {threshold: 0}
    query: SELECT guid FROM activities ORDER BY guid
    transform: row.guid
    cel: rows == ['a1', 'a2', 'a3']
`, fixtures.RunOptions{})

		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		Expect(result.Children).To(BeEmpty())
	})
})
