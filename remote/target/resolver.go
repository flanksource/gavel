package target

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Resolver opens, starts, probes and provisions the configured targets once
// per process.
type Resolver struct {
	cfg     verify.RemoteConfig
	opts    Options
	mu      sync.Mutex
	targets map[string]*resolution
}

type resolution struct {
	once   sync.Once
	target targetapi.Target
	err    error
}

var _ targetapi.Resolver = (*Resolver)(nil)

// NewResolver resolves the targets of cfg with opts.
func NewResolver(cfg verify.RemoteConfig, opts Options) *Resolver {
	return &Resolver{cfg: cfg, opts: opts, targets: map[string]*resolution{}}
}

// Has reports whether name is a configured target.
func (r *Resolver) Has(name string) bool {
	_, ok := r.cfg.Targets[name]
	return ok
}

// Resolve returns the named target, ready to sync and run steps. Concurrent
// and later calls share the first call's result.
func (r *Resolver) Resolve(ctx context.Context, name string) (targetapi.Target, error) {
	if !r.Has(name) {
		return nil, r.unknown(name)
	}
	r.mu.Lock()
	res, ok := r.targets[name]
	if !ok {
		res = &resolution{}
		r.targets[name] = res
	}
	r.mu.Unlock()
	res.once.Do(func() { res.target, res.err = r.resolve(ctx, name) })
	return res.target, res.err
}

func (r *Resolver) unknown(name string) error {
	return fmt.Errorf("no remote target named %q (configured: %s)", name, strings.Join(slices.Sorted(maps.Keys(r.cfg.Targets)), ", "))
}

// WorkDir is the local workspace root targets sync from.
func (r *Resolver) WorkDir() string { return r.opts.WorkDir }

// Names are the configured targets, sorted.
func (r *Resolver) Names() []string { return slices.Sorted(maps.Keys(r.cfg.Targets)) }

// Open returns the named target's driver without touching it.
func (r *Resolver) Open(ctx context.Context, name string) (Driver, error) {
	if !r.Has(name) {
		return nil, r.unknown(name)
	}
	return Open(ctx, name, r.cfg.Targets[name], r.opts)
}

// Prepare starts the named target if needed, then attaches to it.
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

// Attach probes a running target and selects its syncer, without
// provisioning gavel on it; Resolve provisions on top.
func (r *Resolver) Attach(ctx context.Context, driver Driver) (*Remote, error) {
	name, cfg := driver.Name(), r.cfg.Targets[driver.Name()]
	if r.opts.Executable == "" || r.opts.WorkDir == "" {
		return nil, fmt.Errorf("remote target %s: Options.Executable and Options.WorkDir are required", name)
	}
	caps, err := Probe(ctx, driver)
	if err != nil {
		return nil, fmt.Errorf("remote target %s: %w", name, err)
	}
	env, err := r.cfg.ResolveEnv("remote target "+name, cfg.Env, os.LookupEnv, os.Environ())
	if err != nil {
		return nil, err
	}
	transport := Transport{Target: name, Exec: driver, RSH: []string{r.opts.Executable, RSHCommand}, Root: cfg.Root()}
	syncer, err := SelectSyncer(SyncRequest{Mode: cfg.SyncMode(), Local: LocalCapabilities(), Remote: caps,
		IsGitRepo: isGitRoot(r.opts.WorkDir), Down: cfg.DownPaths(), Transport: transport})
	if err != nil {
		return nil, err
	}
	return &Remote{cfg: cfg, driver: driver, transport: transport, syncer: syncer, caps: caps, env: env}, nil
}

func (r *Resolver) resolve(ctx context.Context, name string) (targetapi.Target, error) {
	target, err := r.Prepare(ctx, name)
	if err != nil {
		return nil, err
	}
	if target.cfg.Kubernetes != nil {
		target.gavel = "gavel"
		return target, nil
	}
	provisioned := clicky.StartTask("provision gavel on target "+name, func(_ flanksourceContext.Context, task *clickytask.Task) (string, error) {
		opts := r.opts.Binary
		opts.WorkDir, opts.Task = r.opts.WorkDir, task
		return ProvisionBinary(ctx, target.transport, target.caps.Platform, opts)
	}, clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }}))
	if target.gavel, err = provisioned.GetResult(); err != nil {
		return nil, err
	}
	return target, nil
}

// isGitRoot reports whether dir is the top of a git work tree.
func isGitRoot(dir string) bool {
	if dir == "" {
		return false
	}
	abs, err := filepath.Abs(dir)
	return err == nil && utils.FindGitRoot(abs) == abs
}

// Remote is a started, probed target with its syncer chosen; after Resolve
// it is also provisioned and implements targetapi.Target.
type Remote struct {
	cfg       verify.RemoteTarget
	driver    Driver
	transport Transport
	syncer    Syncer
	caps      Capabilities
	env       map[string]string
	gavel     string
}

var _ targetapi.Target = (*Remote)(nil)

func (t *Remote) Name() string                 { return t.transport.Target }
func (t *Remote) Platform() targetapi.Platform { return t.caps.Platform }
func (t *Remote) SourceDir() string            { return t.cfg.SourceDir() }
func (t *Remote) GavelPath() string            { return t.gavel }
func (t *Remote) Syncer() string               { return t.syncer.Name() }

func (t *Remote) SyncUp(ctx context.Context, localRoot string, extra []string) error {
	if err := t.syncer.Up(ctx, SyncUp{LocalRoot: localRoot, RemoteRoot: t.SourceDir(), Exclude: t.cfg.Sync.Exclude}); err != nil {
		return err
	}
	return t.uploadExtra(ctx, localRoot, extra)
}

func (t *Remote) SyncDown(ctx context.Context, localRoot string, paths []string) error {
	if paths == nil {
		paths = t.cfg.DownPaths()
	}
	return t.syncer.Down(ctx, SyncDown{RemoteRoot: t.SourceDir(), LocalRoot: localRoot, Paths: paths, Gavel: t.gavel})
}

func (t *Remote) CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error {
	return t.syncer.CopyFile(ctx, local, remote, mode)
}

// RemoveAll deletes an absolute remote path other than /.
func (t *Remote) RemoveAll(ctx context.Context, remote string) error {
	if clean := path.Clean(remote); !path.IsAbs(clean) || clean == "/" {
		return fmt.Errorf("remote target %s: refuse to remove %q: want an absolute path below /", t.Name(), remote)
	}
	_, err := run(ctx, t.driver, []string{"rm", "-rf", "--", remote}, nil)
	return err
}

// Exec runs req in the source dir unless it names another, with the target's
// env under req's.
func (t *Remote) Exec(ctx context.Context, req targetapi.ExecRequest) (int, error) {
	if req.Dir == "" {
		req.Dir = t.SourceDir()
	}
	env := maps.Clone(t.env)
	if env == nil {
		env = map[string]string{}
	}
	maps.Copy(env, req.Env)
	req.Env = env
	return t.driver.Exec(ctx, req)
}
