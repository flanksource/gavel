package agents

import (
	"os"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	promptlibrary "github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// hostDelivery is a delivery over the host sources every gavel process passes.
func hostDelivery() delivery {
	sources, err := promptlibrary.HostSources(nil)
	Expect(err).NotTo(HaveOccurred())
	return delivery{Options: Options{PromptSources: sources}}
}

var _ = Describe("a managed session's prompt sources", func() {
	It("resolves against the host layer the delivery was given, as the dashboard's prompt runs do", func(ctx SpecContext) {
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		d := hostDelivery()

		promptCtx, err := d.promptRunContext(ctx, GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		rendered, err := captaincli.RenderPrompt(promptCtx, captaincli.PromptInvocation{
			Reference: "ship",
			Options:   captaincli.AIPromptOptions{Spec: &api.Spec{Name: "agent:claude-sonnet-5"}, Vars: `{"worktree":"/src/acme/.worktrees/topic","branch":"topic"}`},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(rendered.Input.Variables).To(HaveKeyWithValue("gavelExecutable", executable))
	})
})
