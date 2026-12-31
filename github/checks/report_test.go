package checks

import (
	"fmt"
	"strings"
	"testing"

	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestChecks(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "GitHub check reporting") }

var _ = Describe("bounded check output", func() {
	DescribeTable("links only omitted rows", func(count int, omitted string) {
		snap := testui.Snapshot{}
		for i := range count {
			snap.Tests = append(snap.Tests, parsers.Test{Name: fmt.Sprintf("Test%d", i), Failed: true, File: fmt.Sprintf("file%d.go", i), Line: 1})
		}
		out := Render(&snap, Config{}, "https://example.org/runs/7")
		Expect(out.Annotations).To(HaveLen(min(count, 10)))
		Expect(out.Summary).To(ContainSubstring("[" + omitted + "](https://example.org/runs/7)"))
	}, Entry("zero", 0, "View full results"), Entry("one", 1, "View full results"), Entry("ten", 10, "View full results"), Entry("eleven", 11, "Show 1 more finding"))
	It("caps annotations independently of summary rows and preserves the snapshot", func() {
		snap := testui.Snapshot{}
		for i := 1; i <= 120; i++ {
			snap.Tests = append(snap.Tests, parsers.Test{Name: fmt.Sprintf("case%d", i), File: fmt.Sprintf("dir/f%d.go", i%8), Line: i, Failed: true, Message: strings.Repeat("é", 700)})
		}
		out := Render(&snap, Config{}, "https://example.org/runs/1")
		Expect(out.Annotations).To(HaveLen(10))
		Expect([]rune(out.Annotations[0].Message)).To(HaveLen(500))
		Expect(out.Summary).To(ContainSubstring("[Show 110 more findings](https://example.org/runs/1)"))
		Expect(snap.Tests).To(HaveLen(120))
	})
	It("limits a file to three annotations and deduplicates failures", func() {
		snap := testui.Snapshot{}
		for i := 1; i <= 6; i++ {
			t := parsers.Test{Name: "TestFile", Failed: true, File: "a.go", Line: i}
			snap.Tests = append(snap.Tests, t, t)
		}
		snap.Tests = append(snap.Tests, parsers.Test{Name: "Bad", File: "../outside", Line: 1, Failed: true})
		out := Render(&snap, Config{}, "")
		Expect(out.Annotations).To(HaveLen(3))
		Expect(out.Summary).NotTo(ContainSubstring("Show "))
		Expect(strings.Count(out.Summary, "TestFile")).To(Equal(6))
	})
})
