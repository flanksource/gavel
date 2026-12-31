package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
)

// builderTiming is how patient a builder's jobs are.
type builderTiming struct {
	// renewal is the pause between two renewals of a workspace, and ttl how
	// long it is kept without one.
	renewal, ttl time.Duration
	// pushPause is the first pause before a push is tried again that another
	// one to the repository held up, and pushLimit how long that goes on.
	pushPause, pushLimit time.Duration
	// cancel bounds telling the builder to cancel a job.
	cancel time.Duration
	// shutdownPause is the first pause before a job is told again that its result
	// is in.
	shutdownPause time.Duration
	// queued is how long a job waits for a slot before that is said, when only its
	// state tells.
	queued time.Duration
}

const maxPushPause, maxShutdownPause = 10 * time.Second, 5 * time.Second

var defaultBuilderTiming = builderTiming{renewal: builderapi.SessionRenewal, ttl: builderapi.SessionTTL,
	pushPause: 500 * time.Millisecond, pushLimit: 5 * time.Minute, cancel: 10 * time.Second, shutdownPause: 200 * time.Millisecond, queued: 3 * time.Second}

// builder is a gavel-proxy builder a Session runs jobs on, through its own
// client: over its HTTPS API when the runner names one, else over ssh.
type builder struct {
	name   string
	client client.Client
	// attachable is whether another connection can follow a job (Resolver.AttachJob).
	attachable bool
	env        map[string]string
	keys       *workspaceKeys
	timing     builderTiming
}

// dialBuilder logs in to the builder. A builder with an API is never tried
// over ssh, nor the other way around.
func dialBuilder(ctx context.Context, name string, cfg verify.SSHRunner) (client.Client, error) {
	options := client.SSHOptions{URL: cfg.URL, Identity: cfg.Identity}
	if cfg.KnownHosts != "" {
		options.KnownHosts = []string{cfg.KnownHosts}
	}
	var c client.Client
	var err error
	if cfg.UsesAPI() {
		c, err = client.DialAPI(ctx, client.APIOptions{URL: cfg.API, SSH: options})
	} else {
		c, err = client.DialSSH(ctx, options)
	}
	if err != nil {
		return nil, builderError(name, err)
	}
	return c, nil
}

// unsavedBuilder is the builder that answered on an ssh runner saved as a plain
// one. It has no worktrees to lease, so its jobs go through its client too,
// over the same ssh listener.
func (r *Resolver) unsavedBuilder(ctx context.Context, name string, proxy *remote.ProxyInfo) (JobRunner, error) {
	cfg := r.config().Runners[name]
	hint, err := provision.SaveBuilderHint(name, cfg, proxy)
	if err != nil {
		return nil, err
	}
	logger.Warnf("remote runner %s is a gavel-proxy builder, which its config does not say: %s", name, hint)
	return r.builder(ctx, name, cfg)
}

// builder connects to the named builder, cfg.
func (r *Resolver) builder(ctx context.Context, name string, cfg verify.RemoteRunner) (*builder, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", name, err)
	}
	all := r.config()
	env, err := all.ResolveEnv("remote runner "+name, cfg.Env, os.LookupEnv, os.Environ())
	if err != nil {
		return nil, err
	}
	_, _, repo, err := cfg.SSH.Parse()
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: %w", name, err)
	}
	c, err := dialBuilder(ctx, name, *cfg.SSH)
	if err != nil {
		return nil, err
	}
	return &builder{name: name, client: c, attachable: cfg.SSH.UsesAPI(), env: env, timing: defaultBuilderTiming,
		keys: &workspaceKeys{opts: WorkspaceKeyOptions{WorkDir: r.opts.WorkDir, Name: r.opts.Workspace, FallbackRepo: repo}}}, nil
}

func (b *builder) Syncer() string { return verify.SyncGit }

func (b *builder) Close() error {
	if err := b.client.Close(); err != nil {
		return fmt.Errorf("remote runner %s: close the connection: %w", b.name, err)
	}
	return nil
}

func (b *builder) repo(ctx context.Context) (string, error) {
	key, err := b.keys.resolve(ctx)
	if err != nil {
		return "", fmt.Errorf("remote runner %s: %w", b.name, err)
	}
	return key.Repo, nil
}

// Load is the builder's room for jobs of the work dir's repository
// (serve.BuilderStatus).
func (b *builder) Load(ctx context.Context) (serve.RunnerStatus, error) {
	repo, err := b.repo(ctx)
	if err != nil {
		return serve.RunnerStatus{}, err
	}
	info, err := within(ctx, func() (client.Builder, error) { return b.client.Builder(ctx, repo) })
	if err != nil {
		return serve.RunnerStatus{}, b.loadError(fmt.Errorf("read its free slots: %w", err))
	}
	status, err := serve.BuilderStatus(info.Capacity)
	if err != nil {
		return serve.RunnerStatus{}, fmt.Errorf("remote runner %s: %w", b.name, err)
	}
	return status, nil
}

