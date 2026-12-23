package fixtures

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("native eval steps", func() {
	var dir string
	BeforeEach(func() { dir = GinkgoT().TempDir() })
	execute := func(body string) []FixtureResult {
		GinkgoHelper()
		node, err := ParseFixtureDocuments(filepath.Join(dir, "check.fixture.yaml"), []byte("kind: Fixture\nsteps:\n"+body), ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := RunNodes(context.Background(), []*FixtureNode{node}, RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		return results
	}
	It("keeps integers exact and exposes CEL Script outputs downstream", func() {
		results := execute(`- id: nums
  eval: |
    let n = 9007199254740993
    return [n, n+1]
  cel: value[0] == 9007199254740993
- kind: eval
  value: {$cel: "nums.value[1]"}
  cel: value == 9007199254740994`)
		Expect(results).To(HaveLen(2))
		for _, r := range results {
			Expect(r.Status).To(Equal(task.StatusPASS), r.Error)
		}
	})
	It("reads files relative to the fixture and preserves literal braces", func() {
		Expect(os.WriteFile(filepath.Join(dir, "sample.yaml"), []byte("label: '{{.literal}}'"), 0600)).To(Succeed())
		results := execute(`- id: source
  kind: eval
  foreach: "['sample']"
  value: {$file: '{{.item}}.yaml', format: yaml}
  cel: value.label.contains('literal')
- kind: eval
  value: {$file: sample.yaml}
  cel: value.contains('label:')`)
		Expect(results).To(HaveLen(2))
		for _, r := range results {
			Expect(r.Status).To(Equal(task.StatusPASS), r.Error)
		}
	})
	It("renders nested JSON files and keeps rows in memory on request", func() {
		Expect(os.WriteFile(filepath.Join(dir, "data.json"), []byte(`[{"n":9007199254740993}]`), 0600)).To(Succeed())
		results := execute(`- id: source
  kind: eval
  value: {samples: {$file: data.json, format: json}}
  cel: value.samples[0].n == 9007199254740993
- eval: source.value.samples
  records: {threshold: -1}
  cel: rows == value && rowCount == 1 && !truncated`)
		Expect(results).To(HaveLen(2))
		for _, r := range results {
			Expect(r.Status).To(Equal(task.StatusPASS), r.Error)
		}
	})
	DescribeTable("identifies invalid file inputs", func(input, message string) {
		Expect(os.WriteFile(filepath.Join(dir, "broken"), []byte("["), 0600)).To(Succeed())
		results := execute("- kind: eval\n  value: " + input)
		Expect(results).To(HaveLen(1))
		Expect(results[0].Error).To(ContainSubstring(message))
	},
		Entry("missing file", "{$file: missing}", "missing"),
		Entry("invalid JSON", "{$file: broken, format: json}", "broken (json)"),
		Entry("invalid YAML", "{$file: broken, format: yaml}", "broken (yaml)"),
		Entry("unknown format", "{$file: broken, format: xml}", "got \"xml\""),
	)
	It("exposes lazy recorded rows through both rows and value", func() {
		results := execute(`- id: measured
  eval: "[{'ms': 3}, {'ms': 5}]"
  records: {kind: timings, threshold: 0}
  cel: rowCount == 2 && !truncated && size(records.stream)>0 && rows[0].ms==3
- eval: measured.value.map(r, r.ms).sum()
  cel: value == 8`)
		Expect(results).To(HaveLen(2))
		for _, r := range results {
			Expect(r.Status).To(Equal(task.StatusPASS), r.Error)
		}
	})
})
