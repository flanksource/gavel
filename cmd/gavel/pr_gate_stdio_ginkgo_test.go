package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/gavel/projects"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGateMCPServer(t *testing.T) {
	path := os.Getenv("GAVEL_GATE_TEST_CATALOG")
	if path == "" {
		return
	}
	defer projects.UseFileForTest(path)()
	os.Args = []string{"gavel", "mcp", "serve", "--transport", "stdio"}
	main()
}

var _ = Describe("PR gate stdio", func() {
	It("compares a pinned revision and projects its head before clean shutdown", func(ctx SpecContext) {
		p := newShipProject()
		dir := p.worktrees[0]
		out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
		Expect(err).NotTo(HaveOccurred())
		head := strings.TrimSpace(string(out))
		path, err := projects.FilePath()
		Expect(err).NotTo(HaveOccurred())
		bin, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		client := aichat.NewMCPToolProvider(aichat.MCPToolProviderOptions{Servers: []aichat.MCPServer{{
			Name: "gavel", Command: bin, Args: []string{"-test.run=^TestGateMCPServer$"}, Env: []string{"GAVEL_GATE_TEST_CATALOG=" + path},
		}}})
		DeferCleanup(client.Close)
		set, err := client.ToolSet(ctx)
		Expect(err).NotTo(HaveOccurred())
		for _, tool := range set.Definitions {
			if tool.Name != "gavel_git worktree compare" {
				continue
			}
			args := map[string]any{"id": dir, "head": head, "target": "main", "base": head}
			for _, script := range []string{"", "result.Head"} {
				if script != "" {
					args["celscript"] = script
				}
				result, err := tool.Handler(ctx, args)
				Expect(err).NotTo(HaveOccurred())
				data, err := json.Marshal(result)
				Expect(err).NotTo(HaveOccurred())
				Expect(string(data)).To(ContainSubstring(head))
				if script != "" {
					Expect(string(data)).NotTo(ContainSubstring("MergeBase"))
				}
			}
			Expect(client.Close()).To(Succeed())
			return
		}
		Fail("missing worktree compare tool")
	}, SpecTimeout(time.Minute))
})
