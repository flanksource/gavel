package prepare

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/utils"
)

// defaultSteps discovers the built-in steps once per family and run.
type defaultSteps struct {
	workDir    string
	goSteps    []phased
	nodeSteps  []phased
	playwright []phased
	scanned    map[string]bool
}

func (d *defaultSteps) forSubject(name string) ([]phased, error) {
	if d.scanned == nil {
		d.scanned = map[string]bool{}
	}
	var out []phased
	for _, family := range []struct {
		key     string
		members []string
		steps   *[]phased
		scan    func() ([]phased, error)
	}{
		{"go", goFamily, &d.goSteps, d.goGenerate},
		{"node", nodeFamily, &d.nodeSteps, d.nodeInstalls},
		{"playwright", []string{string(parsers.Playwright)}, &d.playwright, d.playwrightBrowsers},
	} {
		if !slices.Contains(family.members, name) {
			continue
		}
		if !d.scanned[family.key] {
			steps, err := family.scan()
			if err != nil {
				return nil, err
			}
			*family.steps, d.scanned[family.key] = steps, true
		}
		out = append(out, *family.steps...)
	}
	return out, nil
}

// goGenerate runs `go generate ./...` in each module whose packages declare a
// //go:generate directive; modules without one need no step.
func (d *defaultSteps) goGenerate() ([]phased, error) {
	modules, err := goGenerateModules(d.workDir)
	if err != nil {
		return nil, err
	}
	var steps []phased
	for _, module := range modules {
		steps = append(steps, phased{buildPhase, commandStep("go generate "+d.rel(module), module, "go", "generate", "./...")})
	}
	return steps, nil
}

// nodeInstalls installs each yarn and bun lockfile under workDir exactly as it
// pins; the toolchain step's `deps use` installs the npm and pnpm ones.
func (d *defaultSteps) nodeInstalls() ([]phased, error) {
	dirs, err := runners.NodeLockfileDirs(d.workDir)
	if err != nil {
		return nil, err
	}
	var steps []phased
	for _, dir := range dirs {
		if depsInstalls(dir) {
			continue
		}
		manager, _ := runners.DetectPackageManager(dir)
		steps = append(steps, phased{installPhase, Step{
			Name: "node install " + d.rel(dir), Command: strings.Join(runners.NodeInstallArgs(manager), " "),
			Run: nodeInstall(dir),
		}})
	}
	return steps, nil
}

// playwrightBrowsers downloads the browsers each playwright package's
// @playwright/test version expects (no --with-deps: that needs root).
func (d *defaultSteps) playwrightBrowsers() ([]phased, error) {
	dirs, err := runners.PlaywrightPackageDirs(d.workDir)
	if err != nil {
		return nil, err
	}
	var steps []phased
	for _, dir := range dirs {
		command, prefix := runners.DetectPackageManager(dir)
		argv := append(append([]string{command}, prefix...), "playwright", "install")
		steps = append(steps, phased{buildPhase, commandStep("playwright browsers "+d.rel(dir), dir, argv...)})
	}
	return steps, nil
}

func (d *defaultSteps) rel(dir string) string {
	if rel, err := filepath.Rel(d.workDir, dir); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return dir
}

// goGenerateModules are the module roots (the nearest go.mod at or above each
// package) of the packages under root that declare //go:generate, skipping
// the directories `go generate ./...` skips.
func goGenerateModules(root string) ([]string, error) {
	var modules []string
	err := utils.WalkGitIgnoredBounded(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && skippedByGoTool(entry.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		declares, err := declaresGoGenerate(path)
		if err != nil || !declares {
			return err
		}
		module, err := goModuleRoot(filepath.Dir(path))
		if err != nil {
			return err
		}
		if !slices.Contains(modules, module) {
			modules = append(modules, module)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("find //go:generate under %s: %w", root, err)
	}
	slices.Sort(modules)
	return modules, nil
}

func skippedByGoTool(name string) bool {
	return name == "vendor" || name == "testdata" || name == "node_modules" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

func declaresGoGenerate(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return bytes.HasPrefix(data, []byte("//go:generate ")) || bytes.Contains(data, []byte("\n//go:generate ")), nil
}

func goModuleRoot(dir string) (string, error) {
	for cur := dir; ; cur = filepath.Dir(cur) {
		if _, err := os.Stat(filepath.Join(cur, "go.mod")); err == nil {
			return cur, nil
		}
		if filepath.Dir(cur) == cur {
			return "", fmt.Errorf("%s declares //go:generate but is in no Go module", dir)
		}
	}
}
