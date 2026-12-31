package runner

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Resolver opens, starts, probes and provisions the configured runners once
// per process, or again once Options.Reload shows a runner's config changed.
type Resolver struct {
	cfg     verify.RemoteConfig
	opts    Options
	mu      sync.Mutex
	runners map[string]*resolution
}

// resolution is one runner's provisioned Remote and, once Resolve has
// succeeded, the same Remote bound to the work dir's stable workspace. cfg is
// the runner config it was resolved from.
type resolution struct {
	cfg    verify.RemoteRunner
	once   sync.Once
	remote *Remote
	err    error

	stableMu sync.Mutex
	stable   *Remote
}

// stableWorkspace binds the remote to the work dir's stable workspace once
// that succeeds; a failed attempt is retried by the next call.
func (res *resolution) stableWorkspace(ctx context.Context) (*Remote, error) {
	res.stableMu.Lock()
	defer res.stableMu.Unlock()
	if res.stable != nil {
		return res.stable, nil
	}
	stable, err := res.remote.Stable(ctx)
	if err != nil {
		return nil, err
	}
	res.stable = stable
	return stable, nil
}

var _ runnerapi.Resolver = (*Resolver)(nil)

// NewResolver resolves the runners of cfg with opts.
func NewResolver(cfg verify.RemoteConfig, opts Options) *Resolver {
	return &Resolver{cfg: cfg, opts: opts, runners: map[string]*resolution{}}
}

// WithWorkspace is a resolver of the same runners whose stable workspace is
// name (--workspace) instead of the current branch's; "" keeps r's.
func (r *Resolver) WithWorkspace(name string) *Resolver {
	if name == "" {
		return r
	}
	opts := r.opts
	opts.Workspace = name
	return NewResolver(r.config(), opts)
}

// config is the runner config as last loaded.
func (r *Resolver) config() verify.RemoteConfig {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cfg
}

