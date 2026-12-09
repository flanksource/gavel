package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/verify"
)

// These specs cover the CodeQL findings on the pr/ui HTTP surface: unsafe
// quoting of the build metadata script, and path traversal through the
// prompt-override and test-run endpoints.
var _ = Describe("pr/ui security hardening", func() {
	Describe("dashboard build-info script", func() {
		// A build stamped with a quote must not be able to terminate the JSON
		// string or the <script> element it is embedded in.
		It("escapes quotes and script terminators in the build metadata", func() {
			backend := BuildInfo{
				Version: `1.0"</script><script>alert(1)</script>`,
				Commit:  `de"ad`,
				Date:    "2026-01-01",
			}

			frontend := BuildInfo{Version: "1.1", Commit: "frontend", Date: "2026-01-02"}
			html := pageHTML(pageData{Build: backend, Frontend: frontend})

			Expect(html).ToNot(ContainSubstring("<script>alert(1)</script>"))
			Expect(html).ToNot(ContainSubstring(`1.0"</script>`))
			Expect(strings.Count(html, "</script>")).To(Equal(2), "one per legitimate script element")

			for _, metadata := range []struct {
				assignment string
				want       BuildInfo
			}{
				{"window.__GAVEL__=", backend},
				{"window.__GAVEL_UI__=", frontend},
			} {
				_, raw, found := strings.Cut(html, metadata.assignment)
				Expect(found).To(BeTrue(), "missing %s", metadata.assignment)
				var decoded BuildInfo
				Expect(json.NewDecoder(strings.NewReader(raw)).Decode(&decoded)).To(Succeed(), metadata.assignment)
				Expect(decoded).To(Equal(metadata.want), metadata.assignment)
			}
		})
	})

	Describe("prompt override file writes", func() {
		// The config layer sits one level below the spec's temp root so a `..`
		// escape lands somewhere the spec fully owns and can assert on.
		newConfigDir := func() (base, dir string) {
			base = GinkgoT().TempDir()
			dir = filepath.Join(base, "workspace")
			Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
			return base, dir
		}

		escapes := []string{
			"../escaped.prompt",
			"nested/../../escaped.prompt",
			"./../escaped.prompt",
		}

		for _, path := range escapes {
			It("rejects the traversing path "+path, func() {
				base, dir := newConfigDir()
				outside := filepath.Join(base, "escaped.prompt")

				cfg := verify.GavelConfig{}
				err := persistPromptOverride(&cfg, &verify.PromptSpec{}, promptWrite{
					Dir: dir, Source: "file", Path: path, Text: "body",
				})

				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring(path))
				_, statErr := os.Stat(outside)
				Expect(os.IsNotExist(statErr)).To(BeTrue(), "no file may be written outside the config dir")
			})
		}

		It("rejects an absolute path", func() {
			base, dir := newConfigDir()
			target := filepath.Join(base, "abs.prompt")

			cfg := verify.GavelConfig{}
			err := persistPromptOverride(&cfg, &verify.PromptSpec{}, promptWrite{
				Dir: dir, Source: "file", Path: target, Text: "body",
			})

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring(target))
			_, statErr := os.Stat(target)
			Expect(os.IsNotExist(statErr)).To(BeTrue())
		})

		It("writes a contained relative path", func() {
			_, dir := newConfigDir()
			Expect(os.MkdirAll(filepath.Join(dir, "prompts"), 0o755)).To(Succeed())

			cfg := verify.GavelConfig{}
			ov := &verify.PromptSpec{}
			Expect(persistPromptOverride(&cfg, ov, promptWrite{
				Dir: dir, Source: "file", Path: "prompts/custom.prompt", Text: "hello",
			})).To(Succeed())

			data, err := os.ReadFile(filepath.Join(dir, "prompts", "custom.prompt"))
			Expect(err).ToNot(HaveOccurred())
			Expect(string(data)).To(Equal("hello"))
			Expect(ov.File).To(Equal("prompts/custom.prompt"))
		})
	})

	Describe("overlayFrontmatter", func() {
		It("merges the prompt block one level deep without losing sibling keys", func() {
			base := map[string]any{
				"model":  "claude",
				"prompt": map[string]any{"system": "base-system", "schema": "base-schema"},
			}
			over := map[string]any{
				"effort": "high",
				"prompt": map[string]any{"system": "over-system"},
			}

			Expect(overlayFrontmatter(base, over)).To(Equal(map[string]any{
				"model":  "claude",
				"effort": "high",
				"prompt": map[string]any{"system": "over-system", "schema": "base-schema"},
			}))
		})
	})

	Describe("test run snapshot reads", func() {
		newWorkspace := func() string {
			dir := GinkgoT().TempDir()
			Expect(os.MkdirAll(filepath.Join(dir, ".gavel"), 0o755)).To(Succeed())
			return dir
		}
		readRun := func(dir, runID string) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			(&Server{}).handleTestRun(w, httptest.NewRequest(http.MethodGet,
				"/api/tests/run?dir="+url.QueryEscape(dir)+"&runId="+url.QueryEscape(runID), nil))
			return w
		}

		It("reads a contained run snapshot", func() {
			dir := newWorkspace()
			path := filepath.Join(dir, ".gavel", "run-2026-01-01T00-00-00Z.json")
			Expect(os.WriteFile(path, []byte(`{"ok":true}`), 0o644)).To(Succeed())

			w := readRun(dir, "run-2026-01-01T00-00-00Z")
			Expect(w.Code).To(Equal(http.StatusOK))
			Expect(w.Body.String()).To(Equal(`{"ok":true}`))
		})

		It("rejects a run id naming a file outside the workspace .gavel directory", func() {
			dir := newWorkspace()
			Expect(os.WriteFile(filepath.Join(dir, "secret.json"), []byte(`{"secret":true}`), 0o644)).To(Succeed())

			w := readRun(dir, "run-x/../../secret")
			Expect(w.Code).To(Equal(http.StatusBadRequest))
			Expect(w.Body.String()).NotTo(ContainSubstring(`"secret":true`))
		})

		It("rejects a symlink inside .gavel that escapes it", func() {
			dir := newWorkspace()
			outside := filepath.Join(GinkgoT().TempDir(), "secret.json")
			Expect(os.WriteFile(outside, []byte(`{"secret":true}`), 0o644)).To(Succeed())
			Expect(os.Symlink(outside, filepath.Join(dir, ".gavel", "run-link.json"))).To(Succeed())

			w := readRun(dir, "run-link")
			Expect(w.Code).NotTo(Equal(http.StatusOK))
			Expect(w.Body.String()).NotTo(ContainSubstring(`"secret":true`))
		})
	})
})
