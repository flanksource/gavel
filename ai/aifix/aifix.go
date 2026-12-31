// Package aifix drives an AI provider (via Captain's streaming agent providers)
// to fix linter violations and re-lint
// until the result is clean, max-iterations is reached, or the cumulative
// cost cap is hit. Provider selection is determined by AIConfig.Backend.
package aifix

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons/logger"
	gavelai "github.com/flanksource/gavel/ai"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/prompts"
	"github.com/flanksource/gavel/verify"
)

//go:embed lint-ai-fix.prompt
var lintAIFixPrompt string

// Prompts returns the configurable lint.fix prompt descriptor.
func Prompts() []prompts.Prompt {
	return []prompts.Prompt{{
		ID:          prompts.LintFix,
		Title:       "Lint AI fix",
		Description: "Repairs violations for `gavel lint --ai-fix` and the `gavel commit` lint gate.",
		ConfigPath:  prompts.LintFix,
		Default:     lintAIFixPrompt,
		UsedBy:      []string{"gavel lint --ai-fix", "gavel commit (lint gate)"},
	}, {
		ID: prompts.CommitFix, ConfigPath: prompts.CommitFix,
		Title: "Commit AI fix", Description: "Repairs commit lint findings, inheriting ai and lint.fix settings.",
		Default: lintAIFixPrompt, UsedBy: []string{"gavel commit"},
	}}
}

// Request is the public input to aifix.Run.
type Request struct {
	Initial       []*linters.LinterResult
	MaxIterations int

	// AIConfig and AIRequestProto are projections of the same resolved operation.
	AIConfig captainai.Config

	// AIRequestProto is the initial request. BuildRequest renders subsequent
	// violation sets using the invocation's captured configuration.
	AIRequestProto captainai.Request
	BuildRequest   func([]*linters.LinterResult) (captainai.Request, error)

	// ReLint is invoked after each AI iteration to check whether
	// violations remain. It must run with the same scope (linters, files)
	// that the AI just attempted to fix.
	ReLint func(ctx context.Context) ([]*linters.LinterResult, error)

	// OnEvent (optional) is forwarded directly from the captain loop. Each
	// event carries the iteration index and the captain Event payload.
	OnEvent func(iter int, ev captainai.Event)
}

// Result summarises the outcome of an AI fix run.
type Result struct {
	FinalResults []*linters.LinterResult
	StopReason   string
	TotalCostUSD float64
	Iterations   int
}

// Run executes the AI-fix loop and returns the post-fix lint results.
func Run(ctx context.Context, req Request) (*Result, error) {
	if err := lintResultError(req.Initial); err != nil {
		return nil, err
	}
	if len(req.Initial) == 0 || !hasViolations(req.Initial) {
		return &Result{FinalResults: req.Initial, StopReason: "condition-met"}, nil
	}
	if req.ReLint == nil {
		return nil, fmt.Errorf("aifix.Run: ReLint is required")
	}
	if req.BuildRequest == nil {
		return nil, fmt.Errorf("aifix.Run: BuildRequest is required")
	}

	gavelai.NormalizeEnv()

	p, err := captainai.NewProvider(req.AIConfig)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := gavelai.CloseProvider(p); err != nil {
			logger.Warnf("aifix: failed to close AI provider: %v", err)
		}
	}()
	streamer, ok := p.(captainai.StreamingProvider)
	if !ok {
		return nil, fmt.Errorf("aifix: runtime %q is not streaming; choose a streaming runtime", p.GetRuntime())
	}

	current := req.Initial

	// captainai.LoopOptions.BuildRequest cannot return an error, so park
	// any ReLint failure in this closure variable and surface it once the
	// loop unwinds. Returning continue=false ensures we stop fast instead
	// of asking the model to "fix" stale violations.
	var loopErr error
	loopStopReason := "loop-error"
	loopRes, err := captainai.RunUntil(ctx, captainai.LoopOptions{
		Provider:      aiuse.Metered(repairTaskProvider{streamer}),
		MaxIterations: req.MaxIterations,
		MaxCostUSD:    req.AIConfig.Budget.Cost,
		SessionReuse:  true,
		BuildRequest: func(iter int, _ *captainai.LoopIteration) (captainai.Request, bool) {
			if iter == 0 {
				return req.AIRequestProto, true
			}
			next, e := req.ReLint(ctx)
			if e == nil {
				e = lintResultError(next)
			}
			if e != nil {
				loopErr = fmt.Errorf("re-lint between iterations failed: %w", e)
				loopStopReason = "relint-error"
				return captainai.Request{}, false
			}
			current = next
			if !hasViolations(current) {
				return captainai.Request{}, false
			}
			turn, e := req.BuildRequest(current)
			if e != nil {
				loopErr = fmt.Errorf("resolve lint.fix prompt: %w", e)
				loopStopReason = "prompt-error"
				return captainai.Request{}, false
			}
			return turn, true
		},
		OnEvent: req.OnEvent,
	})
	if err != nil {
		return &Result{
			FinalResults: current,
			StopReason:   loopReason(loopRes, "error"),
			TotalCostUSD: loopTotal(loopRes),
			Iterations:   loopIters(loopRes),
		}, err
	}
	if loopErr != nil {
		return &Result{
			FinalResults: current,
			StopReason:   loopStopReason,
			TotalCostUSD: loopTotal(loopRes),
			Iterations:   loopIters(loopRes),
		}, fmt.Errorf("aifix: %w", loopErr)
	}

	return &Result{
		FinalResults: current,
		StopReason:   loopRes.StopReason,
		TotalCostUSD: loopRes.TotalCost,
		Iterations:   len(loopRes.Iterations),
	}, nil
}

