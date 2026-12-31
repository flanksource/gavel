package main

import (
	"fmt"
	"slices"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func (o *remoteOffload) publishRemoteView(progress *jobProgress, snap *testui.Snapshot) {
	job := progress.job
	if job.view.ID == "" {
		return
	}
	if status := snap.Status.Traces; status != nil && status.Process != nil {
		job.view.ProcessRun, job.view.Process = status.ProcessRun, status.Process
	}
	var rows []parsers.Test
	for _, test := range snap.Tests {
		if test.Framework == "task" {
			rows = append(rows, remoteTaskRows(job.view.ID, test)...)
		}
	}
	progress.showRemoteTasks(rows)
	if !snap.Status.Running {
		rows = nil
	}
	if o.ui != nil {
		o.ui.SetRemoteRun(job.view, progress.token, rows)
	}
}

func remoteTaskRows(runID string, group parsers.Test) []parsers.Test {
	var rows []parsers.Test
	children := group.Children
	if group.TaskID != "" {
		group.TaskID = runID + ":" + group.TaskID
		group.CanStop = false
		group.Children = nil
		rows = append(rows, group)
	}
	for _, child := range children {
		rows = append(rows, remoteTaskRows(runID, child)...)
	}
	return rows
}

func (p *jobProgress) showRemoteTasks(rows []parsers.Test) {
	if clicky.Flags.NoProgress {
		return
	}
	if p.children == nil {
		p.children = map[string]*clickytask.ManagedRun{}
	}
	for _, row := range rows {
		observed := p.children[row.TaskID]
		if observed == nil {
			if !row.Running && !row.Pending {
				continue
			}
			observed = clickytask.StartManagedRun(fmt.Sprintf("%s · %s", p.job.label(), row.Name))
			p.children[row.TaskID] = observed
		}
		observed.Task().SetDescription(row.Message)
		if row.Progress != nil {
			observed.Task().SetProgress(row.Progress.Done, row.Progress.Total)
		}
		taskContext, _ := row.Context.(map[string]any)
		switch {
		case taskContext["status"] == string(clickytask.StatusCancelled):
			observed.Finish(clickytask.StatusCancelled, nil)
		case row.Passed || row.Skipped:
			observed.Finish(clickytask.StatusSuccess, nil)
		case row.Failed:
			observed.Finish(clickytask.StatusFailed, nil)
		}
	}
}

func (p *jobProgress) finishRemoteTasks(success bool) {
	status := clickytask.StatusCancelled
	if success {
		status = clickytask.StatusSuccess
	}
	for _, run := range p.children {
		if run.Task().Status() == clickytask.StatusRunning {
			run.Finish(status, nil)
		}
	}
}

func (o *remoteOffload) startedOnBuilder(started testui.BuilderJob) {
	o.builderMu.Lock()
	defer o.builderMu.Unlock()
	o.builderJobs = append(o.builderJobs, started)
	if o.ui != nil {
		o.ui.SetBuilderJobs(o.builderJobs)
	}
}

// startedOn are the jobs the run started on one builder.
func (o *remoteOffload) startedOn(runner string) []testui.BuilderJob {
	o.builderMu.Lock()
	defer o.builderMu.Unlock()
	return slices.DeleteFunc(slices.Clone(o.builderJobs), func(started testui.BuilderJob) bool { return started.Runner != runner })
}

func (o *remoteOffload) attachRemoteRuns(snapshot *testui.Snapshot) {
	if o == nil || snapshot.Metadata == nil {
		return
	}
	if o.router != nil {
		o.router.mu.Lock()
		snapshot.Metadata.Routes = slices.Clone(o.router.routes)
		o.router.mu.Unlock()
	}
	o.builderMu.Lock()
	snapshot.Metadata.BuilderJobs = slices.Clone(o.builderJobs)
	o.builderMu.Unlock()
	snapshot.Status.RemoteWork = o.remoteWork()
	for _, job := range o.jobs {
		if job.view.ID != "" {
			snapshot.Metadata.RemoteRuns = append(snapshot.Metadata.RemoteRuns, job.view)
		}
	}
}
