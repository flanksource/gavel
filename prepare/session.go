package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/xdg"
	"github.com/flanksource/deps/pkg/projectenv"
)

type StepReporter func(Step, func(io.Writer) error) error
type Execute func(context.Context, StepReporter) error

// Session shares preparation among the selected tests and linters of one run.
type Session struct {
	// ReportPlan receives the distinct pending steps in execution order.
	ReportPlan func(context.Context, []Step, Execute) error
	report     StepReporter
	mu         sync.Mutex
	tools      map[string]projectenv.Result // by the provisioning step's key
	done       map[string]string            // completed step to the installed bin directory, if any
	plans      map[string][]Step
}

func NewSession(report StepReporter) *Session {
	return &Session{report: report, tools: map[string]projectenv.Result{}, done: map[string]string{}, plans: map[string][]Step{}}
}

func (s *Session) Ensure(ctx context.Context, target Target) (Environment, error) {
	envs, err := s.EnsureAll(ctx, []Target{target})
	if err != nil {
		return Environment{}, err
	}
	return envs[0], nil
}

// EnsureAll plans the selection up front and returns an environment per target.
func (s *Session) EnsureAll(ctx context.Context, targets []Target) ([]Environment, error) {
	cache, err := xdg.CacheDir()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	plans, pending, err := s.pending(targets)
	if err != nil {
		return nil, err
	}
	envs := make([]Environment, len(targets))
	run := func(ctx context.Context, report StepReporter) error {
		b := batch{Session: s, report: report, cache: filepath.Join(cache, "gavel", "prepare")}
		for i, target := range targets {
			env, err := b.execute(ctx, target, plans[i])
			if err != nil {
				return err
			}
			envs[i] = env
		}
		return nil
	}
	if s.ReportPlan != nil && len(pending) > 0 {
		err = s.ReportPlan(ctx, pending, run)
	} else {
		err = run(ctx, s.report)
	}
	return envs, err
}

type batch struct {
	*Session
	report StepReporter
	cache  string
}

func (s *batch) execute(ctx context.Context, target Target, steps []Step) (Environment, error) {
	var tools projectenv.Result
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return Environment{}, err
		}
		if step.provision {
			prepared, err := s.provision(ctx, target, step, tools)
			if err != nil {
				return Environment{}, err
			}
			tools.Environment = mergeEnvironment(tools.Environment, prepared.Environment)
			tools.Tools = append(tools.Tools, prepared.Tools...)
			continue
		}
		if err := s.runStep(ctx, target, step, tools); err != nil {
			return Environment{}, err
		}
		if bin := s.done[step.key]; bin != "" && !slices.Contains(tools.Environment.PathPrepend, bin) {
			tools.Environment.PathPrepend = append([]string{bin}, tools.Environment.PathPrepend...)
		}
	}
	return Environment{project: tools.Environment}, nil
}

func (s *Session) pending(targets []Target) ([][]Step, []Step, error) {
	plans := make([][]Step, len(targets))
	var pending []Step
	seen := make(map[string]bool)
	for i, target := range targets {
		steps, err := s.plan(target)
		if err != nil {
			return nil, nil, err
		}
		plans[i] = steps
		for _, step := range steps {
			if _, done := s.done[step.key]; done || seen[step.key] {
				continue
			}
			seen[step.key] = true
			pending = append(pending, step)
		}
	}
	return plans, pending, nil
}

func (s *Session) plan(target Target) ([]Step, error) {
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
	steps, err := target.planProject(family, dir)
	if err != nil {
		return nil, err
	}
	// A provisioned directory has one immutable toolchain per session. Use
	// its identity here, before the actual tool versions are available.
	var sources []string
	for i := range steps {
		step := &steps[i]
		step.Project = target.projectLabel(step.dir)
		if step.provision {
			step.key = step.dir + "\x00" + step.family
			sources = append(sources, step.key)
			continue
		}
		id, err := json.Marshal([]any{step.dir, step.Command, step.cache, sources})
		if err != nil {
			return nil, err
		}
		step.key = string(id)
	}
	s.plans[key] = steps
	return steps, nil
}

func (s *batch) provision(ctx context.Context, target Target, step Step, inherited projectenv.Result) (projectenv.Result, error) {
	if result, ok := s.tools[step.key]; ok {
		return result, nil
	}
	var result projectenv.Result
	err := s.perform(step, func(out io.Writer) (status string, err error) {
		result, status, err = prepareToolchain(ctx, target, s.cache, step, inherited, out)
		return status, err
	})
	if err == nil {
		s.tools[step.key] = result
		s.done[step.key] = ""
	}
	return result, err
}

func (s *batch) runStep(ctx context.Context, target Target, step Step, tools projectenv.Result) error {
	if _, done := s.done[step.key]; done {
		return nil
	}
	step.toolID = toolVersions(tools.Tools)
	var binDir string
	if err := s.perform(step, func(out io.Writer) (string, error) {
		status, err := runArtifact(ctx, s.cache, target.cacheScope(step.dir), step, tools.Environment.Apply(os.Environ()), out)
		if status == "ran" {
			binDir = step.binDir
		}
		return status, err
	}); err != nil {
		return err
	}
	s.done[step.key] = binDir
	return nil
}

func (s *batch) perform(step Step, run func(io.Writer) (string, error)) error {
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
