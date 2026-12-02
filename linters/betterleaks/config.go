package betterleaks

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
	"github.com/hairyhenderson/toml"
)

// configFilenames is the list of filenames gavel searches for at each
// candidate directory. Both betterleaks and gitleaks ship with their own
// default names; we pick whichever is present.
var configFilenames = []string{
	".betterleaks.toml",
	"betterleaks.toml",
	".gitleaks.toml",
	"gitleaks.toml",
}

type configLayer struct {
	dir string
	cfg verify.GavelConfig
}

// DiscoverConfigs walks the standard gavel config hierarchy layer-by-layer
// (verify.GavelConfigDirs: home dir → git root's parent → git root → cwd), collecting the native betterleaks/gitleaks
// config in each directory plus any extra paths declared by that layer's
// `.gavel.yaml`. `secrets.configs` entries resolve from the directory
// containing the `.gavel.yaml` that declared them and must stay inside it; an
// entry that escapes is logged and skipped.
//
// Paths are deduped so the same file referenced twice only appears once.
// Non-existent paths are silently skipped — the caller treats an empty
// result as "no secrets config present, skip the linter".
func DiscoverConfigs(workDir string) []string {
	var candidates []string
	for _, layer := range discoverConfigLayers(workDir) {
		candidates = appendConfigsInDir(candidates, layer.dir)
		candidates = appendExtraConfigs(candidates, layer.dir, layer.cfg.Secrets.Configs)
	}

	seen := make(map[string]struct{}, len(candidates))
	out := make([]string, 0, len(candidates))
	for _, p := range candidates {
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = p
		}
		if _, ok := seen[abs]; ok {
			continue
		}
		seen[abs] = struct{}{}
		out = append(out, abs)
	}
	return out
}

func discoverConfigLayers(workDir string) []configLayer {
	sourceConfigs := make(map[string]verify.GavelConfig)
	if trace, err := verify.LoadGavelConfigTrace(workDir); err == nil {
		for _, source := range trace.Sources {
			sourceConfigs[source.Path] = source.Config
		}
	} else {
		logger.V(2).Infof("betterleaks: failed to load config trace for %s: %v", workDir, err)
	}

	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		absWorkDir = workDir
	}
	dirs := verify.GavelConfigDirs(absWorkDir)
	layers := make([]configLayer, 0, len(dirs))
	for _, dir := range dirs {
		layers = append(layers, configLayer{
			dir: dir.Dir,
			cfg: sourceConfigs[filepath.Join(dir.Dir, verify.GavelConfigFileName)],
		})
	}
	return layers
}

func appendConfigsInDir(acc []string, dir string) []string {
	for _, name := range configFilenames {
		p, err := utils.ResolveWithin(dir, name)
		if err != nil {
			logger.Warnf("betterleaks: skipping config %s in %s: %v", name, dir, err)
			continue
		}
		if _, err := os.Stat(p); err == nil {
			acc = append(acc, p)
			return acc
		}
	}
	return acc
}

func appendExtraConfigs(acc []string, baseDir string, extras []string) []string {
	for _, extra := range extras {
		resolved, err := utils.ResolveWithin(baseDir, extra)
		if err != nil {
			logger.Warnf("betterleaks: ignoring secrets.configs entry %q declared in %s: %v", extra, baseDir, err)
			continue
		}
		if _, err := os.Stat(resolved); err == nil {
			acc = append(acc, resolved)
		} else {
			logger.V(2).Infof("betterleaks: skipping missing extra config %s", resolved)
		}
	}
	return acc
}

// ResolveConfig returns a path suitable to pass to `betterleaks -c`.
// It takes the list of TOML files discovered at DiscoverConfigs and:
//   - returns "" if no configs exist (caller should skip the linter);
//   - returns the sole config path unchanged when there's only one, so we
//     don't rewrite user files that are already canonical;
//   - otherwise parses each TOML, merges them additively (dedupe rules by
//     ID, union disabledRules, append allowlists, later files win for
//     scalars), writes the result to <scratch>/betterleaks.toml, and
//     returns that path;
//   - when ignored paths are present, wraps the resolved config with a Git
//     ignore path allowlist in <scratch>/betterleaks-scan.toml.
//
// <scratch> is linters.ScratchDir: outside workDir, so the scan never dirties it.
type ResolveConfigOptions struct {
	WorkDir      string
	Configs      []string
	IgnoredPaths []string
}

