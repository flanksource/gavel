package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/testrunner/runners"
	"gopkg.in/yaml.v3"
)

const nodeToolsFile = "node_modules/.gavel-tools.json"
const nodeWorkspaceToken = "/__gavel_prepared_workspace__"

func nodeShim(path string) bool {
	return filepath.Base(filepath.Dir(path)) == ".bin" && within("node_modules", path)
}

func nodeTransient(path string) bool {
	return filepath.Dir(path) == "node_modules" && slices.Contains([]string{".vite", ".vite-temp", ".cache"}, filepath.Base(path))
}

func prepareToolchain(ctx context.Context, target Target, cache string, step Step, inherited projectenv.Result, out io.Writer) (projectenv.Result, string, error) {
	if step.family == ToolchainNode {
		manager, _ := runners.DetectPackageManager(step.dir)
		if manager == "yarn" || manager == "bun" {
			result, err := standaloneManager(ctx, step.dir, manager)
			return result, "ran", err
		}
	}
	spec, err := nodeArtifacts(step.dir, step.family)
	if err != nil {
		return projectenv.Result{}, "", err
	}
	install := func(out io.Writer) (projectenv.Result, error) {
		if step.inherits {
			return installWithInheritedTools(ctx, step.dir, inherited, out)
		}
		return useToolchains(ctx, step.dir, step.family, out)
	}
	if spec == nil {
		result, err := install(out)
		return result, "ran", err
	}
	step.cache = spec
	step.Command = "deps use"
	if step.inherits {
		step.toolID = toolVersions(inherited.Tools)
	}
	step.Run = func(_ context.Context, out io.Writer) error {
		result, err := install(out)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(step.dir, "node_modules"), 0o755); err != nil {
			return err
		}
		return writeNodeTools(step.dir, result)
	}
	scope := target.cacheScope(step.dir)
	status, err := runArtifact(ctx, cache, scope, step, nil, out)
	if err != nil {
		return projectenv.Result{}, "", err
	}
	result, valid, err := readNodeTools(step.dir)
	if err != nil {
		return projectenv.Result{}, "", err
	}
	if valid {
		return result, status, nil
	}
	result, err = install(out)
	if err != nil {
		return result, "", err
	}
	if err := writeNodeTools(step.dir, result); err != nil {
		return result, "", err
	}
	return result, "ran", nil
}

func toolVersions(tools []projectenv.Tool) []string {
	versions := make([]string, 0, len(tools))
	for _, tool := range tools {
		versions = append(versions, tool.Name+"@"+tool.Version)
	}
	return versions
}

func standaloneManager(ctx context.Context, dir, manager string) (projectenv.Result, error) {
	result := projectenv.Result{ProjectDir: dir}
	if _, err := exec.LookPath(manager); err != nil && manager == "yarn" {
		shims, err := runners.CorepackShims()
		if err != nil {
			return result, err
		}
		result.Environment.PathPrepend = []string{shims}
		result.Environment.Set = map[string]string{"COREPACK_ENABLE_DOWNLOAD_PROMPT": "0"}
	}
	env := result.Environment.Apply(os.Environ())
	path := executable(manager, env)
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Dir, cmd.Env = dir, env
	data, err := cmd.CombinedOutput()
	if err != nil {
		return result, fmt.Errorf("resolve %s in %s: %w: %s", manager, dir, err, strings.TrimSpace(string(data)))
	}
	result.Tools = []projectenv.Tool{{Name: manager, Path: path, Version: strings.TrimSpace(string(data))}}
	return result, nil
}

