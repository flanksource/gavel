package testrunner

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// Local runs combine shards and omit partitions when narrowed to paths.
func localCellIndex(local verify.TestConfig) (map[string]verify.TestCell, error) {
	available, err := local.Cells()
	if err != nil {
		return nil, err
	}
	if len(local.Partitions) > 0 {
		local.Partitions = nil
		narrowed, err := local.Cells()
		if err != nil {
			return nil, err
		}
		available = append(available, narrowed...)
	}
	byName := map[string]verify.TestCell{}
	for _, cell := range available {
		byName[cell.Name] = cell
	}
	return byName, nil
}

// Local runs combine shards. CI snapshots can instead name individual shards.
func (opts RunOptions) failedCells(local, configured verify.TestConfig) ([]verify.TestCell, error) {
	names := map[string]bool{}
	for _, tests := range opts.scope.failures {
		for _, test := range tests {
			if test.Cell != "" {
				names[test.Cell] = true
			}
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	byName, err := localCellIndex(local)
	if err != nil {
		return nil, err
	}
	var cells []verify.TestCell
	for _, name := range slices.Sorted(maps.Keys(names)) {
		cell, ok := byName[name]
		if !ok {
			cell, err = configured.Cell(name)
			if err != nil {
				return nil, fmt.Errorf("--failed: %w", err)
			}
		}
		cells = append(cells, cell)
	}
	return cells, nil
}

func (s cellScope) failuresForCell() map[Framework][]parsers.Test {
	result := map[Framework][]parsers.Test{}
	for fw, tests := range s.failures {
		for _, test := range tests {
			if test.Cell == "" || test.Cell == s.cell {
				result[fw] = append(result[fw], test)
			}
		}
	}
	return result
}

// A downloaded snapshot can come from a different checkout.
func relativeFailureRoots(tests []parsers.Test, root string) error {
	for i := range tests {
		test := &tests[i]
		if filepath.IsAbs(test.WorkDir) {
			rel, err := filepath.Rel(root, test.WorkDir)
			if err != nil {
				return err
			}
			test.WorkDir = rel
		}
		if err := relativeFailureRoots(test.Children, root); err != nil {
			return err
		}
	}
	return nil
}

type rerunPackage struct {
	framework Framework
	path      string
}

func (opts RunOptions) rerunPackage(fw Framework, dir, pkg string) rerunPackage {
	if dir == "" {
		dir = opts.WorkDir
	}
	if filepath.IsAbs(dir) {
		base := opts.Dirs.GitRoot
		if base == "" {
			base = opts.WorkDir
		}
		if rel, err := filepath.Rel(base, dir); err == nil {
			dir = rel
		}
	}
	return rerunPackage{fw, filepath.Join(dir, pkg)}
}

func (opts RunOptions) checkRerun(tests []parsers.Test) error {
	type identity struct {
		rerunPackage
		name string
	}
	ran := map[identity]bool{}
	var visit func([]parsers.Test)
	visit = func(nodes []parsers.Test) {
		for _, t := range nodes {
			ran[identity{opts.rerunPackage(t.Framework, t.WorkDir, t.PackagePath), t.FullName()}] = true
			visit(t.Children)
		}
	}
	visit(tests)
	for fw, failures := range opts.scope.failures {
		if !opts.ownsFramework(fw) {
			continue
		}
		for _, test := range failures {
			pkg := opts.rerunPackage(fw, test.WorkDir, test.PackagePath)
			if opts.scope.draw != nil && opts.scope.draw.delegated[pkg] {
				continue
			}
			if !test.PackageInterruption && !ran[identity{pkg, test.FullName()}] {
				return fmt.Errorf("--failed: did not rerun %s %s %s", fw, pkg.path, test.FullName())
			}
		}
	}
	return nil
}
