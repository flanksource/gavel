package verify

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Interactive slot configuration", func() {
	var path string
	BeforeEach(func() { path = filepath.Join(GinkgoT().TempDir(), GavelConfigFileName) })
	It("adds, edits and clears named pools without losing other limits", func() {
		edit, err := OpenSlotEdit(path, false)
		Expect(err).NotTo(HaveOccurred())
		values := map[string]any{"tools.scanner": "50%", "linters.custom-check": "2", "global": "4"}
		Expect(edit.Preview(values)).To(MatchYAML("slots: {global: '4', tools: {scanner: 50%}, linters: {custom-check: '2'}}"))
		Expect(edit.Save()).To(Succeed())
		edit, err = OpenSlotEdit(path, false)
		Expect(err).NotTo(HaveOccurred())
		values = edit.Values()
		Expect(values).To(HaveKeyWithValue("tools.scanner", "50%"))
		values["tools.scanner"] = ""
		values["linters.custom-check"] = "1"
		Expect(edit.Preview(values)).To(MatchYAML("slots: {global: '4', linters: {custom-check: '1'}}"))
		Expect(edit.Save()).To(Succeed())
	})
	It("previews then saves the home limits without replacing other sections", func() {
		const before = "# local settings\nslots: {global: 8, projectDefault: 3, go: {compile: 4}}\n# unchanged\ntest: {timeout: 10m}\n"
		Expect(os.WriteFile(path, []byte(before), 0600)).To(Succeed())
		edit, err := OpenSlotEdit(path, false)
		Expect(err).NotTo(HaveOccurred())
		Expect(edit.Values()).To(HaveKeyWithValue("global", "8"))
		Expect(edit.Values()).To(HaveKeyWithValue("compile", "4"))
		preview, err := edit.Preview(map[string]any{"global": "50%", "projectDefault": "", "adaptive": true, "compile": "3", "link": "1", "goAdaptive": true})
		Expect(err).NotTo(HaveOccurred())
		Expect(preview).To(MatchYAML("slots: {global: 50%, adaptive: true, go: {compile: '3', link: '1', adaptive: true}}"))
		Expect(os.ReadFile(path)).To(Equal([]byte(before)))
		Expect(edit.Save()).To(Succeed())
		Expect(os.ReadFile(path)).To(Equal([]byte("# local settings\n" + preview + "# unchanged\ntest: {timeout: 10m}\n")))
	})
	It("can create and clear a project override without importing home values", func() {
		edit, err := OpenSlotEdit(path, true)
		Expect(err).NotTo(HaveOccurred())
		Expect(edit.Preview(map[string]any{"project": "2"})).To(MatchYAML("slots: {project: '2'}"))
		Expect(edit.Save()).To(Succeed())
		edit, err = OpenSlotEdit(path, true)
		Expect(err).NotTo(HaveOccurred())
		Expect(edit.Values()).To(Equal(map[string]any{"project": "2"}))
		Expect(edit.Preview(nil)).To(ContainSubstring("Remove"))
		Expect(edit.Save()).To(Succeed())
		Expect(os.ReadFile(path)).To(BeEmpty())
	})
	It("rejects invalid combinations and stale writes", func() {
		edit, err := OpenSlotEdit(path, false)
		Expect(err).NotTo(HaveOccurred())
		_, err = edit.Preview(map[string]any{"link": "101%"})
		Expect(err).To(MatchError(ContainSubstring("slots.go.link")))
		_, err = edit.Preview(map[string]any{"goAdaptive": true})
		Expect(err).To(MatchError(ContainSubstring("slots.go.adaptive")))
		Expect(edit.Preview(map[string]any{"compile": "4"})).To(ContainSubstring("compile"))
		Expect(os.WriteFile(path, []byte("slots: {global: 5}\n"), 0600)).To(Succeed())
		Expect(edit.Save()).To(MatchError(ContainSubstring("changed")))
		Expect(os.ReadFile(path)).To(Equal([]byte("slots: {global: 5}\n")))
	})
	It("refuses to discard unrecognized slot settings", func() {
		Expect(os.WriteFile(path, []byte("slots: {global: 2, futureKey: 4}\n"), 0600)).To(Succeed())
		_, err := OpenSlotEdit(path, false)
		Expect(err).To(MatchError(ContainSubstring("futureKey")))
	})
	It("leaves existing settings untouched when the user accepts the defaults", func() {
		Expect(os.WriteFile(path, []byte("slots: {global: 2, go: {link: 1}}\n"), 0600)).To(Succeed())
		edit, err := OpenSlotEdit(path, false)
		Expect(err).NotTo(HaveOccurred())
		Expect(edit.Preview(edit.Values())).To(BeEmpty())
		Expect(edit.Save()).To(MatchError(ContainSubstring("no slot changes")))
	})
})
