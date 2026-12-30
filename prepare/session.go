package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/xdg"
	"github.com/flanksource/deps/pkg/projectenv"
)

type StepReporter func(Step, func(io.Writer) error) error

// Session shares preparation among the selected tests and linters of one run,
// and with the other jobs of its worktree's lease (LeaseEnv).
type Session struct {
	report StepReporter
	mu     sync.Mutex
	tools  map[string]projectenv.Result
	done   map[string]bool
	plans  map[string][]Step
}

func NewSession(report StepReporter) *Session {
	return &Session{report: report, tools: map[string]projectenv.Result{}, done: map[string]bool{}, plans: map[string][]Step{}}
}

func (s *Session) Ensure(ctx context.Context, target Target) (Environment, error) {
	cache, err := xdg.CacheDir()
	if err != nil {
		return Environment{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	steps, err := s.plan(ctx, target)
	if err != nil {
		return Environment{}, err
	}
	var tools projectenv.Result
	for _, step := range steps {
		if step.provision {
			prepared, err := s.provision(ctx, target, filepath.Join(cache, "gavel", "prepare"), step, tools)
			if err != nil {
				return Environment{}, err
			}
			tools.Environment = mergeEnvironment(tools.Environment, prepared.Environment)
			tools.Tools = append(tools.Tools, prepared.Tools...)
			continue
		}
		if err := s.runStep(ctx, target, filepath.Join(cache, "gavel", "prepare"), step, tools); err != nil {
			return Environment{}, err
		}
	}
	return Environment{project: tools.Environment}, nil
}

func (s *Session) plan(ctx context.Context, target Target) ([]Step, error) {
	family := Toolchain(target.Name)
	dir, err := target.projectDir(family)
	if err != nil {
		return nil, err
	}
	config, _ := target.Config.PrepareFor(target.Category, target.Name)
	encoded, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	key := dir + "\x00" + target.Name + "\x00" + string(encoded)
	if target.Name == "playwright" {
		key += "\x00" + target.WorkDir
	}
	if steps, ok := s.plans[key]; ok {
		return steps, nil
	}
	leased, err := leaseOf(dir)
	if err != nil {
		return nil, err
	}
	var steps []Step
	err = leased.exclusive(ctx, func() (err error) {
		steps, err = target.planProject(family, dir)
		return err
	})
	if err == nil {
		s.plans[key] = steps
	}
	return steps, err
}

func (s *Session) provision(ctx context.Context, target Target, cache string, step Step, inherited projectenv.Result) (projectenv.Result, error) {
	if result, ok := s.tools[step.dir]; ok {
		return result, nil
	}
	leased, err := leaseOf(step.dir)
	if err != nil {
		return projectenv.Result{}, err
	}
	var result projectenv.Result
	err = s.perform(step, func(out io.Writer) (status string, err error) {
		result, status, err = once(ctx, leased, "toolchains", func() (projectenv.Result, string, error) {
			return prepareToolchain(ctx, target, cache, step, inherited, out)
		})
		return status, err
	})
	if err == nil {
		s.tools[step.dir] = result
	}
	return result, err
}

func (s *Session) runStep(ctx context.Context, target Target, cache string, step Step, tools projectenv.Result) error {
	step.toolID = toolVersions(tools.Tools)
	identity, err := json.Marshal([]any{step.Command, step.cache, step.toolID})
	if err != nil {
		return err
	}
	key := step.dir + "\x00" + string(identity)
	if s.done[key] {
		return nil
	}
	leased, err := leaseOf(step.dir)
	if err != nil {
		return err
	}
	if err := s.perform(step, func(out io.Writer) (string, error) {
		_, status, err := once(ctx, leased, string(identity), func() (struct{}, string, error) {
			status, err := runArtifact(ctx, cache, target.cacheScope(step.dir), step, tools.Environment.Apply(os.Environ()), out)
			return struct{}{}, status, err
		})
		return status, err
	}); err != nil {
		return err
	}
	s.done[key] = true
	return nil
}

func (s *Session) perform(step Step, run func(io.Writer) (string, error)) error {
	fn := func(out io.Writer) error {
		start := time.Now()
		status, err := run(out)
		if err != nil {
			return fmt.Errorf("prepare %s: %w", step.Name, err)
		}
		_, err = fmt.Fprintf(out, "%s %s (%s)\n", status, step.Name, time.Since(start).Round(time.Millisecond))
		return err
	}
	if s.report != nil {
		return s.report(step, fn)
	}
	logger.Infof("===== prepare: %s =====", step.Name)
	return fn(os.Stderr)
}

const CacheScopeEnv = "GAVEL_PREPARE_SCOPE"

func (t Target) cacheScope(dir string) string {
	root := os.Getenv(CacheScopeEnv)
	if root == "" {
		root = t.Root
		if data, err := os.ReadFile(filepath.Join(t.Root, ".git")); err == nil {
			if gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: "); ok {
				if !filepath.IsAbs(gitdir) {
					gitdir = filepath.Join(t.Root, gitdir)
				}
				if common, err := os.ReadFile(filepath.Join(gitdir, "commondir")); err == nil {
					root = strings.TrimSpace(string(common))
					if !filepath.IsAbs(root) {
						root = filepath.Join(gitdir, root)
					}
				}
			}
		} else if dir, err := os.Stat(filepath.Join(t.Root, ".git")); err == nil && dir.IsDir() {
			root = filepath.Join(t.Root, ".git")
		}
	}
	rel, _ := filepath.Rel(t.Root, dir)
	return root + "\x00" + rel
}

type Environment struct{ project projectenv.Environment }

// ApplyProcess makes a toolchain visible to doctor's post-install checks.
func (e Environment) ApplyProcess() error { return ApplyEnvironment(e.project) }

func (e Environment) Variables() map[string]string {
	vars := maps.Clone(e.project.Set)
	if vars == nil {
		vars = map[string]string{}
	}
	for _, key := range e.project.Unset {
		vars[key] = ""
	}
	if len(e.project.PathPrepend) > 0 {
		vars["PATH"] = e.project.Path(os.Environ())
	}
	return vars
}

func (e Environment) Executable(name string) string {
	return executable(name, e.Environ())
}

func (e Environment) Environ() []string { return e.project.Apply(os.Environ()) }

func mergeEnvironment(base, override projectenv.Environment) projectenv.Environment {
	base.PathPrepend = append(override.PathPrepend, base.PathPrepend...)
	base.Unset = append(base.Unset, override.Unset...)
	if base.Set == nil {
		base.Set = map[string]string{}
	}
	maps.Copy(base.Set, override.Set)
	return base
}
