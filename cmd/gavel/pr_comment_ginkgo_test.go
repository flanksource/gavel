package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel pr comment", func() {
	It("previews a Markdown file relative to its own directory without credentials", func(ctx SpecContext) {
		dir := GinkgoT().TempDir()
		file := filepath.Join(dir, "report.md")
		Expect(os.WriteFile(file, []byte("![Logo](logo.png)"), 0600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "logo.png"), []byte("\x89PNG\r\n\x1a\nimage"), 0600)).To(Succeed())
		for _, opts := range []PRCommentOptions{{Body: "@" + file}, {BodyFile: file}} {
			opts.Args = []string{"https://dev.azure.com/acme/product/_git/service/pullrequest/27"}
			opts.DryRun = true
			result, err := runPRComment(ctx, opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(result).To(HaveField("Images", 1))
		}
	})
	It("requires an explicit PR and a single body source", func(ctx SpecContext) {
		for _, opts := range []PRCommentOptions{{Body: "hello"}, {Args: []string{"27"}}, {Args: []string{"27"}, Body: "hello", BodyFile: "report.md"}} {
			_, err := runPRComment(ctx, opts)
			Expect(err).To(HaveOccurred())
		}
	})
})
