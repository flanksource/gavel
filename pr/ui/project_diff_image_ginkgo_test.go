package ui

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project diff image", func() {
	It("previews an untracked PNG and keeps its staged version after another edit", func() {
		dir := createDiffRepository()
		const path = "src/icon 512.PNG"
		const png = "\x89PNG\r\n\x1a\n\x00"
		read := func(layer string) string {
			GinkgoHelper()
			rec := httptest.NewRecorder()
			serveDiffImage(rec, httptest.NewRequest(http.MethodGet, "/diff?image="+layer, nil), dir, path)
			Expect(rec.Code).To(Equal(http.StatusOK), rec.Body.String())
			Expect(rec.Header().Get("Content-Type")).To(Equal("image/png"))
			Expect(rec.Header().Get("X-Content-Type-Options")).To(Equal("nosniff"))
			return rec.Body.String()
		}
		writeDiffFile(dir, path, png+"first")
		Expect(read("worktree")).To(Equal(png + "first"))
		runDiffGit(dir, "add", path)
		writeDiffFile(dir, path, png+"second")
		Expect([]string{read("index"), read("worktree")}).To(Equal([]string{png + "first", png + "second"}))
	})

	It("rejects non-image files before reading their bytes", func() {
		rec := httptest.NewRecorder()
		serveDiffImage(rec, httptest.NewRequest(http.MethodGet, "/diff?image=worktree", nil), GinkgoT().TempDir(), "archive.zip")
		Expect(rec.Code).To(Equal(http.StatusUnsupportedMediaType))
	})
})
