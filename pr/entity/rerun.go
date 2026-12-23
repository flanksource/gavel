package entity

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/pr/model"
)

// RerunOptions are `pr rerun`'s options.
type RerunOptions struct {
	Selector
	All bool `flag:"all" help:"Rerun every job of the runs, not only the failed, timed out and cancelled ones"`
}

func (RerunOptions) ClickyActionFlags() {}

// RerunRun is a workflow run that rerun started again, or skipped because it has not finished.
type RerunRun struct {
	ID   int64    `json:"id"`
	Name string   `json:"name,omitempty"`
	URL  string   `json:"url,omitempty"`
	Jobs []string `json:"jobs,omitempty"`
}

// Rerun is what `pr rerun` started again.
type Rerun struct {
	Repo   string `json:"repo,omitempty"`
	Number int    `json:"number,omitempty"`
	All    bool   `json:"all,omitempty"`
	// Started are the runs with a new attempt. Jobs names a run's failed jobs; the jobs that
	// depend on them run again too.
	Started []RerunRun `json:"started"`
	// Running are the selected runs that have not finished, which GitHub does not rerun.
	Running []RerunRun `json:"running,omitempty"`
}

func (r Rerun) Pretty() api.Text {
	text := clicky.Text("")
	if r.Number != 0 {
		text = clicky.Text(fmt.Sprintf("PR #%d", r.Number), "font-bold").NewLine()
	}
	for i, run := range slices.Concat(r.Started, r.Running) {
		if i > 0 {
			text = text.NewLine()
		}
		if i < len(r.Started) {
			text = text.Append("↻ rerunning ", "text-green-600")
		} else {
			text = text.Append("● still running, not rerun: ", "text-yellow-600")
		}
		text = text.Append(run.label(), "font-bold")
		if len(run.Jobs) > 0 {
			text = text.Append(" ("+strings.Join(run.Jobs, ", ")+")", "")
		}
		if run.URL != "" {
			text = text.NewLine().Append("  "+run.URL, "text-blue-600")
		}
	}
	return text
}

func (r RerunRun) label() string {
	if r.Name != "" {
		return r.Name
	}
	return fmt.Sprintf("run %d", r.ID)
}

// rerun starts the failed jobs of a PR's finished workflow runs again, or the run or job an
// Actions URL names.
func (d Deps) rerun(ctx context.Context, id string, opts RerunOptions) (*Rerun, error) {
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	result := &Rerun{Repo: t.Repo, Number: t.PR, All: opts.All}
	if t.RunID != 0 {
		if t.JobID != 0 && opts.All {
			return nil, rejected(errors.New("--all reruns a whole run; name the run's URL, not a job's"))
		}
		if err := t.client.RerunJobs(ctx, model.RerunInput{RunID: t.RunID, JobID: t.JobID, All: opts.All}); err != nil {
			return nil, err
		}
		result.Started = []RerunRun{{ID: t.RunID, URL: strings.TrimSpace(id)}}
		return result, nil
	}
	snapshot, err := t.client.Status(ctx, t.PR, model.StatusOptions{})
	if err != nil {
		return nil, err
	}
	if snapshot == nil {
		return nil, fmt.Errorf("read PR #%d's workflow runs: the provider returned no status", t.PR)
	}
	finished, running := rerunnable(snapshot.Runs, opts.All)
	result.Running = running
	switch {
	case len(finished) == 0 && len(running) > 0:
		return nil, rejected(fmt.Errorf("%s of PR #%d is still running, and GitHub reruns only finished runs; `gavel pr status --follow` waits for it", labels(running), t.PR))
	case len(finished) == 0 && opts.All:
		return nil, rejected(fmt.Errorf("PR #%d has no workflow runs to rerun", t.PR))
	case len(finished) == 0:
		return nil, rejected(fmt.Errorf("PR #%d has no failed, timed out or cancelled jobs to rerun; --all reruns every job", t.PR))
	}
	var failed []error
	for _, run := range finished {
		if err := t.client.RerunJobs(ctx, model.RerunInput{RunID: run.ID, All: opts.All}); err != nil {
			failed = append(failed, err)
			continue
		}
		result.Started = append(result.Started, run)
	}
	if len(failed) > 0 && len(result.Started) > 0 {
		failed = append(failed, fmt.Errorf("%s was rerun", labels(result.Started)))
	}
	return result, errors.Join(failed...)
}

// rerunnable splits the runs with failed jobs, or every run when all, into finished and running.
func rerunnable(runs map[int64]*model.WorkflowRun, all bool) (finished, running []RerunRun) {
	for _, id := range slices.Sorted(maps.Keys(runs)) {
		run := runs[id]
		row := RerunRun{ID: id, Name: run.Name, URL: run.URL}
		for _, job := range run.Jobs {
			if model.NeedsJobLogs(job.Conclusion) {
				row.Jobs = append(row.Jobs, job.Name)
			}
		}
		switch {
		case !all && len(row.Jobs) == 0 && !model.NeedsJobLogs(run.Conclusion):
		case strings.EqualFold(run.Status, "completed"):
			finished = append(finished, row)
		default:
			running = append(running, row)
		}
	}
	return finished, running
}

func labels(runs []RerunRun) string {
	names := make([]string, len(runs))
	for i, run := range runs {
		names[i] = run.label()
	}
	return strings.Join(names, ", ")
}
