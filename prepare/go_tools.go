package prepare

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"

	"golang.org/x/mod/modfile"
)

func (t Target) goTools(dir string, commands map[string]bool) ([]Step, error) {
	file := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	mod, err := modfile.Parse(file, data, nil)
	if err != nil {
		return nil, err
	}
	var steps []Step
	declared := map[string]string{}
	for _, tool := range mod.Tool {
		name := path.Base(tool.Path)
		if previous, ok := declared[name]; ok {
			return nil, fmt.Errorf("%s: tools %s and %s both install %s", file, previous, tool.Path, name)
		}
		declared[name] = tool.Path
		steps = append(steps, t.installTool(dir, name, tool.Path))
	}
	// Older modules invoke these generators directly, without a tool directive.
	for _, gen := range []struct{ pkg, module, version string }{
		{"golang.org/x/tools/cmd/goyacc", "golang.org/x/tools", "v0.52.0"},
		{"modernc.org/golex", "modernc.org/golex", "v1.1.0"},
	} {
		name := path.Base(gen.pkg)
		if !commands[name] || declared[name] != "" {
			continue
		}
		for _, req := range mod.Require {
			if req.Mod.Path == gen.module {
				gen.version = req.Mod.Version
			}
		}
		steps = append(steps, t.installTool(dir, name, gen.pkg+"@"+gen.version))
	}
	return steps, nil
}

func (t Target) installTool(dir, name, pkg string) Step {
	step := commandStep(t.label("go install "+name, dir), dir, "go", "install", pkg)
	step.binDir = filepath.Join(dir, ".gavel", "prepare", "bin")
	step.Run = func(ctx context.Context, out io.Writer) error {
		return step.run(ctx, os.Environ(), out)
	}
	return step
}

func (t Target) goGenerateSteps(dir string, g generators, steps []Step) ([]Step, error) {
	if len(g.commands) == 0 {
		return steps, nil
	}
	projects := g.projects
	if g.runNode() && !slices.Contains(projects, dir) {
		if _, err := os.Stat(filepath.Join(dir, "package.json")); err == nil {
			projects = append([]string{dir}, projects...)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	for _, project := range projects {
		prerequisites, err := t.nodeToolchainSteps(project)
		if err != nil {
			return nil, err
		}
		steps = append(steps, prerequisites...)
		if g.corepack[project] {
			prefix := filepath.Join(project, ".gavel", "prepare", "corepack")
			step := commandStep(t.label("corepack", project), project, "npm", "install", "--prefix", prefix,
				"--no-save", "--no-audit", "--no-fund", "--ignore-scripts", "corepack@0.36.0")
			step.binDir = filepath.Join(prefix, "node_modules", ".bin")
			step.ready = func(_ context.Context, _ Step, env []string) (bool, error) {
				return filepath.IsAbs(executable("corepack", env)), nil
			}
			steps = append(steps, step)
		}
	}
	return append(steps, commandStep(t.label("go generate", dir), dir, "go", "generate", "./...")), nil
}
