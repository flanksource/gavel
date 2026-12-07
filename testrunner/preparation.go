package testrunner

import (
	"context"
	"fmt"
	"path/filepath"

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

func (o *TestOrchestrator) preparePackages(frameworks []Framework, packages map[Framework][]string) error {
	if !o.Prepare {
		return nil
	}
	if o.Preparation == nil {
		o.Preparation = prepare.NewSession(nil)
	}
	if o.prepared == nil {
		o.prepared = map[preparedPackage]prepare.Environment{}
	}
	ctx := o.Context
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
	key := preparedPackage{framework, pkg}
	if _, ok := o.prepared[key]; ok {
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
	o.prepared[key] = env
	return nil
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
	return selected, nil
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
