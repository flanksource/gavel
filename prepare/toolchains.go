package prepare

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	depsconfig "github.com/flanksource/deps/pkg/config"
	"github.com/flanksource/deps/pkg/installer"
	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/testrunner/runners"
)

// toolchainStep provisions the toolchains the project's manifests ask for
// (go.mod, package.json, pom.xml, pyproject.toml, …) with `deps use`, and
// applies their environment to this process, which every later step and
// every framework and linter inherits.
func toolchainStep(workDir string) Step {
	return Step{Name: "toolchains", Command: "deps use " + workDir, Run: func(ctx context.Context, out io.Writer) error {
		result, err := useToolchains(ctx, workDir, out)
		if err != nil {
			return err
		}
		for _, tool := range result.Tools {
			fmt.Fprintf(out, "%s %s (%s)\n", tool.Name, tool.Version, tool.Path)
		}
		return ApplyEnvironment(result.Environment)
	}}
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
