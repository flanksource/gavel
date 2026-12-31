package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/clicky"
	"golang.org/x/term"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/verify"
)

// noSavedRun is a job ID that no run of this checkout names the builder of.
type noSavedRun struct {
	id       string
	builders []string
}

func (e noSavedRun) Error() string {
	return fmt.Sprintf("no saved run started job %s: name its builder with --runner (%s)", e.id, strings.Join(e.builders, ", "))
}

func apiBuilders(runners map[string]verify.RemoteRunner) []string {
	var builders []string
	for _, name := range slices.Sorted(maps.Keys(runners)) {
		if cfg := runners[name]; cfg.SSH != nil && cfg.SSH.UsesAPI() {
			builders = append(builders, name)
		}
	}
	return builders
}

// attachBuilders are the builders to look for a job on: the one that a saved run
// started it on, else every one with an API.
func attachBuilders(id string, runners map[string]verify.RemoteRunner, root string) ([]string, error) {
	name, err := builderOfJob(id, runners, root)
	var unsaved noSavedRun
	switch {
	case errors.As(err, &unsaved):
		return unsaved.builders, nil
	case err != nil:
		return nil, err
	}
	return []string{name}, nil
}

type foundJob struct {
	runner string
	client.Job
	// short is the start of its ID that no other job found has.
	short string
}

func (j foundJob) String() string {
	job := runner.StatusJob(j.Job)
	state := job.State
	if place := job.Place(); place != "" {
		state += ", " + place
	}
	return fmt.Sprintf("%s on %s (%s): %s", j.short, j.runner, state, job.Description)
}

func (j foundJob) command() string {
	return fmt.Sprintf("gavel remote attach %s --runner %s", j.short, j.runner)
}

// jobFinder finds the job to follow among the caller's jobs on builders: the one
// whose ID starts with id, or without an id the one that has not ended.
type jobFinder struct {
	id       string
	builders []string
	list     func(ctx context.Context, builder string) ([]client.Job, error)
	// choose asks which of several jobs is meant, false when nobody can be asked.
	choose func(ctx context.Context, jobs []foundJob) (foundJob, bool, error)
}

func (f jobFinder) job(ctx context.Context) (foundJob, error) {
	jobs, unread := f.jobs(ctx)
	if exact := slices.IndexFunc(jobs, func(j foundJob) bool { return j.ID == f.id }); exact >= 0 {
		return jobs[exact], nil
	}
	var found []foundJob
	for _, job := range jobs {
		if f.id != "" && strings.HasPrefix(job.ID, f.id) || f.id == "" && !job.Done() && !runner.PreparesWorkspace(job.Job) {
			found = append(found, job)
		}
	}
	switch {
	case len(found) == 0:
		return foundJob{}, f.none(jobs, unread)
	case len(found) == 1:
		return found[0], nil
	}
	chosen, asked, err := f.choose(ctx, found)
	if asked || err != nil {
		return chosen, err
	}
	lines := []string{fmt.Sprintf("job %s is not unique, name one of these:", f.id)}
	if f.id == "" {
		lines = []string{fmt.Sprintf("you have %d jobs that run or wait, name one:", len(found))}
	}
	for _, job := range found {
		lines = append(lines, "  "+job.command()+"   # "+job.String())
	}
	return foundJob{}, errors.New(strings.Join(lines, "\n"))
}

func (f jobFinder) none(jobs []foundJob, unread error) error {
	where := strings.Join(f.builders, ", ")
	if unread != nil {
		return fmt.Errorf("found no job to follow, but not every builder answered: %w", unread)
	}
	if f.id == "" {
		return fmt.Errorf("none of your jobs of this repository runs or waits on %s. Name one that has ended by its ID to see its result", where)
	}
	return fmt.Errorf("no job %s among your %d of this repository that %s still knows: gavel remote status lists those that run", f.id, len(jobs), where)
}

// jobs asks every builder at once. unread is why some did not answer.
func (f jobFinder) jobs(ctx context.Context) (jobs []foundJob, unread error) {
	ctx, cancel := context.WithTimeout(ctx, provision.CheckTimeout)
	defer cancel()
	answers, failures := make([][]client.Job, len(f.builders)), make([]error, len(f.builders))
	var asked sync.WaitGroup
	for i, name := range f.builders {
		asked.Go(func() { answers[i], failures[i] = f.list(ctx, name) })
	}
	asked.Wait()
	var ids []string
	for i, answer := range answers {
		for _, job := range answer {
			jobs, ids = append(jobs, foundJob{runner: f.builders[i], Job: job}), append(ids, job.ID)
		}
	}
	for i := range jobs {
		jobs[i].short = provision.ShortID(jobs[i].ID, ids)
	}
	return jobs, errors.Join(failures...)
}

func chooseBuilderJob(ctx context.Context, jobs []foundJob) (foundJob, bool, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return foundJob{}, false, nil
	}
	labels := make([]string, len(jobs))
	for i, job := range jobs {
		labels[i] = job.String()
	}
	choice, ok := clicky.PromptSelectCtx(ctx, labels, clicky.PromptSelectOptions[string]{Title: "Follow which job?"})
	if !ok {
		return foundJob{}, true, errors.New("cancelled: no job was chosen")
	}
	return jobs[slices.Index(labels, choice)], true, nil
}
