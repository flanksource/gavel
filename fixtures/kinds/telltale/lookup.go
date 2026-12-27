package telltale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// Lookup asks a Telltale server, or without one the telltale command, what a
// step can name.
type Lookup struct{ Server, Token string }

// Agent is one agent a step can call.
type Agent struct {
	ID        string `json:"agentId"`
	Service   string `json:"service"`
	Version   string `json:"version"`
	Connected bool   `json:"connected"`
	Group     string `json:"group"`
}

// Operation is one call an agent answers. ParamsSchema describes its params.
type Operation struct {
	Name         string          `json:"name"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	ParamsSchema json.RawMessage `json:"paramsSchema"`
	Mutates      bool            `json:"mutates"`
}

// Capture is one kind of trace a step can record.
type Capture struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

func (l Lookup) client() (*client, error) {
	server, err := serverURL(l.Server)
	if err != nil {
		return nil, err
	}
	return &client{server: server, token: l.Token}, nil
}

// Agents lists the connected agents.
func (l Lookup) Agents(ctx context.Context) ([]Agent, error) {
	var agents []Agent
	if l.Server == "" {
		var groups map[string][]Agent
		if err := command(ctx, &groups, "agents", "list", "--json"); err != nil {
			return nil, err
		}
		for _, group := range groups {
			agents = append(agents, group...)
		}
	} else if err := l.get(ctx, "/api/agents", &agents); err != nil {
		return nil, err
	}
	agents = slices.DeleteFunc(agents, func(agent Agent) bool { return !agent.Connected || agent.ID == "" })
	slices.SortFunc(agents, func(a, b Agent) int { return strings.Compare(a.ID, b.ID) })
	return agents, nil
}

// Operations lists what agent answers, which only a server knows.
func (l Lookup) Operations(ctx context.Context, agent string) ([]Operation, error) {
	if l.Server == "" {
		return nil, errors.New("set server, or TELLTALE_URL in the fixture's env, to list an agent's operations")
	}
	if agent == "" {
		return nil, errors.New("choose an agent to list its operations")
	}
	var operations []Operation
	return operations, l.get(ctx, "/api/agents/"+escape(agent)+"/catalog", &operations)
}

// Captures lists the traces the installed telltale command knows.
func (Lookup) Captures(ctx context.Context) ([]Capture, error) {
	var captures []Capture
	return captures, command(ctx, &captures, "explain", "--json")
}

func (l Lookup) get(ctx context.Context, path string, into any) error {
	c, err := l.client()
	if err != nil {
		return err
	}
	raw, err := c.request(ctx, "GET", path, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("telltale %s: %w", path, err)
	}
	return nil
}

func command(ctx context.Context, into any, args ...string) error {
	raw, err := exec.CommandContext(ctx, "telltale", args...).Output()
	name := "telltale " + strings.Join(args, " ")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
