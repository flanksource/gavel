package ui

import (
	"github.com/flanksource/gavel/sandbox"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("hosted GitHub checks", func() {
	It("keeps the matrix identity in each hosted check", func() {
		Expect(hostedCheckName(sandbox.RunSpec{Kind: "test", Cell: "DB=pg"})).To(Equal("Gavel / Test / DB=pg"))
		Expect(hostedCheckName(sandbox.RunSpec{Kind: "lint"})).To(Equal("Gavel / Lint"))
		Expect(hostedCheckName(sandbox.RunSpec{Kind: "test", Args: []string{"--lint"}})).To(Equal("Gavel / Verify"))
	})
})
