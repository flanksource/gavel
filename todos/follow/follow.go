// Package follow runs TODO lifecycle steps in the foreground: each run is
// admitted, its approvals answered at the terminal it was started from, and
// awaited to its outcome, which is reported as it lands. It is what
// `gavel todo run --follow` and the plan review commands dispatch through, so
// the two cannot disagree about what a followed run is.
package follow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/flanksource/captain/pkg/ai/approval"
	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/bulk"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/todos/types"
	"github.com/ghodss/yaml"
	"golang.org/x/term"
)

// Policy is what a followed run may do beyond dispatching.
type Policy struct {
	// DryRun prints the resolved run instead of dispatching it.
	DryRun bool
	// AllowCommit permits a step whose resolved spec declares commits.
	AllowCommit bool
}

// ErrInterrupted is a run the operator interrupted; a loop stops there.
var ErrInterrupted = errors.New("todo run interrupted")

// Failure is one todo's run failing after it resolved. It is a failure of that
// run, not of the loop: Run reports it and moves on, where a resolution error —
// configuration every run shares — aborts.
type Failure struct {
	Todo *types.TODO
	Err  error
}

func (f *Failure) Error() string { return fmt.Sprintf("todo %s: %v", run.Label(f.Todo), f.Err) }
func (f *Failure) Unwrap() error { return f.Err }

// Step runs one lifecycle step for one todo end to end: the step chosen and
// reported, the run admitted, and — unless dry-running — awaited to its outcome.
// The result carries the run's session and the status the lifecycle decided.
func Step(ctx context.Context, req run.Request, policy Policy) (bulk.ItemResult, error) {
	if err := attachApprovals(&req); err != nil {
		return bulk.ItemResult{}, err
	}
	prepared, err := run.Resolve(ctx, req)
	if err != nil {
		return bulk.ItemResult{}, err
	}
	req.Prepared = prepared
	var item bulk.ItemResult
	// The report is rendered from the run's own result, before its outcome is
	// persisted: a failed SaveAttempt must not be able to swallow what the agent
	// said, and the status printed is the one the lifecycle decided rather than one
	// read back off a TODO the write may never have reached.
	req.OnComplete = func(outcome *lifecycle.StepOutcome, status string, runErr error) {
		item.Status = status
		PrintResult(req.Todo.DisplayID(), prepared.Step.Name, outcome, status, runErr)
	}
	fmt.Println(clicky.Text("step: "+prepared.Step.Name, "text-green-600 font-bold").
		Append("  "+prepared.Reason, "text-gray-500").ANSI())
	if policy.DryRun {
		return bulk.ItemResult{Status: "dry-run"}, printDryRun(prepared)
	}
	if err := bulk.CommitPolicy(prepared, policy.AllowCommit); err != nil {
		return bulk.ItemResult{}, err
	}
	started, err := start(ctx, req)
	if err != nil {
		return bulk.ItemResult{}, &Failure{Todo: req.Todo, Err: err}
	}
	item.SessionID = started.SessionID
	if err := await(started); err != nil {
		if errors.Is(err, ErrInterrupted) {
			return item, err
		}
		return item, &Failure{Todo: req.Todo, Err: err}
	}
	return item, nil
}

// start admits the run. A live run on another process is a question, not a
// failure: ask, and dispatch alongside it when that is the answer.
func start(ctx context.Context, req run.Request) (run.StartResult, error) {
	started, err := run.Start(req)
	var owned *todos.ErrRunOwnedElsewhere
	if errors.As(err, &owned) && !req.Options.Concurrent && run.ConfirmConcurrent(ctx, owned.Error()) {
		req.Options.Concurrent = true
		return run.Start(req)
	}
	return started, err
}

// attachApprovals picks who answers the run's ask-policy tool calls and
// todo_ask questions: the operator at this terminal when stdin is one, and
// otherwise Captain's durable broker, which the dashboard answers.
func attachApprovals(req *run.Request) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		req.Approvals = true
		fmt.Println(clicky.Text("approvals: answered on the dashboard (stdin is not a terminal)", "text-gray-500").ANSI())
		return nil
	}
	terminal, err := approval.NewTerminal(approval.TerminalOptions{In: os.Stdin, Out: os.Stdout})
	if err != nil {
		return fmt.Errorf("attach terminal approvals: %w", err)
	}
	req.OnApproval = terminal.OnApproval
	return nil
}

// await blocks until a started run reports its outcome, honouring an interrupt
// by stopping the run and giving it a moment to drain. A result with nothing to
// wait for — a run that already finished — returns at once.
func await(started run.StartResult) error {
	if started.Done == nil {
		return nil
	}
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupts)
	select {
	case err := <-started.Done:
		return err
	case sig := <-interrupts:
		logger.Warnf("Received signal %v, shutting down gracefully...", sig)
		if started.Stop != nil {
			started.Stop(todos.ErrExecutionCancelled)
		}
		fmt.Println(clicky.Text("Interrupted - cleaning up...", "text-yellow-600 font-bold").ANSI())
		select {
		case err := <-started.Done:
			if err != nil && !errors.Is(err, todos.ErrExecutionCancelled) {
				return errors.Join(ErrInterrupted, err)
			}
		case <-time.After(5 * time.Second):
			logger.Warnf("Timeout waiting for graceful shutdown")
		}
		return ErrInterrupted
	}
}

// printDryRun shows exactly the run that would follow: the rendered prompt,
// the layer stack that produced the spec (lowest precedence first) and the
// resolved spec itself.
func printDryRun(prepared *run.Prepared) error {
	resolution := prepared.Resolution
	for _, warning := range resolution.Warnings {
		fmt.Printf("Warning: %s\n", warning)
	}
	if resolution.RuntimePresets != nil {
		fmt.Println("Runtime presets:")
		for _, preset := range resolution.RuntimePresets.Presets {
			fmt.Printf("  %s (%s)\n", preset.Name, preset.ID)
		}
	}
	fmt.Println("### Prompt")
	fmt.Println(resolution.Prompt)
	fmt.Println("### Layers (lowest precedence first)")
	for _, layer := range resolution.Trace {
		fmt.Printf("  %-40s %s\n", layer.Name, layer.Scope)
	}
	encoded, err := yaml.Marshal(resolution.Spec)
	if err != nil {
		return fmt.Errorf("marshal resolved Captain spec as YAML: %w", err)
	}
	fmt.Println("### Spec")
	fmt.Println(string(encoded))
	return nil
}
