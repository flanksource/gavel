// Package gobuild registers the Go fixture step.
package gobuild

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/flanksource/gavel/fixtures"
)

//go:embed schema.json
var schema []byte

func init() { fixtures.RegisterKind(Kind{}) }

type Kind struct{}

var _ fixtures.ExecutableKind = Kind{}

func (Kind) Name() string            { return "go" }
func (Kind) Icon() string            { return "file-code" }
func (Kind) Schema() json.RawMessage { return schema }

func (Kind) RawConfigKeys() []string {
	return []string{"run", "cwd", "tags", "ldflags", "trimpath"}
}

type command struct {
	Exec   string         `json:"exec"`
	Args   []string       `json:"args,omitempty"`
	Env    map[string]any `json:"env,omitempty"`
	Script string         `json:"script,omitempty"`
}

func (Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	cfg, err := fixtures.KindConfig[command](step)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	binary := step.Opts.PreparedExecutable
	if binary == "" {
		return fixtures.StepOutcome{}, fmt.Errorf("go step: no executable was prepared")
	}
	cfg.Exec = binary
	if cfg.Script != "" {
		cfg.Exec = "bash"
		cfg.Args = append([]string{"gavel-go", binary}, cfg.Args...)
	}
	execStep := *step
	execStep.Spec.Config, err = json.Marshal(cfg)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	kind, err := fixtures.DefaultKinds.Lookup("exec")
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	outcome, err := kind.Execute(ctx, &execStep)
	outcome.Result.Type = step.Spec.Kind
	return outcome, err
}
