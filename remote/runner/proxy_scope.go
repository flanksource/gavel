package runner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

type workspaceKey struct{ name, root string }

type executionResolver struct {
	parent *Resolver
	mu     sync.Mutex
	active map[workspaceKey]*proxyRunner
}

func (r *Resolver) ForExecution() (runnerapi.Resolver, func() error) {
	s := &executionResolver{parent: r, active: make(map[workspaceKey]*proxyRunner)}
	return s, s.close
}
func (s *executionResolver) Has(name string) bool { return s.parent.Has(name) }
func (s *executionResolver) Resolve(ctx context.Context, name string) (runnerapi.Runner, error) {
	return s.ResolveAt(ctx, name, runnerapi.WorkspaceInput{Root: s.parent.WorkDir()})
}
func (s *executionResolver) ResolveAt(ctx context.Context, name string, input runnerapi.WorkspaceInput) (runnerapi.Runner, error) {
	cfg := s.parent.config().Runners[name]
	if cfg.Proxy == nil {
		return s.parent.Resolve(ctx, name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return nil, errors.New("execution closed")
	}
	root, err := s.WorkspaceRoot(ctx, name, input.Root)
	if err != nil {
		return nil, err
	}
	input.Root = root
	key := workspaceKey{name, root}
	if err := validateWorkspaceInput(ctx, input); err != nil {
		return nil, err
	}
	if p := s.active[key]; p != nil {
		if !p.closed.Load() {
			return p, nil
		}
		delete(s.active, key)
	}
	p, err := (proxyTarget{name: name, cfg: cfg, defaults: s.parent.config()}).open(ctx, JobSource{Root: input.Root})
	if err != nil {
		return nil, err
	}
	s.active[key] = p
	return p, nil
}
func (s *executionResolver) close() error {
	s.mu.Lock()
	active := s.active
	s.active = nil
	s.mu.Unlock()
	var err error
	for _, p := range active {
		err = errors.Join(err, p.release(context.Background()))
	}
	return err
}

func (s *executionResolver) WorkspaceRoot(ctx context.Context, name, dir string) (string, error) {
	if s.parent.config().Runners[name].Proxy == nil {
		return dir, nil
	}
	prefix, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--show-prefix").Output()
	if err != nil {
		return "", fmt.Errorf("resolve proxy repository for %s: %w", dir, err)
	}
	for range strings.Count(string(prefix), "/") {
		dir = filepath.Dir(dir)
	}
	return dir, nil
}

func validateWorkspaceInput(ctx context.Context, input runnerapi.WorkspaceInput) error {
	for _, pattern := range input.Down {
		if err := verify.ValidateDownPattern(pattern); err != nil {
			return err
		}
	}
	if err := validateExtraUpload(input.Root, input.Up); err != nil {
		return err
	}
	if err := checkUploadSizes(input); err != nil {
		return err
	}
	if input.Private == "" {
		return nil
	}
	repo, err := exec.CommandContext(ctx, "git", "-C", input.Root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return fmt.Errorf("resolve sync.private repository: %w", err)
	}
	root, err := filepath.EvalSymlinks(strings.TrimSuffix(string(repo), "\n"))
	if err != nil {
		return err
	}
	private, err := filepath.EvalSymlinks(input.Private)
	if err != nil {
		return fmt.Errorf("sync.private: %w", err)
	}
	rel, err := filepath.Rel(root, private)
	if err != nil {
		return err
	}
	if !filepath.IsLocal(rel) {
		return nil
	}
	for _, item := range input.Up {
		resolved, err := filepath.EvalSymlinks(filepath.Join(input.Root, item))
		if err != nil {
			return fmt.Errorf("sync.up %q: %w", item, err)
		}
		a, err := filepath.Rel(resolved, private)
		if err != nil {
			return err
		}
		b, err := filepath.Rel(private, resolved)
		if err != nil {
			return err
		}
		if filepath.IsLocal(a) || filepath.IsLocal(b) {
			return errors.New("sync.private overlaps sync.up")
		}
	}
	files, err := exec.CommandContext(ctx, "git", "-C", root, "--literal-pathspecs", "ls-files", "--cached", "--others", "--exclude-standard", "--", rel).Output()
	if err != nil {
		return fmt.Errorf("check sync.private against Git: %w", err)
	}
	if len(files) > 0 {
		return errors.New("sync.private must be ignored by Git or outside the checkout")
	}
	return nil
}

func checkUploadSizes(input runnerapi.WorkspaceInput) error {
	if len(input.Up) == 0 {
		return nil
	}
	root, err := os.OpenRoot(input.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	var size int64
	for _, item := range input.Up {
		err := fs.WalkDir(root.FS(), item, func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if info.Mode().IsRegular() {
				if info.Size() > 1<<30-size {
					return fmt.Errorf("sync.up exceeds 1 GiB at %s", file)
				}
				size += info.Size()
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
