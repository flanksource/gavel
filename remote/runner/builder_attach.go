package runner

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"

	"github.com/flanksource/gavel/remote"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// BuilderRoom is a gavel-proxy builder's room for jobs, in jobs, and the
// caller's jobs that have not ended: in every repository, or only the work dir's from
// a builder that does not tell the others (client.Builder.Jobs).
type BuilderRoom struct {
	builderapi.Capacity
	// Jobs are listed only by a builder with an API: over ssh a connection
	// knows its own alone.
	Jobs []client.Job
}

// BuilderRoom asks the named builder.
func (r *Resolver) BuilderRoom(ctx context.Context, name string) (BuilderRoom, error) {
	cfg, err := r.Config(name)
	if err != nil {
		return BuilderRoom{}, err
	}
	b, err := r.builder(ctx, name, cfg)
	if err != nil {
		return BuilderRoom{}, err
	}
	defer b.client.Close()
	return b.room(ctx)
}

func (b *builder) room(ctx context.Context) (BuilderRoom, error) {
	repo, err := b.repo(ctx)
	if err != nil {
		return BuilderRoom{}, err
	}
	info, err := b.client.Builder(ctx, repo)
	if err != nil {
		return BuilderRoom{}, builderError(b.name, err)
	}
	room := BuilderRoom{Capacity: info.Capacity}
	if !b.attachable {
		return room, nil
	}
	if info.Jobs != nil {
		room.Jobs = info.Jobs
		return room, nil
	}
	jobs, err := b.client.Jobs(ctx, repo)
	if err != nil {
		return BuilderRoom{}, builderError(b.name, fmt.Errorf("list your jobs: %w", err))
	}
	room.Jobs = slices.DeleteFunc(jobs, client.Job.Done)
	return room, nil
}

// AttachJob follows a job on the named builder again, from its first event to its
// end, whether it still runs or not. While it runs its workspace is kept, as
// the command that started it may be gone. A ctx that ends leaves it running.
func (r *Resolver) AttachJob(ctx context.Context, name, id string, opts RunJobOptions) (*testui.Snapshot, int, error) {
	cfg, err := r.Config(name)
	switch {
	case err != nil:
		return nil, 0, err
	case opts.Stderr == nil:
		return nil, 0, fmt.Errorf("runner %s: RunJobOptions.Stderr is required", name)
	case cfg.Kind() != verify.RunnerSSH || !cfg.SSH.UsesAPI():
		return nil, 0, noAPI(name)
	}
	b, err := r.builder(ctx, name, cfg)
	if err != nil {
		return nil, 0, err
	}
	defer b.client.Close()
	job, err := b.job(ctx, id)
	if err != nil {
		return nil, 0, err
	}
	w := &builderWorkspace{builder: b, detached: true}
	if !job.Done() {
		w = b.hold(ctx, client.Workspace{ID: job.Workspace, Repo: job.Repo, SHA: job.SHA})
		defer w.stop()
		w.detached = true
		bound, stop := w.lease.bound(ctx)
		defer stop()
		ctx = bound
	}
	if job.Done() {
		opts.OnUI = nil // its events name a UI that has ended with it
	}
	if opts.OnPhase == nil && job.State == client.StateQueued {
		opts.OnPhase = func(phase remote.Phase) {
			if phase.Name == remote.PhaseQueue {
				fmt.Fprintln(opts.Stderr, phase.Sentence(name))
			}
		}
	}
	snapshot, code, err := finishJob(w.follow(ctx, job, w.output(opts)), opts)
	if err != nil && errors.Is(err, context.Canceled) {
		return nil, code, fmt.Errorf("stopped following job %s, which goes on for as long as the command that started it does: %w", id, err)
	}
	return snapshot, code, err
}

func (b *builder) job(ctx context.Context, id string) (client.Job, error) {
	repo, err := b.repo(ctx)
	if err != nil {
		return client.Job{}, err
	}
	jobs, err := b.client.Jobs(ctx, repo)
	if err != nil {
		return client.Job{}, builderError(b.name, fmt.Errorf("list your jobs: %w", err))
	}
	for _, job := range jobs {
		if job.ID == id {
			return job, nil
		}
	}
	return client.Job{}, fmt.Errorf("remote runner %s: no job %s among your %d of %s that it still knows: check the ID, and that this is the job's repository", b.name, id, len(jobs), repo)
}
