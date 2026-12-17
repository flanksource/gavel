package parsers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/utils"
)

type TestLocation struct {
	File              string
	Line              int
	IsGinkgoBootstrap bool
}

// BuildTestLocationMap scans Go test files and builds a map of test names to locations.
// The key format is "TestName" for top-level tests.
func BuildTestLocationMap(dir string) (map[string]TestLocation, error) {
	locations := make(map[string]TestLocation)

	// Bounded: locations are keyed by bare test name, so a nested checkout's
	// copy of a test file would overwrite the real one's location.
	err := utils.WalkGitIgnoredBounded(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return err
		}

		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil // Skip unparseable files
		}

		ast.Inspect(node, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok {
				return true
			}
			if strings.HasPrefix(fn.Name.Name, "Test") {
				pos := fset.Position(fn.Pos())
				locations[fn.Name.Name] = TestLocation{
					File:              pos.Filename,
					Line:              pos.Line,
					IsGinkgoBootstrap: ContainsRunSpecs(fn),
				}
			}
			return true
		})
		return nil
	})

	return locations, err
}

// ContainsRunSpecs checks if a function body contains a call to RunSpecs,
// which indicates a Ginkgo bootstrap test function.
func ContainsRunSpecs(fn *ast.FuncDecl) bool {
	if fn.Body == nil {
		return false
	}
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch callee := call.Fun.(type) {
		case *ast.Ident:
			found = found || callee.Name == "RunSpecs"
		case *ast.SelectorExpr:
			found = found || callee.Sel.Name == "RunSpecs"
		}
		return !found
	})
	return found
}

// GinkgoBootstrap is the name of the Test function in dir, not below it, that calls RunSpecs.
func GinkgoBootstrap(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return "", fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") && ContainsRunSpecs(fn) {
				return fn.Name.Name, nil
			}
		}
	}
	return "", fmt.Errorf("no Test function calling RunSpecs in %s", dir)
}
