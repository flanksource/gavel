package fixtures

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"time"

	"github.com/flanksource/clicky/task"
)

// HookReport is one hook's entry in an attempt's Result.Metadata["hooks"].
type HookReport struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	DurationMs int64  `json:"durationMs"`
	Error      string `json:"error,omitempty"`
}

// hookAttempt is one attempt's started hook runs and what each reported;
// reports[i] belongs to runs[i], and a Before that failed reports last.
type hookAttempt struct {
	step    *StepContext
	runs    []HookRun
	reports []HookReport
}

// runHooked runs execute between the step's resolved hooks: Before in
// declaration order, then After in reverse over the outcome. A Before error
// skips execute and still ends the hooks already started; an After error
// fails the attempt naming its hook, after the outcome's own error. Every
// error is folded into the returned outcome, so the retrier records it whole.
// The attempt's hook env stays on the step until the next attempt starts, so
// the last attempt's wait observations and teardown still see it rather than
// the runner's own variables.
func runHooked(ctx context.Context, step *StepContext, execute func(context.Context) (StepOutcome, error)) (StepOutcome, error) {
	if len(step.Spec.Hooks) == 0 {
		return execute(ctx)
	}
	step.Opts.hookEnv = nil
	attempt := &hookAttempt{step: step}
	var outcome StepOutcome
	err := attempt.before(ctx)
	if err == nil {
		step.Opts.hookEnv = attempt.env()
		outcome, err = execute(ctx)
	}
	outcome = withExecuteError(outcome, err)
	attempt.after(ctx, &outcome)
	if outcome.Result.Metadata == nil {
		outcome.Result.Metadata = map[string]any{}
	}
	outcome.Result.Metadata["hooks"] = attempt.reports
	return outcome, nil
}

func (a *hookAttempt) before(ctx context.Context) error {
	for _, spec := range a.step.Spec.Hooks {
		started := time.Now()
		run, err := startHook(ctx, a.step, spec)
		report := HookReport{Name: spec.Key(), Kind: spec.Kind, DurationMs: time.Since(started).Milliseconds()}
		if err != nil {
			report.Error = err.Error()
			a.reports = append(a.reports, report)
			return fmt.Errorf("hook %s: %w", spec.Key(), err)
		}
		a.runs = append(a.runs, run)
		a.reports = append(a.reports, report)
	}
	return nil
}

func startHook(ctx context.Context, step *StepContext, spec HookSpec) (HookRun, error) {
	hook, err := DefaultHooks.Lookup(spec.Kind)
	if err != nil {
		return nil, err
	}
	config := spec.Config
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	run, err := hook.Before(ctx, step, config)
	if err == nil && run == nil {
		return nil, fmt.Errorf("hook kind %q returned no run from Before", spec.Kind)
	}
	return run, err
}

// env merges the started runs' env in declaration order: a later hook wins.
func (a *hookAttempt) env() map[string]string {
	env := map[string]string{}
	for _, run := range a.runs {
		maps.Copy(env, run.Env())
	}
	return env
}

func (a *hookAttempt) after(ctx context.Context, outcome *StepOutcome) {
	for i := len(a.runs) - 1; i >= 0; i-- {
		started := time.Now()
		err := a.runs[i].After(ctx, a.step, outcome)
		a.reports[i].DurationMs += time.Since(started).Milliseconds()
		if err != nil {
			a.reports[i].Error = err.Error()
			*outcome = failHook(*outcome, a.reports[i].Name, err)
		}
	}
}

// failHook fails the outcome naming the hook whose After failed, after the
// outcome's own error; an errored outcome stays errored.
func failHook(outcome StepOutcome, name string, err error) StepOutcome {
	message := fmt.Sprintf("hook %s: %v", name, err)
	if outcome.Result.Error != "" {
		message = outcome.Result.Error + "; " + message
	}
	if outcome.Result.Status != task.StatusERR {
		outcome.Result.Status = task.StatusFAIL
	}
	outcome.Result.Error = message
	return outcome
}
