// Package prepare readies a checkout for `gavel test|lint --prepare`: it
// provisions the project's toolchains with `deps use`, then runs each selected
// framework's and linter's pre-build steps (go generate, frozen-lockfile node
// installs, playwright browsers, or the steps .gavel.yaml configures instead).
package prepare

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"

	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/verify"
)

// Step is one preparation step, run in order before any framework or linter.
type Step struct {
	Name    string // shown in logs and the UI
	Command string // what it runs, for display
	Run     func(ctx context.Context, out io.Writer) error
}

// Options are the frameworks and linters a run is about to execute in WorkDir.
type Options struct {
	WorkDir    string
	Frameworks []string // any spelling --framework accepts
	Linters    []string
	Config     verify.GavelConfig
}

// The families whose toolchains `deps use` provisions, and whose built-in
// pre-build steps apply to a framework or linter.
var (
	goFamily     = []string{string(parsers.GoTest), string(parsers.Ginkgo), "golangci-lint", "uir"}
	nodeFamily   = []string{string(parsers.Vitest), string(parsers.Jest), string(parsers.Playwright), "eslint", "oxlint", "react-doctor", "tsc"}
	pythonFamily = []string{"ruff", "pyright"}
)

// phase orders the steps: dependency installs before the builds that use them.
type phase int

const (
	installPhase phase = iota
	buildPhase
)

type phased struct {
	phase phase
	step  Step
}

type subject struct{ category, name string }

// Plan lists the steps for opts: the toolchains first, then each framework's
// and linter's configured steps or, when none are configured, its built-in
// ones. A step shared by several frameworks (go generate for go test and
// golangci-lint) runs once.
func Plan(opts Options) ([]Step, error) {
	subjects, err := subjectsOf(opts)
	if err != nil {
		return nil, err
	}
	defaults := &defaultSteps{workDir: opts.WorkDir}
	var planned []phased
	toolchains, node := false, false
	for _, s := range subjects {
		configured, set := opts.Config.PrepareFor(s.category, s.name)
		toolchains = toolchains || set || inFamily(s.name, goFamily, nodeFamily, pythonFamily)
		node = node || inFamily(s.name, nodeFamily)
		if set {
			for _, hook := range configured {
				planned = append(planned, phased{buildPhase, shellStep(opts.WorkDir, s.name, hook)})
			}
			continue
		}
		steps, err := defaults.forSubject(s.name)
		if err != nil {
			return nil, err
		}
		planned = append(planned, steps...)
	}
	slices.SortStableFunc(planned, func(a, b phased) int { return int(a.phase) - int(b.phase) })
	var out []Step
	if toolchains {
		dirs := []string{opts.WorkDir}
		if node {
			// A node project below the root that is not one of its workspace
			// members is a project of its own, which `deps use` on the root
			// does not provision.
			lockDirs, err := runners.NodeLockfileDirs(opts.WorkDir)
			if err != nil {
				return nil, err
			}
			lockDirs = slices.DeleteFunc(lockDirs, func(dir string) bool { return dir == opts.WorkDir || !depsInstalls(dir) })
			if lockDirs, err = pinnedFirst(lockDirs); err != nil {
				return nil, err
			}
			dirs = append(dirs, lockDirs...)
		}
		out = append(out, toolchainStep(dirs))
	}
	seen := map[string]bool{}
	for _, p := range planned {
		if key := p.step.Name + "\x00" + p.step.Command; !seen[key] {
			seen[key] = true
			out = append(out, p.step)
		}
	}
	return out, nil
}

func subjectsOf(opts Options) ([]subject, error) {
	var subjects []subject
	for _, name := range opts.Frameworks {
		framework, err := parsers.ParseFramework(name)
		if err != nil {
			return nil, fmt.Errorf("prepare: %w", err)
		}
		subjects = append(subjects, subject{"test", string(framework)})
	}
	for _, name := range opts.Linters {
		subjects = append(subjects, subject{"lint", name})
	}
	return subjects, nil
}

// The toolchain families Toolchain names.
const (
	ToolchainGo     = "go"
	ToolchainNode   = "node"
	ToolchainPython = "python"
)

// Toolchain is the family whose toolchain `deps use` provisions for a
// framework or linter, by its canonical name, or "" when it needs none.
func Toolchain(name string) string {
	switch {
	case slices.Contains(goFamily, name):
		return ToolchainGo
	case slices.Contains(nodeFamily, name):
		return ToolchainNode
	case slices.Contains(pythonFamily, name):
		return ToolchainPython
	}
	return ""
}

func inFamily(name string, families ...[]string) bool {
	for _, family := range families {
		if slices.Contains(family, name) {
			return true
		}
	}
	return false
}

// shellStep runs a configured hook with `sh -c` in workDir.
func shellStep(workDir, owner string, hook verify.HookStep) Step {
	name := hook.Name
	if name == "" {
		name = owner + " prepare"
	}
	step := commandStep(name, workDir, "sh", "-c", hook.Run)
	step.Command = hook.Run
	return step
}

// commandStep runs argv in dir.
func commandStep(name, dir string, argv ...string) Step {
	return Step{Name: name, Command: strings.Join(argv, " "), Run: func(ctx context.Context, out io.Writer) error {
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = dir, out, out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s in %s: %w", strings.Join(argv, " "), dir, err)
		}
		return nil
	}}
}