func ResolveConfig(opts ResolveConfigOptions) (string, error) {
	base, err := resolveBaseConfig(opts.WorkDir, opts.Configs)
	if err != nil || len(opts.IgnoredPaths) == 0 {
		return base, err
	}
	return writeScanConfig(opts, base)
}

func resolveBaseConfig(workDir string, configs []string) (string, error) {
	if len(configs) == 0 {
		return "", nil
	}
	if len(configs) == 1 {
		return configs[0], nil
	}

	var merged tomlConfig
	for _, p := range configs {
		cfg, err := loadTOMLConfig(p, maxExtendDepth)
		if err != nil {
			return "", err
		}
		merged = mergeTOMLConfigs(merged, cfg)
	}
	// betterleaks applies extend.disabledRules only to rules of an extended
	// config; inlined rules are local to this file, so drop disabled ones here.
	disabled := make(map[string]struct{}, len(merged.Extend.DisabledRules))
	for _, id := range merged.Extend.DisabledRules {
		disabled[id] = struct{}{}
	}
	enabled := merged.Rules[:0]
	for _, rule := range merged.Rules {
		if _, off := disabled[rule.ID]; !off {
			enabled = append(enabled, rule)
		}
	}
	merged.Rules = enabled

	tmpDir, err := linters.ScratchDir(workDir, "betterleaks")
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(merged); err != nil {
		return "", fmt.Errorf("encode merged toml: %w", err)
	}
	out := filepath.Join(tmpDir, "betterleaks.toml")
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", out, err)
	}
	return out, nil
}

// maxExtendDepth bounds extend.path chains so a cycle fails instead of recursing forever.
const maxExtendDepth = 4

// loadTOMLConfig parses path and inlines its extend.path chain: the extended
// file (resolved relative to the file declaring it) is loaded first and the
// declaring config merged over it, then Path is cleared. A merged config may
// then carry useDefault from another layer without also naming a path, which
// betterleaks rejects, and no relative path outlives the file it was written for.
func loadTOMLConfig(path string, depth int) (tomlConfig, error) {
	contained, err := utils.ResolveWithin(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return tomlConfig{}, fmt.Errorf("read %s: %w", path, err)
	}
	data, err := os.ReadFile(contained)
	if err != nil {
		return tomlConfig{}, fmt.Errorf("read %s: %w", path, err)
	}
	var cfg tomlConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return tomlConfig{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.Extend.Path == "" {
		return cfg, nil
	}
	if depth == 0 {
		return tomlConfig{}, fmt.Errorf("%s: extend.path chain deeper than %d", path, maxExtendDepth)
	}
	extended, err := utils.ResolveWithin(filepath.Dir(path), cfg.Extend.Path)
	if err != nil {
		return tomlConfig{}, fmt.Errorf("%s extend.path %q: %w", path, cfg.Extend.Path, err)
	}
	if filepath.Ext(extended) != ".toml" {
		return tomlConfig{}, fmt.Errorf("%s extend.path %q must be a .toml file", path, cfg.Extend.Path)
	}
	if info, err := os.Stat(extended); err == nil && !info.Mode().IsRegular() {
		return tomlConfig{}, fmt.Errorf("%s extend.path %q must be a .toml file, not %s", path, cfg.Extend.Path, info.Mode().Type())
	}
	parent, err := loadTOMLConfig(extended, depth-1)
	if err != nil {
		return tomlConfig{}, fmt.Errorf("%s extend.path: %w", path, err)
	}
	cfg.Extend.Path = ""
	return mergeTOMLConfigs(parent, cfg), nil
}

func writeScanConfig(opts ResolveConfigOptions, base string) (string, error) {
	cfg := tomlConfig{
		Allowlists: []tomlAllowlist{{
			Description: "Paths ignored by Git",
			Paths:       ignoredPathRegexes(opts.IgnoredPaths),
		}},
	}
	if base == "" {
		cfg.Extend.UseDefault = true
	} else {
		cfg.Extend.Path = base
	}

	tmpDir, err := linters.ScratchDir(opts.WorkDir, "betterleaks")
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return "", fmt.Errorf("encode betterleaks scan config: %w", err)
	}
	out := filepath.Join(tmpDir, "betterleaks-scan.toml")
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", out, err)
	}
	return out, nil
}

