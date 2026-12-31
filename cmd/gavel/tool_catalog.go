package main

import (
	"context"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"

	"cel.dev/cel-go/cel"
	captools "github.com/flanksource/captain/pkg/ai/tools"
	"github.com/flanksource/captain/pkg/aichat"
	clickyaichat "github.com/flanksource/clicky/aichat"
	"github.com/flanksource/clicky/celscript"
	"github.com/flanksource/clicky/mcp"
	"github.com/flanksource/clicky/rpc"
	ui "github.com/flanksource/gavel/pr/ui"
	"github.com/spf13/cobra"
)

// Clicky's timeout stops waiting for a result. CEL's runtime cost limit
// also interrupts computation inside comprehensions that never read rows.
type scriptBudget struct{}

func (scriptBudget) CompileOptions() []cel.EnvOption { return nil }
func (scriptBudget) ProgramOptions() []cel.ProgramOption {
	return []cel.ProgramOption{cel.CostLimit(1_000_000)}
}

func toolScripts() *celscript.Engine {
	return celscript.New(celscript.Options{CelEnvs: func(context.Context) []cel.EnvOption {
		return []cel.EnvOption{cel.Lib(scriptBudget{})}
	}})
}

// toolCatalogWorkingDirFlag is the property every catalog tool takes to pin
// the directory its call runs in (clicky.WorkingDirFromContext).
const toolCatalogWorkingDirFlag = "cwd"

// dashboardToolCatalog is the catalog the local dashboard serves: rootCmd, with
// the user's home directory as the tree a call's cwd must lie in. A dashboard
// that cannot say where home is refuses to start rather than accept any path.
func dashboardToolCatalog() (*gavelToolCatalog, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve the home directory the tool catalog's working directories must lie in: %w", err)
	}
	return newGavelToolCatalog(rootCmd, home)
}

// gavelToolCatalog is gavel's CLI as an in-process tool catalog: the commands
// and parameters `gavel mcp` exposes, run inside the serving process, each
// call in the directory its `cwd` names. The dashboard's chat and the prompt
// runs it starts share this one catalog.
type gavelToolCatalog struct {
	*clickyaichat.CobraToolProvider
	ignored []mcp.IgnoredParamRule
}

// newGavelToolCatalog projects root — the process tree, entity operations and
// plain commands alike — through the exclusions `gavel mcp` applies. A call's
// `cwd` must lie beneath workingDirRoot.
func newGavelToolCatalog(root *cobra.Command, workingDirRoot string) (*gavelToolCatalog, error) {
	excluded, err := compileCommandPatterns(inProcessExcludedCommands())
	if err != nil {
		return nil, err
	}
	provider, err := clickyaichat.NewCobraToolProvider(clickyaichat.CobraToolProviderOptions{
		Root:    root,
		Scripts: toolScripts(),
		Filter: func(info captools.ToolInfo) bool {
			return info.Operation != nil && !matchesAny(excluded, info.Operation.Name)
		},
		Strategies:     ui.ChatToolStrategies(),
		WorkingDirFlag: toolCatalogWorkingDirFlag,
		WorkingDirRoot: workingDirRoot,
	})
	if err != nil {
		return nil, fmt.Errorf("create the gavel tool catalog: %w", err)
	}
	return &gavelToolCatalog{CobraToolProvider: provider, ignored: gavelMCPIgnoredParams()}, nil
}

// ToolSet is the provider's tool set with gavelMCPIgnoredParams removed from
// every input schema, as `gavel mcp` removes them.
func (c *gavelToolCatalog) ToolSet(ctx context.Context) (aichat.ToolSet, error) {
	set, err := c.CobraToolProvider.ToolSet(ctx)
	if err != nil {
		return aichat.ToolSet{}, err
	}
	operations := map[string]*rpc.RPCOperation{}
	for _, definition := range set.Definitions {
		if definition.Operation == nil {
			return aichat.ToolSet{}, fmt.Errorf("tool %q projects no command", definition.Name)
		}
		operations[definition.Name] = definition.Operation
		if err := c.stripIgnored(definition.Operation, definition.InputSchema); err != nil {
			return aichat.ToolSet{}, err
		}
	}
	for _, entry := range set.Catalog {
		operation, ok := operations[entry.Name]
		if !ok {
			return aichat.ToolSet{}, fmt.Errorf("catalog entry %q has no tool definition", entry.Name)
		}
		if err := c.stripIgnored(operation, entry.InputSchema); err != nil {
			return aichat.ToolSet{}, err
		}
	}
	return set, nil
}

// stripIgnored removes from op's input schema the parameters gavel mcp hides.
func (c *gavelToolCatalog) stripIgnored(op *rpc.RPCOperation, schema map[string]any) error {
	command := op.Name
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		return fmt.Errorf("command %q input schema properties are %T, want an object", command, schema["properties"])
	}
	ignored := map[string]bool{}
	for _, rule := range c.ignored {
		if matched, _ := path.Match(rule.ToolGlob, command); !matched {
			continue
		}
		for _, param := range rule.Params {
			name := strings.TrimPrefix(param, "--")
			ignored[name] = true
			delete(properties, name)
		}
	}
	raw, present := schema["required"]
	if !present {
		return nil
	}
	required, ok := raw.([]string)
	if !ok {
		return fmt.Errorf("command %q input schema required is %T, want []string", command, raw)
	}
	kept := make([]string, 0, len(required))
	for _, name := range required {
		if !ignored[name] {
			kept = append(kept, name)
		}
	}
	schema["required"] = kept
	return nil
}

func compileCommandPatterns(patterns []string) ([]*regexp.Regexp, error) {
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, pattern := range patterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("command pattern %q: %w", pattern, err)
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}

func matchesAny(patterns []*regexp.Regexp, command string) bool {
	for _, pattern := range patterns {
		if pattern.MatchString(command) {
			return true
		}
	}
	return false
}
