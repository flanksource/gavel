package testrunner

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/internal/changegraph"
	"github.com/flanksource/gavel/testrunner/parsers"
)

func (opts RunOptions) ChangeOptions() changeset.Options {
	return changeset.Options{Dir: opts.WorkDir, Changed: opts.Changed, Since: opts.Since, Files: opts.ChangedFiles}
}

func (opts RunOptions) ChangeSelection() *changeset.Selection {
	if opts.Selection != nil {
		return opts.Selection
	}
	return changeset.NewSelection(opts.ChangeOptions())
}

func (o *TestOrchestrator) selectChanges(packages map[Framework][]string) error {
	o.Selection = o.ChangeSelection()
	ctx := o.Context
	if ctx == nil {
		ctx = context.Background()
	}
	selected, err := o.Selection.Resolve(ctx, o.WorkDir)
	if err != nil {
		return err
	}
	if selected != nil {
		logger.Infof("%s", selected.Summary())
		if len(selected.Changes) == 0 {
			for framework := range packages {
				packages[framework] = nil
			}
			logger.Infof("Change selection: no applicable test work")
			return nil
		}
	}
	if (selected != nil || o.Cache) && (len(packages[parsers.GoTest]) > 0 || len(packages[parsers.Ginkgo]) > 0) {
		toolchain, needed, err := o.selectionToolchain(packages)
		if err != nil || !needed {
			return err
		}
		runtime, _, err := o.runtimeFor(parsers.GoTest, "")
		if err != nil {
			return err
		}
		if workspace, ok := runtime.Env["GOWORK"]; ok {
			if toolchain.Env == nil {
				toolchain.Env = os.Environ()
			}
			toolchain.Env = append(toolchain.Env, "GOWORK="+workspace)
		}
		o.selector, err = newSelectorContext(o.WorkDir, o.Tags, toolchain)
		if err != nil {
			return fmt.Errorf("initialize selector: %w", err)
		}
	}
	if selected != nil && o.selector != nil {
		for _, framework := range []Framework{parsers.GoTest, parsers.Ginkgo} {
			before := len(packages[framework])
			packages[framework], err = o.selector.filterByChangeGraph(packages[framework], selected.Paths(o.WorkDir))
			if err != nil {
				return err
			}
			logger.Infof("[%s] change-graph: %d → %d packages", framework, before, len(packages[framework]))
		}
	}
	return nil
}

func (o *TestOrchestrator) selectionToolchain(packages map[Framework][]string) (changegraph.GoToolchain, bool, error) {
	toolchain := changegraph.GoToolchain{Executable: "go"}
	if !o.Prepare || o.DryRun {
		return toolchain, true, nil
	}
	goFrameworks := []Framework{parsers.GoTest, parsers.Ginkgo}
	if o.Failed != "" {
		failed, err := FailedTestsByFramework(o.Dirs.StateRoot, o.Failed)
		if err != nil {
			return toolchain, false, err
		}
		goFrameworks = slices.DeleteFunc(goFrameworks, func(fw Framework) bool { return len(failed[fw]) == 0 })
	}
	if o.dispatched {
		// The rest are prepared by the shards that run them.
		packages = firstPackage(goFrameworks, packages)
	}
	if err := o.preparePackages(o.Context, goFrameworks, packages); err != nil {
		return toolchain, false, err
	}
	for _, framework := range goFrameworks {
		if pkgs := packages[framework]; len(pkgs) > 0 {
			env, _ := o.environment(framework, pkgs[0])
			return changegraph.GoToolchain{Executable: env.Executable("go"), Env: env.Environ()}, true, nil
		}
	}
	return toolchain, false, nil
}

func firstPackage(frameworks []Framework, packages map[Framework][]string) map[Framework][]string {
	for _, framework := range frameworks {
		if pkgs := packages[framework]; len(pkgs) > 0 {
			return map[Framework][]string{framework: pkgs[:1]}
		}
	}
	return nil
}
