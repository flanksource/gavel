package main

import (
	"cmp"
	"path/filepath"
	"slices"

	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/testrunner"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// packageRef is a package as one framework runs it.
type packageRef struct {
	dir       string
	framework parsers.Framework
}

// refOf is the package of a test. Go test and ginkgo run a package together.
func refOf(framework parsers.Framework, dir string) packageRef {
	if framework == parsers.Ginkgo {
		framework = parsers.GoTest
	}
	return packageRef{dir: dir, framework: framework}
}

func shardPackages(shard router.Shard, gitRoot string) map[packageRef]bool {
	packages := map[packageRef]bool{}
	for _, unit := range shard.Units {
		for _, path := range unitPaths(unit) {
			for _, framework := range testrunner.UnitFrameworks(unit) {
				packages[refOf(framework, filepath.Join(gitRoot, path))] = true
			}
		}
	}
	return packages
}

// handedOut moves the packages of batch that runners were given, which this
// machine's run shows as pending until it ends, to those runners. There each
// stands for its tests until the runner shows some.
func handedOut(parts []remoteTests, batch []parsers.Test) ([]remoteTests, []parsers.Test) {
	parts = slices.Clone(parts)
	for i, part := range parts {
		if len(part.packages) == 0 {
			continue
		}
		var waiting []parsers.Test
		batch, waiting = takePending(batch, part)
		if part.settled {
			continue
		}
		shown := map[packageRef]bool{}
		for _, leaf := range collectLeaves(part.tests, func(test parsers.Test) bool { return test.PackagePath != "" }) {
			shown[testPackage(leaf, part.root)] = true
		}
		waiting = slices.DeleteFunc(waiting, func(test parsers.Test) bool { return shown[testPackage(test, part.root)] })
		parts[i].tests = slices.Concat(part.tests, waiting)
	}
	return parts, batch
}

// testPackage is the package of a test, whose path is relative to root when it
// names no work dir, as in the live tests of an older gavel.
func testPackage(test parsers.Test, root string) packageRef {
	return refOf(test.Framework, filepath.Join(cmp.Or(test.WorkDir, root), test.PackagePath))
}

// takePending splits off the packages of part that tests has as pending.
func takePending(tests []parsers.Test, part remoteTests) (kept, taken []parsers.Test) {
	for _, test := range tests {
		if len(test.Children) == 0 {
			if test.Pending && part.packages[testPackage(test, part.root)] {
				taken = append(taken, test)
			} else {
				kept = append(kept, test)
			}
			continue
		}
		children, moved := takePending(test.Children, part)
		if len(moved) == 0 {
			kept = append(kept, test)
			continue
		}
		taken = append(taken, moved...)
		if len(children) > 0 {
			test.Children = children
			kept = append(kept, rolledUp(test))
		}
	}
	return kept, taken
}
