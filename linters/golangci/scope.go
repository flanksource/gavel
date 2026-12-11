package golangci

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/utils"
	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// Scope the native issue stream before golangci-lint applies fixes or caps.
// A path-except rule composes with the existing native exclusions and diff filters.
func (g *GolangciLint) scopeArgs(ctx context.Context, args []string) ([]string, func(), error) {
	scopes := g.Files
	if len(scopes) == 0 {
		scopes = g.Scopes
	}
	if !slices.ContainsFunc(scopes, func(path string) bool { return strings.HasSuffix(path, ".go") }) {
		return args, nil, nil
	}
	workDir, err := filepath.Abs(g.WorkDir)
	if err != nil {
		return nil, nil, err
	}
	targets := packageArgs(g.Files)
	configPath, nativeArgs, err := scopeConfigPath(workDir, targets, args)
	if err != nil {
		return nil, nil, err
	}
	config, err := readScopeConfig(configPath)
	if err != nil {
		return nil, nil, err
	}
	configDir := workDir
	if configPath != "" {
		configDir = filepath.Dir(configPath)
	}
	base, err := scopeBaseDir(ctx, workDir, configDir, config)
	if err != nil {
		return nil, nil, err
	}
	pattern, err := scopePattern(workDir, base, scopes)
	if err != nil {
		return nil, nil, err
	}
	if err := addScopeRule(config, pattern); err != nil {
		return nil, nil, err
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return nil, nil, fmt.Errorf("encode scoped config: %w", err)
	}
	nativeArgs, err = preserveNewSelection(ctx, workDir, config, nativeArgs)
	if err != nil {
		return nil, nil, err
	}
	// Preserve cfg-relative paths and ${config-path} for the original config.
	file, err := os.CreateTemp(configDir, ".gavel-golangci-*.yaml")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() {
		if err := os.Remove(file.Name()); err != nil {
			logger.Warnf("remove scoped golangci-lint config: %v", err)
		}
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		cleanup()
		return nil, nil, err
	}
	return slices.Insert(nativeArgs, 1, "--config="+file.Name()), cleanup, nil
}

func scopeConfigPath(workDir string, targets, args []string) (string, []string, error) {
	var configPath string
	var noConfig bool
	var nativeArgs []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		key, value, hasValue := strings.Cut(arg, "=")
		switch {
		case arg == "--":
			nativeArgs = append(nativeArgs, args[i:]...)
			i = len(args)
		case key == "--no-config":
			noConfig = true
			if hasValue {
				var err error
				noConfig, err = strconv.ParseBool(value)
				if err != nil {
					return "", nil, err
				}
			}
		case key == "--config" || key == "-c" || strings.HasPrefix(arg, "-c") && !strings.HasPrefix(arg, "--"):
			if key == "--config" || key == "-c" {
				if !hasValue {
					i++
					if i == len(args) {
						return "", nil, fmt.Errorf("%s requires a path", key)
					}
					value = args[i]
				}
			} else {
				value = arg[2:]
			}
			configPath = value
		default:
			nativeArgs = append(nativeArgs, arg)
		}
	}
	if noConfig {
		if configPath != "" {
			return "", nil, fmt.Errorf("can't combine --config with --no-config")
		}
		return "", nativeArgs, nil
	}
	if configPath != "" {
		if rest, ok := strings.CutPrefix(configPath, "~/"); ok {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", nil, err
			}
			configPath = filepath.Join(home, rest)
		}
		return pathAt(workDir, configPath), nativeArgs, nil
	}
	first := workDir
	if len(targets) > 0 {
		first = pathAt(workDir, targets[0])
		if info, err := os.Stat(first); err != nil || !info.IsDir() {
			first = filepath.Dir(first)
		}
	}
	dirs := []string{workDir}
	for dir := first; ; dir = filepath.Dir(dir) {
		dirs = append(dirs, dir)
		if dir == filepath.Dir(dir) {
			break
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, home)
	}
	for _, dir := range dirs {
		for _, name := range []string{".golangci.json", ".golangci.toml", ".golangci.yaml", ".golangci.yml"} {
			path := filepath.Join(dir, name)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path, nativeArgs, nil
			} else if err != nil && !errors.Is(err, os.ErrNotExist) {
				return "", nil, err
			}
		}
	}
	return "", nativeArgs, nil
}

