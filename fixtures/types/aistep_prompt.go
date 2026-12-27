package types

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/prompts/library"
	"github.com/flanksource/repomap"
)

// aiPrompt is an ai step's `prompt:`: its text, or a prompt of the library
// (gavel's own, or the repository's .captain/prompts) with the args it takes.
type aiPrompt struct {
	Text string
	Name string
	Args map[string]any
}

func (p *aiPrompt) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte(`"`)) {
		return json.Unmarshal(data, &p.Text)
	}
	var named struct {
		Name string         `json:"name"`
		Args map[string]any `json:"args"`
	}
	if err := json.Unmarshal(data, &named); err != nil {
		return fmt.Errorf("prompt must be text or {name, args}: %w", err)
	}
	p.Name, p.Args = named.Name, named.Args
	return nil
}

func (p aiPrompt) empty() bool { return p.Name == "" && strings.TrimSpace(p.Text) == "" }

// resolve is the prompt sent to the model. A library prompt gives its
// instructions and output schema; its other settings are the step's to make.
func (p aiPrompt) resolve(ctx context.Context, directory string) (api.Prompt, error) {
	if p.Name == "" {
		return api.Prompt{User: p.Text, Source: "fixtures.ai-prompt"}, nil
	}
	return library.Render(ctx, library.RenderOptions{Directory: directory, Name: p.Name, Data: p.Args})
}

// PromptDirectory is where a fixture's library prompts are looked up: its
// repository, or its own directory outside one.
func PromptDirectory(sourceDir string) string {
	if root := repomap.FindGitRoot(sourceDir); root != "" {
		return root
	}
	return sourceDir
}
