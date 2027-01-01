package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/remote/runnerapi"
)

type gitSyncProgress struct {
	runner string
	group  *task.Group
	cancel context.CancelFunc
	steps  []*task.Step
	next   int
}

func (g *gitSyncProgress) Plan(repos []string) {
	if g.group == nil {
		return
	}
	for _, repo := range repos {
		g.steps = append(g.steps, g.group.PlanStep("git push · "+g.runner+" · "+repo))
	}
}

func (g *gitSyncProgress) cancelPending() {
	for _, step := range g.steps[g.next:] {
		step.Finish(context.Canceled)
	}
}

func (g *gitSyncProgress) Push(repo string, run func(io.Writer) error) error {
	if g.group == nil {
		log := newRunnerLog(g.runner + " · " + repo)
		defer log.Flush()
		return run(log)
	}
	if g.next >= len(g.steps) {
		return fmt.Errorf("unexpected git push for %s", repo)
	}
	step := g.steps[g.next]
	g.next++
	if err := step.Start(); err != nil {
		step.Finish(err)
		return err
	}
	stop := context.AfterFunc(step.Task().Context(), g.cancel)
	log := &remote.LineWriter{Emit: func(line string) {
		if !updateGitPush(step, line) {
			writeTaskLine(step.Task(), line)
		}
	}}
	err := run(log)
	log.Flush()
	stop()
	if cause := step.Task().Context().Err(); cause != nil {
		err = errors.Join(err, cause)
	}
	finishGitPush(step, err)
	return err
}

func syncRemoteGit(ctx context.Context, r runnerapi.Runner, root string) error {
	if clicky.Flags.NoProgress || task.IsNoRender() {
		return r.SyncUp(runner.WithGitProgress(ctx, &gitSyncProgress{runner: r.Name()}), root, nil)
	}
	name := "Sync git · " + r.Name()
	group := clicky.StartGroup[struct{}](name, task.WithGroupContext(ctx))
	run := group.Add(name, func(ctx commonsContext.Context, _ *task.Task) (struct{}, error) {
		runCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		g := &gitSyncProgress{runner: r.Name(), group: group.Group, cancel: cancel}
		defer g.cancelPending()
		return struct{}{}, r.SyncUp(runner.WithGitProgress(runCtx, g), root, nil)
	}, task.WithSlots(0), task.WithCancellationDrain(), task.WithRetryConfig(task.RetryConfig{Retryable: func(error) bool { return false }}))
	_, err := run.GetResult()
	return err
}
