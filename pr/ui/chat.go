package ui

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	captools "github.com/flanksource/captain/pkg/ai/tools"
	"github.com/flanksource/captain/pkg/aichat"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	captaindb "github.com/flanksource/captain/pkg/database"
	clickyaichat "github.com/flanksource/clicky/aichat"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/ai/chatprompt"
	"github.com/flanksource/gavel/verify"
	"github.com/spf13/cobra"
)

func newGavelChatServer(root *cobra.Command, catalog ToolCatalog, cwd string, db *captaindb.DB) (*aichat.Service, error) {
	threads, err := aichat.NewDatabaseThreadStore(db)
	if err != nil {
		return nil, fmt.Errorf("create Gavel chat thread store: %w", err)
	}
	authority, err := aichat.NewDatabaseExecutionAuthority(db)
	if err != nil {
		return nil, fmt.Errorf("create Gavel chat execution authority: %w", err)
	}
	tools, err := chatTools(root, catalog)
	if err != nil {
		return nil, err
	}
	return aichat.NewService(aichat.ServiceOptions{
		Profile:        gavelChatRuntimeProfile(cwd),
		ToolStrategies: tools.Strategies(),
		ToolPolicy:     tools.ToolPolicy(),
		Tools:          tools,
		Threads:        aichat.FixedThreadStore(threads),
		Authority:      authority,
	}), nil
}

// ToolCatalog is a tool provider together with the permission model it was
// built with: the host's CLI tool catalog (SetToolCatalog), which the chat, the
// prompt catalog and `gavel mcp` all derive from the one process tree.
type ToolCatalog interface {
	aichat.ToolProvider
	Strategies() []api.PermissionStrategy
	ToolPolicy() api.PermissionPolicy
}

// ChatToolStrategies derive the permission of a tool no rule names: a read
// (GET) runs without asking. The entity tools and a host's CLI tool catalog
// share them, so a tool asks or runs the same way from either.
func ChatToolStrategies() []api.PermissionStrategy {
	return []api.PermissionStrategy{api.HTTPVerbStrategy{}, api.MCPHintStrategy{}}
}

// AgentRunCommands are anchored regexps over the space-joined command path of
// every operation that starts an AI agent run. No tool surface offers them: a
// tool call that starts another agent escapes the calling run's budget and
// approvals. `gavel mcp`, the host catalog and the entity chat all exclude them.
func AgentRunCommands() []string {
	return []string{"^prompt run$", "^todo (run|triage|merge|plan)$"}
}

var agentRunCommands = regexp.MustCompile(strings.Join(AgentRunCommands(), "|"))

// StartsAgentRun reports whether command (a space-joined command path) starts
// an AI agent run.
func StartsAgentRun(command string) bool {
	return agentRunCommands.MatchString(command)
}

// newEntityChatTools derives tools from the entity operations of root alone:
// every generated operation that starts no agent run is a tool, and no plain
// CLI command is.
func newEntityChatTools(root *cobra.Command) (*clickyaichat.CobraToolProvider, error) {
	provider, err := clickyaichat.NewCobraToolProvider(clickyaichat.CobraToolProviderOptions{
		Root:       root,
		Strategies: ChatToolStrategies(),
		Filter: func(info captools.ToolInfo) bool {
			return IsEntityOperation(info.Operation) && !StartsAgentRun(info.Operation.Name)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create Gavel chat tools: %w", err)
	}
	return provider, nil
}

// chatTools are the assistant's tools: the host's CLI tool catalog when it runs
// one (the local dashboard does; it holds the entity operations beside the
// plain commands, from the same tree), else the entity operations alone (hosted
// mode, which runs no CLI catalog).
func chatTools(root *cobra.Command, catalog ToolCatalog) (ToolCatalog, error) {
	if catalog != nil {
		return catalog, nil
	}
	return newEntityChatTools(root)
}

// DashboardChatTools is the assistant's tool set over the process tree and the
// host's catalog, as the chat session loads it.
func DashboardChatTools(catalog ToolCatalog) (aichat.ToolProvider, error) {
	root, err := entityCommandRoot()
	if err != nil {
		return nil, err
	}
	return chatTools(root, catalog)
}

func gavelChatRuntimeProfile(cwd string) aichat.RuntimeProfileProvider {
	return aichat.RuntimeProfileProviderFunc(func(_ context.Context, options ...aichat.RuntimeProfileOption) (aichat.RuntimeProfile, error) {
		selection := aichat.ApplyRuntimeProfileOptions(options...)
		if len(selection.Presets) > 0 {
			return aichat.RuntimeProfile{}, aichat.RequestError(http.StatusBadRequest,
				fmt.Sprintf("runtime presets %q are not available in Gavel chat", strings.Join(selection.Presets, ",")))
		}
		config, _, err := captainconfig.Load()
		if err != nil {
			return aichat.RuntimeProfile{}, fmt.Errorf("load Captain chat settings: %w", err)
		}
		if err := config.AI.Validate(); err != nil {
			return aichat.RuntimeProfile{}, fmt.Errorf("validate Captain chat settings: %w", err)
		}
		cfg, err := verify.LoadGavelConfig(cwd)
		if err != nil {
			return aichat.RuntimeProfile{}, err
		}
		layers, err := cfg.Chat.Assistant.Layers(verify.PromptResolveOptions{Base: cfg.AI, DefaultPrompt: chatprompt.Default, Dir: cwd, Name: "chat.assistant"})
		if err != nil {
			return aichat.RuntimeProfile{}, err
		}
		layers = append(layers, api.SpecLayer{
			Name: "gavel", Scope: api.SpecLayerGlobal,
			Spec: api.Spec{Setup: &shell.Setup{Cwd: cwd}},
		})
		composed, err := api.ComposeSpecLayers(api.ResolveSpecOptions{
			Layers: layers,
			Saved:  &config.AI,
		})
		if err != nil {
			return aichat.RuntimeProfile{}, fmt.Errorf("compose Gavel chat runtime profile: %w", err)
		}
		return aichat.RuntimeProfile{Composed: composed, Saved: &config.AI}, nil
	})
}
