package main

import (
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures/kinds/form"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fixture editor schema", func() {
	It("offers the configured runners for runsOn, connection pickers for connections, and each kind's icon", func() {
		dir := GinkgoT().TempDir()
		config := "remote:\n  runners:\n    acme-linux:\n      docker: {image: golang}\n"
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte(config), 0o600)).To(Succeed())

		bundle, err := fixtureEditorSchema(dir)()
		Expect(err).NotTo(HaveOccurred())
		document := bundle["document"].(map[string]any)
		branches := map[string]map[string]any{}
		for _, branch := range document["properties"].(map[string]any)["steps"].(map[string]any)["items"].(map[string]any)["oneOf"].([]any) {
			b := branch.(map[string]any)
			branches[b["title"].(string)] = b
		}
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
})
