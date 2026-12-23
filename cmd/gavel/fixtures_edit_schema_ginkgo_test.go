package main

import (
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/form"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func editorStepBranches(document map[string]any) map[string]map[string]any {
	GinkgoHelper()
	items := document["properties"].(map[string]any)["steps"].(map[string]any)["items"].(map[string]any)
	branches := map[string]map[string]any{}
	for _, raw := range items["oneOf"].([]any) {
		branch := raw.(map[string]any)
		branches[branch["title"].(string)] = branch
	}
	return branches
}

var _ = Describe("fixture editor schema", func() {
	It("offers the configured runners for runsOn, connection pickers for connections, and each kind's icon", func() {
		dir := GinkgoT().TempDir()
		config := "remote:\n  runners:\n    acme-linux:\n      docker: {image: golang}\n"
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte(config), 0o600)).To(Succeed())

		bundle, err := fixtureEditorSchema(dir)()
		Expect(err).NotTo(HaveOccurred())
		document := bundle["document"].(map[string]any)
		branches := editorStepBranches(document)
		property := func(kind, name string) map[string]any {
			return branches[kind]["properties"].(map[string]any)[name].(map[string]any)
		}
		queryConnection := property("query", "connection")["oneOf"].([]any)[0].(map[string]any)

		Expect([]any{
			property("exec", "runsOn")["enum"],
			document["properties"].(map[string]any)["runsOn"].(map[string]any)["enum"],
			property("facet", "connection")["x-clicky-lookup"],
			queryConnection["x-clicky-lookup"],
			branches["exec"]["x-icon"],
			branches["query"]["x-icon"],
		}).To(Equal([]any{
			[]string{"local", "acme-linux"},
			[]string{"local", "acme-linux"},
			form.ConnectionLookup(nil),
			form.ConnectionLookup(nil),
			"terminal",
			"database",
		}))
	})

	// The editor keeps the authoritative step oneOf — the form renders a union of
	// object branches as rows with a kind picker — and only names the rows.
	It("keeps the step oneOf over every kind and titles each step row", func() {
		bundle, err := fixtureFormSchema()
		Expect(err).NotTo(HaveOccurred())
		document := bundle["document"].(map[string]any)
		steps := document["properties"].(map[string]any)["steps"].(map[string]any)

		Expect(steps["x-item"]).To(Equal(map[string]any{
			"title":      []string{"name", "id"},
			"summary":    []string{"exec", "script", "paths", "linters", "action", "url", "query"},
			"noun":       "step",
			"nounPlural": "steps",
		}))
		Expect(editorStepBranches(document)).To(HaveLen(len(fixtures.DefaultKinds.Names())))
	})
})