// reload re-reads the runner config with Options.Reload, when set, so a
// runner a fixture step reconfigured mid-run (gavel remote add --force)
// resolves with its new spec instead of the one the process started with.
func (r *Resolver) reload() error {
	if r.opts.Reload == nil {
		return nil
	}
	cfg, err := r.opts.Reload()
	if err != nil {
		return fmt.Errorf("reload the remote runner config: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cfg = cfg
	return nil
}

// Has reports whether name is a configured runner.
func (r *Resolver) Has(name string) bool {
	_, ok := r.config().Runners[name]
	return ok
}

// Resolve returns the named runner, provisioned and bound to the work dir's
// stable workspace (Remote.Workspace), ready to sync and run steps.
// Concurrent and later calls share the first successful binding. A stable
// workspace outlives the run, so there is nothing to release.
func (r *Resolver) Resolve(ctx context.Context, name string) (runnerapi.Runner, error) {
	if r.config().Runners[name].Proxy != nil {
		return nil, fmt.Errorf("proxy runner %s requires an execution scope", name)
	}
	res, err := r.provisioned(ctx, name)
	if err != nil {
		return nil, err
	}
	return res.stableWorkspace(ctx)
}

// JobRunner returns the named runner, provisioned, to run jobs on (Remote.Job).
// An ssh runner is on a connection of the caller's own, dialed now; any other is
// shared by all callers.
func (r *Resolver) JobRunner(ctx context.Context, name string) (JobRunner, error) {
	if err := r.reload(); err != nil {
		return nil, err
	}
	switch cfg := r.config().Runners[name]; {
	case cfg.Proxy != nil:
		return proxyTarget{name: name, cfg: cfg}, cfg.Validate()
	case cfg.SSH != nil && cfg.SSH.Proxy:
		return r.builder(ctx, name, cfg)
	case cfg.SSH != nil:
		return r.connect(ctx, name)
	}
	res, err := r.provisioned(ctx, name)
	if err != nil {
		return nil, err
	}
	return res.remote, nil
}

// connect attaches to the named ssh runner on one connection that Remote.Close
// ends. One that turns out to be a builder takes jobs as a saved one does.
func (r *Resolver) connect(ctx context.Context, name string) (JobRunner, error) {
	driver, err := r.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	connected, err := driver.(*sshDriver).connect(ctx)
	if err != nil {
		return nil, err
	}
	defer closeAfter(ctx, connected.conn, 0)()
	remote, err := r.Attach(ctx, connected)
	if err != nil {
		_ = connected.conn.Close()
		return nil, err
	}
	if proxy := connected.info.Proxy; proxy != nil {
		_ = connected.conn.Close()
		return r.unsavedBuilder(ctx, name, proxy)
	}
	return remote, nil
}

// provisioned resolves the named runner once per process, and again when its
// reloaded config differs from the one its cached resolution was made from.
func (r *Resolver) provisioned(ctx context.Context, name string) (*resolution, error) {
	if err := r.reload(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	cfg, configured := r.cfg.Runners[name]
	res, ok := r.runners[name]
	if configured && (!ok || !reflect.DeepEqual(res.cfg, cfg)) {
		res = &resolution{cfg: cfg}
		r.runners[name] = res
	}
	r.mu.Unlock()
	if !configured {
		return nil, r.unknown(name)
	}
	res.once.Do(func() { res.remote, res.err = r.resolve(ctx, name) })
	return res, res.err
}

func (r *Resolver) unknown(name string) error {
	return fmt.Errorf("no remote runner named %q (configured: %s)", name, strings.Join(r.Names(), ", "))
}

// WorkDir is the local workspace root runners sync from.
func (r *Resolver) WorkDir() string { return r.opts.WorkDir }

// Names are the configured runners, sorted.
func (r *Resolver) Names() []string { return slices.Sorted(maps.Keys(r.config().Runners)) }

// Open returns the named runner's driver without touching it.
func (r *Resolver) Open(ctx context.Context, name string) (Driver, error) {
	cfg, ok := r.config().Runners[name]
	if !ok {
		return nil, r.unknown(name)
	}
	return Open(ctx, name, cfg, r.opts)
}

// Prepare starts the named runner if needed, then attaches to it.
func (r *Resolver) Prepare(ctx context.Context, name string) (*Remote, error) {
	driver, err := r.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	if _, err := driver.Ensure(ctx); err != nil {
		return nil, err
	}
	return r.Attach(ctx, driver)
}

// Attach probes a running runner and selects its syncer, without
// provisioning gavel on it; Resolve provisions on top. The work dir's
// workspace is keyed on first need (Remote.Key), so attaching works from any
// directory and opens no workspace.
func (r *Resolver) Attach(ctx context.Context, driver Driver) (*Remote, error) {
	all := r.config()
	name, cfg := driver.Name(), all.Runners[driver.Name()]
	if r.opts.Executable == "" || r.opts.WorkDir == "" {
		return nil, fmt.Errorf("remote runner %s: Options.Executable and Options.WorkDir are required", name)
	}
	env, err := all.ResolveEnv("remote runner "+name, cfg.Env, os.LookupEnv, os.Environ())
	if err != nil {
		return nil, err
	}
	remote := &Remote{cfg: cfg, driver: driver, env: env, up: &sync.Mutex{},
		transport: Transport{Runner: name, Exec: driver, RSH: []string{r.opts.Executable, RSHCommand, cmp.Or(r.opts.ConfigDir, r.opts.WorkDir)}, Root: cfg.Root()}}
	if err := remote.attach(ctx); err != nil {
		return nil, err
	}
	remote.syncer, err = SelectSyncer(SyncRequest{Mode: cfg.SyncMode(), Local: LocalCapabilities(), Remote: remote.caps,
		IsGitRepo: isGitRoot(r.opts.WorkDir), Down: cfg.DownPaths(), Transport: remote.transport, SSH: cfg.SSH})
	if err != nil {
		return nil, err
	}
	if remote.syncer.Name() == "rsync" {
		remote.jobs = make(chan struct{}, 1)
	}
	remote.keys = &workspaceKeys{opts: WorkspaceKeyOptions{WorkDir: r.opts.WorkDir, Name: r.opts.Workspace}}
	if ssh := remote.ssh(); ssh != nil {
		remote.keys.opts.FallbackRepo = ssh.repo
	}
	return remote, nil
}

// attach learns the runner's capabilities: an ssh runner's from its
// handshake, any other's from the probe. No runner has a source directory
// until it is bound to a workspace (Remote.Workspace).
func (t *Remote) attach(ctx context.Context) error {
	ssh := t.ssh()
	if ssh == nil {
		caps, err := Probe(ctx, t.driver)
		if err != nil {
			return fmt.Errorf("remote runner %s: %w", t.Name(), err)
		}
		t.caps = caps
		return nil
	}
	caps, err := ssh.Capabilities(ctx)
	if err != nil {
		return err
	}
	t.caps, t.gavel = caps, sshGavel
	return nil
}

func (r *Resolver) resolve(ctx context.Context, name string) (*Remote, error) {
	runner, err := r.Prepare(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := r.prepareGavel(ctx, runner); err != nil {
		return nil, err
	}
	return runner, nil
}

func (r *Resolver) prepareGavel(ctx context.Context, runner *Remote) error {
	if runner.gavel != "" {
		// An ssh runner's gavel is the service's own, provisioned by gavel remote add/update.
		return nil
	}
	if runner.cfg.Kubernetes != nil {
		runner.gavel = "gavel"
		return nil
	}
	binary, err := r.binaryOptions()
	if err != nil {
		return err
	}
	provisioned := clicky.StartTask("provision gavel on runner "+runner.Name(), func(_ flanksourceContext.Context, task *clickytask.Task) (string, error) {
		binary.Task = task
		return ProvisionBinary(ctx, runner.transport, runner.caps.Platform, binary)
	}, clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }}))
	runner.gavel, err = provisioned.GetResult()
	return err
}

func (r *Resolver) binaryOptions() (provision.BinaryOptions, error) {
	opts := r.opts.Binary
	opts.WorkDir = r.opts.WorkDir
	if opts.Binary != "" || opts.Version != "" || provision.IsReleaseVersion(opts.LocalVersion) {
		return opts, nil
	}
	executable, err := filepath.EvalSymlinks(r.opts.Executable)
	if err != nil {
		return opts, fmt.Errorf("resolve Gavel executable for runner provisioning: %w", err)
	}
	checkout, err := provision.GavelCheckout(filepath.Dir(executable))
	if checkout != "" {
		opts.WorkDir = checkout
	}
	return opts, err
}

// isGitRoot reports whether dir is the top of a git work tree.
func isGitRoot(dir string) bool {
	if dir == "" {
		return false
	}
	abs, err := filepath.Abs(dir)
	return err == nil && utils.FindGitRoot(abs) == abs
}

// Remote is a started, probed runner with its syncer chosen; after Resolve
// it is also provisioned and implements runnerapi.Runner. It syncs and runs
// commands once bound to a workspace (Workspace).
type Remote struct {
	cfg       verify.RemoteRunner
	driver    Driver
	transport Transport
	syncer    Syncer
	caps      Capabilities
	env       map[string]string
	gavel     string
	// keys keys the work dir's stable workspace on first need (Key).
	keys *workspaceKeys
	// key and sourceDir are the workspace this Remote is bound to and its
	// src, "" until it is.
	key       WorkspaceKey
	sourceDir string
	// lease holds the bound job worktree; nil for any other workspace.
	lease *workspaceLease
	// jobs holds an rsync runner, whose jobs run in its stable workspace,
	// for one job at a time (Job); nil on the git syncers.
	jobs chan struct{}
	// up serializes SyncUp into one workspace.
	up *sync.Mutex
	// syncedTree is the tree of the last snapshot a git syncer synced into
	// the bound workspace, under up; an unchanged tree is not synced again.
	syncedTree string
}

var _ runnerapi.Runner = (*Remote)(nil)

func (t *Remote) Name() string                 { return t.transport.Runner }
func (t *Remote) Platform() runnerapi.Platform { return t.caps.Platform }
func (t *Remote) SourceDir() string            { return t.sourceDir }
func (t *Remote) GavelPath() string            { return t.gavel }
func (t *Remote) Syncer() string               { return t.syncer.Name() }

// KubeContext is the Kubernetes context of the cluster the runner's pod is in,
// as this host names it; "" for any other runner, or an unnamed one.
func (t *Remote) KubeContext() string {
	if t.cfg.Kubernetes == nil {
		return ""
	}
	return t.cfg.Kubernetes.Context
}

// Key is the work dir's stable workspace on this runner, keyed on the first
// call that succeeds.
func (t *Remote) Key(ctx context.Context) (WorkspaceKey, error) {
	key, err := t.keys.resolve(ctx)
	if err != nil {
		return WorkspaceKey{}, fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	return key, nil
}

// Stable is this runner bound to the work dir's stable workspace.
func (t *Remote) Stable(ctx context.Context) (*Remote, error) {
	key, err := t.Key(ctx)
	if err != nil {
		return nil, err
	}
	stable, _, err := t.Workspace(ctx, WorkspaceRequest{Key: key})
	return stable, err
}

// ssh is the runner's ssh driver; nil for the other kinds.
func (t *Remote) ssh() *sshDriver {
	ssh, _ := t.driver.(*sshDriver)
	return ssh
}

func (t *Remote) unbound() error {
	if t.sourceDir == "" {
		return fmt.Errorf("remote runner %s: not bound to a workspace: open one with Remote.Workspace", t.Name())
	}
	return nil
}

func (t *Remote) SyncUp(ctx context.Context, localRoot string, extra []string) error {
	if err := t.unbound(); err != nil {
		return err
	}
	if err := validateExtraUpload(localRoot, extra); err != nil {
		return err
	}
	t.up.Lock()
	defer t.up.Unlock()
	if err := t.syncTree(ctx, localRoot); err != nil || len(extra) == 0 {
		return err
	}
	return uploadExtra(ctx, extraUpload{exec: t.transport.Exec, local: localRoot, remote: t.SourceDir(), gavel: t.GavelPath(), paths: extra})
}

// syncTree syncs localRoot into the bound workspace. A git syncer snapshots
// it first and skips the push and checkout when the snapshot's tree is the
// one it last synced there.
func (t *Remote) syncTree(ctx context.Context, localRoot string) error {
	up := SyncUp{LocalRoot: localRoot, RemoteRoot: t.SourceDir(), Key: t.key, Exclude: t.cfg.Sync.Exclude}
	if _, ok := t.syncer.(snapshotPusher); !ok {
		return t.syncer.Up(ctx, up)
	}
	snapshot, tree, err := snapshotWithTree(ctx, localRoot)
	if err != nil {
		return fmt.Errorf("remote runner %s: %w", t.Name(), err)
	}
	if tree == t.syncedTree {
		logger.Debugf("remote runner %s: %s already holds tree %s, skipping the sync", t.Name(), t.key, tree)
		return nil
	}
	up.Snapshot = &snapshot
	if err := t.syncer.Up(ctx, up); err != nil {
		return err
	}
	t.syncedTree = tree
	return nil
}

func (t *Remote) SyncDown(ctx context.Context, localRoot string, paths []string) error {
	if err := t.unbound(); err != nil {
		return err
	}
	if paths == nil {
		paths = t.cfg.DownPaths()
	}
	return t.syncer.Down(ctx, SyncDown{RemoteRoot: t.SourceDir(), LocalRoot: localRoot, Paths: paths, Gavel: t.gavel})
}

func (t *Remote) CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error {
	return t.syncer.CopyFile(ctx, local, remote, mode)
}

// RemoveAll deletes an absolute remote path: below / on a docker or
// kubernetes runner, inside the bound workspace on an ssh runner.
func (t *Remote) RemoveAll(ctx context.Context, remote string) error {
	return t.syncer.RemoveAll(ctx, remote)
}

// Exec runs req in the source dir unless it names another, with the runner's
// env under req's. RunJobCommand is the exception: its job carries the
// runner's env (job.Job.Env), so it gets only req's, never the env twice.
func (t *Remote) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if req.Dir == "" {
		if err := t.unbound(); err != nil {
			return 0, err
		}
		req.Dir = t.SourceDir()
	}
	if len(req.Argv) > 1 && req.Argv[1] == RunJobCommand {
		return t.driver.Exec(ctx, req)
	}
	env := maps.Clone(t.env)
	if env == nil {
		env = map[string]string{}
	}
	maps.Copy(env, req.Env)
	req.Env = env
	return t.driver.Exec(ctx, req)
}