// loadError is why its room could not be read. Over its API a builder that does
// not answer may be back in a moment, with its workspaces and jobs, which the
// lease of the workspace decides. An ssh connection does not come back.
func (b *builder) loadError(err error) error {
	var failure client.Failure
	limited := errors.As(err, &failure) && failure.Code == client.CodeLimited
	if limited || errors.Is(err, context.DeadlineExceeded) || b.attachable && errors.Is(err, client.ErrUnreachable) {
		return fmt.Errorf("remote runner %s: %w: %w", b.name, router.ErrAway, err)
	}
	return builderError(b.name, err)
}

// Job pushes source's snapshot and makes a workspace of it, prepared once, of
// which every job gets a copy.
func (b *builder) Job(ctx context.Context, source JobSource) (JobWorkspace, func(context.Context) error, error) {
	repo, err := b.repo(ctx)
	if err != nil {
		return nil, nil, err
	}
	snapshot, err := source.snapshot(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("remote runner %s: %w", b.name, err)
	}
	ref, err := b.push(ctx, source.Root, repo, snapshot)
	if err != nil {
		return nil, nil, err
	}
	request := client.CreateWorkspace{Repo: repo, Ref: ref, SHA: snapshot.SHA, Queue: true}
	if snapshot.Base != (job.SourceBase{}) {
		request.Base = &builderapi.Base{SHA: snapshot.Base.SHA, Main: snapshot.Base.Main}
	}
	phases := &builderPhases{report: source.phase, running: remote.PhasePrepare, patience: b.timing.queued}
	defer phases.end()
	phases.later(b.timing.queued/6, remote.Phase{Name: remote.PhasePrepare}) // it may have to wait first
	request.OnQueue = phases.queue
	progress := &outputTail{prefix: b.name}
	made, err := b.client.CreateWorkspace(ctx, request, io.MultiWriter(progress, &remote.LineWriter{Emit: phases.progress}))
	if err != nil {
		return nil, nil, builderError(b.name, fmt.Errorf("make a workspace of %s: %w%s", repo, err, progress))
	}
	w := b.hold(ctx, made)
	if err := w.prepare(ctx, source.Prepare, phases); err != nil {
		return nil, nil, errors.Join(err, w.release(ctx))
	}
	return w, w.release, nil
}

// push sends snapshot to a ref of its own. The builder takes one push to a
// repository at a time, so one that finds another in progress tries again.
func (b *builder) push(ctx context.Context, root, repo string, snapshot remote.WorkingTreeSnapshot) (string, error) {
	started := time.Now()
	for pause := b.timing.pushPause; ; pause = min(2*pause, maxPushPause) {
		ref, err := newOffloadRef(snapshot.SHA)
		if err != nil {
			return "", err
		}
		err = b.client.Push(ctx, client.Push{Dir: root, Repo: repo, Commit: snapshot.SHA, Ref: ref, Progress: &outputTail{prefix: b.name}})
		switch {
		case err == nil:
			return ref, nil
		case !errors.Is(err, builderapi.ErrBusy):
			return "", builderError(b.name, fmt.Errorf("git push to %s: %w", repo, err))
		case time.Since(started)+pause > b.timing.pushLimit:
			return "", fmt.Errorf("remote runner %s: it took no push to %s for %s, try again later: %w", b.name, repo, b.timing.pushLimit, err)
		}
		logger.V(1).Infof("remote runner %s: push to %s again: %v", b.name, repo, err)
		// Up to half again as long, so that two clients do not meet again.
		select {
		case <-time.After(pause + rand.N(pause/2+1)):
		case <-ctx.Done():
			return "", fmt.Errorf("remote runner %s: wait to push to %s: %w", b.name, repo, context.Cause(ctx))
		}
	}
}

// builderError is err of a builder's client as gavel reports it: job.ErrBusy
// for a builder without a free slot, marked gone when the builder or the
// workspace went away.
func builderError(name string, err error) error {
	var failure client.Failure
	errors.As(err, &failure)
	switch {
	case errors.Is(err, builderapi.ErrBusy):
		return fmt.Errorf("remote runner %s: %w: %w", name, job.ErrBusy, err)
	case errors.Is(err, client.ErrUnreachable), errors.Is(err, builderapi.ErrGone):
		return gone(fmt.Errorf("remote runner %s: %w", name, err))
	case errors.Is(err, builderapi.ErrDenied):
		return fmt.Errorf("remote runner %s: your ssh key is not allowed to do this, ask the builder's administrator for access: %w", name, err)
	case errors.Is(err, builderapi.ErrOutdated):
		return fmt.Errorf("remote runner %s: it is too old for this gavel: %s: %w", name, updateBuilderHint(name), err)
	case failure.Code == client.CodeTooLarge:
		return fmt.Errorf("remote runner %s: %w. Name fewer paths or, with --failed, fewer failed tests, or run them here", name, err)
	case errors.Is(err, builderapi.ErrBadCommand):
		return fmt.Errorf("remote runner %s: its image for jobs lacks a command, or cannot run it, which its administrator can change: %w", name, err)
	case errors.Is(err, builderapi.ErrInternal):
		return fmt.Errorf("remote runner %s: the builder failed, its log says why: %w", name, err)
	}
	return fmt.Errorf("remote runner %s: %w", name, err)
}

func updateBuilderHint(name string) string {
	return "run gavel remote update " + name + ", or upgrade its Helm release if it runs on Kubernetes"
}
