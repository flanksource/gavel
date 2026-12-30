package testrunner

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

type preparedPackage struct {
	framework Framework
	path      string
}

type preparedPackages struct {
	mu           sync.RWMutex
	environments map[preparedPackage]prepare.Environment
}

func (o *TestOrchestrator) preparePackages(ctx context.Context, frameworks []Framework, packages map[Framework][]string) error {
	if !o.Prepare {
		return nil
	}
	o.startPreparation()
	if ctx == nil {
		ctx = context.Background()
	}
	for _, framework := range frameworks {
		for _, pkg := range packages[framework] {
			if err := o.preparePackage(ctx, framework, pkg); err != nil {
				return err
			}
		}
	}
	return nil
}

func (o *TestOrchestrator) preparePackage(ctx context.Context, framework Framework, pkg string) error {
	if _, ok := o.environment(framework, pkg); ok {
		return nil
	}
	target, err := o.preparationTarget(framework, pkg)
	if err != nil {
		return err
	}
	env, err := o.Preparation.Ensure(ctx, target)
	if err != nil {
		return err
	}
	o.prepared.mu.Lock()
	defer o.prepared.mu.Unlock()
	o.prepared.environments[preparedPackage{framework, pkg}] = env
	return nil
}

// startPreparation makes what preparePackages fills. Dispatched shards prepare
// side by side, so it must have run before they do.
func (o *TestOrchestrator) startPreparation() {
	if o.Preparation == nil {
		o.Preparation = prepare.NewSession(nil)
	}
	if o.prepared == nil {
		o.prepared = &preparedPackages{environments: map[preparedPackage]prepare.Environment{}}
	}
}

// environment is what preparing pkg gave, if it was prepared.
func (o *TestOrchestrator) environment(framework Framework, pkg string) (prepare.Environment, bool) {
	if o.prepared == nil {
		return prepare.Environment{}, false
	}
	o.prepared.mu.RLock()
	defer o.prepared.mu.RUnlock()
	env, ok := o.prepared.environments[preparedPackage{framework, pkg}]
	return env, ok
}

func (o *TestOrchestrator) preparationTarget(framework Framework, pkg string) (prepare.Target, error) {
	dir := pkg
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(o.WorkDir, dir)
	}
	root := o.Dirs.GitRoot
	if root == "" {
		root = utils.FindGitRoot(o.WorkDir)
	}
	if root == "" {
		root = o.WorkDir
	}
	config, err := verify.LoadGavelConfig(verify.RuntimeConfigDirectory(dir, o.runtimeConfigDir))
	if err != nil {
		return prepare.Target{}, err
	}
	return prepare.Target{Category: "test", Name: string(framework), WorkDir: dir, Root: root, Config: config}, nil
}

func (o *TestOrchestrator) discoverPackages(detected map[Framework]*runners.TestOptions) (map[Framework][]string, error) {
	base, err := o.baseTestOptions()
	if err != nil {
		return nil, err
	}
	selected := make(map[Framework][]string)
	for fw, opts := range detected {
		merged, err := base.Merge(*opts)
		if err != nil {
			return nil, err
		}
		detected[fw] = &merged
		runner, ok := o.registry.Get(fw)
		if !ok {
			return nil, fmt.Errorf("no runner registered for framework %s, registry = %s", fw, renderText(o.registry.Pretty()))
		}
		packages, err := runner.DiscoverPackages(merged)
		if err != nil {
			return nil, fmt.Errorf("failed to discover packages for %s: %w", fw, err)
		}
		selected[fw], err = o.configuredPackages(fw, packages)
		if err != nil {
			return nil, err
		}
	}
	if o.ExactPackages && detected[parsers.GoTest] != nil {
		o.untested = o.withoutTests(selected)
		selected[parsers.GoTest] = append(selected[parsers.GoTest], o.untested...)
	}
	return selected, nil
}

// withoutTests are the starting paths in which no selected framework has a package.
func (o *TestOrchestrator) withoutTests(selected map[Framework][]string) []string {
	known := map[string]bool{}
	for _, packages := range selected {
		for _, pkg := range packages {
			known[o.absolute(pkg)] = true
		}
	}
	var untested []string
	for _, path := range o.StartingPaths {
		if known[o.absolute(path)] {
			continue
		}
		if path != "." {
			path = "./" + strings.TrimPrefix(filepath.ToSlash(path), "./")
		}
		untested = append(untested, path)
	}
	return untested
}

// PreparationTargets discovers the projects used by doctor without running tests.
func PreparationTargets(opts RunOptions) ([]prepare.Target, error) {
	workDir, err := filepath.Abs(opts.WorkDir)
	if err != nil {
		return nil, err
	}
	opts.WorkDir = workDir
	opts.Recursive = true
	o := TestOrchestrator{RunOptions: opts, registry: DefaultRegistry(workDir)}
	detected, err := o.registry.DetectAll(workDir, o.testArgv())
	if err != nil {
		return nil, err
	}
	if len(opts.Frameworks) > 0 {
		detected, err = filterFrameworks(detected, opts.Frameworks)
		if err != nil {
			return nil, err
		}
	}
	packages, err := o.discoverPackages(detected)
	if err != nil {
		return nil, err
	}
	var targets []prepare.Target
	for _, framework := range parsers.AllFrameworks {
		for _, pkg := range packages[framework] {
			target, err := o.preparationTarget(framework, pkg)
			if err != nil {
				return nil, err
			}
			targets = append(targets, target)
		}
	}
	return targets, nil
}
