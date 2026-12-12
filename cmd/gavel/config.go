package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	captainapi "github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	gaveldocs "github.com/flanksource/gavel"
	"github.com/flanksource/gavel/processruntime"
	promptregistry "github.com/flanksource/gavel/prompts/registry"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type ConfigOptions struct {
	Args    []string `json:"-" args:"true"`
	Resolve bool     `json:"resolve,omitempty" flag:"resolve" short:"r" help:"Resolve registered AI prompts with saved defaults and field provenance"`
	Runtime bool     `json:"runtime,omitempty" flag:"runtime" help:"Show effective linter and test runtime settings, with environment names only"`
	Schema  bool     `json:"schema,omitempty" flag:"schema" help:"Print the .gavel.yaml JSON Schema and exit"`
}

type ConfigResult struct {
	TargetPath string                     `json:"targetPath" yaml:"targetPath"`
	TargetDir  string                     `json:"targetDir" yaml:"targetDir"`
	GitRoot    string                     `json:"gitRoot,omitempty" yaml:"gitRoot,omitempty"`
	Sources    []verify.GavelConfigSource `json:"sources,omitempty" yaml:"sources,omitempty"`
	Merged     verify.GavelConfig         `json:"merged" yaml:"merged"`
}

type ResolvedConfigResult struct {
	Config  verify.GavelConfig              `json:"config" yaml:"config"`
	Prompts []promptregistry.ResolvedPrompt `json:"prompts" yaml:"prompts"`
	Trace   verify.GavelConfigTrace         `json:"-" yaml:"-"`
}

func init() {
	configCmd := clicky.AddNamedCommandWithContext("config", rootCmd, ConfigOptions{}, runConfig)
	configCmd.Use = "config [path]"
	configCmd.Short = "Show merged .gavel.yaml and the files that contributed to it"
	configCmd.Args = cobra.MaximumNArgs(1)
	configCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(os.Stderr, configHelp(cmd).ANSI())
	})
}

