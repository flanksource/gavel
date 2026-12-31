package fixtures

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/commons-db/types"
	flanksourceContext "github.com/flanksource/commons/context"
	ghodss "github.com/ghodss/yaml"
)

// EnvSchemaJSON is the schema of an `env:` map: each variable is text, or a
// `valueFrom` read when the step runs.
const EnvSchemaJSON = `{"type": "object", "additionalProperties": {"oneOf": [
  {"type": ["string", "number", "boolean"]},
  {"type": "object", "additionalProperties": false, "required": ["valueFrom"], "properties": {"valueFrom": {
    "type": "object", "additionalProperties": false, "minProperties": 1, "maxProperties": 1,
    "description": "Where the value is read from when the step runs. It is given to the process and left out of the results.",
    "properties": {
      "secretKeyRef": {"type": "object", "description": "A key of a Kubernetes secret.", "additionalProperties": false, "required": ["name", "key"], "properties": {"name": {"type": "string"}, "key": {"type": "string"}}},
      "configMapKeyRef": {"type": "object", "description": "A key of a Kubernetes config map.", "additionalProperties": false, "required": ["name", "key"], "properties": {"name": {"type": "string"}, "key": {"type": "string"}}},
      "helmRef": {"type": "object", "description": "A value of a Helm release, by JSONPath.", "additionalProperties": false, "required": ["name", "key"], "properties": {"name": {"type": "string"}, "key": {"type": "string"}}},
      "serviceAccount": {"type": "string", "minLength": 1, "description": "A Kubernetes service account, for a token of it."},
      "onePassword": {"type": "string", "minLength": 1, "description": "A 1Password reference: op://vault/item/field."}
    }
  }}}
]}}`

// EnvSchema is EnvSchemaJSON as a new schema tree.
func EnvSchema() map[string]any {
	var schema map[string]any
	if err := json.Unmarshal([]byte(EnvSchemaJSON), &schema); err != nil {
		panic(fmt.Sprintf("fixtures: EnvSchemaJSON: %v", err))
	}
	return schema
}

// EnvReferences are the variables of env that are read from elsewhere, as
// `NAME: {valueFrom: …}`.
func EnvReferences(env map[string]any) map[string]any {
	references := map[string]any{}
	for name, value := range env {
		if fields, ok := value.(map[string]any); ok && fields["valueFrom"] != nil {
			references[name] = value
		}
	}
	return references
}

func literalEnv(env map[string]any) map[string]any {
	literal := maps.Clone(env)
	for name := range EnvReferences(env) {
		delete(literal, name)
	}
	return literal
}

// ResolvedEnv is env with each reference as the value the step, or the file's
// setup, resolved it to.
func (o RunOptions) ResolvedEnv(env map[string]any) (map[string]any, error) {
	resolved := maps.Clone(env)
	for name, reference := range EnvReferences(env) {
		value, ok := o.ConnectionEnv[name]
		if o.Setup.resolvedFileEnv(name, reference) {
			value, ok = o.Setup.Env[name]
		}
		if !ok {
			return nil, fmt.Errorf("env %s: its valueFrom was not resolved before the command started", name)
		}
		resolved[name] = value
	}
	return resolved, nil
}

// resolvedFileEnv reports whether the setup resolved the file's `env:` entry
// name, declared as reference.
func (p *PreparedSetup) resolvedFileEnv(name string, reference any) bool {
	return p != nil && reflect.DeepEqual(p.fileEnv[name], reference)
}

// envReferences are the references the step's own processes need: its `env:`
// over its document's, without those the file's setup resolved.
func (s *StepContext) envReferences() map[string]any {
	env := map[string]any{}
	// The params form is what a file's references may wait for.
	if s.Spec.ID != ParamsStepID {
		maps.Copy(env, s.Test.FrontMatter.Env)
		maps.Copy(env, s.Test.Env)
	}
	maps.Copy(env, configEnv(s.config()))
	references := EnvReferences(env)
	maps.DeleteFunc(references, s.Opts.Setup.resolvedFileEnv)
	return references
}

// config is the step's own, or the options of a markdown test or lint fence.
func (s *StepContext) config() json.RawMessage {
	if len(s.Spec.Config) == 0 && s.Test.RunnerStep != nil {
		if config, err := ghodss.YAMLToJSON([]byte(s.Test.RunnerStep.Config)); err == nil {
			return config
		}
	}
	return s.Spec.Config
}

// configEnv is a step config's `env:`, or a test or lint step's
// `runtime.env`; empty where its kind has none, or means something else by it.
func configEnv(config json.RawMessage) map[string]any {
	env := map[string]any{}
	var fields, runtime map[string]json.RawMessage
	if json.Unmarshal(config, &fields) != nil {
		return env
	}
	_ = json.Unmarshal(fields["runtime"], &runtime)
	for _, raw := range []json.RawMessage{runtime["env"], fields["env"]} {
		var declared map[string]any
		if json.Unmarshal(raw, &declared) == nil {
			maps.Copy(env, declared)
		}
	}
	return env
}

