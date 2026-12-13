package testrunner

import (
	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("streaming runner starts", func() {
	It("starts only the Go and Ginkgo packages in the batch and preserves the previous snapshot", func() {
		updates := make(chan []parsers.Test, 3)
		s := NewTestStreamer(updates)
		s.SetPackageOutline([]parsers.Test{
			{PackagePath: ".", Framework: parsers.GoTest, Pending: true},
			{PackagePath: ".", Framework: parsers.Ginkgo, Pending: true},
			{PackagePath: "other", Framework: parsers.GoTest, Pending: true},
			{PackagePath: ".", Framework: parsers.Vitest, Pending: true},
		})
		initial := <-updates
		s.startPackages([]string{"."}, parsers.GoTest, parsers.Ginkgo)
		var live []parsers.Test
		Expect(updates).To(Receive(&live))
		Expect(initial).To(HaveEach(HaveField("Pending", true)))
		Expect(live).To(Equal([]parsers.Test{
			{PackagePath: ".", Framework: parsers.GoTest, Running: true},
			{PackagePath: ".", Framework: parsers.Ginkgo, Running: true},
			{PackagePath: "other", Framework: parsers.GoTest, Pending: true},
			{PackagePath: ".", Framework: parsers.Vitest, Pending: true},
		}))
	})
})
