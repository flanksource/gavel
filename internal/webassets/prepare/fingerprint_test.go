package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFingerprints(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gavel frontend fingerprints")
}

var _ = Describe("Gavel frontend fingerprints", func() {
	DescribeTable("uses published dependencies when preparing static bundles", func(ci, profile string) {
		GinkgoT().Setenv("CI", ci)
		command := frontends[0].buildCommand(profile, "")
		Expect(slices.Contains(command.Environ(), "CI=true")).To(BeTrue(), "static bundles must use CI dependency resolution")
		Expect(command.Args).To(ContainElement("UI_PROFILE=" + profile))
		Expect(command.Environ()).NotTo(ContainElement(HavePrefix("GAVEL_UI_LOCAL_CLICKY=")))
	},
		Entry("local production bundle", "", "production"),
		Entry("local debug bundle", "false", "debug"),
		Entry("CI production bundle", "true", "production"),
	)

	It("hands a local clicky-ui sibling to the frontend build", func() {
		command := frontends[1].buildCommand("production", "/src/clicky-ui/packages/ui")
		Expect(command.Environ()).To(ContainElements("CI=true", "GAVEL_UI_LOCAL_CLICKY=/src/clicky-ui/packages/ui"))
	})

	It("fingerprints a local clicky-ui sibling's source, manifest and built stylesheets", func() {
		dir := GinkgoT().TempDir()
		write := func(file, text string) {
			Expect(os.MkdirAll(filepath.Dir(filepath.Join(dir, file)), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644)).To(Succeed())
		}
		write("package.json", `{"exports":{".":{"import":"./dist/index.js"},"./styles.css":"./dist/styles.css","./theme.css":"./dist/styles/theme.css"}}`)
		write("src/index.ts", "export {}")

		_, err := localClickyInputs(dir)
		Expect(err).To(MatchError(ContainSubstring("dist/styles.css")), "a missing stylesheet means the sibling was never built")

		write("dist/styles.css", "a{}")
		write("dist/styles/theme.css", "b{}")
		Expect(localClickyInputs(dir)).To(Equal([]string{
			filepath.Join(dir, "src"),
			filepath.Join(dir, "package.json"),
			filepath.Join(dir, "dist/styles.css"),
			filepath.Join(dir, "dist/styles/theme.css"),
		}))
	})

	It("retains the fingerprint after backend-only edits and changes it after frontend edits", func() {
		root := GinkgoT().TempDir()
		write := func(file, text string) {
			Expect(os.WriteFile(filepath.Join(root, file), []byte(text), 0o644)).To(Succeed())
		}
		hash := func() []byte {
			sum := sha256.New()
			Expect(hashInputs(sum, root)).To(Succeed())
			return sum.Sum(nil)
		}
		write("handler.go", "package ui")
		write("entry.ts", "export const label = 'one'")
		original := hash()
		write("handler.go", "package ui\nconst label = \"two\"")
		Expect(hash()).To(Equal(original))
		write("entry.ts", "export const label = 'two'")
		Expect(hash()).NotTo(Equal(original))
	})
})
