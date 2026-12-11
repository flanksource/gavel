package types

import (
	"context"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("exec NDJSON records", func() {
	It("records foreach rows in one kind and keeps stderr workflow commands", func() {
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
steps:
  - id: emit
    kind: exec
    foreach: "['a', 'b']"
    records: {format: ndjson, kind: output, columns: [{name: id}]}
    script: |
      printf '%s\n' '::progress::1/1' 'diagnostic' >&2
      printf '%s\n' '{"id":"{{.item}}"}'
    cel: rowCount == 1 && rows[0].id == item && stderr.contains('diagnostic')
  - id: check
    kind: query
    connection: records
    query: SELECT id, stream_id FROM records_output ORDER BY id
    cel: >-
      rowCount == 2 && rows.map(r, r.id) == ['a', 'b']
      && emit.items[0].records.stream != emit.items[1].records.stream
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(2))
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		}
	})

	It("keeps completed rows after malformed output", func() {
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
steps:
  - id: emit
    kind: exec
    continueOnError: true
    records: {format: ndjson, kind: output}
    script: |
      printf '%s\n' '{"id":"a"}' 'invalid'
  - id: inspect
    kind: query
    connection: records
    query: SELECT id FROM records_output
    cel: emit.truncated && emit.rowCount == 1 && row.id == 'a'
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(2))
		Expect(results[0].Status).To(Equal(task.StatusERR), results[0].Error)
		Expect(results[0].Error).To(ContainSubstring("ndjson object 2"))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error+results[1].CELTrace)
	})

	It("keeps completed rows across timeouts and records an empty stream with declared columns", func() {
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
steps:
  - id: emit
    kind: exec
    timeout: 1s
    continueOnError: true
    records: {format: ndjson}
    script: |
      printf '%s\n' '{"id":"done"}'
      sleep 15
  - id: empty
    kind: exec
    records: {format: ndjson, columns: [{name: id}]}
    exec: "true"
    cel: rowCount == 0 && !truncated
  - id: inspect
    kind: query
    connection: records
    query: SELECT id FROM records_emit UNION ALL SELECT id FROM records_empty
    cel: emit.truncated && emit.rowCount == 1 && rowCount == 1 && row.id == 'done'
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(3))
		Expect(results[0].Error).To(ContainSubstring("timed out"))
		for _, result := range results[1:] {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		}
	})

	It("exposes the terminal recording after a retry", func() {
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
steps:
  - id: emit
    kind: exec
    records: {format: ndjson, kind: output}
    retry: {attempts: 2, when: "exitCode != 0"}
    script: |
      if [ ! -f retry ]; then
        touch retry
        printf '%s\n' '{"id":"first"}'
        exit 1
      fi
      printf '%s\n' '{"id":"second"}'
    cel: rowCount == 1 && rows[0].id == 'second' && !truncated
  - id: inspect
    kind: query
    connection: records
    query: SELECT count(DISTINCT stream_id) AS streams FROM records_output
    cel: row.streams == 2
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(2))
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		}
	})

	It("refuses a recorded exec step that has no id to key its recording", func() {
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(`
kind: Fixture
steps:
  - name: anonymous
    kind: exec
    records: {format: ndjson, kind: output}
    script: printf '%s\n' '{"id":"a"}'
`), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("needs an id"))
	})

	It("restores recorded exec rows on resume from the stored reference", func() {
		body := `
kind: Fixture
records: exec-resume
steps:
  - id: emit
    kind: exec
    records: {format: ndjson, columns: [{name: id}]}
    script: printf '%s\n' '{"id":"saved"}'
  - id: inspect
    kind: exec
    exec: "true"
    cel: emit.rows[0].id == 'saved'
`
		opts := fixtures.RunOptions{WorkDir: GinkgoT().TempDir()}
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(body), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(2))
		outputs := results[0].Metadata["outputs"].(map[string]any)
		Expect(outputs).NotTo(HaveKey("rows"))
		opts.Resume = &fixtures.Resume{FromStep: "inspect", Prior: map[string]fixtures.PriorStep{"emit": {Outputs: outputs}}}
		resumed, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(body), opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(resumed).To(HaveLen(2))
		Expect(resumed[1].Status).To(Equal(task.StatusPASS), resumed[1].Error+resumed[1].CELTrace)
	})
})
