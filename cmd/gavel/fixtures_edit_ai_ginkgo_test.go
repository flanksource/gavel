package main

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fixture editor prompts", func() {
	It("names a prompt by its file, whatever title it has, with its schemas, once per name", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		prompts := filepath.Join(dir, ".captain", "prompts")
		Expect(os.MkdirAll(prompts, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(prompts, "greet.prompt"), []byte("---\nname: Say hello\ninput:\n  schemaType: json-schema\n  schema:\n    type: object\n    properties:\n      who: {type: string}\n---\nHello {{who}}.\n"), 0o600)).To(Succeed())

		Expect(os.WriteFile(filepath.Join(prompts, "ship.prompt"), []byte("---\nname: ship\ndescription: mine\n---\nShip it.\n"), 0o600)).To(Succeed())

		listed, err := fixtureEditorPrompts(context.Background(), dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(listed).To(ContainElement(And(HaveField("Name", "greet"), HaveField("Title", "Say hello"), HaveField("InputSchema", HaveKey("properties")))))
		Expect(listed).To(ContainElement(HaveField("Name", "pr-rebase")))
		var ship []string
		for _, prompt := range listed {
			if prompt.Title == "ship" {
				ship = append(ship, prompt.Name+": "+prompt.Description)
			}
		}
		Expect(ship).To(Equal([]string{"ship: mine"}), "a repository's prompt replaces the one gavel ships")
	})
})
