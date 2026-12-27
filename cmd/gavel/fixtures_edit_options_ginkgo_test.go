package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

var _ = Describe("fixture editor options", func() {
	var root string
	values := func(req testui.FixtureEditOptionsRequest) []string {
		GinkgoHelper()
		req.Path = filepath.Join(root, "checks")
		options, err := fixtureEditorOptions(context.Background(), req)
		Expect(err).NotTo(HaveOccurred())
		found := []string{}
		for _, option := range options {
			found = append(found, option.Value)
		}
		return found
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		for name, content := range map[string]string{
			"go.mod":            "module example.com/app\n\ngo 1.24\n",
			".gitignore":        "skipped.tsx\n",
			"a/a_test.go":       "package a\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {}\nfunc TestTwo(t *testing.T) {}\n",
			"a/live_test.go":    "//go:build live && linux && !slow\n\npackage a\n\nimport \"testing\"\n\nfunc TestLive(t *testing.T) {}\n",
			"b/b_test.go":       "package b\n\nimport \"testing\"\n\nfunc TestThree(t *testing.T) {}\n",
			"checks/r/Page.tsx": "", "checks/skipped.tsx": "", "checks/notes.txt": "",
		} {
			Expect(os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(root, name), []byte(content), 0o600)).To(Succeed())
		}
		Expect(exec.Command("git", "-C", root, "init", "-q").Run()).To(Succeed())
	})

	It("offers the folders with tests, and the tests under the step's paths", func() {
		step := map[string]any{"framework": []any{"go"}, "paths": []any{"./a/..."}}
		Expect(values(testui.FixtureEditOptionsRequest{Field: "packages", Step: step})).To(Equal([]string{"./a", "./b"}))
		Expect(values(testui.FixtureEditOptionsRequest{Field: "tests", Step: step})).To(ConsistOf("^TestOne$", "^TestTwo$", "^TestLive$"))
	})

	It("offers the build tags the step's tests ask for, without the platform's own", func() {
		Expect(values(testui.FixtureEditOptionsRequest{Field: "build-tags", Step: map[string]any{"paths": []any{"./a"}}})).To(Equal([]string{"live", "slow"}))
		Expect(values(testui.FixtureEditOptionsRequest{Field: "build-tags", Step: map[string]any{"paths": []any{"./b"}}})).To(BeEmpty())
	})

	It("offers refs to count changes from, and the registered hooks and kinds", func() {
		for _, args := range [][]string{{"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "x"}, {"branch", "-M", "main"}, {"branch", "topic"}, {"tag", "v1"}} {
			output, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(output))
		}
		refs := values(testui.FixtureEditOptionsRequest{Field: "refs"})
		Expect(refs[:2]).To(Equal([]string{"HEAD", "staged"}))
		Expect(refs[2:]).To(ConsistOf("main", "topic", "v1"))
		Expect(values(testui.FixtureEditOptionsRequest{Field: "hook-kinds"})).To(ContainElement("github-file-commands"))
		Expect(values(testui.FixtureEditOptionsRequest{Field: "step-kinds"})).To(ContainElements("exec", "test"))
	})

	It("lists from the step's cwd, which starts from the fixture's folder", func() {
		for _, cwd := range []string{"../b", "$GIT_ROOT_DIR/b", "{{.GIT_ROOT_DIR}}/b", filepath.Join(root, "b")} {
			options, err := fixtureEditorOptions(context.Background(), testui.FixtureEditOptionsRequest{Path: filepath.Join(root, "checks"), Field: "root-files", Step: map[string]any{"cwd": cwd}})
			Expect(err).NotTo(HaveOccurred(), cwd)
			Expect(options).To(HaveLen(1), cwd)
			Expect(options[0].Value).To(Equal("b_test.go"), cwd)
		}
		_, err := fixtureEditorOptions(context.Background(), testui.FixtureEditOptionsRequest{Path: root, Field: "root-files", Step: map[string]any{"cwd": "{{.steps.build.dir}}"}})
		Expect(err).To(MatchError(ContainSubstring("only known when the fixture runs")))
	})

	It("lists from the step's working directory, and says when that is not a folder", func() {
		Expect(values(testui.FixtureEditOptionsRequest{Field: "root-files", Step: map[string]any{"work-dir": filepath.Join(root, "b")}})).To(Equal([]string{"b_test.go"}))
		_, err := fixtureEditorOptions(context.Background(), testui.FixtureEditOptionsRequest{Path: root, Field: "packages", Step: map[string]any{"work-dir": filepath.Join(root, "none")}})
		Expect(err).To(MatchError(ContainSubstring("is not a folder")))
	})

	It("offers the files a kind can name from the fixture's folder, and every file from the repository", func() {
		Expect(values(testui.FixtureEditOptionsRequest{Field: "files", Step: map[string]any{"kind": "facet"}})).To(Equal([]string{"r/Page.tsx"}))
		all := values(testui.FixtureEditOptionsRequest{Field: "root-files"})
		Expect(all).To(ContainElements("a/a_test.go", "checks/notes.txt"))
		Expect(all).NotTo(ContainElement("checks/skipped.tsx"))
	})

	It("says when a Telltale server is only known at run time", func() {
		_, err := fixtureEditorOptions(context.Background(), testui.FixtureEditOptionsRequest{Path: root, Field: "agents", Step: map[string]any{"server": "{{.services.t.url}}"}})
		Expect(err).To(MatchError(ContainSubstring("only known when the fixture runs")))
	})
})
