// Package stepplugin runs the kinds of fixture step that fixture-<kind>
// executables add (commons-db's plugin/fixturestep).
package stepplugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/plugin/fixturestep"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/findings"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/models"
)

// Source is the kinds of a registry's plugins.
type Source struct{ Registry *fixturestep.Registry }

func (s Source) Names() []string { return s.Registry.Kinds() }

// Lookup starts the plugin for name, to learn what its steps take.
func (s Source) Lookup(name string) (fixtures.Kind, error) {
	info, err := s.Registry.Info(context.Background(), name)
	if err != nil {
		return nil, err
	}
	kind := Kind{registry: s.Registry, info: info}
	if info.Observes {
		return observing{kind}, nil
	}
	return kind, nil
}

// Kind is a kind of step a plugin adds.
type Kind struct {
	registry *fixturestep.Registry
	info     fixturestep.Info
}

var (
	_ fixtures.IconKind      = Kind{}
	_ fixtures.RawConfigKeys = Kind{}
	_ fixtures.HostOnlyKind  = Kind{}
	_ fixtures.Observer      = observing{}
)

func (k Kind) Name() string            { return k.info.Kind }
func (k Kind) Icon() string            { return k.info.Icon }
func (k Kind) Schema() json.RawMessage { return k.info.Schema }
func (k Kind) RawConfigKeys() []string { return k.info.RawKeys }

// HostOnly is because the plugin is installed here, and not on a runner.
func (Kind) HostOnly() {}

func (k Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	request, err := k.request(ctx, step)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("%s step %s: %w", k.info.Kind, stepName(step), err)
	}
	outcome, err := k.registry.Execute(ctx, k.info.Kind, request, eventsOf(step))
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("%s step %s: %w", k.info.Kind, stepName(step), err)
	}
	return k.outcome(step, outcome)
}

// observing is a Kind whose steps can be waited on.
type observing struct{ Kind }

func (k observing) Observe(ctx context.Context, _ *fixtures.StepContext, handle any) (map[string]any, error) {
	raw, ok := handle.(json.RawMessage)
	if !ok {
		return nil, fmt.Errorf("%s: Observe got a %T handle, want the one Execute returned", k.info.Kind, handle)
	}
	observation, err := k.registry.Observe(ctx, k.info.Kind, raw)
	if err != nil {
		return nil, err
	}
	return plainOutputs(observation.Outputs)
}

func (k Kind) request(ctx context.Context, step *fixtures.StepContext) (fixturestep.ExecuteRequest, error) {
	request := fixturestep.ExecuteRequest{Step: stepName(step), Config: step.Spec.Config}
	if len(request.Config) == 0 {
		request.Config = json.RawMessage(`{}`)
	}
	// The plugin's own working directory is not this one.
	for dir, path := range map[*string]string{&request.FixtureDir: step.Test.SourceDir, &request.WorkDir: step.WorkDir, &request.TmpDir: step.TmpDir} {
		if path == "" {
			continue
		}
		absolute, err := filepath.Abs(path)
		if err != nil {
			return request, err
		}
		*dir = absolute
	}
	if len(k.info.Connections) == 0 {
		return request, nil
	}
	opened, err := dbconn.StepConnections(ctx, step, dbconn.Options{})
	if err != nil {
		return request, err
	}
	request.Connections, request.Config, err = Connections(opened, k.info.Connections, request.Config)
	return request, err
}

// Connections resolves the connections that config names under keys, as a
// plugin gets them, and returns config without the credentials it did not ask for.
func Connections(opened *dbconn.Connections, keys []fixturestep.ConnectionKey, config json.RawMessage) (map[string]fixturestep.Connection, json.RawMessage, error) {
	var given map[string]any
	if err := json.Unmarshal(config, &given); err != nil {
		return nil, nil, err
	}
	connections := map[string]fixturestep.Connection{}
	for _, key := range keys {
		// An optional connection param left empty names none.
		if given[key.Key] == nil || given[key.Key] == "" {
			continue
		}
		connection, err := connectionOf(opened, given[key.Key], key.Credentials)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key.Key, err)
		}
		connections[key.Key] = connection
	}
	public, err := withoutSecrets(config, keys, connections)
	return connections, public, err
}

