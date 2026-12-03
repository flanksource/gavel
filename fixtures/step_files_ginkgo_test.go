package fixtures_test

import (
	"encoding/json"
	"path/filepath"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("attached step files", func() {
	var (
		htmlPath, pdfPath string
		hidePassed        *fixtures.DisplayOptions
	)

	BeforeEach(func() {
		dir := GinkgoT().TempDir()
		htmlPath = filepath.Join(dir, "report.html")
		pdfPath = filepath.Join(dir, "report.pdf")
		hidePassed = &fixtures.DisplayOptions{ShowStdout: fixtures.OutputOnFailure, ShowStderr: fixtures.OutputOnFailure}
	})

	passingWithFiles := func() fixtures.FixtureResult {
		files, err := fixtures.PlainValue([]fixtures.StepFile{
			{Path: htmlPath, Mime: "text/html"},
			{Path: pdfPath, Mime: "application/pdf"},
		})
		Expect(err).NotTo(HaveOccurred())
		return fixtures.FixtureResult{
			Status:   task.StatusPASS,
			Name:     "render report",
			Metadata: map[string]any{fixtures.FilesMetadataKey: files},
			Display:  hidePassed,
		}
	}

	It("prints every file path on a passing result that hides passed results", func() {
		lines := visibleFixtureLines(passingWithFiles().Pretty().ANSI())

		Expect(lines).To(HaveLen(3))
		Expect(lines[0]).To(ContainSubstring("render report"))
		Expect(lines[1]).To(Equal("file: " + htmlPath + " (text/html)"))
		Expect(lines[2]).To(Equal("file: " + pdfPath + " (application/pdf)"))
	})

	It("prints the file paths of a result decoded from JSON", func() {
		raw, err := json.Marshal(passingWithFiles())
		Expect(err).NotTo(HaveOccurred())
		var decoded fixtures.FixtureResult
		Expect(json.Unmarshal(raw, &decoded)).To(Succeed())
		decoded.Display = hidePassed

		files, err := decoded.AttachedFiles()

		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(Equal([]fixtures.StepFile{
			{Path: htmlPath, Mime: "text/html"},
			{Path: pdfPath, Mime: "application/pdf"},
		}))
		Expect(visibleFixtureLines(decoded.Pretty().ANSI())).To(ContainElement("file: " + htmlPath + " (text/html)"))
	})

	It("prints the file paths in the --no-progress compact line", func() {
		previous := clicky.Flags.NoProgress
		clicky.Flags.NoProgress = true
		DeferCleanup(func() { clicky.Flags.NoProgress = previous })

		lines := visibleFixtureLines(passingWithFiles().PrettyFull().ANSI())

		Expect(lines).To(HaveLen(3))
		Expect(lines[1]).To(Equal("file: " + htmlPath + " (text/html)"))
	})

	It("reports malformed attached-file metadata instead of dropping it", func() {
		result := fixtures.FixtureResult{Status: task.StatusPASS, Name: "bad files",
			Metadata: map[string]any{fixtures.FilesMetadataKey: "not a list"}, Display: hidePassed}

		lines := visibleFixtureLines(result.Pretty().ANSI())

		Expect(lines).To(HaveLen(2))
		Expect(lines[1]).To(HavePrefix("files: decode attached files"))
	})

	It("keeps passing nodes that attached files when passed results are hidden", func() {
		withFiles := passingWithFiles()
		plain := fixtures.FixtureResult{Status: task.StatusPASS, Name: "plain step"}
		step := &fixtures.FixtureNode{Name: "render report", Type: fixtures.TestNode, Results: &withFiles}
		parent := &fixtures.FixtureNode{Name: "fixture", Type: fixtures.TestNode,
			Results:  &fixtures.FixtureResult{Status: task.StatusPASS, Name: "fixture"},
			Children: []*fixtures.FixtureNode{step}}
		root := &fixtures.FixtureNode{Name: "root", Children: []*fixtures.FixtureNode{
			parent,
			{Name: "plain step", Type: fixtures.TestNode, Results: &plain},
		}}

		root.ApplyDisplayOptions(fixtures.DisplayOptions{})

		Expect(root.Children).To(Equal([]*fixtures.FixtureNode{parent}))
		Expect(parent.Children).To(Equal([]*fixtures.FixtureNode{step}))
	})
})
