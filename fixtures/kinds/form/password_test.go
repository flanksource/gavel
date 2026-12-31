package form_test

import (
	"context"
	"encoding/json"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("a password answered in a form", func() {
	const document = `kind: Fixture
params:
  type: object
  required: [user, password]
  properties: {user: {type: string}, password: {type: string, format: password}}
steps:
  - {id: use, exec: printf, args: ["%s", "{{.params.password}}"], cel: stdout == "hunter22"}
`
	expectRedacted := func(results []fixtures.FixtureResult) {
		GinkgoHelper()
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error)
		raw, err := json.Marshal(results)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(raw)).NotTo(ContainSubstring("hunter22"))
		Expect(string(raw)).To(ContainSubstring("operator-name"))
	}

	It("reaches the steps and stays out of the results, asked for or supplied", func() {
		answers := map[string]any{"user": "operator-name", "password": "hunter22"}
		expectRedacted(runDocument(context.Background(), document, fixtures.RunOptions{Prompter: answering(answers, false)}))
		expectRedacted(runDocument(context.Background(), document, fixtures.RunOptions{Params: answers}))
	})
})