// withoutSecrets is config with only the name and type of each connection
// written inline that the plugin did not ask the credentials of.
func withoutSecrets(config json.RawMessage, keys []fixturestep.ConnectionKey, connections map[string]fixturestep.Connection) (json.RawMessage, error) {
	if len(connections) == 0 {
		return config, nil
	}
	var given map[string]json.RawMessage
	if err := json.Unmarshal(config, &given); err != nil {
		return nil, err
	}
	for _, key := range keys {
		connection, ok := connections[key.Key]
		if !ok || key.Credentials || connection.Reference != "" {
			continue
		}
		public, err := json.Marshal(connection)
		if err != nil {
			return nil, err
		}
		given[key.Key] = public
	}
	return json.Marshal(given)
}

// connectionOf is given as a plugin gets it: with its address and credentials
// only when the plugin declared that it needs them.
func connectionOf(opened *dbconn.Connections, given any, credentials bool) (fixturestep.Connection, error) {
	resolved, err := opened.Resolve(given)
	if err != nil {
		return fixturestep.Connection{}, err
	}
	connection := fixturestep.Connection{Name: resolved.Connection.Name, Type: resolved.Connection.Type}
	if _, named := given.(string); named {
		connection.Reference = resolved.Ref
	}
	if credentials {
		connection.URL, connection.Username, connection.Password = resolved.Connection.URL, resolved.Connection.Username, resolved.Connection.Password
		connection.Properties = resolved.Connection.Properties
	}
	return connection, nil
}

// eventsOf shows on step what its plugin says as it runs.
func eventsOf(step *fixtures.StepContext) fixturestep.Events {
	stdout, stderr := step.Stdout(), step.Stderr()
	return fixturestep.Events{
		Log: func(log fixturestep.Log) {
			stream := stdout
			if log.Stderr {
				stream = stderr
			}
			_, _ = io.WriteString(stream, log.Text)
		},
		Progress: func(progress fixturestep.Progress) {
			if progress.Message != "" {
				step.ReportPhase(progress.Message)
			}
			if progress.Total > 0 {
				_ = step.Progress(progress.Done, progress.Total)
			}
		},
	}
}

func (k Kind) outcome(step *fixtures.StepContext, outcome fixturestep.Outcome) (fixtures.StepOutcome, error) {
	outputs, err := plainOutputs(outcome.Outputs)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	result := fixtures.FixtureResult{Name: stepName(step), Type: k.info.Kind, Status: task.StatusPASS}
	if outcome.Status == fixturestep.StatusFailed {
		result.Status, result.Error = task.StatusFAIL, outcome.Message
	}
	if len(outcome.View) > 0 {
		result.Metadata = map[string]any{fixtures.ViewMetadataKey: outcome.View}
	}
	violations := make([]models.Violation, 0, len(outcome.Findings))
	for _, finding := range outcome.Findings {
		violations = append(violations, violationOf(k.info.Kind, finding))
	}
	result = findings.Apply(result, violations)
	return fixtures.StepOutcome{Result: result, Outputs: outputs, Handle: outcome.Handle}, nil
}

func violationOf(kind string, finding fixturestep.Finding) models.Violation {
	rule := finding.Rule
	if rule == "" {
		rule = kind
	}
	return models.Violation{
		File: finding.File, Line: finding.Line, Message: &finding.Message, Source: kind,
		Rule: &models.Rule{Method: rule}, Severity: models.ViolationSeverity(finding.Severity),
	}
}

// plainOutputs are outputs with whole numbers as integers, as CEL compares them.
func plainOutputs(outputs map[string]any) (map[string]any, error) {
	if outputs == nil {
		return map[string]any{}, nil
	}
	plain, err := fixtures.PlainValue(outputs)
	if err != nil {
		return nil, err
	}
	return plain.(map[string]any), nil
}

func stepName(step *fixtures.StepContext) string {
	for _, name := range []string{step.Spec.Name, step.Spec.ID, step.Test.Name} {
		if name != "" {
			return name
		}
	}
	return step.Spec.Kind
}
