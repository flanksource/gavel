package runner

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/verify"
)

// StatusSource answers provision.Status and a provision.Monitor about the
// resolver's runners. It keeps its connections to builders until Close.
type StatusSource struct {
	resolver *Resolver
	mu       sync.Mutex
	builders map[string]statusBuilder
}

type statusBuilder struct {
	cfg verify.RemoteRunner
	*builder
}

// NewStatusSource reads the runners of resolver.
func NewStatusSource(resolver *Resolver) *StatusSource {
	return &StatusSource{resolver: resolver, builders: map[string]statusBuilder{}}
}

// Options are the runners as the config has them now.
func (s *StatusSource) Options() (provision.StatusOptions, error) {
	if err := s.resolver.reload(); err != nil {
		return provision.StatusOptions{}, err
	}
	return provision.StatusOptions{Runners: s.resolver.config().Runners, Container: s.resolver.ContainerStatus, Builder: s.builderStatus}, nil
}

// Close ends the connections. The source can be used again after it.
func (s *StatusSource) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var failed []error
	for name, held := range s.builders {
		failed = append(failed, held.Close())
		delete(s.builders, name)
	}
	return errors.Join(failed...)
}

func (s *StatusSource) take(name string) (statusBuilder, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	held, ok := s.builders[name]
	delete(s.builders, name)
	return held, ok
}

func (s *StatusSource) keep(held statusBuilder) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.builders[held.name] = held
}

// Jobs are the jobs of the user that run on the named builder now.
func (s *StatusSource) Jobs(ctx context.Context, name string) ([]client.Job, error) {
	room, err := s.room(ctx, name)
	return room.Jobs, err
}

func (s *StatusSource) builderStatus(ctx context.Context, name string) (provision.BuilderReading, error) {
	room, err := s.room(ctx, name)
	if err != nil {
		return provision.BuilderReading{}, err
	}
	return room.reading(), nil
}

// room asks a builder over the connection of the last time. That one may
// have ended since, so it is asked once more over a new one.
func (s *StatusSource) room(ctx context.Context, name string) (BuilderRoom, error) {
	cfg, err := s.resolver.Config(name)
	if err != nil {
		return BuilderRoom{}, err
	}
	if held, ok := s.take(name); ok {
		if reflect.DeepEqual(held.cfg, cfg) {
			if room, err := held.room(ctx); err == nil {
				s.keep(held)
				return room, nil
			}
		}
		_ = held.Close()
	}
	b, err := s.resolver.builder(ctx, name, cfg)
	if err != nil {
		return BuilderRoom{}, err
	}
	room, err := b.room(ctx)
	if err != nil {
		return BuilderRoom{}, errors.Join(err, b.Close())
	}
	s.keep(statusBuilder{cfg: cfg, builder: b})
	return room, nil
}

func (r BuilderRoom) reading() provision.BuilderReading {
	reading := provision.BuilderReading{
		Slots: provision.BuilderSlots{Used: r.Slots.Used, Limit: r.Slots.Limit, Queued: r.Slots.Queued},
		Resources: &provision.BuilderResources{CPUs: r.CPUs, MemoryBytes: r.MemoryBytes, Load1: r.Host.Load1, HostCPUs: r.Host.CPUs,
			HostMemoryBytes: r.Host.MemoryBytes, HostMemoryAvailableBytes: r.Host.MemoryAvailableBytes},
	}
	for _, job := range r.Jobs {
		reading.Jobs = append(reading.Jobs, StatusJob(job))
	}
	return reading
}

// StatusJob is a builder's job in the words people read. The hidden commands gavel
// runs there are named by what they do.
func StatusJob(job client.Job) provision.BuilderJob {
	out := provision.BuilderJob{ID: job.ID, State: job.State, Description: job.Description, Command: job.Command, Repo: job.Repo, Created: job.Created, Started: job.Started,
		Usage: job.Usage, AI: job.AI, Trace: job.Trace}
	switch {
	case PreparesWorkspace(job):
		out.Description = "Prepare workspace"
		if job.State == client.StateRunning {
			out.State = provision.JobPreparing
		}
	case job.Description == "" || strings.Contains(job.Description, RunJobCommand):
		out.Description = "gavel test or lint"
	}
	if job.Queue != nil {
		out.Queue = &provision.JobQueue{Ahead: job.Queue.Ahead, Limit: job.Queue.Limit}
	}
	return out
}

// PreparesWorkspace is whether a job only makes the workspace of the jobs to come.
func PreparesWorkspace(job client.Job) bool { return job.Command == sshGavel+" "+PrepareCommand }

// BuilderJobs are the caller's jobs of the work dir's repository that the named
// builder still knows, also those that have ended.
func (r *Resolver) BuilderJobs(ctx context.Context, name string) ([]client.Job, error) {
	cfg, err := r.Config(name)
	switch {
	case err != nil:
		return nil, err
	case cfg.SSH == nil || !cfg.SSH.UsesAPI():
		return nil, noAPI(name)
	}
	b, err := r.builder(ctx, name, cfg)
	if err != nil {
		return nil, err
	}
	defer b.client.Close()
	repo, err := b.repo(ctx)
	if err != nil {
		return nil, err
	}
	jobs, err := b.client.Jobs(ctx, repo)
	if err != nil {
		return nil, builderError(name, fmt.Errorf("list your jobs: %w", err))
	}
	return jobs, nil
}

func noAPI(name string) error {
	return fmt.Errorf("runner %s has no HTTPS API to follow a job with: over ssh a job ends with the command that started it. gavel remote status says whether the runner is a builder with an API that is not saved yet", name)
}

// ContainerStatus reads a docker or kubernetes runner's state; a running one
// is probed for its platform and syncer. A failure is the row's error.
func (r *Resolver) ContainerStatus(ctx context.Context, name string) provision.StatusRow {
	driver, err := r.Open(ctx, name)
	if err != nil {
		return provision.StatusRow{State: provision.StateError, Error: err.Error()}
	}
	status, err := driver.Status(ctx)
	if err != nil {
		return provision.StatusRow{State: provision.StateError, Error: err.Error()}
	}
	row := provision.StatusRow{State: status.State, Ref: status.Ref}
	if status.Stale() {
		row.Hint = fmt.Sprintf("Run gavel remote start %s --recreate: it was started from spec %s, its config is now %s", name, status.Spec, status.Want)
	}
	if status.State != StateRunning {
		return row
	}
	remote, err := r.Attach(ctx, driver)
	if err != nil {
		row.Error = err.Error()
		return row
	}
	row.Platform, row.Sync = remote.Platform().OS+"/"+remote.Platform().Arch, remote.Syncer()
	return row
}
