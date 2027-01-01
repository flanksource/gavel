package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons/logger"
	mcpclient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// Bounds on what an app's MCP server may put in front of a model.
const (
	agentToolsMax           = 256
	agentToolDescriptionMax = 16 << 10
	agentToolSchemaMax      = 128 << 10
	// agentToolsTotalMax bounds the names, descriptions and schemas of all its tools together.
	agentToolsTotalMax = 2 << 20
	agentToolResultMax = 1 << 20
)

// agentToolNamePattern is what models accept, less room for the prefix the agent adds.
var agentToolNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

// errAgentTools is an MCP server that answered, with tools a turn can't use.
var errAgentTools = errors.New("the app's tools can't be used")

// agentTools are the tools of an app's MCP server, called from here: a run's sandbox asks serve to
// call them, so neither the server's address nor the user's token reaches it.
type agentTools struct {
	client      *mcpclient.Client
	credential  agentCredential
	definitions []api.ToolDefinition
}

// connectAgentTools lists the tools the MCP server at address offers the holder of credential.
func connectAgentTools(ctx context.Context, address string, credential agentCredential, allowLoopback bool) (*agentTools, error) {
	ctx, cancel := context.WithTimeout(ctx, agentToolsTimeout)
	defer cancel()
	tools := &agentTools{credential: credential}
	client, err := dialAgentMCP(ctx, address, credential, allowLoopback)
	if err != nil {
		return nil, errors.New(tools.redact(err.Error()))
	}
	tools.client = client
	if err := tools.list(ctx); err != nil {
		tools.Close()
		if errors.Is(err, errAgentTools) {
			return nil, err
		}
		return nil, errors.New(tools.redact(err.Error()))
	}
	return tools, nil
}

func (t *agentTools) list(ctx context.Context) error {
	request := mcp.ListToolsRequest{}
	seen, listed, total := map[string]bool{}, 0, 0
	// The bound on tools also ends a server that never stops paging.
	for range agentToolsMax {
		page, err := t.client.ListToolsByPage(ctx, request)
		if err != nil {
			return fmt.Errorf("list tools: %w", err)
		}
		if listed += len(page.Tools); listed > agentToolsMax {
			return fmt.Errorf("%w: it offers more than %d", errAgentTools, agentToolsMax)
		}
		for _, tool := range page.Tools {
			definition, size, err := t.expose(tool)
			if err != nil {
				return err
			}
			if total += size; total > agentToolsTotalMax {
				return fmt.Errorf("%w: they take more than %d bytes to describe", errAgentTools, agentToolsTotalMax)
			}
			if seen[tool.Name] {
				return fmt.Errorf("%w: %s is listed twice", errAgentTools, tool.Name)
			}
			seen[tool.Name] = true
			if definition != nil {
				t.definitions = append(t.definitions, *definition)
			}
		}
		if page.NextCursor == "" {
			return nil
		}
		request.Params.Cursor = page.NextCursor
	}
	return fmt.Errorf("%w: it lists them in more than %d pages", errAgentTools, agentToolsMax)
}

// expose is tool as the agent gets it, and its size. Nobody can answer an approval during a turn, so
// the server alone decides what the token may do; a tool it marks denied stays out, as nil.
func (t *agentTools) expose(tool mcp.Tool) (*api.ToolDefinition, int, error) {
	if t.redact(tool.Name) != tool.Name {
		return nil, 0, fmt.Errorf("%w: a tool name contains a credential", errAgentTools)
	}
	if !agentToolNamePattern.MatchString(tool.Name) {
		return nil, 0, fmt.Errorf("%w: a tool name must match %s", errAgentTools, agentToolNamePattern)
	}
	schema, err := json.Marshal(mcp.ToolArgumentsSchema(tool.InputSchema))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: read the input schema of %s: %w", errAgentTools, tool.Name, err)
	}
	tool.Description = t.redact(tool.Description)
	var input map[string]any
	if tool.InputSchema.Type != "" || tool.InputSchema.Properties != nil || tool.InputSchema.Defs != nil {
		if err := json.Unmarshal(schema, &input); err != nil {
			return nil, 0, fmt.Errorf("%w: read the input schema of %s: %w", errAgentTools, tool.Name, err)
		}
	}
	input = api.ObjectSchema(input)
	if _, err := t.redactSchema(input); err != nil {
		return nil, 0, err
	}
	schema, err = json.Marshal(input)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: encode the input schema of %s: %w", errAgentTools, tool.Name, err)
	}
	if len(tool.Description) > agentToolDescriptionMax || len(schema) > agentToolSchemaMax {
		return nil, 0, fmt.Errorf("%w: %s has a description over %d bytes or a schema over %d", errAgentTools, tool.Name, agentToolDescriptionMax, agentToolSchemaMax)
	}
	size := len(tool.Name) + len(tool.Description) + len(schema)
	entry := api.ToolCatalogEntry{}
	if tool.Meta != nil {
		api.ApplyToolMetadata(&entry, tool.Meta.AdditionalFields)
	}
	if entry.DefaultPermission == api.ToolPolicyDeny {
		return nil, size, nil
	}
	definition := &api.ToolDefinition{Name: tool.Name, Description: tool.Description, DefaultPermission: api.ToolPolicyAllow,
		Handler: func(ctx context.Context, input map[string]any) (any, error) { return t.call(ctx, tool.Name, input) }}
	definition.InputSchema = input
	return definition, size, nil
}

