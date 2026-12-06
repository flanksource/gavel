package doctor

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	clickyexec "github.com/flanksource/clicky/exec"
	"github.com/flanksource/gavel/lint"
	"github.com/flanksource/gavel/lint/shims"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/testrunner/runners"
)

// probeTimeout bounds one `<tool> --version`.
const probeTimeout = 15 * time.Second

const (
	fixHint = "--fix provisions it with deps use, as every remote job's --prepare does"
	gitHint = "install or upgrade git; on a Debian or Ubuntu runner: gavel remote update <runner> --dependencies"
)

// tool is one executable a toolchain needs and how to ask its version.
type tool struct {
	name string
	args []string
	hint string
}

// toolchainTools are the executables each family needs; node's package
// managers come from the checkout's lockfiles.
var toolchainTools = map[string][]tool{
	prepare.ToolchainGo:     {{"go", []string{"version"}, fixHint}},
	prepare.ToolchainNode:   {{"node", []string{"--version"}, fixHint}},
	prepare.ToolchainPython: {{"uv", []string{"--version"}, fixHint}, {"python3", []string{"--version"}, fixHint}},
}

// checkToolchains checks git, then each toolchain the subjects (frameworks
// and linters) need, in family order.
func checkToolchains(ctx context.Context, workDir string, subjects []string) ([]Check, error) {
	needs := map[string][]string{}
	for _, subject := range subjects {
		if family := prepare.Toolchain(subject); family != "" {
			needs[family] = append(needs[family], subject)
		}
	}
	checks := []Check{checkGit(ctx)}
	for _, family := range []string{prepare.ToolchainGo, prepare.ToolchainNode, prepare.ToolchainPython} {
		if len(needs[family]) == 0 {
			continue
		}
		tools := toolchainTools[family]
		if family == prepare.ToolchainNode {
			managers, err := packageManagers(workDir)
			if err != nil {
				return nil, err
			}
			tools = append(slices.Clone(tools), managers...)
		}
		for _, t := range tools {
			c := probe(ctx, t)
			c.For = needs[family]
			checks = append(checks, c)
		}
	}
	return checks, nil
}

// packageManagers are the package managers the checkout's node lockfiles pin.
func packageManagers(workDir string) ([]tool, error) {
	dirs, err := runners.NodeLockfileDirs(workDir)
	if err != nil {
		return nil, fmt.Errorf("doctor: %w", err)
	}
	var tools []tool
	for _, dir := range dirs {
		manager, _ := runners.DetectPackageManager(dir)
		if !slices.ContainsFunc(tools, func(t tool) bool { return t.name == manager }) {
			tools = append(tools, tool{manager, []string{"--version"}, fixHint})
		}
	}
	return tools, nil
}

// checkGit checks git, which every remote job's checkout needs, against the
// release gavel recommends.
func checkGit(ctx context.Context) Check {
	c := probe(ctx, tool{"git", []string{"--version"}, gitHint})
	if c.Status != StatusOK {
		return c
	}
	why, err := serve.GitTooOld(c.Version)
	switch {
	case err != nil:
		c.Status, c.Detail, c.Hint = StatusFailed, err.Error(), gitHint
	case why != "":
		c.Status, c.Detail, c.Hint = StatusFailed, why, gitHint
	}
	return c
}

// probe finds t on PATH and runs it for its version: the first line it prints.
func probe(ctx context.Context, t tool) Check {
	c := Check{Kind: KindToolchain, Name: t.name}
	path, err := shims.LookPath(t.name)
	if err != nil {
		c.Status, c.Detail, c.Hint = StatusMissing, "not found on PATH", t.hint
		return c
	}
	c.Path = path
	result := clickyexec.NewExec(path, t.args...).WithoutShell().WithContext(ctx).WithTimeout(probeTimeout).Run().Result()
	version, _, _ := strings.Cut(strings.TrimSpace(result.Stdout+"\n"+result.Stderr), "\n")
	if !result.IsOk() {
		c.Status, c.Detail, c.Hint = StatusFailed, fmt.Sprintf("%s %s exited %d: %v: %s", t.name, strings.Join(t.args, " "), result.ExitCode, result.Error, version), t.hint
		return c
	}
	c.Status, c.Version = StatusOK, strings.TrimSpace(version)
	return c
}

// linterChecks is one check per linter and project root; a root other than
// workDir is named after the linter. The path is the executable the lint run
// starts, which may be a runner (node, pnpm) rather than the linter itself.
func linterChecks(workDir string, executables []lint.LinterExecutable) []Check {
	checks := make([]Check, 0, len(executables))
	for _, e := range executables {
		name := e.Linter
		if rel, err := filepath.Rel(workDir, e.ProjectRoot); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			name += " @ " + filepath.ToSlash(rel)
		}
		c := Check{Kind: KindLinter, Name: name, Path: e.Path, Status: StatusOK}
		switch {
		case e.Missing != "":
			c.Status, c.Detail, c.Hint = StatusMissing, e.Missing, linterHint(e.Linter)
		case e.Path == "":
			c.Detail = "runs in-process"
		}
		checks = append(checks, c)
	}
	return checks
}

// linterHint says how a missing linter gets installed.
func linterHint(linter string) string {
	switch prepare.Toolchain(linter) {
	case prepare.ToolchainNode:
		return "--fix installs the node dependencies that provide it (node_modules/.bin)"
	case prepare.ToolchainPython:
		return "--fix syncs the uv environment; add it to the project's dev dependencies if it is not there"
	}
	if linter == "golangci-lint" {
		return "--fix installs it, as the lint run does when a golangci config is present"
	}
	return "install " + linter + " on the host's PATH"
}
