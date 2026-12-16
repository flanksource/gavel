package runner

import (
	"context"
	"errors"
	"fmt"
	"github.com/flanksource/gavel/verify"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/flanksource/gavel/remote/runnerapi"
)

type executionResolver struct {
	parent *Resolver
	mu     sync.Mutex
	active map[string]*proxyRunner
}

func (r *Resolver) ForExecution() (runnerapi.Resolver, func() error) {
	s := &executionResolver{parent: r, active: make(map[string]*proxyRunner)}
	return s, s.close
}
func (s *executionResolver) Has(name string) bool { return s.parent.Has(name) }
func (s *executionResolver) Resolve(ctx context.Context, name string) (runnerapi.Runner, error) {
	return s.ResolveAt(ctx, name, runnerapi.WorkspaceInput{Root: s.parent.WorkDir()})
}
func (s *executionResolver) ResolveAt(ctx context.Context, name string, input runnerapi.WorkspaceInput) (runnerapi.Runner, error) {
	cfg := s.parent.cfg.Runners[name]
	if cfg.Proxy == nil {
		return s.parent.Resolve(ctx, name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return nil, errors.New("execution closed")
	}
	if err := validateWorkspaceInput(ctx, input); err != nil {
		return nil, err
	}
	if p := s.active[name]; p != nil {
		return p, nil
	}
	p, err := (proxyTarget{name: name, cfg: cfg, defaults: s.parent.cfg}).open(ctx, input.Root)
	if err != nil {
		return nil, err
	}
	s.active[name] = p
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

func validateWorkspaceInput(ctx context.Context, input runnerapi.WorkspaceInput) error {
	for _, pattern := range input.Down {
		if err := verify.ValidateDownPattern(pattern); err != nil {
			return err
		}
	}
	if err := validateExtraUpload(input.Root, input.Up); err != nil {
		return err
	}
	if input.Private == "" {
		return nil
	}
	root, err := filepath.EvalSymlinks(input.Root)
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
		a, err := filepath.Rel(item, rel)
		if err != nil {
			return err
		}
		b, err := filepath.Rel(rel, item)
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
