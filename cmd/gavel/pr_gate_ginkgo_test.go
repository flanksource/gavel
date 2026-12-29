package main

import (
	"context"
	"encoding/json"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"os/exec"
	"strings"
)

var _ = Describe("PR gate catalog", func() {
	It("stops expensive scripts even without a row stream", func() {
		_, err := toolScripts().Run(context.Background(), "result.exists(x, result.exists(y, x + y < 0))", map[string]any{"result": make([]int, 2000)})
		Expect(err).To(MatchError(ContainSubstring("cost limit exceeded")))
	})

	It("binds and executes only scoped read tools", func() {
		p := newShipProject()
		catalog, err := newGavelToolCatalog(rootCmd, p.root)
		Expect(err).NotTo(HaveOccurred())
		dir := p.worktrees[0]
		out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
		Expect(err).NotTo(HaveOccurred())
		head := strings.TrimSpace(string(out))
		gate := bindLibraryPrompt(catalog, "pr-gate", map[string]any{"worktree": dir, "baseSha": head, "headSha": head, "mode": "submit", "goal": "review", "base": "main", "summary": "change", "commits": []any{map[string]any{"sha": head, "message": "change"}}, "verification": []any{}})
		Expect(gate.tools).To(HaveLen(5))
		for _, name := range []string{"git_worktree_compare", "git_worktree_test-history", "git_worktree_lint-history", "git_worktree_verify-history"} {
			tool := gate.tools[name]
			Expect(exposedInputs(tool)).NotTo(ContainElement(BeElementOf("id", "head", "base", "target", "published")))
			Expect(exposedInputs(tool)).To(ContainElements("celscript", "maxResultTokens"), name)
			_, err := tool.Handler(gate.ctx, map[string]any{})
			Expect(err).NotTo(HaveOccurred(), name)
			if name == "git_worktree_compare" {
				data, err := tool.Handler(gate.ctx, map[string]any{"celscript": "result.Head"})
				Expect(err).NotTo(HaveOccurred())
				encoded, err := json.Marshal(data)
				Expect(err).NotTo(HaveOccurred())
				Expect(string(encoded)).To(ContainSubstring(head))
				_, err = tool.Handler(gate.ctx, map[string]any{"maxResultTokens": 1})
				Expect(err).To(MatchError(ContainSubstring("maxResultTokens")))
			}
			_, err = tool.Handler(gate.ctx, map[string]any{"id": p.repo})
			Expect(err).To(HaveOccurred())
		}
	})
})
