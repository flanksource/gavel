package testrunner

import (
	"fmt"
	"maps"
	"slices"

	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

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
	available, err := local.Cells()
	if err != nil {
		return nil, err
	}
	byName := map[string]verify.TestCell{}
	for _, cell := range available {
		byName[cell.Name] = cell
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

func (opts RunOptions) checkRerun(tests []parsers.Test) error {
	type identity struct {
		framework Framework
		pkg, name string
	}
	ran := map[identity]bool{}
	var visit func([]parsers.Test)
	visit = func(nodes []parsers.Test) {
		for _, t := range nodes {
			ran[identity{t.Framework, t.PackagePath, t.FullName()}] = true
			visit(t.Children)
		}
	}
	visit(tests)
	for fw, failures := range opts.scope.failures {
		if !opts.ownsFramework(fw) {
			continue
		}
		for _, test := range failures {
			if !test.PackageInterruption && !ran[identity{fw, test.PackagePath, test.FullName()}] {
				return fmt.Errorf("--failed: did not rerun %s %s %s", fw, test.PackagePath, test.FullName())
			}
		}
	}
	return nil
}
