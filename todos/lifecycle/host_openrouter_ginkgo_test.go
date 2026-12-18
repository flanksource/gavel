// Tests how a hosted step's layers select OpenRouter: as the step's model, on Captain's Claude
// transport, and never as a fallback.
package lifecycle_test

import (
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/todos/lifecycle"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("hosted OpenRouter selection", func() {
	It("runs a step's OpenRouter model on Captain's Claude transport", func() {
		layers := []api.SpecLayer{api.RequestSpecLayer("step", api.Spec{Model: api.Model{Name: "agent:openrouter/qwen/qwen3-coder"}})}
		Expect(lifecycle.HostedOpenRouter(layers)).To(Succeed())
		Expect(layers[0].Spec.Model.Name).To(Equal(modelkeys.OpenRouterModelPrefix + "qwen/qwen3-coder"))
		Expect(layers[0].Spec.Model.Mode).To(Equal(api.ModeAgent))
	})

	It("refuses an OpenRouter model as a fallback", func() {
		layers := []api.SpecLayer{api.RequestSpecLayer("step", api.Spec{Model: api.Model{Name: "agent:sonnet,openrouter/qwen/qwen3-coder"}})}
		Expect(lifecycle.HostedOpenRouter(layers)).To(MatchError("select OpenRouter as the step's model, not as a fallback"))
		Expect(layers[0].Spec.Model.Name).To(Equal("agent:sonnet,openrouter/qwen/qwen3-coder"))
	})
})
