package query_test

import (
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("query file directive", func() {
	It("loads fixture-relative SQL and leaves parameter binding to the query provider", func() {
		dir, _ := fixtureDir()
		writeFile(filepath.Join(dir, "activity.sql"), "SELECT guid FROM activities WHERE guid = {{.params.guid}}")
		result := runYAML(dir, `
kind: Fixture
steps:
  - id: activity
    kind: query
    connection: lab
    query:
      $file: activity.sql
    params: {guid: a2}
    cel: row.guid == 'a2'
`, fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
	})
})
