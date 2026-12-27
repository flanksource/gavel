package runners

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// isGoIgnoredDir reports whether the go tool ignores a directory and, with it,
// everything below it. `go help packages`: directory names beginning with "."
// or "_" are ignored, as are directories named "testdata".
//
// Discovery has to honour the same rule. A `_test.go` file under `testdata/` is
// a fixture for some other test to read, not a package: it is excluded from
// `./...`, is usually not even compilable on its own, and handing its directory
// to `go test` or `ginkgo` fails the run ("Found no test suites, did you forget
// to run `ginkgo bootstrap`?").
func isGoIgnoredDir(name string) bool {
	return name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

func matchesBuildConstraints(dir, name string, tags []string) (bool, error) {
	context := build.Default
	context.BuildTags = append([]string(nil), tags...)
	matched, err := context.MatchFile(dir, name)
	if err != nil {
		return false, fmt.Errorf("evaluate build constraints for %s: %w", filepath.Join(dir, name), err)
	}
	return matched, nil
}

// hasGinkgoImports reports whether the given Go file imports Ginkgo (v1 or
// v2). Uses the AST (ImportsOnly) so string literals that mention the import
// path in non-test code or other test files don't false-positive. Fails
// closed: parse errors return false so a malformed file is treated as
// "not ginkgo" — the Go runner will surface the parse error itself.
//
// Shared between Ginkgo.Detect/DiscoverPackages and GoTest's Ginkgo exclusion
// logic so the two agree on what "imports ginkgo" means.
func hasGinkgoImports(path string) bool {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		logger.V(2).Infof("ginkgo detect: parse %s: %v", path, err)
		return false
	}
	for _, imp := range file.Imports {
		if imp.Path == nil {
			continue
		}
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if importPath == "github.com/onsi/ginkgo" ||
			importPath == "github.com/onsi/ginkgo/v2" ||
			strings.HasPrefix(importPath, "github.com/onsi/ginkgo/v2/") {
			return true
		}
	}
	return false
}

var ErrNoGinkgoBootstrap = errors.New("no Test function calling RunSpecs")

// GinkgoBootstrap is the name of the Test function that calls RunSpecs in dir, not below it,
// among the files a build with tags includes.
func GinkgoBootstrap(dir string, tags []string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		matched, err := matchesBuildConstraints(dir, entry.Name(), tags)
		if err != nil {
			return "", err
		}
		if !matched {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return "", fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") && parsers.ContainsRunSpecs(fn) {
				return fn.Name.Name, nil
			}
		}
	}
	return "", fmt.Errorf("%w in %s with build tags %v", ErrNoGinkgoBootstrap, dir, tags)
}
