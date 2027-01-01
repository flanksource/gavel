package prepare

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/flanksource/commons/xdg"

	depsconfig "github.com/flanksource/deps/pkg/config"
	"github.com/flanksource/deps/pkg/installer"
	"github.com/flanksource/deps/pkg/projectenv"
)

// useToolchains provisions family's toolchain for the project in workDir, or every toolchain the project
// uses when family is empty. deps use fails when it cannot provide a version the project accepts.
func useToolchains(ctx context.Context, workDir, family string, out io.Writer) (projectenv.Result, error) {
	cfg, err := depsconfig.LoadDefaultConfig()
	if err != nil {
		return projectenv.Result{}, fmt.Errorf("deps use: %w", err)
	}
	cache, err := xdg.CacheDir()
	if err != nil {
		return projectenv.Result{}, fmt.Errorf("deps use: %w", err)
	}
	root := filepath.Join(cache, "gavel", "deps")
	options := installer.DefaultOptions()
	options.AppDir, options.BinDir, options.CacheDir = filepath.Join(root, "opt"), filepath.Join(root, "bin"), filepath.Join(root, "cache")
	opts := projectenv.Options{Directory: workDir, Config: cfg, Installer: options, Output: out}
	if family != "" {
		opts.Only = []string{family}
	}
	result, err := projectenv.Use(ctx, opts)
	if err != nil {
		return projectenv.Result{}, fmt.Errorf("deps use %s: %w", workDir, err)
	}
	// Python linters also run outside Python projects, which need no interpreter.
	if (family == ToolchainGo || family == ToolchainNode) && !slices.ContainsFunc(result.Tools, func(t projectenv.Tool) bool { return t.Name == family }) {
		return projectenv.Result{}, fmt.Errorf("deps use %s: the project does not say which %s it uses, so none was installed", workDir, family)
	}
	for _, tool := range result.Tools {
		fmt.Fprintf(out, "%s %s (%s)\n", tool.Name, tool.Version, tool.Path)
	}
	return result, nil
}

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