func runConfig(ctx context.Context, opts ConfigOptions) (any, error) {
	if opts.Schema {
		return nil, writeConfigSchema(os.Stdout)
	}
	workDir, err := getWorkingDir(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	target := "."
	if len(opts.Args) > 0 && opts.Args[0] != "" {
		target = opts.Args[0]
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(workDir, target)
	}

	trace, err := verify.LoadGavelConfigTrace(target)
	if err != nil {
		return nil, fmt.Errorf("failed to load config trace: %w", err)
	}
	if opts.Resolve {
		saved, _, err := captainconfig.Load()
		if err != nil {
			return nil, fmt.Errorf("load saved AI defaults: %w", err)
		}
		resolved, err := promptregistry.Resolve(promptregistry.ResolveOptions{Trace: trace, Saved: &saved.AI,
			Normalize: func(spec captainapi.Spec) (captainapi.SpecNormalization, error) {
				return (captaincli.AIRuntimeOptions{}).Normalize(captaincli.AIRuntimeNormalizeOptions{Spec: spec, Saved: saved, Cwd: trace.TargetDir})
			},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to resolve AI config: %w", err)
		}
		return ResolvedConfigResult{Config: trace.Merged, Prompts: resolved, Trace: trace}, nil
	}
	if opts.Runtime {
		return resolvedProcessRuntime(trace.Merged)
	}

	return ConfigResult{
		TargetPath: trace.TargetPath,
		TargetDir:  trace.TargetDir,
		GitRoot:    trace.GitRoot,
		Sources:    trace.Sources,
		Merged:     trace.Merged,
	}, nil
}

func writeConfigSchema(w io.Writer) error {
	schema, err := verify.ConfigJSONSchema()
	if err != nil {
		return fmt.Errorf("render .gavel.yaml schema: %w", err)
	}
	_, err = io.WriteString(w, schema)
	return err
}

type RuntimeConfigResult struct {
	Runtime processruntime.Summary `json:"runtime" yaml:"runtime"`
	Args    []string               `json:"args,omitempty" yaml:"args,omitempty"`
}

func resolvedProcessRuntime(config verify.GavelConfig) (map[string]map[string]RuntimeConfigResult, error) {
	result := make(map[string]map[string]RuntimeConfigResult)
	for category, names := range map[string][]string{"lint": verify.BuiltinLinterNames, "test": {"go", "ginkgo", "jest", "vitest", "playwright", "fixture"}} {
		result[category] = make(map[string]RuntimeConfigResult)
		for _, name := range names {
			runtime, args, err := config.RuntimeFor(category, name, processruntime.Options{})
			if err != nil {
				return nil, err
			}
			result[category][name] = RuntimeConfigResult{Runtime: runtime.Summary(), Args: args}
		}
	}
	return result, nil
}

func configHelp(cmd *cobra.Command) api.Text {
	const (
		heading = "font-bold text-purple-600"
		flag    = "text-cyan-600 font-bold"
		code    = "text-green-500"
		muted   = "text-muted"
	)

	t := clicky.Text("Show the merged .gavel.yaml for a path and every file that contributed to it.", "font-bold").
		NewLine().NewLine().
		Append("USAGE", heading).NewLine().
		Append("  ").Append("gavel config [path]", code).NewLine().NewLine().
		Append("RESOLUTION ORDER", heading).NewLine().
		Append("  0. ", flag).Append("built-in defaults", muted).NewLine().
		Append("  1. ", flag).Append("~/.gavel.yaml", code).Append(" when present", muted).NewLine().
		Append("  2. ", flag).Append("<git-root>/../.gavel.yaml", code).Append(" for sibling repository defaults", muted).NewLine().
		Append("  3. ", flag).Append("<git-root>/.gavel.yaml", code).Append(" when the target is inside a git repo", muted).NewLine().
		Append("  4. ", flag).Append("every directory through <target-dir>/.gavel.yaml", code).Append(" or the parent directory when the target path is a file", muted).NewLine().NewLine().
		Append("OUTPUT", heading).NewLine().
		Append("  interactive output shows merged YAML with comments for non-git-root sources", muted).NewLine().
		Append("  redirected output writes merged YAML only", muted).NewLine().
		Append("  use ", muted).Append("--json", flag).Append(" or ", muted).Append("--yaml", flag).Append(" for machine-readable merged config", muted).NewLine().NewLine().
		Append("RESOLVED AI CONFIG", heading).NewLine().
		Append("  ").Append("--resolve", flag).Append(" / ").Append("-r", flag).Append(" expands every registered prompt", muted).NewLine().
		Append("  shows the full effective spec and field origins, including saved Captain defaults", muted).NewLine().
		Append("  ").Append("lint.fix.model", code).Append(" controls lint --ai-fix; commit.fix overrides it for commit repair", muted).NewLine().
		Append("  ").Append("commit.message.model", code).Append(" controls commit-message generation independently", muted).NewLine().
		Append("  with ", muted).Append("--json", flag).Append(" or ", muted).Append("--yaml", flag).Append(" returns {config, prompts}", muted).NewLine().NewLine().
		Append("EXAMPLES", heading).NewLine().
		Append("  ").Append("gavel config", code).Append("                         inspect config for the current directory", muted).NewLine().
		Append("  ").Append("gavel config ./pkg/api", code).Append("               inspect config for a nested directory", muted).NewLine().
		Append("  ").Append("gavel config ./cmd/gavel/main.go", code).Append("   inspect config for a specific file path", muted).NewLine().
		Append("  ").Append("gavel config --yaml", code).Append("                 emit merged config as YAML", muted).NewLine().
		Append("  ").Append("gavel config --resolve", code).Append("              inspect resolved prompts, specs, and origins", muted).NewLine().
		Append("  ").Append("gavel config --schema", code).Append("               print the .gavel.yaml JSON Schema", muted).NewLine().
		Append("  ").Append("gavel config > merged.gavel.yaml", code).Append("      write merged YAML without source comments", muted).NewLine().
		Append("  ").Append("gavel --cwd ../repo config src/app.ts", code).Append("  resolve a relative path from another working tree", muted).NewLine().NewLine().
		Append("UBER EXAMPLE", heading).NewLine().
		Append("  bundled from ", muted).Append("gavel.yaml.example", code).Append(" so the file and help stay in sync", muted).NewLine().
		Add(clicky.CodeBlock("yaml", gaveldocs.GavelConfigExample)).
		NewLine().
		Add(renderHelpFlagGroups(cmd))

	return t
}

func renderHelpFlagGroups(cmd *cobra.Command) api.Text {
	t := clicky.Text("")
	for _, group := range helpFlagGroups(cmd) {
		t = t.Add(renderHelpFlags(group.Title, group.Flags))
	}
	return t.Append(globalHelpHint)
}

func renderHelpFlags(title string, flags *pflag.FlagSet) api.Text {
	const (
		heading = "font-bold text-purple-600"
		flag    = "text-cyan-600 font-bold"
		muted   = "text-muted"
	)

	t := clicky.Text(title, heading).NewLine()
	count := 0

	flags.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		count++
		t = t.Append("  ").Append(formatFlagUsage(f), flag).Append("  ").Append(formatFlagDescription(f), muted).NewLine()
	})

	if count == 0 {
		t = t.Append("  none", muted).NewLine()
	}

	return t.NewLine()
}

func formatFlagUsage(f *pflag.Flag) string {
	parts := make([]string, 0, 2)
	if f.Shorthand != "" && f.ShorthandDeprecated == "" {
		parts = append(parts, "-"+f.Shorthand)
	}

	long := "--" + f.Name
	if f.Value.Type() != "bool" {
		long += " " + flagValueName(f)
	}
	parts = append(parts, long)

	return strings.Join(parts, ", ")
}

func flagValueName(f *pflag.Flag) string {
	switch f.Value.Type() {
	case "duration":
		return "duration"
	case "int":
		return "int"
	case "string":
		return "string"
	case "stringSlice":
		return "strings"
	default:
		return f.Value.Type()
	}
}

func formatFlagDescription(f *pflag.Flag) string {
	desc := f.Usage
	if shouldShowFlagDefault(f) {
		desc += fmt.Sprintf(" (default %s)", f.DefValue)
	}
	return desc
}

func shouldShowFlagDefault(f *pflag.Flag) bool {
	if f.DefValue == "" {
		return false
	}
	if f.Value.Type() == "bool" && f.DefValue == "false" {
		return false
	}
	return true
}

func pruneEmpty(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any)
		for k, val := range x {
			pruned := pruneEmpty(val)
			if pruned == nil {
				continue
			}
			out[k] = pruned
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, val := range x {
			pruned := pruneEmpty(val)
			if pruned == nil {
				continue
			}
			out = append(out, pruned)
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case string:
		if x == "" {
			return nil
		}
		return x
	case bool:
		if !x {
			return nil
		}
		return x
	case float64:
		if x == 0 {
			return nil
		}
		return x
	case nil:
		return nil
	default:
		return x
	}
}
