// Package prepare readies a checkout for `gavel test|lint --prepare`: it
// provisions the project's toolchains with `deps use`, then runs each selected
// framework's and linter's pre-build steps (go generate, frozen-lockfile node
// installs, playwright browsers, or the steps .gavel.yaml configures instead).
package prepare

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// Step is one preparation step, run in order before any framework or linter.
type Step struct {
	Name      string // shown in logs and the UI
	Project   string // module or workspace relative to the checkout
	Command   string // what it runs, for display
	Run       func(ctx context.Context, out io.Writer) error
	dir       string
	argv      []string
	cache     *artifactSpec
	toolID    []string
	provision bool
	family    string
	inherits  bool
	ready     func(context.Context, Step, []string) (bool, error)
	binDir    string
	key       string
	// connections are given to the command when it runs, and are no part of
	// what its cached output depends on.
	connections []connectionuse.Use
}

func (s Step) run(ctx context.Context, environment []string, out io.Writer) error {
	if len(s.connections) == 0 {
		return s.runWith(ctx, environment, out)
	}
	return verify.WithHookConnections(ctx, verify.HookUses{Hook: s.Name, WorkDir: s.dir, Uses: s.connections}, func(env []string) error {
		if environment == nil {
			environment = os.Environ()
		}
		return s.runWith(ctx, slices.Concat(environment, env), out)
	})
}

func (s Step) runWith(ctx context.Context, environment []string, out io.Writer) error {
	if len(s.argv) == 0 || environment == nil {
		return s.Run(ctx, out)
	}
	argv := slices.Clone(s.argv)
	argv[0] = executable(argv[0], environment)
	if s.binDir != "" && s.argv[0] == "go" {
		environment = append(environment, "GOBIN="+s.binDir)
	}
	return runCommand(ctx, s.dir, argv, environment, out)
}

func executable(name string, environment []string) string {
	for _, pair := range environment {
		if path, ok := strings.CutPrefix(pair, "PATH="); ok {
			return ResolveExecutable(name, path)
		}
	}
	return name
}

func ResolveExecutable(name, path string) string {
	if strings.ContainsRune(name, os.PathSeparator) {
		return name
	}
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return candidate
		}
	}
	return name
}

// The families whose toolchains `deps use` provisions, and whose built-in
// pre-build steps apply to a framework or linter.
var (
	goFamily     = []string{string(parsers.GoTest), string(parsers.Ginkgo), "golangci-lint", "uir"}
	nodeFamily   = []string{string(parsers.Vitest), string(parsers.Jest), string(parsers.Playwright), "eslint", "oxlint", "react-doctor", "tsc"}
	pythonFamily = []string{"ruff", "pyright"}
)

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
	case name == ToolchainNode || slices.Contains(nodeFamily, name):
		return ToolchainNode
	case slices.Contains(pythonFamily, name):
		return ToolchainPython
	}
	return ""
}

// shellStep runs a configured hook with `sh -c` in workDir.
func shellStep(workDir, owner string, hook verify.PrepareStep) Step {
	name := hook.Name
	if name == "" {
		name = owner + " prepare"
	}
	step := commandStep(name, workDir, "sh", "-c", hook.Run)
	step.Command, step.connections = hook.Run, hook.Connections
	if len(hook.Inputs) > 0 || len(hook.Outputs) > 0 || len(hook.Env) > 0 {
		step.cache = &artifactSpec{Inputs: hook.Inputs, Outputs: hook.Outputs, Env: hook.Env}
	}
	return step
}

// commandStep runs argv in dir.
func commandStep(name, dir string, argv ...string) Step {
	return Step{Name: name, Command: strings.Join(argv, " "), dir: dir, argv: argv, Run: func(ctx context.Context, out io.Writer) error {
		return runCommand(ctx, dir, argv, nil, out)
	}}
}

func runCommand(ctx context.Context, dir string, argv, env []string, out io.Writer) error {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = dir, env, out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s in %s: %w", strings.Join(argv, " "), dir, err)
	}
	return nil
}
