package provision

import (
	"context"
	"errors"
	"fmt"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
)

var noRetry = clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }})

// run shows the operation as one task group named title, one task per step.
// The tasks are chained with WithDependencies, so they run in order, and each
// is named by its outcome when it finishes; an unselected step shows as
// skipped. The first failure stops the operation: the steps after it are
// cancelled without running.
func (s *session) run(ctx context.Context, title string, steps []step) error {
	group := clicky.StartGroup[struct{}](title, clickytask.WithGroupContext(ctx))
	results := make([]StepResult, len(steps))
	handles := make([]clickytask.TypedTask[struct{}], len(steps))
	for i, st := range steps {
		opts := []clickytask.Option{noRetry}
		if i > 0 {
			opts = append(opts, clickytask.WithDependencies(handles[i-1].Task))
		}
		handles[i] = group.Add(st.title, s.stepTask(st, &results[i]), opts...)
	}
	for i, st := range steps {
		_, err := handles[i].GetResult()
		if err == nil && handles[i].Status() == clickytask.StatusCancelled {
			err = errors.Join(errors.New("cancelled"), context.Cause(ctx))
		}
		if err != nil {
			for _, later := range handles[i+1:] {
				later.WaitFor()
			}
			return fmt.Errorf("%s: %w", st.title, err)
		}
		if st.name != "" {
			s.steps = append(s.steps, results[i])
		}
	}
	return nil
}

// stepTask runs one step as its task. A failed step aborts the session, and a
// step that would run after it cancels itself: a cancelled dependency does not
// stop a clicky dependent, only a failed one does.
func (s *session) stepTask(st step, res *StepResult) func(flanksourceContext.Context, *clickytask.Task) (struct{}, error) {
	return func(ctx flanksourceContext.Context, t *clickytask.Task) (struct{}, error) {
		*res = StepResult{Step: st.name, Title: st.title}
		switch {
		case s.aborted.Load():
			t.Cancel()
			return struct{}{}, nil
		case st.name != "" && !s.selected[st.name]:
			res.State, res.Reason = StateSkipped, "not selected"
			s.finish(t, *res)
			return struct{}{}, nil
		}
		s.current, s.task = res, t
		defer func() { s.current, s.task = nil, nil }()
		err := st.run(ctx, res)
		if err == nil && st.name != "" {
			if res.State != StateChanged && res.State != StateUnchanged {
				err = fmt.Errorf("provision: step %s finished without reporting changed or unchanged", st.name)
			} else {
				s.finish(t, *res)
			}
		}
		if err != nil {
			s.aborted.Store(true)
		}
		return struct{}{}, err
	}
}

// finish names a step's task by its outcome, e.g. "binary ✓ unchanged",
// "install ↻ changed" or, in a dry run, "install ↻ would change", and
// describes it with the reason.
func (s *session) finish(t *clickytask.Task, res StepResult) {
	label := string(res.State)
	if res.State == StateChanged && s.dryRun {
		label = "would change"
	}
	t.SetName(res.Step + " " + stepMarkers[res.State][0] + " " + label)
	t.SetDescription(res.Reason)
	if res.State == StateSkipped {
		t.SetStatus(clickytask.StatusSKIP)
	}
}

// skip shows the running implicit step as skipped, saying why.
func (s *session) skip(why string) {
	s.task.SetDescription(why)
	s.task.SetStatus(clickytask.StatusSKIP)
}

// log writes one line to the running step's task.
func (s *session) log(line string) {
	taskLines(s.task)(line)
}

// taskLines is where a task's command lines and streamed output go: its log,
// which the render loop streams; with --no-progress no loop runs until the
// end, so they go straight to the log output, prefixed with the task's name.
func taskLines(t *clickytask.Task) func(line string) {
	if clicky.Flags.NoProgress {
		out := logger.GetOutput()
		return func(line string) { fmt.Fprintf(out, "[%s] %s\n", t.Name(), line) }
	}
	return func(line string) { t.Infof("%s", line) }
}
