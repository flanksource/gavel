// Package gobuild is the `go` fixture step kind: a go build on the host, for
// the host or, with a remote runsOn, for that target's platform, with the
// binary copied into the target's source directory.
package gobuild

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/flanksource/clicky/task"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/remote/targetapi"
)

//go:embed schema.json
var schema []byte

func init() { fixtures.RegisterKind(Kind{}) }

// Kind is the `go` fixture step kind.
type Kind struct{}

var _ fixtures.HostKind = Kind{}

func (Kind) Name() string            { return "go" }
func (Kind) Schema() json.RawMessage { return schema }

// RunsOnHost keeps a remote step's build on the host: it cross-compiles for
// the target and copies the binary over.
func (Kind) RunsOnHost() {}

func (Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	cfg, err := fixtures.KindConfig[Config](step)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	if err := cfg.Validate(); err != nil {
		return fixtures.StepOutcome{}, err
	}
	if step.Spec.ID == "" {
		return fixtures.StepOutcome{}, fmt.Errorf("go step: an id is required, it names the GO_BIN_<ID> export")
	}
	root, err := moduleRoot(step.WorkDir)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	target, remote := step.Target()
	build, err := planBuild(cfg, root, step.WorkDir, target)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	if err := build.run(ctx, step); err != nil {
		return fixtures.StepOutcome{}, err
	}
	sum, err := fileSHA256(build.Output)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	binary, name := build.Output, targetapi.Local
	if remote {
		binary, name = path.Join(target.SourceDir(), cfg.Output), target.Name()
		if err := target.CopyFile(ctx, build.Output, binary, 0o755); err != nil {
			return fixtures.StepOutcome{}, fmt.Errorf("go step: copy %s to %s on target %s: %w", build.Output, binary, name, err)
		}
	}
	return fixtures.StepOutcome{
		Result:  fixtures.FixtureResult{Name: step.Spec.ID, Type: "go", Status: task.StatusPASS},
		Outputs: map[string]any{"path": binary, "goos": build.Platform.OS, "goarch": build.Platform.Arch, "target": name, "sha256": sum},
		Exports: map[string]string{exportName(step.Spec.ID): binary},
	}, nil
}

var nonIdentifier = regexp.MustCompile(`[^A-Z0-9_]`)

// exportName is GO_BIN_<id>, upper-cased with every other character an
// underscore.
func exportName(id string) string {
	return "GO_BIN_" + nonIdentifier.ReplaceAllString(strings.ToUpper(id), "_")
}