func loopReason(r *captainai.LoopResult, fallback string) string {
	if r != nil && r.StopReason != "" {
		return r.StopReason
	}
	return fallback
}

func loopTotal(r *captainai.LoopResult) float64 {
	if r == nil {
		return 0
	}
	return r.TotalCost
}

func loopIters(r *captainai.LoopResult) int {
	if r == nil {
		return 0
	}
	return len(r.Iterations)
}

func hasViolations(results []*linters.LinterResult) bool {
	for _, r := range results {
		if r == nil || r.Skipped {
			continue
		}
		if len(r.Violations) > 0 {
			return true
		}
	}
	return false
}

type ResolveOptions struct {
	Name    string
	Base    api.Spec
	Prompt  verify.PromptSpec
	Dir     string
	Linters []string
	Results []*linters.LinterResult
}

func Layers(options ResolveOptions) ([]api.SpecLayer, error) {
	if options.Name == "" {
		options.Name = prompts.LintFix
	}
	return options.Prompt.Layers(verify.PromptResolveOptions{Base: options.Base, DefaultPrompt: lintAIFixPrompt, Data: map[string]any{
		"workDir":    options.Dir,
		"linters":    strings.Join(options.Linters, ", "),
		"violations": formatViolations(options.Results),
	}, Dir: options.Dir, Name: options.Name})
}

func lintResultError(results []*linters.LinterResult) error {
	for _, result := range results {
		if result != nil && !result.Skipped && result.Error != "" {
			return fmt.Errorf("%s lint failed: %s", result.Linter, result.Error)
		}
	}
	return nil
}

func formatViolations(results []*linters.LinterResult) string {
	var s strings.Builder
	for _, r := range results {
		if r == nil || r.Skipped || len(r.Violations) == 0 {
			continue
		}
		for _, v := range r.Violations {
			s.WriteString(formatViolationLine(r.Linter, v))
			s.WriteString("\n")
		}
	}
	return strings.TrimSuffix(s.String(), "\n")
}

func formatViolationLine(linter string, v models.Violation) string {
	rule := ""
	if v.Rule != nil {
		rule = v.Rule.Method
	}
	msg := ""
	if v.Message != nil {
		msg = *v.Message
	}
	loc := v.File
	if v.Line > 0 {
		loc = fmt.Sprintf("%s:%d", loc, v.Line)
	}
	line := fmt.Sprintf("  %s [%s] %s", loc, linter, msg)
	if rule != "" {
		line = fmt.Sprintf("  %s [%s/%s] %s", loc, linter, rule, msg)
	}
	if len(v.Locations) < 2 {
		return line
	}
	for _, l := range v.Locations {
		line += strings.TrimRight(fmt.Sprintf("\n      at %s %s", l, l.Message), " ")
	}
	return line
}
