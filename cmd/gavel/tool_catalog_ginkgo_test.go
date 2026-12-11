package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/mcp"
	"github.com/flanksource/clicky/rpc"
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

func toolNames(set aichat.ToolSet) []string {
	names := make([]string, 0, len(set.Definitions))
	for _, definition := range set.Definitions {
		names = append(names, definition.Name)
	}
	sort.Strings(names)
	return names
}

// gavelMCPToolNames are the tools `gavel mcp tools` lists: rootCmd through the
// MCP server's own registry and configuration.
func gavelMCPToolNames() []string {
	registry := mcp.NewToolRegistry(gavelMCPBuilder().Config())
	Expect(registry.RegisterCommandTree(rootCmd)).To(Succeed())
	names := make([]string, 0)
	for _, tool := range registry.GetTools() {
		// MCP publishes the command path ("pr status"); a chat tool name is the
		// same path with non-identifier characters as underscores ("pr_status").
		names = append(names, strings.ReplaceAll(tool.Name, " ", "_"))
	}
	sort.Strings(names)
	return names
}

// missingFrom are the names of have that want lacks.
func missingFrom(want, have []string) []string {
	var missing []string
	for _, name := range have {
		if !slices.Contains(want, name) {
			missing = append(missing, name)
		}
	}
	return missing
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
		catalog, err = newGavelToolCatalog(rootCmd, GinkgoT().TempDir())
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

	It("holds every entity operation once beside the plain commands, as the chat's whole tool set", func() {
		// A name two commands resolve to fails the tool set, so building it is
		// the duplicate check.
		catalogSet, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		names := toolNames(catalogSet)

		entities, err := ui.DashboardChatTools(nil)
		Expect(err).NotTo(HaveOccurred())
		entitySet, err := entities.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		Expect(toolNames(entitySet)).To(ContainElements("todo", "todo_run", "project", "comments_create", "prompt"))
		Expect(names).To(ContainElements(toolNames(entitySet)))
		Expect(names).To(ContainElements("pr_status", "commit"))

		chat, err := ui.DashboardChatTools(catalog)
		Expect(err).NotTo(HaveOccurred())
		chatSet, err := chat.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		Expect(toolNames(chatSet)).To(Equal(names))
	})

	It("publishes the same tool names gavel mcp does", func() {
		catalogSet, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		mcpNames, catalogNames := gavelMCPToolNames(), toolNames(catalogSet)
		Expect(mcpNames).NotTo(BeEmpty())
		Expect(missingFrom(catalogNames, mcpNames)).To(BeEmpty(), "only gavel mcp publishes these")
		Expect(missingFrom(mcpNames, catalogNames)).To(BeEmpty(), "only the catalog publishes these")
	})

	It("publishes every worktree and branch operation exactly once in the catalog, gavel mcp and /api/v1's OpenAPI", func() {
		want := []string{
			"worktree", "worktree_get", "worktree_commit", "worktree_push", "worktree_test", "worktree_lint",
			"worktree_rebase-start", "worktree_rebase-continue", "worktree_rebase-check", "worktree_rebase-finish", "worktree_rebase-abort",
			"branch", "branch_get", "branch_delete-plan", "branch_delete", "branch_merge",
		}
		gitTools := func(names []string) []string {
			var tools []string
			for _, name := range names {
				if entity, _, _ := strings.Cut(name, "_"); entity == "worktree" || entity == "branch" {
					tools = append(tools, name)
				}
			}
			return tools
		}
		catalogSet, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		Expect(gitTools(toolNames(catalogSet))).To(ConsistOf(want))
		Expect(gitTools(gavelMCPToolNames())).To(ConsistOf(want))

		server := rpc.NewSwaggerServer(&rpc.ServeConfig{
			Title: "gavel", SkipHealth: true,
			Executor: &rpc.ExecutorConfig{Enabled: true, PathPrefix: "/api/v1"}, Include: ui.IsEntityOperation,
		}, rootCmd, nil)
		recorder := httptest.NewRecorder()
		server.HandleOpenAPIJSON(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil))
		var document struct {
			Paths map[string]map[string]any `json:"paths"`
		}
		Expect(json.Unmarshal(recorder.Body.Bytes(), &document)).To(Succeed(), recorder.Body.String())
		var operations []string
		for path, methods := range document.Paths {
			for _, prefix := range []string{"/api/v1/worktree", "/api/v1/branch"} {
				if path == prefix || strings.HasPrefix(path, prefix+"/") {
					for method := range methods {
						operations = append(operations, method+" "+path)
					}
				}
			}
		}
		Expect(operations).To(HaveLen(len(want)), "%v", operations)
	})

	It("runs concurrent calls each in their own cwd, re-resolving the serving process's workspace", func() {
		base := GinkgoT().TempDir()
		serverDir, dirs := filepath.Join(base, "server"), []string{filepath.Join(base, "a"), filepath.Join(base, "b")}
		for _, dir := range append([]string{serverDir}, dirs...) {
			Expect(os.Mkdir(dir, 0o755)).To(Succeed())
		}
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
		probeCatalog, err := newGavelToolCatalog(root, base)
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
