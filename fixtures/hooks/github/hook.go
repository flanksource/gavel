// Package github registers the github-file-commands step hook and the
// gavel:github-actions partial that declares it. Import it for its side effect
// wherever fixtures run:
//
//	import _ "github.com/flanksource/gavel/fixtures/hooks/github"
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures"
)

// HookName is the `kind:` selecting the hook; PartialName the gavel:<name>
// partial that enables it for every step.
const (
	HookName    = "github-file-commands"
	PartialName = "github-actions"
)

const partialYAML = `kind: FixturePartial
hooks:
  - name: file-commands
    kind: github-file-commands
`

func init() {
	fixtures.RegisterHook(hook{})
	fixtures.RegisterPartial(PartialName, []byte(partialYAML))
}

// Names of the files a step's commands append to.
const (
	envVar     = "GITHUB_ENV"
	outputVar  = "GITHUB_OUTPUT"
	pathVar    = "GITHUB_PATH"
	summaryVar = "GITHUB_STEP_SUMMARY"
	stateVar   = "GITHUB_STATE"
)

var fileVars = []string{envVar, outputVar, pathVar, summaryVar, stateVar}

type hook struct{}

func (hook) Name() string { return HookName }

func (hook) Schema() json.RawMessage {
	return json.RawMessage(`{"type": "object", "additionalProperties": false}`)
}

// Before creates one attempt's empty files under a fresh directory of the
// step's temp dir: retries and concurrent foreach items share the step.
func (hook) Before(_ context.Context, step *fixtures.StepContext, _ json.RawMessage) (fixtures.HookRun, error) {
	if step.TmpDir == "" {
		return nil, errors.New("the step has no temp directory")
	}
	dir, err := os.MkdirTemp(step.TmpDir, "filecmd-")
	if err != nil {
		return nil, err
	}
	files := attemptFiles{}
	for _, name := range fileVars {
		files[name] = filepath.Join(dir, name)
		if err := os.WriteFile(files[name], nil, 0o600); err != nil {
			return nil, fmt.Errorf("create %s: %w", name, err)
		}
	}
	return files, nil
}

// attemptFiles are one attempt's files, by variable.
type attemptFiles map[string]string

func (f attemptFiles) Env() map[string]string { return f }

// After lands what the attempt's commands wrote: GITHUB_ENV and GITHUB_PATH in
// the fixture Env, GITHUB_OUTPUT as outputs.<name>, GITHUB_STATE as
// state.<name> and GITHUB_STEP_SUMMARY as the result's metadata summary.
func (f attemptFiles) After(_ context.Context, step *fixtures.StepContext, outcome *fixtures.StepOutcome) error {
	results, err := f.read()
	if err != nil {
		return err
	}
	if err := results.exportToScope(step); err != nil {
		return err
	}
	if err := outcome.MergeOutputsKey("outputs", keyValueMap(results.outputs)); err != nil {
		return err
	}
	if err := outcome.MergeOutputsKey("state", keyValueMap(results.state)); err != nil {
		return err
	}
	if results.summary != "" {
		if outcome.Result.Metadata == nil {
			outcome.Result.Metadata = map[string]any{}
		}
		outcome.Result.Metadata["summary"] = step.Scope.Mask(results.summary)
	}
	return nil
}
