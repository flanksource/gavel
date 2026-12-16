// Tests a hosted repository's steps on its organization's LLM tokens: a step runs on the default
// model of the token its model's provider uses in place of the model gavel's own prompt names.
package lifecycle_test

import (
	"context"
	"errors"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/lifecycle"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a hosted repository's step on its organization's LLM tokens", func() {
	var (
		host     *lifecycle.Host
		ctx      context.Context
		defaults map[string]string
		asked    []string
	)
	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		ctx = context.Background()
		var err error
		host, err = lifecycle.NewRepositoryHost(&fakeProvider{plan: todos.PlanState{Exists: true, Approved: true, Content: "# plan", Revision: 2}},
			GinkgoT().TempDir(), lifecycle.HostDashboard)
		Expect(err).NotTo(HaveOccurred())
		defaults, asked = map[string]string{"anthropic": "claude-haiku-5-5", "openai": "gpt-5.5"}, nil
		host.ModelDefault = func(_ context.Context, provider string) (string, error) {
			asked = append(asked, provider)
			return defaults[provider], nil
		}
	})

	It("runs on its token's default model in place of the one gavel's own prompt names, and previews it", func() {
		step := stepNamed(host.Def, "run")
		preview, err := host.StepDefaults(ctx, step)
		Expect(err).NotTo(HaveOccurred())
		Expect(preview.Spec.Name).To(Equal("claude-haiku-5-5"))

		resolution, err := host.Resolve(ctx, hostTodo(), step, lifecycle.RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(resolution.Spec.Model.Name).To(Equal("claude-haiku-5-5"))
		Expect(resolution.Spec.Model.Mode).To(Equal(api.ModeAgent))
		Expect(asked).To(ConsistOf("anthropic", "anthropic"), "gavel's prompt names Claude, so Anthropic's token says")
	})

	It("keeps the mode and effort gavel's own prompt names", func() {
		preview, err := host.StepDefaults(ctx, stepNamed(host.Def, "triage.new"))
		Expect(err).NotTo(HaveOccurred())
		Expect(preview.Spec.Name).To(Equal("gpt-5.5"), "gavel's prompt names OpenAI's gpt-6-luna")
		Expect(preview.Spec.Mode).To(Equal(api.ModeAPI))
		Expect(string(preview.Spec.Effort)).To(Equal("high"))
	})

	It("runs on the model the repository names", func() {
		host.Config.Todos.Run.Spec = api.Spec{Model: api.Model{Name: "claude-sonnet-5-5"}}
		preview, err := host.StepDefaults(ctx, stepNamed(host.Def, "run"))
		Expect(err).NotTo(HaveOccurred())
		Expect(preview.Spec.Name).To(Equal("claude-sonnet-5-5"))
	})

	It("runs on gavel's own model when the token names no default", func() {
		delete(defaults, "anthropic")
		preview, err := host.StepDefaults(ctx, stepNamed(host.Def, "run"))
		Expect(err).NotTo(HaveOccurred())
		Expect(preview.Spec.Name).To(Equal("claude"))
	})

	It("says why it can't tell the token's default", func() {
		host.ModelDefault = func(context.Context, string) (string, error) { return "", errors.New("database is down") }
		_, err := host.StepDefaults(ctx, stepNamed(host.Def, "run"))
		Expect(err).To(MatchError(ContainSubstring("read the default model of the organization's Anthropic LLM token: database is down")))
	})
})
