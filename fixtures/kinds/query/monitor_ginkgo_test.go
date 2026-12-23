package query_test

import (
	"path/filepath"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("query monitors", func() {
	It("reads a query from a fixture-relative file and records the observation", func() {
		dir, _ := fixtureDir()
		writeFile(filepath.Join(dir, "pressure.sql"), "SELECT count(*) AS active FROM activities")
		result := runYAML(dir, `kind: Fixture
steps:
- eval: monitors.db.row.active
  cel: value == 3 && monitors.db.records.rowCount == 1
  monitors:
  - id: db
    kind: query
    connection: lab
    query: {$file: pressure.sql}
    wait: {until: row.active < 8, attempts: 2}
    records: {kind: pressure}
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
	})
})