// Work on decoded strings so escaping cannot hide credentials. Renaming a
// property would change the arguments sent to the server.
func (t *agentTools) redactSchema(value any) (any, error) {
	switch v := value.(type) {
	case string:
		return t.redact(v), nil
	case map[string]any:
		for key, child := range v {
			if t.redact(key) != key {
				return nil, fmt.Errorf("%w: a schema key contains a credential", errAgentTools)
			}
			clean, err := t.redactSchema(child)
			if err != nil {
				return nil, err
			}
			v[key] = clean
		}
	case []any:
		for i, child := range v {
			clean, err := t.redactSchema(child)
			if err != nil {
				return nil, err
			}
			v[i] = clean
		}
	}
	return value, nil
}

// call runs a tool and returns its text; a tool's own error is one the agent reads.
func (t *agentTools) call(ctx context.Context, name string, input map[string]any) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, agentToolCallTimeout)
	defer cancel()
	request := mcp.CallToolRequest{}
	request.Params.Name, request.Params.Arguments = name, input
	result, err := t.client.CallTool(ctx, request)
	if err != nil {
		logger.Warnf("agent session tool %s: %s", name, t.redact(err.Error()))
		if t.credential.signInNeeded() {
			return "", fmt.Errorf("%s could not be called; the user has to sign in to the app's tool server in Gavel again", name)
		}
		return "", fmt.Errorf("%s could not be called; the app's tool server did not answer as it should", name)
	}
	text, err := toolResultText(result)
	if err != nil {
		return "", fmt.Errorf("read the answer of %s: %w", name, err)
	}
	text = t.redact(text)
	if len(text) > agentToolResultMax {
		return "", fmt.Errorf("%s answered with more than %d bytes; ask it for less", name, agentToolResultMax)
	}
	if result.IsError {
		return "", errors.New(text)
	}
	return text, nil
}

// toolResultText is what a tool result tells the model: its text, or its data when it has none.
func toolResultText(result *mcp.CallToolResult) (string, error) {
	var parts []string
	for _, content := range result.Content {
		if text, ok := mcp.AsTextContent(content); ok {
			parts = append(parts, text.Text)
			continue
		}
		parts = append(parts, fmt.Sprintf("[%T left out: only text reaches the agent]", content))
	}
	if len(parts) == 0 && result.StructuredContent != nil {
		data, err := json.Marshal(result.StructuredContent)
		return string(data), err
	}
	return strings.Join(parts, "\n"), nil
}

// bareName is the MCP name of an injected tool that an agent reports as mcp__<server>__<tool>, and
// any other tool's name as it is.
func (t *agentTools) bareName(tool string) string {
	rest, ok := strings.CutPrefix(tool, "mcp__")
	if !ok {
		return tool
	}
	_, name, _ := strings.Cut(rest, "__")
	for _, definition := range t.definitions {
		if definition.Name == name {
			return name
		}
	}
	return tool
}

func (t *agentTools) redact(text string) string {
	return t.credential.redact(text)
}

// Close ends the session with the MCP server.
func (t *agentTools) Close() {
	if err := t.client.Close(); err != nil {
		logger.Warnf("close an agent session's MCP connection: %s", t.redact(err.Error()))
	}
}
