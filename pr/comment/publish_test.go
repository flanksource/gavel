package comment

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestComment(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "PR comments") }

var _ = Describe("PR comment images", func() {
	var dir string
	var target Target
	var posted string
	var uploads int
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		posted, uploads = "", 0
		Expect(os.WriteFile(filepath.Join(dir, "a b.png"), []byte("\x89PNG\r\n\x1a\nimage"), 0600)).To(Succeed())
		target = Target{
			Upload: func(_ context.Context, img Image) (string, error) {
				uploads++
				Expect(img.MediaType).To(Equal("image/png"))
				return "https://example.org/asset.png", nil
			},
			Post: func(_ context.Context, body string) (string, error) {
				posted = body
				return "https://example.org/comment", nil
			},
		}
	})
	It("rewrites only image destinations including empty alt, tables, titles and reference definitions", func(ctx SpecContext) {
		body := "![Alt](./a%20b.png \"title\")\n\n| Logo |\n| --- |\n| [![](a%20b.png)](https://example.org) |\n\n![icon][logo]\n\n[logo]: <a b.png>\n\n`![](a%20b.png)` [ordinary](a%20b.png) ![](https://example.org/a.png)\n\n```\n![](missing.png)\n```"
		doc, err := Prepare(body, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(doc.Publish(ctx, target)).To(Equal("https://example.org/comment"))
		Expect(uploads).To(Equal(1))
		Expect(posted).To(Equal("![Alt](https://example.org/asset.png \"title\")\n\n| Logo |\n| --- |\n| [![](https://example.org/asset.png)](https://example.org) |\n\n![icon][logo]\n\n[logo]: <https://example.org/asset.png>\n\n`![](a%20b.png)` [ordinary](a%20b.png) ![](https://example.org/a.png)\n\n```\n![](missing.png)\n```"))
	})
	It("validates every file before uploading and confines images to the document directory", func() {
		Expect(os.Symlink(filepath.Dir(dir), filepath.Join(dir, "outside"))).To(Succeed())
		for _, src := range []string{"missing.png", "../bad.png", "outside/bad.png", "file:///etc/passwd", "data:image/png;base64,AA=="} {
			_, err := Prepare("![](a%20b.png) ![]("+src+")", dir)
			Expect(err).To(HaveOccurred(), src)
		}
	})
	It("shares sized HTML images with Markdown and leaves code untouched", func(ctx SpecContext) {
		body := "![A](a%20b.png) <img width=\"20\" src='a%20b.png' alt=\"a\">\n\n<table><tr><td><img src=\"a%20b.png\"></td></tr></table>\n\n`<img src='missing.png'>`"
		doc, err := Prepare(body, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(doc.Publish(ctx, target)).To(Equal("https://example.org/comment"))
		Expect(uploads).To(Equal(1))
		Expect(posted).To(Equal("![A](https://example.org/asset.png) <img width=\"20\" src='https://example.org/asset.png' alt=\"a\">\n\n<table><tr><td><img src=\"https://example.org/asset.png\"></td></tr></table>\n\n`<img src='missing.png'>`"))
	})
	It("decodes entities and leaves shared link definitions intact", func(ctx SpecContext) {
		body := "![icon][asset] ![asset][] ![asset] [source][asset]\n\n[asset]: a&#32;b.png"
		doc, err := Prepare(body, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(doc.Publish(ctx, target)).To(Equal("https://example.org/comment"))
		Expect(posted).To(Equal("![icon](https://example.org/asset.png) ![asset](https://example.org/asset.png) ![asset](https://example.org/asset.png) [source][asset]\n\n[asset]: a&#32;b.png"))
	})
	It("does not post after upload failure", func(ctx SpecContext) {
		target.Upload = func(context.Context, Image) (string, error) { return "", errors.New("upload failed") }
		doc, err := Prepare("![](a%20b.png)", dir)
		Expect(err).NotTo(HaveOccurred())
		_, err = doc.Publish(ctx, target)
		Expect(err).To(MatchError(ContainSubstring("upload failed")))
		Expect(posted).To(BeEmpty())
	})
})
