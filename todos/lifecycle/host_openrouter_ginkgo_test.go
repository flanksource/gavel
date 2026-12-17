// Tests how a hosted step's layers select OpenRouter: as the step's model, on Captain's Claude
// transport, and never as a fallback.
package lifecycle_test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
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

	It("refuses presets that together give an OpenRouter model fallbacks, naming them", func() {
		dir := GinkgoT().TempDir()
		for name, document := range map[string]string{
			"qwen":   "name: qwen\nscope: user\nspec:\n  model: agent:openrouter/qwen/qwen3-coder\n",
			"backup": "name: backup\nscope: user\nspec:\n  fallbacks: [claude-haiku-5-5]\n",
		} {
			Expect(os.WriteFile(filepath.Join(dir, name+".yaml"), []byte(document), 0o600)).To(Succeed())
		}
		source, err := runtimeprofiles.NewFileSource(runtimeprofiles.FileSourceOptions{Kind: runtimeprofiles.KindPreset, Dir: dir})
		Expect(err).NotTo(HaveOccurred())
		catalog, err := runtimeprofiles.NewCatalog(source)
		Expect(err).NotTo(HaveOccurred())
		host, err := lifecycle.NewRepositoryHost(&fakeProvider{}, GinkgoT().TempDir(), lifecycle.HostDashboard, "org")
		Expect(err).NotTo(HaveOccurred())
		host.Catalog = func(context.Context) (*runtimeprofiles.Catalog, error) { return catalog, nil }

		for _, presets := range [][]string{{"qwen"}, {"backup"}} {
			_, err := host.Resolve(context.Background(), hostTodo(), stepNamed(host.Def, "run"), lifecycle.RunOptions{Presets: presets, PresetsSet: true})
			Expect(err).NotTo(HaveOccurred(), "preset %v alone", presets)
		}
		_, err = host.Resolve(context.Background(), hostTodo(), stepNamed(host.Def, "run"), lifecycle.RunOptions{Presets: []string{"qwen", "backup"}, PresetsSet: true})
		Expect(err).To(MatchError(`presets qwen, backup give OpenRouter model openrouter/qwen/qwen3-coder fallbacks (claude-haiku-5-5): OpenRouter's token takes the place of Anthropic's key in Claude, so a run on it calls no other model; pick presets that add no fallbacks to it`))
	})
})