func nodeArtifacts(dir, family string) (*artifactSpec, error) {
	if family != ToolchainNode || strings.ContainsAny(dir, "\"'`$\\\n") {
		return nil, nil
	}
	lockfile, err := os.ReadFile(filepath.Join(dir, "pnpm-lock.yaml"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lock struct{ Importers map[string]yaml.Node }
	if err := yaml.Unmarshal(lockfile, &lock); err != nil {
		return nil, fmt.Errorf("read pnpm lockfile in %s: %w", dir, err)
	}
	importer, standalone := lock.Importers["."]
	if len(lock.Importers) != 1 || !standalone || hasLocalDependency(&importer) {
		return nil, nil
	}
	portable, err := portableNodeInputs(dir)
	if err != nil || !portable {
		return nil, err
	}
	return &artifactSpec{
		Inputs:  []string{"package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml", ".npmrc", ".pnpmfile.cjs", "pnpmfile.cjs", ".nvmrc", ".node-version", "patches/**/*"},
		Outputs: []string{"node_modules"},
		Env:     nodeInstallEnv(),
		Node:    true,
	}, nil
}

func hasLocalDependency(node *yaml.Node) bool {
	if node.Kind == yaml.ScalarNode {
		return strings.HasPrefix(node.Value, "file:") || strings.HasPrefix(node.Value, "link:") ||
			strings.HasPrefix(node.Value, "workspace:")
	}
	return slices.ContainsFunc(node.Content, hasLocalDependency)
}

func portableNodeInputs(dir string) (bool, error) {
	manifest, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false, err
	}
	var pkg struct{ Scripts map[string]string }
	if err := json.Unmarshal(manifest, &pkg); err != nil {
		return false, err
	}
	for _, script := range []string{"preinstall", "install", "postinstall", "prepare", "pnpm:devPreinstall"} {
		if pkg.Scripts[script] != "" {
			return false, nil
		}
	}
	for _, name := range []string{".pnpmfile.cjs", "pnpmfile.cjs"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			return false, nil
		} else if !os.IsNotExist(err) {
			return false, err
		}
	}
	return true, nil
}

func nodeInstallEnv() []string {
	keys := []string{"PATH", "CI", "NODE_ENV", "NODE_OPTIONS", "PNPM_HOME", "COREPACK_HOME"}
	for _, pair := range os.Environ() {
		key, _, _ := strings.Cut(pair, "=")
		if lower := strings.ToLower(key); strings.HasPrefix(lower, "npm_config_") || strings.HasPrefix(lower, "pnpm_") {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

type nodeTools struct {
	Tools       []projectenv.Tool
	Environment projectenv.Environment
	Binaries    map[string]string
}

func toolIdentity(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d/%d", info.Size(), info.ModTime().UnixNano()), nil
}

func writeNodeTools(dir string, result projectenv.Result) error {
	metadata := nodeTools{Tools: result.Tools, Environment: result.Environment, Binaries: map[string]string{}}
	metadata.Environment.PathPrepend = slices.Clone(metadata.Environment.PathPrepend)
	for index, path := range metadata.Environment.PathPrepend {
		if rel, err := filepath.Rel(dir, path); err == nil && filepath.IsLocal(rel) {
			metadata.Environment.PathPrepend[index] = "./" + rel
		}
	}
	for _, tool := range metadata.Tools {
		identity, err := toolIdentity(tool.Path)
		if err != nil {
			return err
		}
		metadata.Binaries[tool.Path] = identity
	}
	data, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, nodeToolsFile), data, 0o600)
}

func readNodeTools(dir string) (projectenv.Result, bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, nodeToolsFile))
	if err != nil {
		return projectenv.Result{}, false, err
	}
	var metadata nodeTools
	if err := json.Unmarshal(data, &metadata); err != nil {
		return projectenv.Result{}, false, err
	}
	for path, previous := range metadata.Binaries {
		if current, err := toolIdentity(path); err != nil || current != previous {
			return projectenv.Result{}, false, nil
		}
	}
	for i, path := range metadata.Environment.PathPrepend {
		if !filepath.IsAbs(path) {
			metadata.Environment.PathPrepend[i] = filepath.Join(dir, path)
		}
	}
	return projectenv.Result{ProjectDir: dir, Tools: metadata.Tools, Environment: metadata.Environment}, true, nil
}
