package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
)

// Snapshot the runner pipe before Clicky starts capturing process output.
func runnerStderr(resultFD int) io.Writer {
	if resultFD != 0 {
		return os.Stderr
	}
	return nil
}

func preparationSession(runner io.Writer) *prepare.Session {
	s := prepare.NewSession(func(step prepare.Step, run func(io.Writer) error) error {
		logger.Infof("===== prepare: %s =====", step.Name)
		return reportStep("prepare", step.Name, step.Command, logger.GetOutput(), run)
	})
	if runner != nil {
		s.ReportPlan = streamPreparation(runner)
	} else if !clicky.Flags.NoProgress && !task.IsNoRender() {
		s.ReportPlan = showPreparation
	}
	return s
}

func showPreparation(ctx context.Context, steps []prepare.Step, execute prepare.Execute) error {
	group := clicky.StartGroup[struct{}]("Prepare", task.WithGroupContext(ctx), task.WithKind("prepare"))
	run := group.Add("Prepare", func(ctx commonsContext.Context, total *task.Task) (struct{}, error) {
		tree := planPreparation(group.Group, total, preparationLabels(steps))
		defer tree.cancelPending()
		return struct{}{}, execute(ctx, tree.report)
	}, task.WithSlots(0), task.WithCancellationDrain(), task.WithRetryConfig(task.RetryConfig{
		Retryable: func(error) bool { return false },
	}))
	_, err := run.GetResult()
	return err
}

type preparationLabel struct {
	Project string `json:"project"`
	Name    string `json:"name"`
}

func preparationLabels(steps []prepare.Step) []preparationLabel {
	labels := make([]preparationLabel, len(steps))
	for i, step := range steps {
		labels[i] = preparationLabel{Project: step.Project, Name: step.Name}
	}
	return labels
}

type preparationTree struct {
	group    *task.Group
	total    *task.Task
	steps    []*task.Step
	labels   []preparationLabel
	projects map[string]*projectProgress
	next     int
	active   *task.Task
}

type projectProgress struct {
	group          *task.Group
	started, total int
}

func planPreparation(group *task.Group, total *task.Task, labels []preparationLabel) *preparationTree {
	tree := &preparationTree{group: group, total: total, labels: labels, projects: map[string]*projectProgress{}}
	total.SetProgress(0, len(labels))
	for i, label := range labels {
		project := tree.projects[label.Project]
		if project == nil {
			project = &projectProgress{group: clicky.StartGroup[struct{}](label.Project, task.WithParentGroup(group), task.WithKind("prepare")).Group}
			tree.projects[label.Project] = project
		}
		project.total++
		branch := "├─ "
		if i == len(labels)-1 {
			branch = "└─ "
		}
		action := strings.TrimSuffix(label.Name, " "+label.Project)
		tree.steps = append(tree.steps, project.group.PlanStep(branch+label.Project+" · "+action))
	}
	return tree
}

func (t *preparationTree) report(step prepare.Step, run func(io.Writer) error) error {
	if err := t.start(); err != nil {
		return err
	}
	out := &remote.LineWriter{Emit: t.log}
	err := reportStep("prepare", step.Name, step.Command, out, run)
	out.Flush()
	t.finish(err)
	return err
}

func (t *preparationTree) start() error {
	if t.active != nil || t.next >= len(t.steps) {
		return fmt.Errorf("unexpected preparation step %d", t.next+1)
	}
	step := t.steps[t.next]
	if err := step.Start(); err != nil {
		return err
	}
	t.active = step.Task()
	name := t.labels[t.next].Project
	project := t.projects[name]
	project.started++
	t.total.SetDescription(fmt.Sprintf("%s %d/%d", name, project.started, project.total))
	return nil
}

func (t *preparationTree) log(line string) {
	for _, status := range []string{"ran", "restored", "reused"} {
		if strings.HasPrefix(line, status+" "+t.labels[t.next].Name+" (") {
			t.active.SetDescription(status)
			return
		}
	}
	if strings.HasPrefix(line, "Progress: ") || strings.HasPrefix(line, "go: downloading ") {
		t.active.SetDescription(line)
		return
	}
	writeTaskLine(t.active, line)
}

func (t *preparationTree) finish(err error) {
	t.steps[t.next].Finish(err)
	t.active = nil
	t.next++
	t.total.SetProgress(t.next, len(t.steps))
	if err == nil && t.next == len(t.steps) {
		t.total.SetDescription("")
	}
}

func (t *preparationTree) cancelPending() {
	for _, step := range t.steps[t.next:] {
		step.Finish(context.Canceled)
	}
}
