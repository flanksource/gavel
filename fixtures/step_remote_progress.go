package fixtures

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"
)

func (report *RunsOnReport) advance(phase string) {
	now := time.Now()
	if report.StartedAt != nil {
		report.Phases = append(report.Phases, RemotePhase{Name: report.Phase, DurationMs: now.Sub(*report.StartedAt).Milliseconds()})
	}
	report.Phase, report.StartedAt, report.Running = phase, &now, nil
}

func (report RunsOnReport) stamp(result *FixtureResult) RunsOnReport {
	report.Phases = slices.Clone(report.Phases)
	report.advance("")
	report.StartedAt = nil
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	result.Metadata["runsOn"] = report
	return report
}

// ReportPhase describes a transition in the host's work without writing to stdout.
func (s *StepContext) ReportPhase(name string) {
	e := s.recorder()
	if e.remote != nil {
		e.remote.advance(name)
		name = e.remote.Runner + " · " + name
		if stream, ok := e.live.(*outputStream); ok && stream.updateBackground(*e.remote) {
			return
		}
	}
	e.showPhase(name, nil, true)
}

// Readiness closes the background step's stream. Replace only the report on
// its completed start result during teardown, preserving earlier snapshots.
func (s *outputStream) updateBackground(report RunsOnReport) bool {
	t := s.tracker
	t.liveMu.Lock()
	closed, finished := s.closed, t.liveClosed
	t.liveMu.Unlock()
	if !closed || finished {
		return false
	}
	t.publishMu.Lock()
	defer t.publishMu.Unlock()
	err := t.publishLocked(s.ctx, func(time.Time) error {
		node := t.fixture[s.fixture]
		if node != nil && node.Result != nil && node.Result.Metadata["background"] == true {
			node.Result = cloneResult(*node.Result)
			node.Result.Metadata["runsOn"] = report
		}
		return nil
	})
	if err != nil && t.liveErr == nil {
		t.liveErr = fmt.Errorf("publish background fixture progress: %w", err)
	}
	return true
}

type remoteUpdate struct {
	metadata map[string]any
	worker   *ExecutionNode
}

func (e *stepEvidence) showPhase(label string, worker *ExecutionNode, immediate bool) {
	update := &remoteUpdate{metadata: map[string]any{"phase": label}, worker: worker}
	if e.remote != nil {
		update.metadata["runsOn"] = *e.remote
	}
	done, total := 0, 0
	if worker != nil {
		done, total = worker.Done, worker.Total
		for _, key := range []string{"status", "description", "findings", QueryMetadataKey, FilesMetadataKey} {
			if value, ok := worker.Metadata[key]; ok {
				update.metadata[key] = value
			}
		}
	}
	e.mu.Lock()
	e.phaseDetails = update.metadata
	e.mu.Unlock()
	if stream, ok := e.live.(*outputStream); ok {
		stream.record(func(p *liveUpdate) {
			p.remote, p.description, p.task = update, &label, e.task
			p.done, p.total, p.hasProgress = done, total, true
		})
		if immediate {
			stream.tracker.publishMu.Lock()
			defer stream.tracker.publishMu.Unlock()
			stream.tracker.publishLiveLocked(stream.ctx)
		}
	} else if e.task != nil {
		e.task.SetDescription(label)
		e.task.SetProgress(done, total)
	}
}

// A seeded worker runs one node. Its iterations belong under the host's key,
// while the host owns the final verdict and the separate output stream.
func (u *remoteUpdate) apply(node *ExecutionNode) {
	node.Metadata = maps.Clone(u.metadata)
	node.State = ExecutionRunning
	if u.worker == nil {
		return
	}
	if u.worker.State == ExecutionWaiting {
		node.State = ExecutionWaiting
	}
	if u.worker.Foreach == nil {
		return
	}
	progress := *u.worker.Foreach
	node.Foreach = &progress
	node.Children = make([]*ExecutionNode, len(u.worker.Children))
	for i, child := range u.worker.Children {
		item := cloneExecutionNode(child)
		item.Key = fmt.Sprintf("%s/iteration:%d", node.Key, i)
		item.Origin, item.Source = node.Origin, node.Source
		item.Step = node.Step
		if item.Step != nil && item.Step.Icon != "" && item.Result != nil {
			item.Result = cloneResult(*item.Result)
			item.Result.setStepRef(*item.Step)
		}
		item.PIDs = nil
		node.Children[i] = item
	}
}

func (r *remoteStep) progress(_ context.Context, snapshot ExecutionSnapshot) error {
	if snapshot.Root == nil || len(snapshot.Root.Children) != 1 {
		return fmt.Errorf("remote step %s expected one worker node", stepLabel(r.step))
	}
	node := snapshot.Root.Children[0]
	if node == nil {
		return fmt.Errorf("remote step %s received an empty worker node", stepLabel(r.step))
	}
	if node.State == ExecutionQueued || node.FinishedAt != nil {
		return nil
	}
	worker := *node
	if len(node.Metadata) > 0 {
		var err error
		worker.Metadata, err = rebaseRemotePaths(node.Metadata, r.runner.SourceDir(), r.localRoot)
		if err != nil {
			return err
		}
	}
	if node.Foreach != nil {
		var err error
		worker.Children, err = rebaseRemotePaths(node.Children, r.runner.SourceDir(), r.localRoot)
		if err != nil {
			return err
		}
	}
	immediate := false
	if worker.Foreach != nil {
		immediate = !r.foreachStarted || worker.Foreach.Completed == worker.Foreach.Count
		r.foreachStarted = true
		worker.Done, worker.Total = worker.Foreach.Completed, worker.Foreach.Count
	}
	return r.step.recorder().showWorker(&worker, immediate)
}

func (e *stepEvidence) showWorker(worker *ExecutionNode, immediate bool) error {
	worker.Metadata, worker.Children = scrubbed(e.scope, worker.Metadata), scrubbed(e.scope, worker.Children)
	report := e.remote
	phase := "Executing"
	if reported, ok := worker.Metadata["phase"].(string); ok && reported != "" {
		phase = reported
	}
	if worker.State == ExecutionWaiting {
		phase = "Waiting for input"
	}
	changed := report.Phase != phase
	if changed {
		report.advance(phase)
	}
	report.Running = runningSteps(worker, nil)
	label := phase
	if phase == "Executing" {
		for _, key := range []string{"status", "description"} {
			if value, ok := worker.Metadata[key].(string); ok && value != "" {
				label = value
				break
			}
		}
	}
	e.showPhase(report.Runner+" · "+label, worker, immediate || changed)
	if stream, ok := e.live.(*outputStream); ok {
		if len(worker.Metadata) > 0 {
			stream.publishInitialDetail()
		}
		return nil
	}
	if e.progress != nil && worker.Total > 0 {
		return e.progress(worker.Done, worker.Total)
	}
	return nil
}