func ignoredPathRegexes(paths []string) []string {
	regexes := make([]string, 0, len(paths))
	for _, path := range paths {
		directory := strings.HasSuffix(path, "/")
		path = strings.TrimSuffix(filepath.ToSlash(path), "/")
		if path == "" {
			continue
		}
		pattern := "^" + regexp.QuoteMeta(path)
		if directory {
			pattern += "(?:/|$)"
		} else {
			pattern += "$"
		}
		regexes = append(regexes, pattern)
	}
	return regexes
}

// tomlConfig is an INTERNAL minimal mirror of the gitleaks/betterleaks TOML
// schema, used only to merge multiple config files into one. It is NOT a
// user-facing gavel DSL — users author rules in their own .betterleaks.toml
// files and gavel just combines them. Only the fields that need to survive
// round-tripping are modeled; unknown keys are dropped.
type tomlConfig struct {
	Title       string          `toml:"title,omitempty"`
	Description string          `toml:"description,omitempty"`
	Extend      tomlExtend      `toml:"extend,omitempty"`
	Rules       []tomlRule      `toml:"rules,omitempty"`
	Allowlists  []tomlAllowlist `toml:"allowlists,omitempty"`
}

type tomlExtend struct {
	UseDefault    bool     `toml:"useDefault,omitempty"`
	Path          string   `toml:"path,omitempty"`
	URL           string   `toml:"url,omitempty"`
	DisabledRules []string `toml:"disabledRules,omitempty"`
}

type tomlRule struct {
	ID          string          `toml:"id"`
	Description string          `toml:"description,omitempty"`
	Regex       string          `toml:"regex,omitempty"`
	SecretGroup int             `toml:"secretGroup,omitempty"`
	Entropy     float64         `toml:"entropy,omitempty"`
	Path        string          `toml:"path,omitempty"`
	Keywords    []string        `toml:"keywords,omitempty"`
	Tags        []string        `toml:"tags,omitempty"`
	SkipReport  bool            `toml:"skipReport,omitempty"`
	Allowlists  []tomlAllowlist `toml:"allowlists,omitempty"`
}

type tomlAllowlist struct {
	Description string   `toml:"description,omitempty"`
	Condition   string   `toml:"condition,omitempty"`
	RegexTarget string   `toml:"regexTarget,omitempty"`
	TargetRules []string `toml:"targetRules,omitempty"`
	Commits     []string `toml:"commits,omitempty"`
	Paths       []string `toml:"paths,omitempty"`
	Regexes     []string `toml:"regexes,omitempty"`
	StopWords   []string `toml:"stopwords,omitempty"`
}

// mergeTOMLConfigs combines override onto base:
//   - Scalars: later wins when non-zero.
//   - Rules: deduped by ID. Same ID in override replaces the base entry,
//     preserving order for new IDs.
//   - Allowlists: appended (additive — users expect to stack suppression
//     rules across configs, not override them).
//   - Extend.DisabledRules: unioned and deduped.
//   - Extend.UseDefault/Path/URL: last-write-wins (override only if set).
//     Path is already inlined and cleared by loadTOMLConfig on resolve.
func mergeTOMLConfigs(base, override tomlConfig) tomlConfig {
	if override.Title != "" {
		base.Title = override.Title
	}
	if override.Description != "" {
		base.Description = override.Description
	}

	if override.Extend.UseDefault {
		base.Extend.UseDefault = true
	}
	if override.Extend.Path != "" {
		base.Extend.Path = override.Extend.Path
	}
	if override.Extend.URL != "" {
		base.Extend.URL = override.Extend.URL
	}
	base.Extend.DisabledRules = dedupeStrings(append(base.Extend.DisabledRules, override.Extend.DisabledRules...))

	byID := make(map[string]int, len(base.Rules))
	for i, r := range base.Rules {
		byID[r.ID] = i
	}
	for _, r := range override.Rules {
		if r.ID == "" {
			base.Rules = append(base.Rules, r)
			continue
		}
		if idx, ok := byID[r.ID]; ok {
			base.Rules[idx] = r
		} else {
			byID[r.ID] = len(base.Rules)
			base.Rules = append(base.Rules, r)
		}
	}

	base.Allowlists = append(base.Allowlists, override.Allowlists...)
	return base
}

func dedupeStrings(in []string) []string {
	if len(in) == 0 {
		return in
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
