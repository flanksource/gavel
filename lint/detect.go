package lint

import "slices"

// DetectLinters returns the linters a run of opts would select, in registry
// order, by the same project-root discovery and config gating Execute and
// DryRun apply. It does not resolve executables: a linter missing locally can
// still be offloaded to a remote runner that has it. opts.RemoteLinters are
// not subtracted.
func DetectLinters(opts Options) ([]string, error) {
	if err := opts.Configure(); err != nil {
		return nil, err
	}
	if err := opts.captureConfigDir(); err != nil {
		return nil, err
	}
	opts.Selection = opts.ChangeSelection()
	var detected []string
	for _, g := range GroupFilesByGitRoot(opts) {
		groupOpts := opts
		groupOpts.WorkDir, groupOpts.Files = g.GitRoot, g.Files
		names, err := detectGroupLinters(groupOpts)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			if !slices.Contains(detected, name) {
				detected = append(detected, name)
			}
		}
	}
	return detected, nil
}

func detectGroupLinters(opts Options) ([]string, error) {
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
	var selected []string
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
			if ok, _ := shouldSelectLinter(inv.projectRoot, projectCfg, linter, explicit); !ok {
				continue
			}
			if scoped, _, err := scopeInvocation(inv, invOpts); err != nil {
				return nil, err
			} else if !scoped.skip {
				selected = append(selected, name)
				break
			}
		}
	}
	return selected, nil
}
