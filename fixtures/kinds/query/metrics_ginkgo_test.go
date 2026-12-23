package query_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = DescribeTable("metric provenance", func(threshold int) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[1704067200,"1"],[1704067230,"3"]]}]}}`)
	}))
	defer server.Close()
	dir := recordsDir()
	writeFile(filepath.Join(dir, ".profiles", "load.yaml"), fmt.Sprintf(`
profile: load
provider:
  type: prometheus
  options:
    url: %s
    language: sql
    range: {start: '2024-01-01T00:00:00Z', end: '2024-01-01T01:00:00Z', step: 30s}
query: SELECT max(value) AS peak FROM prometheus('load')
`, server.URL))
	result := runYAML(dir, fmt.Sprintf(`
kind: Fixture
steps:
  - id: load
    kind: query
    query: {profile: load}
    records: {threshold: %d}
    cel: >-
      rowCount == 1 && metrics.sources[0].samples == 2 &&
      metrics.sources[0].start == '2024-01-01T00:00:00Z' &&
      metrics.sources[0].end == '2024-01-01T01:00:00Z'
`, threshold), fixtures.RunOptions{})
	Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
}, Entry("in memory", -1), Entry("in records", 0))
