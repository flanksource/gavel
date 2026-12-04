package pageexport_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	editorui "github.com/flanksource/gavel/editor/ui"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/pageruntime/pageexport"
	"github.com/flanksource/gavel/sdk/status"
)

func TestPageExport(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Page export")
}

// requireChrome skips loudly when no Chrome is installed, and fails when the
// run selected the chrome label explicitly.
func requireChrome() {
	candidates := []string{"google-chrome", "chromium", "chromium-browser", "chrome", "headless-shell"}
	if runtime.GOOS == "darwin" {
		candidates = append(candidates, "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Chromium.app/Contents/MacOS/Chromium")
	}
	for _, candidate := range candidates {
		if _, err := exec.LookPath(candidate); err == nil {
			return
		}
	}
	message := fmt.Sprintf("no Chrome found (looked for %s)", strings.Join(candidates, ", "))
	if strings.Contains(GinkgoLabelFilter(), "chrome") {
		Fail(message)
	}
	fmt.Fprintf(GinkgoWriter, "\n!!! SKIPPING real-Chrome page export: %s\n", message)
	Skip(message)
}

var _ = Describe("page export", Label("chrome", "network"), func() {
	// WORKAROUND(page-export-timeout): pending until the export finishes reliably; it times out
	// starting Chrome on CI runners and at its 2-minute export deadline locally.
	// Correct fix: find where the export spends its time and fix that (fix/page-export-spec), then make this It again.
	// Ref: discussed with user 2026-12-04
	PIt("renders a TSX page with its data to an HTML snapshot in the stock runtime", func() {
		requireChrome()
		assets, err := fs.Sub(editorui.Assets(), "page-runtime")
		Expect(err).NotTo(HaveOccurred())
		// The user's gavel cache keeps the npm packages the stock runtime resolves across runs.
		cache, err := status.CacheDir()
		Expect(err).NotTo(HaveOccurred())
		dir := GinkgoT().TempDir()
		const title = "Nightly settlement"
		Expect(os.WriteFile(dir+"/Heading.tsx", []byte(`export const Heading = ({ text }: { text: string }) => <h1 id="title">{text}</h1>;`), 0o600)).To(Succeed())
		exporter := pageexport.New(pageruntime.Options{CacheRoot: cache, Directory: dir, Assets: assets})
		DeferCleanup(exporter.Close)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		html, err := exporter.ExportPage(ctx, fixtures.PageExportRequest{
			Runtime: pageruntime.StockRuntime, Dir: dir, Entry: "Report.tsx", Format: "html",
			Files: map[string]string{"Report.tsx": `import { Heading } from "./Heading";
export default function Report({ data }: { data: { title: string } }) { return <Heading text={data.title} />; }`},
			Data: map[string]any{"title": title},
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(string(html)).To(HavePrefix("<!doctype html>"))
		heading := regexp.MustCompile(`<h1[^>]*>[^<]*</h1>`).FindString(string(html))
		// Heading.tsx is not inline: it reached the frame through the dir's source provider.
		Expect(heading).To(Equal(`<h1 data-source="Heading.tsx:1:56" id="title">` + title + `</h1>`))
	})

	It("refuses formats the browser runtime cannot export", func() {
		exporter := pageexport.New(pageruntime.Options{})
		DeferCleanup(exporter.Close)
		_, err := exporter.ExportPage(context.Background(), fixtures.PageExportRequest{Entry: "Report.tsx", Format: "pdf"})
		Expect(err).To(MatchError(ContainSubstring(`format "pdf"`)))
	})
})
