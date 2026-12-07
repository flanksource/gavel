package prepare

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("selected preparation", func() {
	It("prepares only the Playwright workspace and browsers", func() {
		root := GinkgoT().TempDir()
		writeTree(root, map[string]string{
			"go.mod": goMod, "app.go": generator,
			"docs/package.json": "{}", "docs/pnpm-lock.yaml": "",
			"web/package.json":   `{"devDependencies":{"@playwright/test":"1.0.0"}}`,
			"web/pnpm-lock.yaml": "", "web/playwright.config.ts": "",
		})
		target := Target{Category: "test", Name: "playwright", WorkDir: filepath.Join(root, "web"), Root: root}
		steps, err := target.plan()
		Expect(err).NotTo(HaveOccurred())
		var names []string
		for _, step := range steps {
			names = append(names, step.Name)
		}
		Expect(names).To(Equal([]string{"toolchains web", "playwright browsers web"}))
	})

	It("inherits an ancestor's pinned toolchain for an unpinned Playwright workspace", func() {
		root := GinkgoT().TempDir()
		writeTree(root, map[string]string{"package.json": `{"packageManager":"pnpm@11.22.0"}`,
			"web/package.json": "{}", "web/pnpm-lock.yaml": "", "docs/pnpm-lock.yaml": ""})
		target := Target{Category: "test", Name: "playwright", WorkDir: filepath.Join(root, "web"), Root: root}
		steps, err := target.plan()
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(HaveLen(3))
		Expect([]any{steps[0].dir, steps[1].dir, steps[1].inherits, steps[2].Name}).To(Equal([]any{root, target.WorkDir, true, "playwright browsers web"}))
	})

	It("distinguishes pnpm lockfile settings from local dependency references", func() {
		root := GinkgoT().TempDir()
		const standalone = "settings:\n  excludeLinksFromLockfile: false\nimporters:\n  .:\n    dependencies:\n      example:\n        specifier: 1.0.0\n        version: 1.0.0\n"
		writeTree(root, map[string]string{"package.json": "{}", "pnpm-lock.yaml": standalone})
		spec, err := nodeArtifacts(root, ToolchainNode)
		Expect(err).NotTo(HaveOccurred())
		Expect(spec).NotTo(BeNil())
		writeTree(root, map[string]string{"pnpm-lock.yaml": "importers:\n  .:\n    dependencies:\n      example:\n        version: link:../example\n"})
		Expect(nodeArtifacts(root, ToolchainNode)).To(BeNil())
	})

	It("restores matching outputs across checkouts and reruns after an input changes", func() {
		cache := GinkgoT().TempDir()
		GinkgoT().Setenv("XDG_CACHE_HOME", cache)
		GinkgoT().Setenv("HOME", cache)
		first, second := GinkgoT().TempDir(), GinkgoT().TempDir()
		writeTree(first, map[string]string{"input.txt": "one"})
		writeTree(second, map[string]string{"input.txt": "one"})
		hook := verify.PrepareStep{Run: "cp input.txt output.txt", Inputs: []string{"input.txt"}, Outputs: []string{"output.txt"}}
		ctx := GinkgoT().Context()
		Expect(runArtifact(ctx, cache, "test-project", shellStep(first, "test", hook), nil, io.Discard)).To(Equal("ran"))
		Expect(runArtifact(ctx, cache, "test-project", shellStep(second, "test", hook), nil, io.Discard)).To(Equal("restored"))
		Expect(runArtifact(ctx, cache, "test-project", shellStep(second, "test", hook), nil, io.Discard)).To(Equal("reused"))
		writeTree(second, map[string]string{"input.txt": "two"})
		Expect(runArtifact(ctx, cache, "test-project", shellStep(second, "test", hook), nil, io.Discard)).To(Equal("ran"))
		Expect(os.ReadFile(filepath.Join(second, "output.txt"))).To(Equal([]byte("two")))
	})

	It("relocates pnpm shims and keeps changes in one checkout out of the cached tree", func() {
		cache, first, second := GinkgoT().TempDir(), GinkgoT().TempDir(), GinkgoT().TempDir()
		third := GinkgoT().TempDir()
		const name = "node_modules/.bin/example"
		for _, dir := range []string{first, second, third} {
			writeTree(dir, map[string]string{"package.json": "{}"})
		}
		step := Step{Name: "install", Command: "pnpm install", dir: first,
			cache: &artifactSpec{Inputs: []string{"package.json"}, Outputs: []string{"node_modules"}, Node: true},
			Run: func(context.Context, io.Writer) error {
				writeTree(first, map[string]string{name: "NODE_PATH=" + first + "/node_modules"})
				return nil
			}}
		ctx := GinkgoT().Context()
		Expect(runArtifact(ctx, cache, "project", step, nil, io.Discard)).To(Equal("ran"))
		step.dir = second
		Expect(runArtifact(ctx, cache, "project", step, nil, io.Discard)).To(Equal("restored"))
		Expect(os.ReadFile(filepath.Join(second, name))).To(Equal([]byte("NODE_PATH=" + second + "/node_modules")))
		writeTree(second, map[string]string{name: "changed"})
		step.dir = third
		Expect(runArtifact(ctx, cache, "project", step, nil, io.Discard)).To(Equal("restored"))
		Expect(os.ReadFile(filepath.Join(third, name))).To(Equal([]byte("NODE_PATH=" + third + "/node_modules")))
	})

	It("runs again when an earlier execution failed after creating its output", func() {
		cache, first, second := GinkgoT().TempDir(), GinkgoT().TempDir(), GinkgoT().TempDir()
		for _, dir := range []string{first, second} {
			writeTree(dir, map[string]string{"input.txt": "same"})
		}
		hook := verify.PrepareStep{Run: "generate", Inputs: []string{"input.txt"}, Outputs: []string{"output.txt"}}
		step := shellStep(first, "test", hook)
		step.argv = nil
		step.Run = func(context.Context, io.Writer) error {
			writeTree(first, map[string]string{"output.txt": "partial"})
			return errors.New("generator failed")
		}
		ctx := GinkgoT().Context()
		_, err := runArtifact(ctx, cache, "project", step, nil, io.Discard)
		Expect(err).To(MatchError("generator failed"))
		step.dir = second
		step.Run = func(context.Context, io.Writer) error {
			return os.WriteFile(filepath.Join(second, "output.txt"), []byte("complete"), 0o644)
		}
		Expect(runArtifact(ctx, cache, "project", step, nil, io.Discard)).To(Equal("ran"))
	})

	It("publishes a complete artifact once for concurrent matching checkouts", func() {
		cache, first, second := GinkgoT().TempDir(), GinkgoT().TempDir(), GinkgoT().TempDir()
		for _, dir := range []string{first, second} {
			writeTree(dir, map[string]string{"input.txt": "same"})
		}
		type result struct {
			status string
			err    error
		}
		var runs atomic.Int32
		results := make(chan result, 2)
		ctx := GinkgoT().Context()
		for _, dir := range []string{first, second} {
			go func() {
				step := Step{dir: dir, Command: "generate output", cache: &artifactSpec{Inputs: []string{"input.txt"}, Outputs: []string{"output.txt"}},
					Run: func(context.Context, io.Writer) error {
						runs.Add(1)
						return os.WriteFile(filepath.Join(dir, "output.txt"), []byte("complete"), 0o644)
					}}
				status, err := runArtifact(ctx, cache, "project", step, nil, io.Discard)
				results <- result{status, err}
			}()
		}
		a, b := <-results, <-results
		Expect(errors.Join(a.err, b.err)).NotTo(HaveOccurred())
		Expect([]string{a.status, b.status}).To(ConsistOf("ran", "restored"))
		Expect(runs.Load()).To(Equal(int32(1)))
	})
})
