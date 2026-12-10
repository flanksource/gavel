package target

import (
	"bytes"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("sync.down expansion", func() {
	var root string
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		writeFiles(root, map[string]string{".gavel/result.json": "r", "out/bin/tool": "t", "out-b/x": "x", "out/report.xml": "<r/>",
			"reports/a/junit.xml": "<a/>", "reports/b/c/junit.xml": "<c/>", "reports/b/log.txt": "l", "top.xml": "<t/>"})
	})

	DescribeTable("keeps existing plain paths and glob matches, outermost only",
		func(patterns []string, want []string) {
			Expect(GlobDown(root, patterns)).To(Equal(want))
		},
		Entry("plain paths, missing ones skipped", []string{".gavel/", "out", "missing/", "gone.txt"}, []string{".gavel", "out"}),
		Entry("a recursive glob", []string{"reports/**/*.xml"}, []string{"reports/a/junit.xml", "reports/b/c/junit.xml"}),
		Entry("a top-level glob", []string{"*.xml"}, []string{"top.xml"}),
		Entry("a directory glob swallows what lies under it, siblings with a shared prefix kept",
			[]string{"out/**", "out/report.xml", "out-b/x", "**/*.xml"},
			[]string{"out", "out-b/x", "reports/a/junit.xml", "reports/b/c/junit.xml", "top.xml"}),
		Entry("no match", []string{"*.json", "nothing/**"}, []string(nil)),
	)

	It("refuses a pattern leaving the root", func() {
		_, err := GlobDown(root, []string{"../**"})
		Expect(err).To(MatchError(ContainSubstring("inside the source directory")))
	})

	It("prints the matches NUL-terminated as the hidden command", func() {
		var out bytes.Buffer
		Expect(RunGlobCommand([]string{root, "**/junit.xml", ".gavel/"}, &out)).To(Succeed())
		Expect(out.String()).To(Equal(".gavel\x00reports/a/junit.xml\x00reports/b/c/junit.xml\x00"))
	})
})
