package prepare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	depsconfig "github.com/flanksource/deps/pkg/config"
	"github.com/flanksource/deps/pkg/installer"
	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/testrunner/runners"
)

// toolchainStep provisions the toolchains each project's manifests ask for
// (go.mod, package.json, pom.xml, pyproject.toml, …) with `deps use` in each
// of dirs, which also installs an npm or pnpm project's dependencies, and
// applies each project's environment to this process in turn, so every later
// step and every framework and linter inherits them.
func toolchainStep(dirs []string) Step {
	commands := make([]string, len(dirs))
	for i, dir := range dirs {
		commands[i] = "deps use " + dir
	}
	return Step{Name: "toolchains", Command: strings.Join(commands, " && "), Run: func(ctx context.Context, out io.Writer) error {
		results := make([]projectenv.Result, len(dirs))
		for i, dir := range dirs {
			var err error
			if results[i], err = useToolchains(ctx, dir, out); err != nil {
				return err
			}
			// `deps use` reuses a satisfying tool on PATH, so a project that
			// pins nothing takes the toolchain an earlier project provisioned.
			if err := ApplyEnvironment(results[i].Environment); err != nil {
				return err
			}
		}
		tools, err := sharedToolchain(results)
		if err != nil {
			return err
		}
		for _, tool := range tools {
			fmt.Fprintf(out, "%s %s (%s)\n", tool.Name, tool.Version, tool.Path)
		}
		return nil
	}}
}

// depsInstalls reports whether `deps use` installs the dependencies of the
// node project whose lockfile is in dir: it supports npm and pnpm, not yarn
// or bun.
func depsInstalls(dir string) bool {
	manager, _ := runners.DetectPackageManager(dir)
	return manager == "npm" || manager == "pnpm"
}

// pinnedFirst orders node projects so those that pin their node or package
// manager are provisioned before those that take whatever is on PATH.
func pinnedFirst(dirs []string) ([]string, error) {
	var pinned, unpinned []string
	for _, dir := range dirs {
		var manifest struct {
			PackageManager string `json:"packageManager"`
			Engines        struct {
				Node string `json:"node"`
			} `json:"engines"`
		}
		data, err := os.ReadFile(filepath.Join(dir, "package.json"))
		if err != nil {
			return nil, fmt.Errorf("deps use: %w", err)
		}
		if err := json.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("deps use: parse %s/package.json: %w", dir, err)
		}
		isPinned := manifest.PackageManager != "" || manifest.Engines.Node != ""
		for _, name := range []string{".nvmrc", ".node-version"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				isPinned = true
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, fmt.Errorf("deps use: %w", err)
			}
		}
		if isPinned {
			pinned = append(pinned, dir)
		} else {
			unpinned = append(unpinned, dir)
		}
	}
	return append(pinned, unpinned...), nil
}

// sharedToolchain is the tools of several `deps use` projects, each once.
// Every step and run shares one environment, so projects needing different
// versions of a tool, or different values of a variable, are refused.
func sharedToolchain(results []projectenv.Result) ([]projectenv.Tool, error) {
	tools := []projectenv.Tool{}
	set := map[string]string{}
	owner := map[string]string{}
	for _, result := range results {
		for _, tool := range result.Tools {
			i := slices.IndexFunc(tools, func(t projectenv.Tool) bool { return t.Name == tool.Name })
			if i < 0 {
				tools, owner["tool "+tool.Name] = append(tools, tool), result.ProjectDir
			} else if tools[i].Version != tool.Version {
				return nil, fmt.Errorf("deps use: %s needs %s %s but %s needs %s; every prepare step and run shares one PATH",
					result.ProjectDir, tool.Name, tool.Version, owner["tool "+tool.Name], tools[i].Version)
			}
		}
		for key, value := range result.Environment.Set {
			if previous, ok := set[key]; ok && previous != value {
				return nil, fmt.Errorf("deps use: %s sets %s=%s but %s sets %s=%s",
					result.ProjectDir, key, value, owner["env "+key], key, previous)
			}
			set[key], owner["env "+key] = value, result.ProjectDir
		}
	}
	return tools, nil
}

func useToolchains(ctx context.Context, workDir string, out io.Writer) (projectenv.Result, error) {
	cfg, err := depsconfig.LoadDefaultConfig()
	if err != nil {
		return projectenv.Result{}, fmt.Errorf("deps use: %w", err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return projectenv.Result{}, fmt.Errorf("deps use: %w", err)
	}
	root := filepath.Join(cache, "gavel", "deps")
	options := installer.DefaultOptions()
	options.AppDir, options.BinDir, options.CacheDir = filepath.Join(root, "opt"), filepath.Join(root, "bin"), filepath.Join(root, "cache")
	result, err := projectenv.Use(ctx, projectenv.Options{Directory: workDir, Config: cfg, Installer: options, Output: out})
	if err != nil {
		return projectenv.Result{}, fmt.Errorf("deps use %s: %w", workDir, err)
	}
	return result, nil
}

// ApplyEnvironment applies a `deps use` environment to this process.
func ApplyEnvironment(env projectenv.Environment) error {
	path := env.Path(os.Environ())
	for _, key := range env.Unset {
		if err := os.Unsetenv(key); err != nil {
			return err
		}
	}
	for key, value := range env.Set {
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	if len(env.PathPrepend) == 0 {
		return nil
	}
	return os.Setenv("PATH", path)
}

func nodeInstall(dir string) func(context.Context, io.Writer) error {
	return func(ctx context.Context, out io.Writer) error {
		return runners.InstallNodeDependencies(ctx, dir, out)
	}
}
