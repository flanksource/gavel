package library_test

import (
	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"
	"strings"
)

var _ = Describe("PR gate prompt", func() {
	It("restricts the gate to read-only evidence", func() {
		b, err := library.FS.ReadFile("pr-gate.prompt")
		Expect(err).NotTo(HaveOccurred())
		var doc struct {
			Budget struct {
				MaxResultTokens int `yaml:"maxResultTokens"`
			}
			MCP map[string]struct{ Tools map[string]any }
		}
		Expect(yaml.Unmarshal([]byte(strings.Split(string(b), "---")[1]), &doc)).To(Succeed())
		Expect(doc.Budget.MaxResultTokens).To(Equal(6000))
		Expect(doc.MCP["gavel"].Tools).To(HaveLen(5))
		for _, key := range []string{"git_worktree_compare", "git_worktree_test-history", "git_worktree_lint-history", "git_worktree_verify-history", "pr_status"} {
			Expect(doc.MCP["gavel"].Tools).To(HaveKey(key))
		}
	})
})
