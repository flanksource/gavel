package run

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/lifecycle"
	"github.com/flanksource/gavel/todos"
	lifecycle1 "github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/types"
)

// Prepared is a run resolved but not dispatched: the host that owns the todo's
// lifecycle, the step chosen and why, and the exact request captain would be
// given. The dashboard's preview, `--dry-run`, the pre-flight validation every
// entrypoint runs, and Start itself all read it — one fold, so a preview can
// never describe a different run from the one that follows it.
type Prepared struct {
	Host *lifecycle1.Host
	Step lifecycle.Step
	// Reason is why this step was chosen: named by the caller, or picked by the
	// lifecycle's own predicates.
	Reason     string
	Resolution *lifecycle1.Resolution
	// SessionID is the agent session the run will use.
	SessionID string
}

// Resolve chooses the step and folds the run, without dispatching or persisting
// anything. It is a var so tests can substitute a stub without standing up an
// agent.
var Resolve = defaultResolve

func defaultResolve(ctx context.Context, req Request) (*Prepared, error) {
	if req.Todo == nil {
		return nil, errors.New("todo run: no todo")
	}
	if req.Options.ReuseBranch && len(req.Options.Batch) > 1 {
		return nil, fmt.Errorf("reuse-branch continues one todo's branch; this request runs %d todos", len(req.Options.Batch))
	}
	host, err := NewHost(req)
	if err != nil {
		return nil, err
	}
	host.Preview = req.Options.Preview
	step, reason, err := host.StepFor(ctx, req.Todo, req.Options.Step)
	if err != nil {
		return nil, err
	}
	resolution, err := host.Resolve(ctx, req.Todo, step, runOptions(req, nil))
	if err != nil {
		return nil, err
	}
	sessionID := SessionIDFor(resolution.Spec, req.Todo, req.Options.Resume)
	resolution.UseSession(sessionID)
	return &Prepared{Host: host, Step: step, Reason: reason, Resolution: resolution, SessionID: sessionID}, nil
}

// NewHost is the lifecycle host req runs through: a hosted repository's, running the prompt
// through req.Remote, when it is set, and a local one otherwise.
func NewHost(req Request) (*lifecycle1.Host, error) {
	if req.Remote == nil {
		return lifecycle1.NewHost(req.Provider, req.Dir, req.Options.Host)
	}
	host, err := lifecycle1.NewRepositoryHost(req.Provider, req.Dir, req.Options.Host, req.Scope.OrgID.String())
	if err != nil {
		return nil, err
	}
	host.Remote, host.PRs, host.ModelDefault = req.Remote, req.PRs, req.ModelDefault
	return host, nil
}

// runOptions is the caller's decisions in the host's own vocabulary. exec is nil
// for a resolution, and the run's context for a dispatch.
func runOptions(req Request, exec *todos.ExecutorContext) lifecycle1.RunOptions {
	return lifecycle1.RunOptions{
		Presets:        append([]string(nil), req.Options.Presets...),
		PresetsSet:     req.Options.PresetsSet,
		RuntimeProfile: req.Options.RuntimeProfile,
		Exec:           exec,
		Request:        req.Options.Request,
		Prior:          req.Options.Prior,
		Resume:         req.Options.Resume,
		Message:        req.Options.Message,
		Concurrent:     req.Options.Concurrent,
		TakeOver:       req.Options.TakeOver,
		ReuseBranch:    req.Options.ReuseBranch,
		Batch:          append([]string(nil), req.Options.Batch...),
		Approvals:      req.Approvals,
		OnApproval:     req.OnApproval,
	}
}

// Start admits a run and returns as soon as the agent session is prepared; the
// run itself continues in the background. It is a var so tests can substitute a
// stub without standing up an agent.
//
// Start reports todos.ErrRunOwnedElsewhere rather than resolving it: whether to
// run alongside a live run is the caller's question to ask, and its callers are
// HTTP handlers that must not block on a dialog. Terminal callers ask with
// ConfirmConcurrent and retry with Options.Concurrent set.
var Start = defaultStart

