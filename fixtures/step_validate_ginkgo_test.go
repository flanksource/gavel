package fixtures

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("form step references", func() {
	It("reads through quoted delimiters and ignores comments and prose", func() {
		spec := StepSpec{Kind: FormKind, Config: []byte(`{"description":"steps.prose {{/* steps.comment }} */}} {{ printf \"}}\" .steps.missing.value }} {{ .steps.other }}"}`)}
		Expect(stepReferences(spec)).To(Equal([]string{"missing", "other"}))
	})
})
