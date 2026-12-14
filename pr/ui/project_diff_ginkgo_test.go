package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/projects"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project working-tree diff", func() {
	var (
		server *Server
	)

	BeforeEach(func() {
		useProjectsFile(filepath.Join(GinkgoT().TempDir(), "projects.json"))
		server = newTrackedGitServer().server
	})

	AfterEach(func() {
	})

	It("returns staged, unstaged, and untracked patches for a selected folder", func() {
		dir := createDiffRepository()
		writeDiffFile(dir, "src/staged.go", "package src\n\nvar Staged = true\n")
		runDiffGit(dir, "add", "src/staged.go")
		writeDiffFile(dir, "src/unstaged.go", "package src\n\nvar Unstaged = true\n")
		writeDiffFile(dir, "src/new.go", "package src\n\nvar New = true\n")
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/projects/gavel/diff?path=src", nil)
		request.SetPathValue("name", "gavel")
		server.handleProjectDiff(recorder, request)

		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		var response projectDiffResponse
		Expect(json.Unmarshal(recorder.Body.Bytes(), &response)).To(Succeed())
		Expect(response.Path).To(Equal("src"))
		Expect(response.Diff).To(ContainSubstring("var Staged = true"))
		Expect(response.Diff).To(ContainSubstring("var Unstaged = true"))
		Expect(response.Diff).To(ContainSubstring("var New = true"))
		Expect(strings.Index(response.Diff, "src/new.go")).To(BeNumerically("<", strings.Index(response.Diff, "src/staged.go")))
	})

	It("applies commit ignore and allow rules to project status and diff", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
		dir := createDiffRepository()
		writeDiffFile(dir, ".gavel.yaml", "commit:\n  gitignore:\n    - '*.env'\n  allow:\n    - src/keep.env\n    - generated/keep.env\n")
		writeDiffFile(dir, "src/private.env", "PRIVATE=hidden\n")
		writeDiffFile(dir, "src/keep.env", "PUBLIC=visible\n")
		writeDiffFile(dir, "src/staged.env", "STAGED=visible\n")
		writeDiffFile(dir, "generated/private.env", "NESTED_PRIVATE=hidden\n")
		writeDiffFile(dir, "generated/keep.env", "NESTED_PUBLIC=visible\n")
		runDiffGit(dir, "add", "src/staged.env")
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		statusRecorder := httptest.NewRecorder()
		statusRequest := httptest.NewRequest(http.MethodGet, "/api/projects/gavel/status", nil)
		statusRequest.SetPathValue("name", "gavel")
		server.handleProjectStatus(statusRecorder, statusRequest)
		Expect(statusRecorder.Code).To(Equal(http.StatusOK), statusRecorder.Body.String())
		var projectStatus projectStatusResponse
		Expect(json.Unmarshal(statusRecorder.Body.Bytes(), &projectStatus)).To(Succeed())
		paths := make([]string, 0, len(projectStatus.Files))
		for _, file := range projectStatus.Files {
			paths = append(paths, file.Path)
		}
		Expect(paths).To(ContainElements("src/keep.env", "src/staged.env", "generated/keep.env"))
		Expect(paths).NotTo(ContainElement("src/private.env"))
		Expect(paths).NotTo(ContainElement("generated/private.env"))

		response := requestProjectDiff(server, "gavel", "src")
		Expect(response.Diff).To(ContainSubstring("PUBLIC=visible"))
		Expect(response.Diff).To(ContainSubstring("STAGED=visible"))
		Expect(response.Diff).NotTo(ContainSubstring("PRIVATE=hidden"))
		generated := requestProjectDiff(server, "gavel", "generated")
		Expect(generated.Diff).To(ContainSubstring("NESTED_PUBLIC=visible"))
		Expect(generated.Diff).NotTo(ContainSubstring("NESTED_PRIVATE=hidden"))
	})

	It("splits a single file's diff into its staged and unstaged patches", func() {
		dir := createDiffRepository()
		writeDiffFile(dir, "src/staged.go", "package src\n\nvar Staged = true\n")
		runDiffGit(dir, "add", "src/staged.go")
		writeDiffFile(dir, "src/staged.go", "package src\n\nvar Staged = true\nvar Later = true\n")
		writeDiffFile(dir, "src/new.go", "package src\n\nvar New = true\n")
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		both := requestProjectDiff(server, "gavel", "src/staged.go")
		Expect(changedLines(both.Staged)).To(Equal([]string{"-var Staged = false", "+var Staged = true"}))
		Expect(changedLines(both.Unstaged)).To(Equal([]string{"+var Later = true"}))
		Expect(both.Diff).To(ContainSubstring("var Later = true"))

		untracked := requestProjectDiff(server, "gavel", "src/new.go")
		Expect(untracked.Staged).To(BeEmpty())
		Expect(untracked.Unstaged).To(ContainSubstring("--- /dev/null"))
		Expect(changedLines(untracked.Unstaged)).To(Equal([]string{"+package src", "+", "+var New = true"}))

		folder := requestProjectDiff(server, "gavel", "src")
		Expect(folder.Staged).To(BeEmpty())
		Expect(folder.Unstaged).To(BeEmpty())
	})

	It("expands a wholly untracked directory into a patch per file", func() {
		dir := createDiffRepository()
		writeDiffFile(dir, "src/devtools/.gitignore", "*.log\n")
		writeDiffFile(dir, "src/devtools/panel.ts", "export const panel = true;\n")
		writeDiffFile(dir, "src/devtools/nested/inspector.ts", "export const inspector = true;\n")
		writeDiffFile(dir, "src/devtools/noise.log", "ignored output\n")
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		response := requestProjectDiff(server, "gavel", "src/devtools")

		Expect(response.Path).To(Equal("src/devtools"))
		Expect(response.Diff).To(ContainSubstring("export const panel = true;"))
		Expect(response.Diff).To(ContainSubstring("src/devtools/nested/inspector.ts"))
		Expect(response.Diff).To(ContainSubstring("export const inspector = true;"))
		Expect(response.Diff).NotTo(ContainSubstring("noise.log"))
		Expect(response.Binary).To(BeFalse())
	})

	It("serves the selected image from the index and worktree separately", func() {
		dir := createDiffRepository()
		writeDiffFile(dir, "src/icon.png", "\x00index")
		runDiffGit(dir, "add", "src/icon.png")
		writeDiffFile(dir, "src/icon.png", "\x00worktree")
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		for _, layer := range []string{"index", "worktree"} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/projects/gavel/diff?path=src/icon.png&image="+layer, nil)
			req.SetPathValue("name", "gavel")
			server.handleProjectDiff(rec, req)
			Expect([]any{rec.Code, rec.Header().Get("Content-Type"), rec.Body.String()}).To(Equal([]any{200, "image/png", "\x00" + layer}))
		}
	})

	It("marks a selected binary file without hiding text from folder aggregates", func() {
		dir := createDiffRepository()
		Expect(os.WriteFile(filepath.Join(dir, "src", "image.bin"), []byte{0, 1, 2, 3}, 0o600)).To(Succeed())
		writeDiffFile(dir, "src/text.go", "package src\n\nvar Text = true\n")
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		fileResponse := requestProjectDiff(server, "gavel", "src/image.bin")
		Expect(fileResponse.Binary).To(BeTrue())

		folderResponse := requestProjectDiff(server, "gavel", "src")
		Expect(folderResponse.Binary).To(BeFalse())
		Expect(folderResponse.Diff).To(ContainSubstring("Binary files"))
		Expect(folderResponse.Diff).To(ContainSubstring("var Text = true"))
	})

	It("caps large working-tree diffs at a complete line", func() {
		dir := createDiffRepository()
		writeDiffFile(dir, "src/large.txt", strings.Repeat("a changed line with enough content\n", 12_000))
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		response := requestProjectDiff(server, "gavel", "src/large.txt")

		Expect(response.Truncated).To(BeTrue())
		Expect(len(response.Diff)).To(BeNumerically("<=", 256*1024))
		Expect(response.Diff).To(HaveSuffix("\n"))
	})

	It("rejects paths outside the current project change tree", func() {
		dir := createDiffRepository()
		Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

		for _, path := range []string{"../outside", "/absolute", "missing"} {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/projects/gavel/diff?path="+path, nil)
			request.SetPathValue("name", "gavel")
			server.handleProjectDiff(recorder, request)

			Expect(recorder.Code).To(Equal(http.StatusBadRequest), path)
		}
	})
})

