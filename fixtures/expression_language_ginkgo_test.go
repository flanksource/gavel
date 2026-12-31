package fixtures

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// pathLanguage is a stand-in ${{ }} language: an expression is a dotted path
// into the roots, `always()` and `failure()` read the status, and `==` compares
// a path with a quoted literal, loosely, as strings.
type pathLanguage struct{}

func (pathLanguage) Name() string { return "path" }

func (pathLanguage) Evaluate(expression string, ctx ExpressionContext) (any, error) {
	switch expression {
	case "always()":
		return true, nil
	case "failure()":
		return ctx.Status.Failed, nil
	}
	if left, right, ok := strings.Cut(expression, "=="); ok {
		value, err := pathLanguage{}.Evaluate(strings.TrimSpace(left), ctx)
		return fmt.Sprint(value) == strings.Trim(strings.TrimSpace(right), "'"), err
	}
	var value any = ctx.Vars
	for _, key := range strings.Split(expression, ".") {
		switch object := value.(type) {
		case map[string]any:
			value = object[key]
		case map[string]string:
			value = object[key]
		default:
			return nil, fmt.Errorf("%s: %q is not an object", expression, key)
		}
	}
	return value, nil
}

func (pathLanguage) Truthy(value any) bool {
	return value != nil && value != false && value != ""
}

var _ = Describe("Go templates around ${{ }}", func() {
	It("leaves every ${{ }} to the expression language", func() {
		Expect(RenderGoTemplate("{{ .name }}: ${{ github.sha }} and ${{ steps.x.outputs.y }}", map[string]any{"name": "ref"})).
			To(Equal("ref: ${{ github.sha }} and ${{ steps.x.outputs.y }}"))
		Expect(RenderGoTemplate("only ${{ github.sha }}", nil)).To(Equal("only ${{ github.sha }}"))
	})
})

func (pathLanguage) String(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func (pathLanguage) StatusAware(expression string) bool {
	return strings.Contains(expression, "always()") || strings.Contains(expression, "failure()")
}

var _ = Describe("the ${{ }} expression-language hook", func() {
	var executed []string
	var interpolated string
	BeforeEach(func() {
		executed, interpolated = nil, ""
		useKind(fakeKind{name: "expr-step", execute: func(_ context.Context, step *StepContext) (StepOutcome, error) {
			executed = append(executed, step.Spec.ID)
			cfg, err := KindConfig[struct {
				Say  string `json:"say"`
				Fail bool   `json:"fail"`
			}](step)
			if err != nil {
				return StepOutcome{}, err
			}
			if cfg.Say != "" {
				if interpolated, err = step.Interpolate(cfg.Say); err != nil {
					return StepOutcome{}, err
				}
			}
			if cfg.Fail {
				return StepOutcome{Result: FixtureResult{Status: task.StatusFAIL, Error: "scripted"}}, nil
			}
			return StepOutcome{Result: FixtureResult{Status: task.StatusPASS}, Outputs: map[string]any{"version": "1.2"}}, nil
		}})
	})

	When("a language is registered", func() {
		BeforeEach(func() { DeferCleanup(DefaultExpressions.Replace(pathLanguage{})) })

		It("evaluates a wrapped if: through it, status-awareness included, and interpolates a kind's string", func() {
			results := runSteps(
				StepSpec{ID: "build", Kind: "expr-step"},
				StepSpec{ID: "gated", Kind: "expr-step", If: "${{ steps.build.version == '9' }}"},
				StepSpec{ID: "say", Kind: "expr-step", If: "${{ steps.build.version == '1.2' }}", Config: []byte(`{"say":"v${{ steps.build.version }} on ${{ env.NOT_SET_ANYWHERE }}."}`)},
				StepSpec{ID: "breaks", Kind: "expr-step", Config: []byte(`{"fail":true}`)},
				StepSpec{ID: "after", Kind: "expr-step"},
				StepSpec{ID: "cleanup", Kind: "expr-step", If: "${{ always() }}"},
			)

			Expect(executed).To(Equal([]string{"build", "say", "breaks", "cleanup"}))
			Expect(results[1].Error).To(Equal("skipped (if: ${{ steps.build.version == '9' }} = false)"))
			Expect(interpolated).To(Equal("v1.2 on ."))
			Expect(results[4].Error).To(Equal("skipped: step breaks failed"))
			Expect(results[5].Status).To(Equal(task.StatusPASS), results[5].Error)
		})

		It("renders a document's outputs through it", func() {
			useDAGKind()
			results := runDAGFile(`kind: Fixture
id: build
outputs:
  version: "${{ steps.compile.version }}"
steps:
  - { id: compile, kind: dag-step, out: { version: "3.1" } }
---
kind: Fixture
id: test
needs: [build]
if: "${{ needs.build.outputs.version == '3.1' }}"
steps:
  - { id: check, kind: dag-step }
`)

			Expect(results["check"].Status).To(Equal(task.StatusPASS), results["check"].Error)
		})
	})

	It("fails a wrapped if: loudly when no language is registered", func() {
		DeferCleanup(DefaultExpressions.Replace(nil))

		results := runSteps(StepSpec{ID: "gated", Kind: "expr-step", If: "${{ always() }}"})

		Expect(executed).To(BeEmpty())
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("uses ${{ }}, but no expression language is registered for it"))
	})

	DescribeTable("reads only a whole ${{ }} as a wrapped expression",
		func(text, inner string, wrapped bool) {
			got, ok := wrappedExpression(text)
			Expect(ok).To(Equal(wrapped))
			Expect(got).To(Equal(inner))
		},
		Entry("wrapped", "${{ a.b }}", "a.b", true),
		Entry("wrapped with spaces around", "  ${{a}}  ", "a", true),
		Entry("CEL", "a.b == 1", "", false),
		Entry("two expressions", "${{ a }} ${{ b }}", "", false),
		Entry("text around", "v${{ a }}", "", false),
	)
})
