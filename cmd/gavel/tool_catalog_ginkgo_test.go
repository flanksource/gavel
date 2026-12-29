package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/mcp"
	"github.com/flanksource/clicky/rpc"
	ui "github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/projects"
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

// callTool runs the catalog's tool name with input, as a chat or prompt run calls it.
func callTool(catalog *gavelToolCatalog, name string, input map[string]any) (any, error) {
	set, err := catalog.ToolSet(GinkgoT().Context())
	Expect(err).NotTo(HaveOccurred())
	for _, definition := range set.Definitions {
		if definition.Name == name {
			return definition.Handler(GinkgoT().Context(), input)
		}
	}
	Fail("the catalog has no tool " + name)
	return nil, nil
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
		Expect(toolNames(entitySet)).To(ContainElements("todo", "todo_check", "project", "comments_create", "prompt"))
		Expect(names).To(ContainElements(toolNames(entitySet)))
		Expect(names).To(ContainElements("pr_status", "commit"))

		chat, err := ui.DashboardChatTools(catalog)
		Expect(err).NotTo(HaveOccurred())
		chatSet, err := chat.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		Expect(toolNames(chatSet)).To(Equal(names))
	})

	It("publishes the same tool names gavel mcp does, less the in-process test, lint and verify", func() {
		catalogSet, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		mcpNames, catalogNames := gavelMCPToolNames(), toolNames(catalogSet)
		Expect(mcpNames).NotTo(BeEmpty())
		Expect(missingFrom(catalogNames, mcpNames)).To(ConsistOf("test", "lint", "verify"),
			"gavel mcp runs in its own process; the in-process catalog leaves them to git_worktree_test and git_worktree_lint")
		Expect(missingFrom(mcpNames, catalogNames)).To(BeEmpty(), "only the catalog publishes these")
	})

	It("offers no operation that starts an agent run, on any tool surface", func() {
		agentSpawning := []string{"prompt_run", "todo_run", "todo_triage", "todo_merge", "todo_plan"}
		catalogSet, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		hostedChat, err := ui.DashboardChatTools(nil)
		Expect(err).NotTo(HaveOccurred())
		hostedSet, err := hostedChat.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		for surface, names := range map[string][]string{
			"in-process catalog": toolNames(catalogSet), "gavel mcp": gavelMCPToolNames(), "hosted chat": toolNames(hostedSet),
		} {
			Expect(names).To(ContainElement("todo_check"), surface)
			for _, name := range agentSpawning {
				Expect(names).NotTo(ContainElement(name), surface)
			}
		}
	})

	It("takes a cwd only on plain commands, never on an entity operation", func() {
		set, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		schemas := toolSchemas(set)
		Expect(schemas["proc_list"]).To(HaveKey(toolCatalogWorkingDirFlag))
		for _, name := range []string{"git_worktree_get", "git_worktree_commit", "pr_status", "todo"} {
			Expect(schemas[name]).NotTo(HaveKey(toolCatalogWorkingDirFlag), name)
		}
		for _, entry := range set.Catalog {
			if entry.Name == "git_worktree_get" {
				Expect(entry.InputSchema["properties"]).NotTo(HaveKey(toolCatalogWorkingDirFlag))
			}
		}
	})

	It("reads a worktree outside the working directory root through git_worktree_get", func() {
		home, err := os.UserHomeDir()
		Expect(err).NotTo(HaveOccurred())
		repo := GinkgoT().TempDir()
		Expect(strings.HasPrefix(repo, home+string(filepath.Separator))).To(BeFalse(), "the worktree must lie outside $HOME")
		for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.email=t@example.com", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init"}} {
			out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))
		}
		projectCatalog := filepath.Join(GinkgoT().TempDir(), "projects.json")
		DeferCleanup(projects.UseFileForTest(projectCatalog))
		_, err = projects.NewFile(projectCatalog).Create(GinkgoT().Context(), projects.Project{Name: "outside-home", Dir: repo})
		Expect(err).NotTo(HaveOccurred())
		homeCatalog, err := newGavelToolCatalog(rootCmd, home)
		Expect(err).NotTo(HaveOccurred())
		result, err := callTool(homeCatalog, "git_worktree_get", map[string]any{"id": repo})
		Expect(err).NotTo(HaveOccurred())
		Expect(fmt.Sprint(result)).To(ContainSubstring("main"))
	})

	It("runs a plain command in the cwd the call names", func() {
		root := GinkgoT().TempDir()
		dir := filepath.Join(root, "project")
		Expect(os.Mkdir(dir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "Procfile"), []byte("probe-in-cwd: sleep 1\n"), 0o644)).To(Succeed())
		rootCatalog, err := newGavelToolCatalog(rootCmd, root)
		Expect(err).NotTo(HaveOccurred())
		result, err := callTool(rootCatalog, "proc_list", map[string]any{toolCatalogWorkingDirFlag: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect(fmt.Sprint(result)).To(ContainSubstring("probe-in-cwd"))
	})

	It("publishes every worktree and branch operation exactly once in the catalog, gavel mcp and /api/v1's OpenAPI", func() {
		want := []string{
			"git_worktree", "git_worktree_get", "git_worktree_commit", "git_worktree_push", "git_worktree_test", "git_worktree_lint",
			"git_worktree_compare", "git_worktree_test-history", "git_worktree_lint-history", "git_worktree_verify-history",
			"git_worktree_rebase-start", "git_worktree_rebase-continue", "git_worktree_rebase-check", "git_worktree_rebase-finish", "git_worktree_rebase-abort",
			"git_branch", "git_branch_get", "git_branch_delete-plan", "git_branch_delete", "git_branch_merge", "git_branch_rebase",
		}
		gitTools := func(names []string) []string {
			var tools []string
			for _, name := range names {
				if strings.HasPrefix(name, "git_worktree") || strings.HasPrefix(name, "git_branch") {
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
			for _, prefix := range []string{"/api/v1/git/worktree", "/api/v1/git/branch"} {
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
		Expect(toolNames(set)).To(ConsistOf("probe", "celscript_help", "celscript_eval"))
		var definition api.ToolDefinition
		Expect(set.Definitions).To(ContainElement(HaveField("Name", "probe"), &definition))
		probe := definition.Handler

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
