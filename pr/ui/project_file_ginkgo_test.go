package ui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/projects"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("project file editing API", func() {
	const name = "demo project"
	const file = "src/staged.go"
	const staged = "package src\n\nvar Staged = true\n"
	const working = staged + "var Worktree = true\n"
	const edited = working + "var Edited = true\n"
	var dir string
	var handler http.Handler

	BeforeEach(func() {
		useProjectsFile(filepath.Join(GinkgoT().TempDir(), "projects.json"))
		dir = createDiffRepository()
		writeDiffFile(dir, file, staged)
		runDiffGit(dir, "add", file)
		writeDiffFile(dir, file, working)
		Expect(os.Chmod(filepath.Join(dir, file), 0o750)).To(Succeed())
		Expect(seedProjects([]projects.Project{{Name: name, Dir: dir}})).To(Succeed())
		handler = (&Server{}).Handler()
	})

	request := func(method, path string, body any) *httptest.ResponseRecorder {
		data, err := json.Marshal(body)
		Expect(err).NotTo(HaveOccurred())
		endpoint := "/api/projects/" + url.PathEscape(name) + "/file?" + url.Values{"path": {path}}.Encode()
		req := httptest.NewRequest(method, endpoint, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}

	readRevision := func() string {
		response := request(http.MethodGet, file, nil)
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var doc map[string]string
		Expect(json.Unmarshal(response.Body.Bytes(), &doc)).To(Succeed())
		Expect(doc).To(HaveKeyWithValue("source", working))
		Expect(doc["revision"]).NotTo(BeEmpty())
		return doc["revision"]
	}

	It("saves to the working copy and preserves the staged version and file mode", func() {
		response := request(http.MethodPut, file, map[string]string{"source": edited, "revision": readRevision()})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		Expect(os.ReadFile(filepath.Join(dir, file))).To(Equal([]byte(edited)))
		info, err := os.Stat(filepath.Join(dir, file))
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o750)))
		index, err := runProjectGit(GinkgoT().Context(), projectGitCommand{dir: dir, args: []string{"show", ":" + file}})
		Expect(err).NotTo(HaveOccurred())
		Expect(index).To(Equal(staged))
	})

	It("rejects a stale save and preserves the edit made on disk", func() {
		revision := readRevision()
		external := working + "var External = true\n"
		writeDiffFile(dir, file, external)
		response := request(http.MethodPut, file, map[string]string{"source": edited, "revision": revision})
		Expect(response.Code).To(Equal(http.StatusConflict), response.Body.String())
		Expect(os.ReadFile(filepath.Join(dir, file))).To(Equal([]byte(external)))
	})

	It("rejects clean files, directories, traversal, and symlinks", func() {
		Expect(os.Symlink("unstaged.go", filepath.Join(dir, "src", "link.go"))).To(Succeed())
		for _, path := range []string{"src/unstaged.go", "src", "../outside", "src/link.go"} {
			response := request(http.MethodGet, path, nil)
			Expect(response.Code).To(Equal(http.StatusBadRequest), "%s: %s", path, response.Body.String())
		}
	})

	It("accepts an empty edit and requires source in the save request", func() {
		revision := readRevision()
		missing := request(http.MethodPut, file, map[string]string{"revision": revision})
		Expect(missing.Code).To(Equal(http.StatusBadRequest), missing.Body.String())
		empty := request(http.MethodPut, file, map[string]string{"source": "", "revision": revision})
		Expect(empty.Code).To(Equal(http.StatusOK), empty.Body.String())
		Expect(os.ReadFile(filepath.Join(dir, file))).To(BeEmpty())
	})

	It("documents the read and save operations", func() {
		doc := projectsOpenAPI()
		filePath := doc["paths"].(map[string]any)["/api/projects/{name}/file"]
		Expect(filePath).To(HaveKey("get"))
		Expect(filePath).To(HaveKey("put"))
		Expect(doc["components"].(map[string]any)["schemas"]).To(HaveKey("ProjectFileSource"))
	})
})
