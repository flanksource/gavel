package main

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func (p *jobProgress) tester(name string) *task.Step {
	if p.testers[name] == nil {
		p.testers[name] = p.group.PlanStep(p.job.runner + " · " + name)
	}
	return p.testers[name]
}

func (p *jobProgress) cancelTesters() {
	for _, step := range p.testers {
		step.Finish(context.Canceled)
	}
}

type testerSummary struct {
	parsers.TestSummary
	activePackage bool
}

// Package outlines carry the framework even when individual specs omit it.
// Count only leaves, since suite outcomes propagate from their children.
func summarizeTesters(tests []parsers.Test, totals map[string]*testerSummary) parsers.TestSummary {
	var all parsers.TestSummary
	var visit func([]parsers.Test, parsers.Framework)
	visit = func(nodes []parsers.Test, parent parsers.Framework) {
		for i := range nodes {
			t := &nodes[i]
			fw := t.Framework
			switch fw {
			case "task", "hook":
				continue
			case "":
				fw = parent
			}
			var tester *testerSummary
			if totals != nil && fw != "" {
				tester = totals[string(fw)]
				if tester == nil {
					tester = &testerSummary{}
					totals[string(fw)] = tester
				}
			}
			if len(t.Children) > 0 {
				if tester != nil && (t.Pending || t.Running) {
					tester.activePackage = true
				}
				visit(t.Children, fw)
				continue
			}
			sum := t.Sum()
			all = all.Add(sum)
			if tester != nil {
				tester.TestSummary = tester.Add(sum)
			}
		}
	}
	visit(tests, "")
	return all
}

func (p *jobProgress) updateTesters(snapshot *testui.Snapshot, final bool) parsers.TestSummary {
	totals := make(map[string]*testerSummary)
	var all parsers.TestSummary
	if p.job.job.Kind == job.KindLint {
		for _, result := range snapshot.Lint {
			sum := totals[result.Linter]
			if sum == nil {
				sum = &testerSummary{}
				totals[result.Linter] = sum
			}
			sum.Total++
			switch {
			case result.Status == linters.LinterStatusPending:
				sum.Pending++
			case result.InFlight():
				sum.Running++
			case result.Skipped:
				sum.Skipped++
			case linters.HasFailures([]*linters.LinterResult{result}):
				sum.Failed++
			default:
				sum.Passed++
			}
		}
	} else {
		all = summarizeTesters(snapshot.Tests, totals)
	}
	if p.testers != nil {
		for name, sum := range totals {
			updateTester(p.tester(name), sum, final)
		}
	}
	return all
}

func updateTester(step *task.Step, sum *testerSummary, final bool) {
	t := step.Task()
	if t.Status() == task.StatusPending && (sum.Total > sum.Pending || sum.activePackage) {
		if err := step.Start(); err != nil {
			step.Finish(err)
			return
		}
	}
	t.SetProgress(sum.Total-sum.Pending-sum.Running, sum.Total)
	description := fmt.Sprintf("%d passed", sum.Passed)
	if sum.Failed > 0 {
		description += fmt.Sprintf(" · %d failed", sum.Failed)
	}
	if sum.Skipped > 0 {
		description += fmt.Sprintf(" · %d skipped", sum.Skipped)
	}
	if sum.Running > 0 {
		description += fmt.Sprintf(" · %d running", sum.Running)
	}
	t.SetDescription(description)
	if !final && (sum.Total == 0 || sum.activePackage || sum.Running+sum.Pending > 0) {
		return
	}
	switch {
	case sum.Failed > 0:
		step.Finish(fmt.Errorf("%d failed", sum.Failed))
	case sum.Pending+sum.Running+sum.Aborted > 0:
		step.Finish(context.Canceled)
	default:
		step.Finish(nil)
	}
}