func readScopeConfig(path string) (map[string]any, error) {
	if path == "" {
		return map[string]any{"version": "2"}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config map[string]any
	if filepath.Ext(path) == ".toml" {
		err = toml.Unmarshal(data, &config)
	} else {
		err = yaml.Unmarshal(data, &config)
	}
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if config == nil {
		return nil, fmt.Errorf("empty golangci-lint config %s", path)
	}
	return config, nil
}

func scopeBaseDir(ctx context.Context, workDir, configDir string, config map[string]any) (string, error) {
	run, _ := config["run"].(map[string]any)
	switch run["relative-path-mode"] {
	case nil, "", "cfg":
		return configDir, nil
	case "wd":
		return workDir, nil
	case "gomod":
		return workDir, nil // Gavel invokes golangci-lint from the module root.
	case "gitroot":
		cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
		cmd.Dir = workDir
		output, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("find golangci-lint Git root: %w", err)
		}
		return strings.TrimSpace(string(output)), nil
	default:
		return "", fmt.Errorf("invalid golangci-lint relative-path-mode %v", run["relative-path-mode"])
	}
}

func scopePattern(workDir, base string, scopes []string) (string, error) {
	var patterns []string
	for _, scope := range scopes {
		if scope == "" {
			continue
		}
		path := pathAt(workDir, scope)
		paths := []string{path}
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) && strings.ContainsAny(path, "*?[{") {
			var err error
			paths, err = doublestar.FilepathGlob(path)
			if err != nil {
				return "", fmt.Errorf("expand Go lint scope %q: %w", scope, err)
			}
		}
		for _, path := range paths {
			rel, err := filepath.Rel(base, path)
			if err != nil {
				return "", err
			}
			pattern := regexp.QuoteMeta(filepath.ToSlash(rel))
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				if rel == "." {
					pattern = `([^./]|\.[^./]|\.\.[^/]).*`
				} else {
					pattern += "(/.*)?"
				}
			}
			patterns = append(patterns, pattern)
		}
	}
	if len(patterns) == 0 {
		return "", fmt.Errorf("no Go files match the lint scope")
	}
	return "^(" + strings.Join(patterns, "|") + ")$", nil
}

// With --new and a clean tree, golangci-lint uses HEAD~. Check before
// creating the scoped config, which would itself count as an untracked file.
func preserveNewSelection(ctx context.Context, workDir string, config map[string]any, args []string) ([]string, error) {
	issues, _ := config["issues"].(map[string]any)
	onlyNew, _ := issues["new"].(bool)
	for _, arg := range args[1:] {
		if arg == "--" {
			break
		}
		key, value, hasValue := strings.Cut(arg, "=")
		switch key {
		case "--new-from-rev", "--new-from-merge-base", "--new-from-patch":
			return args, nil
		case "-n", "--new":
			onlyNew = true
			if hasValue {
				var err error
				onlyNew, err = strconv.ParseBool(value)
				if err != nil {
					return nil, err
				}
			}
		}
	}
	if !onlyNew || utils.FindGitRoot(workDir) == "" {
		return args, nil
	}
	for _, key := range []string{"new-from-rev", "new-from-merge-base", "new-from-patch"} {
		if value, _ := issues[key].(string); value != "" {
			return args, nil
		}
	}
	for _, gitArgs := range [][]string{{"diff", "--name-only", "--relative", "--"}, {"ls-files", "--others", "--exclude-standard"}} {
		cmd := exec.CommandContext(ctx, "git", gitArgs...)
		cmd.Dir = workDir
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("check Go lint diff scope: %w", err)
		}
		if len(out) != 0 {
			return args, nil
		}
	}
	return slices.Insert(args, 1, "--new-from-rev=HEAD~"), nil
}

func pathAt(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

func addScopeRule(config map[string]any, pattern string) error {
	node := config
	for _, key := range []string{"linters", "exclusions"} {
		if node[key] == nil {
			node[key] = map[string]any{}
		}
		next, ok := node[key].(map[string]any)
		if !ok {
			return fmt.Errorf("golangci-lint %s must be a mapping", key)
		}
		node = next
	}
	rules, ok := node["rules"].([]any)
	if node["rules"] != nil && !ok {
		return fmt.Errorf("golangci-lint exclusion rules must be a list")
	}
	node["rules"] = append(rules, map[string]any{"path-except": pattern, "text": "(?s).*"})
	return nil
}