// WithoutEnvReferences is a step config whose `env:` and `runtime.env` hold
// text only: what they read from elsewhere reaches the step's processes as its
// connections do.
func WithoutEnvReferences(config json.RawMessage) (json.RawMessage, error) {
	references := EnvReferences(configEnv(config))
	if len(references) == 0 {
		return config, nil
	}
	tree, err := decodeOrderedJSON(config)
	if err != nil {
		return nil, err
	}
	fields, _ := tree.(orderedObject)
	dropReferences(fields)
	for _, member := range fields {
		if runtime, ok := member.Value.(orderedObject); ok && member.Key == "runtime" {
			dropReferences(runtime)
		}
	}
	return encodeOrderedJSON(fields)
}

func dropReferences(fields orderedObject) {
	for i, member := range fields {
		if env, ok := member.Value.(orderedObject); ok && member.Key == "env" {
			fields[i].Value = slices.DeleteFunc(env, func(variable orderedMember) bool {
				value, ok := variable.Value.(orderedObject)
				return ok && slices.ContainsFunc(value, func(field orderedMember) bool { return field.Key == "valueFrom" })
			})
		}
	}
}

// ResolveEnv reads what references name, each rendered over the step's roots.
// An error names the variable, never its value.
func (s *StepContext) ResolveEnv(ctx context.Context, references map[string]any) (map[string]string, error) {
	if len(references) == 0 {
		return nil, nil
	}
	lookup, err := setupContext(flanksourceContext.NewContext(ctx), s.WorkDir, &shell.Setup{}, nil)
	if err != nil {
		return nil, fmt.Errorf("env: %w", err)
	}
	vars := s.vars()
	env := make(map[string]string, len(references))
	for _, name := range slices.Sorted(maps.Keys(references)) {
		variable, err := envVariable(name, references[name], vars)
		if err != nil {
			return nil, err
		}
		if env[name], err = lookup.GetEnvValueFromCache(variable, ""); err != nil {
			return nil, fmt.Errorf("env %s: read %s: %w", name, variable.ValueFrom, err)
		}
		if variable.ValueFrom.ConfigMapKeyRef == nil {
			s.Scope.AddSecrets(env[name])
		}
	}
	return env, nil
}

func envVariable(name string, reference any, vars map[string]any) (types.EnvVar, error) {
	variable := types.EnvVar{Name: name}
	tree, err := orderedTree(reference)
	if err == nil && vars != nil {
		tree, err = renderValue(tree, vars)
	}
	if err != nil {
		return variable, fmt.Errorf("env %s: %w", name, err)
	}
	encoded, err := encodeOrderedJSON(tree)
	if err != nil {
		return variable, fmt.Errorf("env %s: %w", name, err)
	}
	var source struct {
		ValueFrom *types.EnvVarSource `json:"valueFrom"`
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&source); err != nil {
		return variable, fmt.Errorf("env %s: %w", name, err)
	}
	if source.ValueFrom == nil || source.ValueFrom.IsEmpty() {
		return variable, fmt.Errorf("env %s: valueFrom needs a secretKeyRef, configMapKeyRef, helmRef, serviceAccount or onePassword, got %s", name, encoded)
	}
	variable.ValueFrom = source.ValueFrom
	return variable, nil
}

func orderedTree(value any) (any, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return decodeOrderedJSON(encoded)
}

// withEnv is the setup, or an empty one, that also reads references into its
// environment, over its own variables of the same names.
func (s *SetupSpec) withEnv(references map[string]any) (*SetupSpec, error) {
	if s == nil {
		s = &SetupSpec{}
	}
	encoded, err := s.MarshalJSON()
	if err != nil {
		return nil, err
	}
	tree, err := decodeOrderedJSON(encoded)
	if err != nil {
		return nil, err
	}
	setup, _ := tree.(orderedObject)
	at := slices.IndexFunc(setup, func(member orderedMember) bool { return member.Key == "envVars" })
	if at < 0 {
		at, setup = len(setup), append(setup, orderedMember{Key: "envVars", Value: []any{}})
	}
	variables, _ := setup[at].Value.([]any)
	for _, name := range slices.Sorted(maps.Keys(references)) {
		reference, err := orderedTree(references[name])
		if err != nil {
			return nil, fmt.Errorf("env %s: %w", name, err)
		}
		if !containsCEL(reference) {
			if _, err := envVariable(name, references[name], nil); err != nil {
				return nil, err
			}
		}
		fields, _ := reference.(orderedObject)
		variables = append(variables, append(orderedObject{{Key: "name", Value: name}}, fields...))
	}
	setup[at].Value = variables
	if encoded, err = encodeOrderedJSON(setup); err != nil {
		return nil, err
	}
	merged := &SetupSpec{}
	return merged, merged.UnmarshalJSON(encoded)
}

// withoutEnvReferences is test as a runner is sent it: the host resolves its
// references and sends their values.
func withoutEnvReferences(test FixtureTest) (FixtureTest, error) {
	test.FrontMatter.Env = literalEnv(test.FrontMatter.Env)
	test.Env = literalEnv(test.Env)
	if test.Step == nil {
		return test, nil
	}
	spec := *test.Step
	config, err := WithoutEnvReferences(spec.Config)
	spec.Config = config
	test.Step = &spec
	return test, err
}
