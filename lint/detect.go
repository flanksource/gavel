package lint

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/verify"
)

// DetectLinters returns the linters a run of opts would select, in registry
// order, by the same project-root discovery and config gating Execute and
// DryRun apply. It does not resolve executables: a linter missing locally can
// still be offloaded to a remote runner that has it. opts.RemoteLinters are
// not subtracted.
func DetectLinters(opts Options) ([]string, error) {
	selected, err := selectInvocations(opts)
	if err != nil {
		return nil, err
	}
	var detected []string
	for _, s := range selected {
		if name := s.inv.linter.Name(); !slices.Contains(detected, name) {
			detected = append(detected, name)
		}
	}
	return detected, nil
}

// PreparationTargets discovers the lint projects used by doctor without running linters.
func PreparationTargets(opts Options) ([]prepare.Target, error) {
	selected, err := selectInvocations(opts)
	if err != nil {
		return nil, err
	}
	targets := make([]prepare.Target, 0, len(selected))
	for _, s := range selected {
		targets = append(targets, prepare.Target{Category: "lint", Name: s.inv.linter.Name(), WorkDir: s.inv.projectRoot, Root: lintGitRoot(s.opts.WorkDir), Config: s.config})
	}
	return targets, nil
}

// LinterExecutable is where the executable of a linter DetectLinters selects
// resolves for one project root. Path is empty for a linter that runs
// in-process or needs no executable; Missing says why none was found.
type LinterExecutable struct {
	Linter      string `json:"linter"`
	ProjectRoot string `json:"projectRoot"`
	Path        string `json:"path,omitempty"`
	Missing     string `json:"missing,omitempty"`
}

// ResolveLinterExecutables resolves the executable of every linter
// DetectLinters selects, per project root, as a lint run would. With install
// a linter that installs itself on demand (golangci-lint with a config file)
// is installed; without it nothing is installed and such a linter reports
// Missing until it is.
func ResolveLinterExecutables(opts Options, install bool) ([]LinterExecutable, error) {
	selected, err := selectInvocations(opts)
	if err != nil {
		return nil, err
	}
	out := make([]LinterExecutable, 0, len(selected))
	for _, s := range selected {
		resolved, err := s.resolveExecutable(install)
		if err != nil {
			return nil, err
		}
		out = append(out, resolved)
	}
	return out, nil
}

// resolveExecutable resolves without installing first: a dry run names a
// required executable it did not find, and the on-demand install path of one
// it would install.
func (s selectedInvocation) resolveExecutable(install bool) (LinterExecutable, error) {
	resolve := func(dryRun bool) (string, string, error) {
		return s.inv.resolveExecutable(s.opts.Context, lintGitRoot(s.opts.WorkDir), s.config, dryRun)
	}
	out := LinterExecutable{Linter: s.inv.linter.Name(), ProjectRoot: s.inv.projectRoot}
	path, missing, err := resolve(true)
	switch {
	case err != nil || missing != "" || path == "":
	case !filepath.IsAbs(path):
		path, missing = "", path+" not found on PATH"
	case install && !fileExists(path):
		path, missing, err = resolve(false)
	case !fileExists(path):
		path, missing = "", "not installed; the lint run installs it at "+path
	}
	out.Path, out.Missing = path, missing
	return out, err
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// selectedInvocation is one linter invocation a run of opts would execute,
// with the options and project config it runs with.
type selectedInvocation struct {
	inv    linterInvocation
	opts   Options
	config verify.GavelConfig
}

func selectInvocations(opts Options) ([]selectedInvocation, error) {
	if err := opts.Configure(); err != nil {
		return nil, err
	}
	if err := opts.captureConfigDir(); err != nil {
		return nil, err
	}
	opts.Selection = opts.ChangeSelection()
	var selected []selectedInvocation
	for _, g := range GroupFilesByGitRoot(opts) {
		groupOpts := opts
		groupOpts.WorkDir, groupOpts.Files = g.GitRoot, g.Files
		group, err := selectGroupInvocations(groupOpts)
		if err != nil {
			return nil, err
		}
		selected = append(selected, group...)
	}
	return selected, nil
}

func selectGroupInvocations(opts Options) ([]selectedInvocation, error) {
	opts, skip, err := opts.WithChanges()
	if err != nil || skip {
		return nil, err
	}
	registry, err := opts.registry()
	if err != nil {
		return nil, err
	}
	requested, explicit, err := resolveRequestedLinters(registry, opts.Linters)
	if err != nil {
		return nil, err
	}
	var selected []selectedInvocation
	for _, name := range requested {
		linter, _ := registry.Get(name)
		invocations, err := partitionInvocations(resolveLinterInvocations(linter, opts), opts)
		if err != nil {
			return nil, err
		}
		for _, inv := range invocations {
			invOpts, projectCfg, _, _, err := inv.configuration(opts)
			if err != nil {
				return nil, err
			}
			if ok, _, err := inv.selectLinter(invOpts, projectCfg, explicit); err != nil {
				return nil, err
			} else if !ok {
				continue
			}
			scoped, _, err := scopeInvocation(inv, invOpts)
			if err != nil {
				return nil, err
			}
			if !scoped.skip {
				selected = append(selected, selectedInvocation{inv: scoped, opts: invOpts, config: projectCfg})
			}
		}
	}
	return selected, nil
}