func createDiffRepository() string {
	dir := GinkgoT().TempDir()
	// main is the PR base the git state tracker compares branches to.
	runDiffGit(dir, "init", "-q", "-b", "main")
	runDiffGit(dir, "config", "user.email", "developer@example.com")
	runDiffGit(dir, "config", "user.name", "Developer")
	writeDiffFile(dir, "src/staged.go", "package src\n\nvar Staged = false\n")
	writeDiffFile(dir, "src/unstaged.go", "package src\n\nvar Unstaged = false\n")
	runDiffGit(dir, "add", "src/staged.go", "src/unstaged.go")
	runDiffGit(dir, "commit", "-qm", "initial")
	return dir
}

func requestProjectDiff(server *Server, project, path string) projectDiffResponse {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/projects/"+project+"/diff?path="+path, nil)
	request.SetPathValue("name", project)
	server.handleProjectDiff(recorder, request)
	Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
	var response projectDiffResponse
	Expect(json.Unmarshal(recorder.Body.Bytes(), &response)).To(Succeed())
	return response
}

func writeDiffFile(dir, path, content string) {
	abs := filepath.Join(dir, filepath.FromSlash(path))
	Expect(os.MkdirAll(filepath.Dir(abs), 0o700)).To(Succeed())
	Expect(os.WriteFile(abs, []byte(content), 0o600)).To(Succeed())
}

func runDiffGit(dir string, args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(output))
}