func defaultStart(req Request) (StartResult, error) {
	if req.Registry == nil {
		return StartResult{}, errors.New("todo run registry is required")
	}
	prepared := req.Prepared
	if prepared == nil {
		resolved, err := Resolve(req.scopedContext(), req)
		if err != nil {
			return StartResult{}, err
		}
		prepared = resolved
	}
	// The run outlives the call, so it gets its own context rather than the
	// caller's — a request finishing must not cancel the agent it started.
	ctx, timeoutCancel := context.WithTimeout(req.scopedContext(), prepared.Resolution.Timeout)
	runCtx, stop := context.WithCancelCause(ctx)
	handle, err := req.Registry.Register(RegisterOptions{
		IssueIDs:   IssueIDs([]*types.TODO{req.Todo}),
		Stoppable:  IsStoppable(prepared.Resolution.Spec),
		Concurrent: req.Options.Concurrent,
		Cancel:     stop,
	})
	if err != nil {
		timeoutCancel()
		return StartResult{}, err
	}
	type startOutcome struct {
		result StartResult
		err    error
	}
	started := make(chan startOutcome, 1)
	done := make(chan error, 1)
	var notifyOnce sync.Once
	notify := func(result StartResult, err error) {
		notifyOnce.Do(func() {
			result.Done, result.Stop = done, stop
			started <- startOutcome{result: result, err: err}
		})
	}
	go func() {
		defer timeoutCancel()
		defer handle.Release()

		execCtx := todos.NewExecutorContext(runCtx, logger.StandardLogger(), nil)
		execCtx.SetRunPreparedHook(func(preparation todos.RunPreparationResult) {
			// The run is stoppable by the identity Captain admitted for it, which
			// only exists from here on.
			handle.BindPromptRun(preparation.PromptRunID)
			notify(StartResult{Status: "started", SessionID: preparation.SessionID, PromptRunID: preparation.PromptRunID}, nil)
		})
		err := runStep(execCtx, req, prepared)
		// A run that ended before Captain admitted it never notified: whatever
		// ended it is Start's error, and ending unadmitted is one even when the
		// step itself succeeded. A run that ended after admission reports its own
		// error through Done, the only channel its caller is still reading.
		startErr := err
		if startErr == nil {
			startErr = errors.New("todo run completed before Captain admission")
		}
		notify(StartResult{}, startErr)
		done <- err
		close(done)
	}()
	outcome := <-started
	return outcome.result, outcome.err
}

// runStep dispatches the prepared step and applies its outcome, returning the
// run's own error: nil when the step ran and its outcome was persisted.
func runStep(execCtx *todos.ExecutorContext, req Request, prepared *Prepared) error {
	outcome, err := prepared.Host.Dispatch(execCtx, req.Todo, prepared.Resolution, runOptions(req, execCtx))
	if errors.Is(err, promptrun.ErrDetached) {
		logger.Infof("todo run %s detached: it runs on for the serve that takes it over", Label(req.Todo))
		return err
	}
	if outcome == nil {
		if err == nil {
			err = fmt.Errorf("lifecycle step %s produced no outcome", prepared.Step.Name)
		}
		logger.Warnf("todo run %s failed: %v", Label(req.Todo), err)
		return err
	}
	err = settleOutcome(outcome, err, req.OnComplete, func(outcome *lifecycle1.StepOutcome, status string) error {
		return prepared.Host.OnOutcome(execCtx, req.Todo, prepared.Step, outcome, status)
	})
	if err != nil && !outcome.Execution.Cancelled {
		logger.Warnf("todo run %s failed: %v", Label(req.Todo), err)
	}
	return err
}

// settleOutcome reports a finished run to its caller and then persists it,
// returning the run's error joined with whatever the write added. A run its
// serve detached from has not finished: it runs on in its environment for the
// serve that takes it over to settle, so nothing is reported or persisted.
//
// The order is the contract, not an accident of layout: a caller that prints what
// the agent said must not lose it to a failing write, so report runs first and
// runs whether or not the write that follows succeeds. The outcome is persisted
// even when the step could not be classified — the attempt happened, and losing
// the transcript of a run that failed to map onto a status is exactly the run
// whose record is worth most.
func settleOutcome(
	outcome *lifecycle1.StepOutcome,
	runErr error,
	report func(*lifecycle1.StepOutcome, string, error),
	persist func(*lifecycle1.StepOutcome, string) error,
) error {
	if errors.Is(runErr, promptrun.ErrDetached) {
		return runErr
	}
	status := outcome.Status
	if runErr != nil && status == "" {
		status = lifecycle.OutcomeKeep
	}
	if report != nil {
		report(outcome, status, runErr)
	}
	if persistErr := persist(outcome, status); persistErr != nil {
		runErr = errors.Join(runErr, persistErr)
	}
	return runErr
}
