package main

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"sync"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky"
	ui "github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/prompts/library"
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

func toolSchemas(set aichat.ToolSet) map[string]map[string]any {
	schemas := map[string]map[string]any{}
	for _, definition := range set.Definitions {
		properties, ok := definition.InputSchema["properties"].(map[string]any)
		Expect(ok).To(BeTrue(), definition.Name)
		schemas[definition.Name] = properties
	}
	return schemas
}

func shipCatalogSelection() api.PromptMCP {
	tpl, err := promptlib.LoadFS(library.FS, "ship.prompt")
	Expect(err).NotTo(HaveOccurred())
	spec, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: map[string]any{
		"worktree": "/src/acme", "branch": "topic", "base": "main", "land": "auto", "mergeMethod": "rebase", "gavelExecutable": "/bin/gavel",
	}})
	Expect(err).NotTo(HaveOccurred())
	Expect(spec.MCP).To(HaveKey("gavel"))
	return spec.MCP["gavel"]
}

type cwdProbeOptions struct {
	Label string `flag:"label" help:"Caller label"`
}

var _ = Describe("gavel tool catalog", func() {
	var catalog *gavelToolCatalog

	BeforeEach(func() {
		var err error
		catalog, err = newGavelToolCatalog(rootCmd)
		Expect(err).NotTo(HaveOccurred())
	})

	It("exposes every tool ship selects, each taking cwd and every argument ship pins", func() {
		set, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		schemas := toolSchemas(set)
		selection := shipCatalogSelection()
		for name, entry := range selection.Tools {
			tool := entry.Tool
			if tool == "" {
				tool = name
			}
			names := make([]string, 0, len(schemas))
			for candidate := range schemas {
				names = append(names, candidate)
			}
			sort.Strings(names)
			Expect(schemas).To(HaveKey(tool), "ship's %s selects %q; the catalog has %v", name, tool, names)
			Expect(schemas[tool]).To(HaveKey(toolCatalogWorkingDirFlag), tool)
			for key := range entry.Set {
				Expect(schemas[tool]).To(HaveKey(key), "%s pins %s", name, key)
			}
			for key := range selection.Set {
				Expect(schemas[tool]).To(HaveKey(key), "the catalog-level set pins %s on %s", key, tool)
			}
		}
	})

	It("hides the parameters gavel mcp hides, keeping commit's publishing flags", func() {
		set, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		schemas := toolSchemas(set)
		Expect(schemas["commit"]).To(SatisfyAll(HaveKey("push"), HaveKey("force-with-lease"), HaveKey("yes"),
			Not(HaveKey("force")), Not(HaveKey("interactive")), Not(HaveKey("work-dir"))))
		Expect(schemas["pr_status"]).To(SatisfyAll(HaveKey("follow"), Not(HaveKey("json")), Not(HaveKey("interval"))))
		Expect(schemas).NotTo(HaveKey("mcp"))
		Expect(schemas).NotTo(HaveKey("serve"))
		Expect(schemas).NotTo(HaveKey("login"))
	})

	It("joins the dashboard chat's entity tools without a name collision", func() {
		entities, err := ui.DashboardChatTools(nil)
		Expect(err).NotTo(HaveOccurred())
		entitySet, err := entities.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		catalogSet, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		cli := toolSchemas(catalogSet)
		var collisions []string
		for name := range toolSchemas(entitySet) {
			if _, ok := cli[name]; ok {
				collisions = append(collisions, name)
			}
		}
		sort.Strings(collisions)
		Expect(collisions).To(BeEmpty())

		tools, err := ui.DashboardChatTools(catalog)
		Expect(err).NotTo(HaveOccurred())
		set, err := tools.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		Expect(toolSchemas(set)).To(SatisfyAll(HaveKey("pr_status"), HaveKey("git_rebase_start"), HaveKey("comments_create"), HaveKey("todo")))
	})

	It("runs concurrent calls each in their own cwd, re-resolving the serving process's workspace", func() {
		serverDir, dirs := GinkgoT().TempDir(), []string{GinkgoT().TempDir(), GinkgoT().TempDir()}
		previous := workingDir
		DeferCleanup(func() { workingDir = previous })
		workingDir = ""
		root := &cobra.Command{Use: "gavel"}
		root.PersistentFlags().StringVar(&workingDir, "cwd", "", "Working directory")
		clicky.AddNamedCommandWithContext("probe", root, cwdProbeOptions{}, func(ctx context.Context, opts cwdProbeOptions) (map[string]string, error) {
			dir, err := getWorkingDir(ctx)
			if err != nil {
				return nil, err
			}
			dirs, err := contextDirs(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]string{"label": opts.Label, "cwd": dir, "invocation": dirs.Invocation}, nil
		})
		probeCatalog, err := newGavelToolCatalog(root)
		Expect(err).NotTo(HaveOccurred())
		serverDirs, err := workspace.Resolve(serverDir)
		Expect(err).NotTo(HaveOccurred())
		set, err := probeCatalog.ToolSet(workspace.With(GinkgoT().Context(), serverDirs))
		Expect(err).NotTo(HaveOccurred())
		Expect(set.Definitions).To(HaveLen(1))
		probe := set.Definitions[0].Handler

		const calls = 16
		results := make([]any, calls)
		var wg sync.WaitGroup
		for i := range calls {
			wg.Add(1)
			go func(i int) {
				defer GinkgoRecover()
				defer wg.Done()
				var callErr error
				results[i], callErr = probe(GinkgoT().Context(), map[string]any{"label": fmt.Sprint(i), "cwd": dirs[i%2]})
				Expect(callErr).NotTo(HaveOccurred())
			}(i)
		}
		wg.Wait()
		for i := range calls {
			dir, err := filepath.EvalSymlinks(dirs[i%2])
			Expect(err).NotTo(HaveOccurred())
			Expect(results[i]).To(SatisfyAll(
				HaveKeyWithValue("label", fmt.Sprint(i)),
				HaveKeyWithValue("cwd", dirs[i%2]),
				HaveKeyWithValue("invocation", BeElementOf(dirs[i%2], dir)),
			), "call %d", i)
		}
		Expect(workingDir).To(BeEmpty(), "no call wrote the process-wide --cwd")
	})
})
