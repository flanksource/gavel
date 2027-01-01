package prepare

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Target is an actual test package or linter invocation selected for execution.
type Target struct {
	Category string
	Name     string
	WorkDir  string
	Root     string
	Config   verify.GavelConfig
}

func (t Target) plan() ([]Step, error) {
	family := Toolchain(t.Name)
	dir, err := t.projectDir(family)
	if err != nil {
		return nil, err
	}
	return t.planProject(family, dir)
}

func (t Target) planProject(family, dir string) ([]Step, error) {
	configured, set := t.Config.PrepareFor(t.Category, t.Name)
	var steps []Step
	if family == ToolchainNode {
		var err error
		steps, err = t.nodeToolchainSteps(dir)
		if err != nil {
			return nil, err
		}
	} else if len(configured) > 0 {
		// Configured commands can use any of the project's toolchains.
		steps = append(steps, t.toolchain(dir, ""))
	} else if family != "" {
		steps = append(steps, t.toolchain(dir, family))
	}
	if set && len(configured) == 0 {
		return steps, nil
	}
	if family == ToolchainGo {
		var g generators
		if !set {
			var err error
			g, err = goGeneratorProjects(dir)
			if err != nil {
				return nil, err
			}
		}
		// A module's tools are for its generators and configured commands. Tests and linters call none.
		if set || len(g.commands) > 0 {
			tools, err := t.goTools(dir, g.commands)
			if err != nil {
				return nil, err
			}
			steps = append(steps, tools...)
		}
		if !set {
			return t.goGenerateSteps(dir, g, steps)
		}
	}
	if set {
		for _, hook := range configured {
			steps = append(steps, shellStep(dir, t.Name, hook))
		}
		return steps, nil
	}
	return t.defaultSteps(family, dir, steps)
}

func (t Target) defaultSteps(family, dir string, steps []Step) ([]Step, error) {
	if family == ToolchainNode {
		if manager, _ := runners.DetectPackageManager(dir); manager == "yarn" || manager == "bun" {
			steps = append(steps, commandStep(t.label("node install", dir), dir, runners.NodeInstallArgs(manager)...))
		}
		if t.Name == string(parsers.Playwright) {
			cmd, prefix := runners.DetectPackageManager(t.WorkDir)
			step := commandStep(t.label("playwright browsers", t.WorkDir), t.WorkDir, append(append([]string{cmd}, prefix...), "playwright", "install")...)
			step.ready = playwrightInstalled
			steps = append(steps, step)
		}
	}
	return steps, nil
}

func (t Target) nodeToolchainSteps(dir string) ([]Step, error) {
	step := t.toolchain(dir, ToolchainNode)
	parent, err := nodeToolchainParent(t.Root, dir)
	if err != nil {
		return nil, err
	}
	if parent == "" {
		return []Step{step}, nil
	}
	step.inherits = true
	return []Step{t.toolchain(parent, ""), step}, nil
}

func (t Target) toolchain(dir, family string) Step {
	return Step{Name: t.label("toolchains", dir), Command: strings.TrimSpace("deps use " + dir + " " + family), dir: dir, provision: true, family: family}
}

func (t Target) label(name, dir string) string {
	return name + " " + t.projectLabel(dir)
}

func (t Target) projectLabel(dir string) string {
	if rel, err := filepath.Rel(t.Root, dir); err == nil && filepath.IsLocal(rel) {
		return rel
	}
	return dir
}

func (t Target) projectDir(family string) (string, error) {
	switch family {
	case ToolchainGo:
		if dir := utils.FindNearestGoModRoot(t.WorkDir); dir != "" {
			return dir, nil
		}
	case ToolchainNode:
		if dir := runners.NodeLockfileDir(t.WorkDir); dir != "" && within(t.Root, dir) {
			return dir, nil
		}
		for dir := t.WorkDir; within(t.Root, dir); dir = filepath.Dir(dir) {
			if info, err := os.Stat(filepath.Join(dir, "package.json")); err == nil && !info.IsDir() {
				return dir, nil
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}
	if !filepath.IsAbs(t.WorkDir) {
		return "", fmt.Errorf("invalid preparation work directory %q", t.WorkDir)
	}
	return t.WorkDir, nil
}
