package main

import (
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
	if snap.Status.Running {
		for _, test := range snap.Tests {
			if test.Framework == "task" {
				rows = append(rows, remoteTaskRows(job.view.ID, test)...)
			}
		}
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

func (o *remoteOffload) attachRemoteRuns(snapshot *testui.Snapshot) {
	if o == nil || snapshot.Metadata == nil {
		return
	}
	for _, job := range o.jobs {
		if job.view.ID != "" {
			snapshot.Metadata.RemoteRuns = append(snapshot.Metadata.RemoteRuns, job.view)
		}
	}
}
