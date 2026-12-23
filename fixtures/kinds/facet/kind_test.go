package facet_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/facet"
	_ "github.com/flanksource/gavel/fixtures/types"
)

func TestFacet(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "Facet fixture kind") }

// fakeFacet stands in for the facet CLI, invoked as
// `<format> <entry> --data <file> -o <out> [flags...]`: it writes
// "<format> <entry>[ <flags...>] <data>" to its -o file.
const fakeFacet = `#!/bin/sh
format="$1"; entry="$2"; data="$4"; out="$6"; shift 6; flags=""
for a in "$@"; do flags="$flags $a"; done
printf '%s %s%s %s' "$format" "$entry" "$flags" "$(cat "$data")" > "$out"
`

func installFakeFacet() {
	bin := GinkgoT().TempDir()
	Expect(os.WriteFile(filepath.Join(bin, "facet"), []byte(fakeFacet), 0o700)).To(Succeed())
	GinkgoT().Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

const reportTemplate = "export default function Report() { return null }"

// recordingExporter renders "<html>" and records the request it got.
type recordingExporter struct{ got []fixtures.PageExportRequest }

func (r *recordingExporter) ExportPage(_ context.Context, req fixtures.PageExportRequest) ([]byte, error) {
	r.got = append(r.got, req)
	return []byte("<html>exported</html>"), nil
}

func fixtureDir() string {
	dir := GinkgoT().TempDir()
	Expect(os.WriteFile(filepath.Join(dir, "Report.tsx"), []byte(reportTemplate), 0o600)).To(Succeed())
	return dir
}

func readString(path string) string {
	content, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	return string(content)
}

func step(dir, config string, opts fixtures.RunOptions) *fixtures.StepContext {
	return &fixtures.StepContext{
		Test: fixtures.FixtureTest{Name: "report", SourceDir: dir},
		Spec: fixtures.StepSpec{ID: "report", Kind: "facet", Config: json.RawMessage(config)},
		Opts: opts, Scope: fixtures.NewStepScope(os.Environ()),
	}
}

var _ = Describe("facet kind", func() {
	DescribeTable("refuses an invalid step before rendering",
		func(config string, opts fixtures.RunOptions, expected string) {
			_, err := facet.Kind{}.Execute(context.Background(), step(fixtureDir(), config, opts))
			Expect(err).To(MatchError(ContainSubstring(expected)))
		},
		Entry("format and formats", `{"template":"Report.tsx","format":"pdf","formats":["html"]}`, fixtures.RunOptions{},
			"exactly one of format or formats"),
		Entry("no format", `{"template":"Report.tsx"}`, fixtures.RunOptions{}, "exactly one of format or formats"),
		Entry("an unknown format", `{"template":"Report.tsx","format":"docx"}`, fixtures.RunOptions{}, `format "docx" is not one of html, pdf, png`),
		Entry("connection mode without a connection", `{"template":"Report.tsx","format":"pdf","mode":"connection"}`, fixtures.RunOptions{},
			"mode connection needs a connection"),
		Entry("cli mode with a connection", `{"template":"Report.tsx","format":"pdf","mode":"cli","connection":"reports"}`, fixtures.RunOptions{},
			"connection applies only to mode connection"),
		Entry("runtime mode rendering pdf", `{"template":"Report.tsx","format":"pdf","mode":"runtime"}`, fixtures.RunOptions{PageExporter: &recordingExporter{}},
			"mode runtime renders html only, not pdf"),
		Entry("runtime mode with options", `{"template":"Report.tsx","format":"html","mode":"runtime","options":{"landscape":true}}`,
			fixtures.RunOptions{PageExporter: &recordingExporter{}}, "mode runtime takes no options"),
		Entry("options for a format the step does not render", `{"template":"Report.tsx","format":"html","options":{"pdf":{"pageSize":"A4"}}}`,
			fixtures.RunOptions{}, "options.pdf sets options for a format the step does not render (formats: html)"),
		Entry("a format's options that are not a map", `{"template":"Report.tsx","format":"pdf","options":{"pdf":"A4"}}`,
			fixtures.RunOptions{}, "options.pdf must be a map of pdf-only options, got string"),
		Entry("runtime mode without a page exporter", `{"template":"Report.tsx","format":"html","mode":"runtime"}`, fixtures.RunOptions{},
			"mode runtime needs a page runtime host: run with --ui"),
		Entry("an absolute filename", `{"template":"Report.tsx","format":"pdf","filename":"/reports/Botswana"}`, fixtures.RunOptions{},
			`filename "/reports/Botswana" must be relative to the output directory`),
		Entry("a filename outside the output directory", `{"template":"Report.tsx","format":"pdf","filename":"../Botswana/G0000026"}`, fixtures.RunOptions{},
			`filename "../Botswana/G0000026" must stay inside the output directory`),
		Entry("a filename with an extension", `{"template":"Report.tsx","format":"pdf","filename":"Botswana/G0000026.pdf"}`, fixtures.RunOptions{},
			`filename "Botswana/G0000026.pdf" must not carry an extension: each format adds its own`),
	)

	It("names each document after the templated filename, subdirectories included, under the output directory", func() {
		installFakeFacet()
		dir := fixtureDir()
		path := filepath.Join(dir, "trace.fixture.yaml")
		Expect(os.WriteFile(path, []byte(`kind: Fixture
params:
  type: object
  properties:
    country: {type: string, default: Botswana}
    scheme: {type: string, default: G0000026}
steps:
  - id: report
    kind: facet
    template: Report.tsx
    formats: [html, pdf]
    output: traces
    filename: '{{.params.country}}/{{.params.scheme}}'
    data: {title: Nightly}
`), 0o600)).To(Succeed())
		file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())

		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: dir})

		Expect(err).NotTo(HaveOccurred())
		report := results[len(results)-1]
		Expect(report.Status).To(Equal(task.StatusPASS), report.Error)
		out := filepath.Join(dir, "traces")
		html, pdf := filepath.Join(out, "Botswana", "G0000026.html"), filepath.Join(out, "Botswana", "G0000026.pdf")
		Expect(report.Metadata["outputs"]).To(Equal(map[string]any{"files": map[string]any{"html": html, "pdf": pdf}, "dir": out}))
		Expect(os.ReadFile(pdf)).To(BeEquivalentTo(`pdf Report.tsx {"title":"Nightly"}`))
	})

	It("exports runtime mode through the host's page exporter, with --facet-runtime over the step's runtime", func() {
		dir := fixtureDir()
		exporter := &recordingExporter{}
		outcome, err := facet.Kind{}.Execute(context.Background(), step(dir,
			`{"template":"Report.tsx","format":"html","mode":"runtime","runtime":"facet","data":{"title":"Nightly"}}`,
			fixtures.RunOptions{PageExporter: exporter, FacetRuntime: "facet@1.2.0"}))

		Expect(err).NotTo(HaveOccurred())
		Expect(exporter.got).To(Equal([]fixtures.PageExportRequest{{Runtime: "facet@1.2.0", Dir: dir, Entry: "Report.tsx",
			Files: map[string]string{"Report.tsx": reportTemplate}, Data: map[string]any{"title": "Nightly"}, Format: "html"}}))
		html := filepath.Join(dir, ".tmp", "facet", "report", "Report.html")
		Expect(outcome.Outputs).To(Equal(map[string]any{"files": map[string]any{"html": html}, "dir": filepath.Dir(html)}))
		Expect(os.ReadFile(html)).To(BeEquivalentTo("<html>exported</html>"))
	})

	DescribeTable("renders cli html as a static snapshot unless the step sets inline",
		func(options string, expected string) {
			installFakeFacet()
			dir := fixtureDir()
			_, err := facet.Kind{}.Execute(context.Background(), step(dir,
				`{"template":"Report.tsx","format":"html","data":{"title":"Nightly"}`+options+`}`, fixtures.RunOptions{}))
			Expect(err).NotTo(HaveOccurred())
			Expect(os.ReadFile(filepath.Join(dir, ".tmp", "facet", "report", "Report.html"))).To(BeEquivalentTo(expected))
		},
		Entry("by default", ``, `html Report.tsx --inline {"title":"Nightly"}`),
		Entry("a live export when inline is false", `,"options":{"inline":false}`, `html Report.tsx {"title":"Nightly"}`),
	)

	DescribeTable("applies shared options to every format and a format's options only to that format",
		func(options string, expectedHTML, expectedPDF string) {
			installFakeFacet()
			dir := fixtureDir()
			_, err := facet.Kind{}.Execute(context.Background(), step(dir,
				`{"template":"Report.tsx","formats":["html","pdf"],"data":{"title":"Nightly"},"options":`+options+`}`, fixtures.RunOptions{}))
			Expect(err).NotTo(HaveOccurred())
			out := filepath.Join(dir, ".tmp", "facet", "report")
			Expect([]string{readString(filepath.Join(out, "Report.html")), readString(filepath.Join(out, "Report.pdf"))}).
				To(Equal([]string{expectedHTML, expectedPDF}))
		},
		Entry("a pdf-only page size", `{"landscape":true,"pdf":{"pageSize":"A4"}}`,
			`html Report.tsx --inline --landscape {"title":"Nightly"}`, `pdf Report.tsx --landscape --page-size A4 {"title":"Nightly"}`),
		Entry("a pdf scale overriding the shared one", `{"scale":1,"pdf":{"scale":2}}`,
			`html Report.tsx --inline --scale 1 {"title":"Nightly"}`, `pdf Report.tsx --scale 2 {"title":"Nightly"}`),
		Entry("an html-only live export", `{"landscape":true,"html":{"inline":false}}`,
			`html Report.tsx --landscape {"title":"Nightly"}`, `pdf Report.tsx --landscape {"title":"Nightly"}`),
	)

	It("renders every format through the facet CLI and attaches each output to the step's result", func() {
		installFakeFacet()
		dir := fixtureDir()
		path := filepath.Join(dir, "report.fixture.yaml")
		Expect(os.WriteFile(path, []byte(`kind: Fixture
steps:
  - id: report
    kind: facet
    template: Report.tsx
    formats: [html, pdf]
    output: out
    data: {title: Nightly}
`), 0o600)).To(Succeed())
		file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())

		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: dir})

		Expect(err).NotTo(HaveOccurred())
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		html, pdf := filepath.Join(dir, "out", "Report.html"), filepath.Join(dir, "out", "Report.pdf")
		Expect(os.ReadFile(html)).To(BeEquivalentTo(`html Report.tsx --inline {"title":"Nightly"}`))
		Expect(os.ReadFile(pdf)).To(BeEquivalentTo(`pdf Report.tsx {"title":"Nightly"}`))
		Expect(results[0].Metadata["outputs"]).To(Equal(map[string]any{"files": map[string]any{"html": html, "pdf": pdf}, "dir": filepath.Join(dir, "out")}))
		var detail map[string]any
		Expect(json.Unmarshal(fixtures.ResultDetail(&results[0]), &detail)).To(Succeed())
		Expect(detail[fixtures.FilesMetadataKey]).To(Equal([]any{
			map[string]any{"path": html, "name": "Report.html", "mime": "text/html", "title": "report html"},
			map[string]any{"path": pdf, "name": "Report.pdf", "mime": "application/pdf", "title": "report pdf"},
		}))
	})
})
