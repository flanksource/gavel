package library_test

import (
	promptlib "github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("comments-route.prompt", func() {
	It("runs in the project without a pinned model, and can read but not change it", func() {
		tpl, err := promptlib.LoadFS(library.FS, "comments-route.prompt")
		Expect(err).NotTo(HaveOccurred())
		spec, _, err := tpl.Render(promptlib.RenderOptions{Declared: true, Data: map[string]any{
			"dir": "/src/acme's repo", "scope": "gavel://project/acme", "message": "Rename {{x}} to <y>",
		}})
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{spec.Setup.Cwd, spec.Model.Name, spec.Model.Mode, spec.Prompt.User}).
			To(Equal([]any{"/src/acme's repo", "", api.ModeAgent, "Rename {{x}} to <y>"}))
		Expect(spec.Permissions.Access).To(Equal(api.AccessReadOnly))
		Expect(spec.Permissions.Tools).To(Equal(api.Tools{
			"Read": api.ToolPolicyAllow, "Glob": api.ToolPolicyAllow, "Grep": api.ToolPolicyAllow, "AskUserQuestion": api.ToolPolicyDeny,
		}), "a per-tool deny of edits or the shell cannot run on Codex")
	})
})
