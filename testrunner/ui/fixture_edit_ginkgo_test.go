package testui_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	_ "github.com/flanksource/gavel/fixtures/types" // registers the exec step kind the fixtures use
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const editYAMLFixture = `kind: Fixture
name: Fixture
steps:
  - id: greet
    name: echo prints its argument
    kind: exec
    script: echo hello
    cel: exitCode == 0
`

var _ = Describe("fixture editor API", func() {
	var root, yamlPath, mdPath, outside string
	var srv *testui.Server

	BeforeEach(func() {
		root, _ = filepath.EvalSymlinks(GinkgoT().TempDir())
		outside, _ = filepath.EvalSymlinks(GinkgoT().TempDir())
		yamlPath = filepath.Join(root, "checks.fixture.yaml")
		mdPath = filepath.Join(root, "nested", "docs.fixture.md")
		Expect(os.MkdirAll(filepath.Dir(mdPath), 0o755)).To(Succeed())
		Expect(os.WriteFile(yamlPath, []byte(editYAMLFixture), 0o644)).To(Succeed())
		Expect(os.WriteFile(mdPath, []byte("# Docs\n\n### command: hi\n\n```bash\necho hi\n```\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "README.md"), []byte("# not a fixture\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(outside, "other.fixture.yaml"), []byte(editYAMLFixture), 0o644)).To(Succeed())
		Expect(os.Symlink(filepath.Join(outside, "other.fixture.yaml"), filepath.Join(root, "link.fixture.yaml"))).To(Succeed())
		srv = testui.NewServer()
		Expect(srv.SetFixtureEdit(testui.FixtureEditOptions{
			Roots:  []string{root},
			Schema: func() (map[string]any, error) { return map[string]any{"schemaVersion": 1}, nil },
		})).To(Succeed())
	})

	read := func(path string) (*httptest.ResponseRecorder, testui.FixtureEditDocument) {
		response := get(srv.Handler(), testui.FixtureEditMount+"/file?"+url.Values{"path": {path}}.Encode())
		var doc testui.FixtureEditDocument
		if response.Code == http.StatusOK {
			Expect(json.Unmarshal(response.Body.Bytes(), &doc)).To(Succeed())
		}
		return response, doc
	}

	write := func(req testui.FixtureEditWrite) *httptest.ResponseRecorder {
		body, err := json.Marshal(req)
		Expect(err).NotTo(HaveOccurred())
		request := httptest.NewRequest(http.MethodPut, testui.FixtureEditMount+"/file", bytes.NewReader(body))
		response := httptest.NewRecorder()
		srv.Handler().ServeHTTP(response, request)
		return response
	}

	It("is not served unless the editor is enabled", func() {
		response := get(testui.NewServer().Handler(), testui.FixtureEditMount)
		Expect(response.Code).To(Equal(http.StatusNotFound))
	})

	It("lists only *.fixture.* files under the roots", func() {
		response := get(srv.Handler(), testui.FixtureEditMount)
		Expect(response.Code).To(Equal(http.StatusOK))
		var listing testui.FixtureEditListing
		Expect(json.Unmarshal(response.Body.Bytes(), &listing)).To(Succeed())
		var rels []string
		for _, file := range listing.Files {
			rels = append(rels, file.Rel+":"+file.Format)
		}
		Expect(rels).To(Equal([]string{"checks.fixture.yaml:yaml", "nested/docs.fixture.md:markdown"}))
	})

	It("honors .gitignore under a root, but lists a root that is itself ignored whole", func() {
		repo, _ := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(exec.Command("git", "init", "-q", repo).Run()).To(Succeed())
		for path, content := range map[string]string{
			".gitignore":                  "scratch/\n*.local.fixture.yaml\n",
			"scratch/a.fixture.yaml":      editYAMLFixture,
			"checks/b.fixture.yaml":       editYAMLFixture,
			"checks/c.local.fixture.yaml": editYAMLFixture,
		} {
			Expect(os.MkdirAll(filepath.Dir(filepath.Join(repo, path)), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repo, path), []byte(content), 0o644)).To(Succeed())
		}
		listed := func(root string) []string {
			server := testui.NewServer()
			Expect(server.SetFixtureEdit(testui.FixtureEditOptions{Roots: []string{root}, Schema: func() (map[string]any, error) { return nil, nil }})).To(Succeed())
			var listing testui.FixtureEditListing
			Expect(json.Unmarshal(get(server.Handler(), testui.FixtureEditMount).Body.Bytes(), &listing)).To(Succeed())
			var rels []string
			for _, file := range listing.Files {
				rels = append(rels, file.Rel)
			}
			return rels
		}
		Expect([]any{listed(repo), listed(filepath.Join(repo, "scratch"))}).
			To(Equal([]any{[]string{"checks/b.fixture.yaml"}, []string{"a.fixture.yaml"}}))
	})

	It("reads a fixture with its steps and their kinds' icons", func() {
		response, doc := read(yamlPath)
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect([]any{doc.Content, doc.ParseError, doc.Steps}).To(Equal([]any{editYAMLFixture, "", []testui.FixtureEditStep{
			{Name: "echo prints its argument", Type: "test", Kind: "exec", Icon: "terminal", Line: 4, Depth: 0},
		}}))
	})

	It("lists each file's steps, and why a file does not parse", func() {
		Expect(os.WriteFile(filepath.Join(root, "broken.fixture.yaml"), []byte("kind: Fixture\nsteps:\n  - kind: [\n"), 0o644)).To(Succeed())
		var listing testui.FixtureEditListing
		Expect(json.Unmarshal(get(srv.Handler(), testui.FixtureEditMount).Body.Bytes(), &listing)).To(Succeed())
		summary := map[string]any{}
		for _, file := range listing.Files {
			kinds := []string{}
			for _, step := range file.Steps {
				kinds = append(kinds, step.Kind)
			}
			summary[file.Rel] = []any{kinds, file.ParseError != ""}
		}
		Expect(summary).To(Equal(map[string]any{
			"broken.fixture.yaml":    []any{[]string{}, true},
			"checks.fixture.yaml":    []any{[]string{"exec"}, false},
			"nested/docs.fixture.md": []any{[]string{"", "exec"}, false},
		}))
	})

	It("refuses files outside the roots, symlinks out of them and non-fixtures", func() {
		for path, status := range map[string]int{
			filepath.Join(outside, "other.fixture.yaml"): http.StatusForbidden,
			filepath.Join(root, "link.fixture.yaml"):     http.StatusForbidden,
			filepath.Join(root, "README.md"):             http.StatusForbidden,
			filepath.Join(root, "missing.fixture.yaml"):  http.StatusNotFound,
		} {
			response, _ := read(path)
			Expect(response.Code).To(Equal(status), path)
		}
	})

	It("saves content and reports parse diagnostics without refusing the write", func() {
		_, doc := read(yamlPath)
		broken := "kind: Fixture\nsteps:\n  - kind: [\n"
		response := write(testui.FixtureEditWrite{Path: yamlPath, Content: broken, BaseModTime: doc.ModTime})
		Expect(response.Code).To(Equal(http.StatusOK), response.Body.String())
		var saved testui.FixtureEditDocument
		Expect(json.Unmarshal(response.Body.Bytes(), &saved)).To(Succeed())
		onDisk, err := os.ReadFile(yamlPath)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{string(onDisk), saved.Content, saved.ParseError != "", len(saved.Diagnostics) > 0, saved.Steps == nil}).
			To(Equal([]any{broken, broken, true, true, true}))
	})

	It("refuses a save over a file changed since it was read", func() {
		_, doc := read(yamlPath)
		later := doc.ModTime.Add(2 * time.Second)
		Expect(os.Chtimes(yamlPath, later, later)).To(Succeed())
		response := write(testui.FixtureEditWrite{Path: yamlPath, Content: "changed", BaseModTime: doc.ModTime})
		onDisk, err := os.ReadFile(yamlPath)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{response.Code, string(onDisk)}).To(Equal([]any{http.StatusConflict, editYAMLFixture}))
	})

	It("serves the schema bundle", func() {
		response := get(srv.Handler(), testui.FixtureEditMount+"/schema")
		Expect([]any{response.Code, response.Body.String()}).To(Equal([]any{http.StatusOK, "{\"schemaVersion\":1}\n"}))
	})

	It("rejects roots that are not fixture files", func() {
		err := testui.NewServer().SetFixtureEdit(testui.FixtureEditOptions{
			Roots:  []string{filepath.Join(root, "README.txt")},
			Schema: func() (map[string]any, error) { return nil, nil },
		})
		Expect(err).To(MatchError(ContainSubstring("README.txt")))
	})
})
