package fixtures

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("folder sync", func() {
	It("keeps ordinary sync maps in git mode and accepts folder shorthand in the step envelope", func() {
		spec, err := splitStep(json.RawMessage(`{"exec":"pwd","sync":{"up":["input"]}}`))
		Expect(err).NotTo(HaveOccurred())
		Expect(spec.Sync).To(Equal(&StepSync{Mode: "git", Up: []string{"input"}}))
		spec, err = splitStep(json.RawMessage(`{"exec":"pwd","sync":"folder"}`))
		Expect(err).NotTo(HaveOccurred())
		Expect(spec.Sync).To(Equal(&StepSync{Mode: "folder"}))
	})

	It("decodes scalar modes and preserves private and explicit empty downloads", func() {
		for _, raw := range []string{`"git"`, `"folder"`, `{"mode":"folder","folder":"inputs","private":"secrets","down":[]}`} {
			var spec StepSync
			Expect(json.Unmarshal([]byte(raw), &spec)).To(Succeed())
			if raw[0] == '{' {
				Expect(spec).To(Equal(StepSync{Mode: "folder", Folder: "inputs", Private: "secrets", Down: []string{}}))
			} else {
				Expect(spec.Mode).To(Equal(raw[1 : len(raw)-1]))
			}
		}
	})
	It("rejects unknown modes, misspelled keys and folder paths in git mode", func() {
		for _, raw := range []string{`"other"`, `{"mode":"git","folder":"inputs"}`, `{"folde":"inputs"}`} {
			var spec StepSync
			Expect(json.Unmarshal([]byte(raw), &spec)).To(HaveOccurred(), raw)
		}
	})
})
