package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// recordsStoreName is a record store's name.
var recordsStoreName = map[string]any{"type": "string", "pattern": `^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`}

// recordsThreshold is a records threshold: a row count, 0 or -1.
var recordsThreshold = map[string]any{"type": "integer", "minimum": records.NeverRecord,
	"description": "How many rows a result reaches before it is recorded into the record store rather than kept as rows: 0 records every result, -1 none."}

// ValidateKindConfig checks a step's config against its kind's JSON schema.
func ValidateKindConfig(kind Kind, config json.RawMessage) error {
	return validateConfigSchema("kind", kind.Name(), kind.Schema(), config)
}

// ValidateEventConfig checks a source's own keys against the schema of the
// plugin that adds its kind.
func ValidateEventConfig(source EventSource, schema json.RawMessage) error {
	return validateConfigSchema("event source", source.Kind, schema, source.Config)
}

// validateConfigSchema checks the config of a step kind or hook kind (owner)
// against the JSON schema it declares.
func validateConfigSchema(owner, name string, schema, config json.RawMessage) error {
	if len(schema) == 0 {
		return fmt.Errorf("%s %q declares no config schema", owner, name)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		return fmt.Errorf("%s %q: parse schema: %w", owner, name, err)
	}
	url := strings.ReplaceAll(owner, " ", "-") + "://" + name + ".json"
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(url, doc); err != nil {
		return fmt.Errorf("%s %q: load schema: %w", owner, name, err)
	}
	compiled, err := compiler.Compile(url)
	if err != nil {
		return fmt.Errorf("%s %q: compile schema: %w", owner, name, err)
	}
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(config))
	if err != nil {
		return fmt.Errorf("decode config: %w", err)
	}
	if err := compiled.Validate(instance); err != nil {
		return fmt.Errorf("config does not match the %s schema: %w", name, err)
	}
	return nil
}

// celFormat marks a field holding a CEL expression, which an editor can offer to try.
const celFormat = "cel"

// HooksSchema is the JSON schema of a `hooks:` list on a document or a step:
// the envelope keys; every other key is the hook kind's config, validated at
// load against its StepHook.Schema.
func HooksSchema() map[string]any {
	names := map[string]any{"type": "array", "items": map[string]any{"type": "string", "minLength": 1}}
	return map[string]any{
		"type":        "array",
		"description": "Step hooks: code that runs around every attempt of the steps it selects. A step's hooks: merge by name over the document's for that step only.",
		"items": map[string]any{
			"type":  "object",
			"anyOf": []any{map[string]any{"required": []string{"name"}}, map[string]any{"required": []string{"kind"}}},
			"properties": map[string]any{
				"name":    map[string]any{"type": "string", "minLength": 1, "description": "Merge key; defaults to kind."},
				"kind":    map[string]any{"type": "string", "minLength": 1, "description": "Registered hook kind; may be omitted when name matches a hook the document already declares."},
				"enabled": map[string]any{"type": "boolean", "description": "false turns an inherited hook off."},
				"on": map[string]any{"type": "object", "additionalProperties": false,
					"description": "Selects the steps the hook wraps; omitted wraps every step, both set wraps steps matching both.",
					"properties":  map[string]any{"kinds": names, "steps": names}},
			},
			"additionalProperties": true,
		},
	}
}

var durationSchema = map[string]any{"type": "string", "format": "duration", "examples": []string{"500ms", "2s", "3m"}}

var backoffSchema = map[string]any{
	"type": "object", "additionalProperties": false,
	"properties": map[string]any{"factor": map[string]any{"type": "number", "minimum": 1}, "max": durationSchema},
}

var jitterSchema = map[string]any{"type": "string", "description": `A percentage ("20%") or an absolute duration ("500ms").`}

// WaitPolicySchema is the JSON schema of a `wait:` block.
func WaitPolicySchema() map[string]any {
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"description": "Poll the step's observable state until a CEL verdict.",
		"properties": map[string]any{
			"attempts": map[string]any{"type": "integer", "minimum": 1},
			"until":    map[string]any{"type": "string", "format": celFormat, "description": "CEL over the step's outputs (+ env, steps); success when true."},
			"failWhen": map[string]any{"type": "string", "format": celFormat, "description": "CEL that ends the wait early, loudly."},
			"interval": durationSchema, "backoff": backoffSchema, "jitter": jitterSchema, "timeout": durationSchema,
		},
	}
}

// RetryPolicySchema is the JSON schema of a `retry:` block.
func RetryPolicySchema() map[string]any {
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"description": "Re-run Execute while `when` holds over the failed result.",
		"properties": map[string]any{
			"attempts": map[string]any{"type": "integer", "minimum": 1},
			"when":     map[string]any{"type": "string", "format": celFormat, "description": "CEL over error, exitCode, outputs, status (and the outputs as roots)."},
			"delay":    durationSchema, "backoff": backoffSchema, "jitter": jitterSchema,
		},
	}
}

// RunsOnSchema is the JSON schema of a step's, document's or front matter's
// `runsOn:`.
func RunsOnSchema() map[string]any {
	return map[string]any{"type": "string", "minLength": 1,
		"description": "Remote runner (remote.runners in .gavel.yaml) the step runs on: the workspace syncs up, the step runs in the runner's gavel worker, and its outputs, exports and configured down paths come back. `local` runs it on the host. A step's runsOn overrides the document's."}
}

// ConnectionUsesSchema is the schema of a step's, or setup's, `connections:`
// list.
func ConnectionUsesSchema() map[string]any {
	schema := connectionuse.Schema(map[string]any{"type": "object", "additionalProperties": false, "required": []string{CELValueKey},
		"properties": map[string]any{CELValueKey: map[string]any{"type": "string", "minLength": 1}}})
	schema["description"] = schema["description"].(string) + " A name may be one the fixture declares, params.<name>, a template or {$cel: <expr>}."
	return schema
}

// DeclaredConnectionSchema is a `connections:` entry that names a connection
// and says where it resolves or which credential it uses.
func DeclaredConnectionSchema() map[string]any {
	properties := connectionuse.AccessProperties()
	properties["connection"] = map[string]any{"type": []string{"string", "object"}, "description": "A connection name, connection:// reference, params.<name>, template or {$cel: <expr>}."}
	properties[connectionRunsOnKey] = map[string]any{"type": "string", "enum": []string{runnerapi.Local, ConnectionRunsOnRemote},
		"description": "Where a remote step resolves the connection: local (the default) on the host, sent to the target resolved; remote by the target's gavel."}
	return map[string]any{"type": "object", "title": "Placed reference", "required": []string{"connection"}, "additionalProperties": false, "properties": properties}
}

// stepEnvelopeProperties are the schema properties every step accepts.
func stepEnvelopeProperties(traces map[string]any) map[string]any {
	return map[string]any{
		"traces":          traces,
		"connections":     ConnectionUsesSchema(),
		"id":              map[string]any{"type": "string", "description": "Step id; later steps read its outputs as steps.<id>."},
		"name":            map[string]any{"type": "string"},
		"icon":            map[string]any{"type": "string", "minLength": 1, "description": "Runtime icon name for the step in the execution tree and detail badge."},
		"if":              map[string]any{"type": "string", "format": celFormat, "description": "CEL gate over env, steps, needs and earlier steps' outputs by id, or a ${{ }} expression of the registered expression language; false skips the step. After an earlier failure only a status-aware gate runs: one calling always(), failure() or cancelled() (success() is the implicit default)."},
		"cel":             map[string]any{"type": "string", "format": celFormat, "description": "CEL verdict over the step's outputs, env and steps."},
		"export":          map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": `Env vars for later steps: NAME: "{{.outputs.x}}"; "*" exports a map; "" suppresses a kind default.`},
		"override":        map[string]any{"type": "boolean", "description": "Allow re-exporting a name an earlier step exported."},
		"background":      map[string]any{"type": "boolean", "description": "Run for the rest of the fixture; the verdict is collected at teardown."},
		"runsOn":          RunsOnSchema(),
		"sync":            stepSyncSchema(),
		"continueOnError": map[string]any{"type": "boolean", "description": "Report this step's failure without skipping the steps after it, which do not depend on it."},
		"foreach":         map[string]any{"type": "string", "format": celFormat, "minLength": 1, "description": "CEL list (over env, steps and earlier steps' outputs by id) the step runs once per item of, each a child node: its templates and CEL read the item as `item` and its 0-based position as `index`. Every item runs; the step fails if any did. Its outputs are {items: [each item's outputs], count}."},
		"concurrency":     map[string]any{"type": "integer", "minimum": 1, "description": "How many foreach items run at once (default 1)."},
		"wait":            WaitPolicySchema(),
		"retry":           RetryPolicySchema(),
		"timeout":         durationSchema,
		"hooks":           HooksSchema(),
	}
}

// DocumentSchema is the JSON schema of a YAML/JSON fixture document, with a
// step oneOf over every registered kind. overrides replace a kind's config
// schema (the CLI derives the test/lint option sets from its own flags).
func DocumentSchema(overrides map[string]json.RawMessage) (map[string]any, error) {
	traces, err := TracesSchema()
	if err != nil {
		return nil, err
	}
	var branches, probes []any
	for _, name := range DefaultKinds.Names() {
		kind, err := DefaultKinds.Lookup(name)
		if err != nil {
			// Only a plugin's kind can fail: it is left out, and a step of it says why.
			logger.Warnf("fixture step %s is not in the schema: %v", name, err)
			continue
		}
		raw := kind.Schema()
		if override, ok := overrides[name]; ok {
			raw = override
		}
		branch, err := stepBranchSchema(kind, raw, traces)
		if err != nil {
			return nil, err
		}
		if monitorKind(name) {
			probe, err := stepBranchSchema(kind, raw, traces)
			if err != nil {
				return nil, err
			}
			props := probe["properties"].(map[string]any)
			for _, field := range []string{"foreground", "background", "export", "override", "foreach", "concurrency", "traces"} {
				delete(props, field)
			}
			props["interval"], props["initialDelay"] = durationSchema, durationSchema
			props["fresh"] = map[string]any{"type": "boolean"}
			props["finishWhen"] = map[string]any{"type": "string", "format": celFormat}
			props["records"] = map[string]any{"type": "object", "required": []string{"kind"}, "additionalProperties": false, "properties": map[string]any{"kind": map[string]any{"type": "string", "minLength": 1}}}
			probe["required"] = append(probe["required"].([]any), "id")
			if probe["$id"] != nil {
				probe["$id"] = "kind://monitor-" + name + ".json"
			}
			probes = append(probes, probe)
		}
		branch["properties"].(map[string]any)["monitors"] = map[string]any{"$ref": "gavel://fixture-document#/$defs/monitors"}
		branches = append(branches, branch)
	}
	defaults := map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{
		"wait": WaitPolicySchema(), "retry": RetryPolicySchema(), "timeout": durationSchema}}
	document := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"$id":     "gavel://fixture-document",
		"$defs":   map[string]any{"monitors": map[string]any{"type": "array", "items": map[string]any{"oneOf": probes}}},
		"title":   "gavel fixture document",
		"type":    "object", "additionalProperties": false, "required": []string{"kind"},
		"if": map[string]any{"required": []string{"defaults"}, "properties": map[string]any{
			"defaults": map[string]any{"required": []string{"retry"}},
		}},
		"then": map[string]any{"properties": map[string]any{
			"steps": map[string]any{"items": map[string]any{"not": map[string]any{
				"required": []string{"kind", "action"},
				"properties": map[string]any{
					"kind":   map[string]any{"const": "pull_request"},
					"action": map[string]any{"enum": []string{"commit", "push", "resolve"}},
				},
			}}},
		}},
		"properties": map[string]any{
			"kind":     map[string]any{"enum": []string{FixtureDocumentKind, FixturePartialKind}},
			"name":     map[string]any{"type": "string"},
			"monitors": map[string]any{"$ref": "#/$defs/monitors"},
			"defaults": defaults,
			"setup":    map[string]any{"type": "object", "description": "Same as the markdown front-matter setup:."},
			"params":   map[string]any{"type": "object", "description": "JSON Schema of the run parameters, asked as a leading `params` form step unless --param/--params satisfy it."},
			"env":      EnvSchema(),
			"traces":   traces,
			"runsOn":   RunsOnSchema(),
			"include":  IncludeSchema(),
			"hooks":    HooksSchema(),
			"on":       TriggersSchema(),
			"id":       map[string]any{"type": "string", "minLength": 1, "description": "Document id: other documents name it in needs: and read needs.<id>.result and needs.<id>.outputs. Declaring id, needs, if, outputs or group on any document runs the file as a DAG: a scope per document, documents side by side once their needs are done (gavel fixtures <file> only)."},
			"needs":    map[string]any{"type": "array", "items": map[string]any{"type": "string", "minLength": 1}, "description": "Ids of the documents that must finish first. The document is skipped when any did not succeed, unless its if: is status-aware (always(), failure())."},
			"if":       map[string]any{"type": "string", "format": celFormat, "description": "Gate of the whole document: CEL over env and needs, with success(), failure(), always() and cancelled(); or a ${{ }} expression of the registered expression language. False skips every step."},
			"outputs":  map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Values rendered when the document ends — Go templates over its steps ({{.steps.build.version}}) or ${{ }} expressions — read by dependents as needs.<id>.outputs.<name>."},
			"group": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"name"}, "description": "Schedules documents together, as a matrix's cells; every member declares the same group.",
				"properties": map[string]any{
					"name":        map[string]any{"type": "string", "minLength": 1},
					"failFast":    map[string]any{"type": "boolean", "description": "Cancel the group's other documents once one fails: their remaining steps skip, but for status-aware ones."},
					"maxParallel": map[string]any{"type": "integer", "minimum": 0, "description": "How many of the group's documents run at once, in file order; 0 is no limit."},
				}},
			"connections": map[string]any{
				"description": "The fixture's connections: a list of default references (one per connection type), or a map of named connections, each a reference or an inline connection spec. A reference may be params.<name>, or a connection of it such as params.context.db, a template or {$cel: <expr>}; {connection: <ref>, access: temporary, ttl, scope} makes a short-lived credential for each step that uses it. Declaring one gives it to no command: a step, or setup, lists what its processes get under its own connections. `records` is reserved for the record store.",
				"oneOf": []any{
					map[string]any{"type": "array", "items": map[string]any{"oneOf": []any{map[string]any{"type": "string", "minLength": 1}, map[string]any{"type": "object"}}}},
					map[string]any{"type": "object", "propertyNames": map[string]any{"not": map[string]any{"const": records.ConnectionName}},
						"additionalProperties": map[string]any{"oneOf": []any{map[string]any{"type": "string", "minLength": 1}, map[string]any{"type": "object"}}}},
				},
			},
			"records": map[string]any{
				"description": "The record store the query steps record their rows into: a name (.gavel/records/<name>, reopened by every run, each run its own stream; unset records into the run's own store, and `gavel fixtures --records` overrides it), or {name, threshold}. threshold is how many rows a step's result reaches before it is recorded rather than kept as rows: default 100 (-P records.threshold), 0 records every result, -1 none.",
				"oneOf": []any{
					recordsStoreName,
					map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{
						"name": recordsStoreName, "threshold": recordsThreshold,
					}},
				},
			},
			"steps": map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"oneOf": branches}},
		},
	}
	attachPartialSchema(document)
	return document, nil
}

// FenceSchema describes a typed Markdown step whose fence supplies the kind.
func FenceSchema(kind Kind) (map[string]any, error) {
	traces, err := TracesSchema()
	if err != nil {
		return nil, err
	}
	branch, err := stepBranchSchema(kind, kind.Schema(), traces)
	if err != nil {
		return nil, err
	}
	delete(branch["properties"].(map[string]any), "kind")
	branch["required"] = branch["required"].([]any)[1:]
	return branch, nil
}

// stepBranchSchema merges the envelope with one kind's config schema: the
// kind's properties next to the envelope's, `kind` pinned to its name, the
// kind's required/anyOf/additionalProperties carried over, and its icon as
// `x-icon`.
func stepBranchSchema(kind Kind, raw json.RawMessage, traces map[string]any) (map[string]any, error) {
	name := kind.Name()
	var config map[string]any
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, fmt.Errorf("kind %q: schema is not a JSON object: %w", name, err)
	}
	properties := stepEnvelopeProperties(traces)
	if kindProps, ok := config["properties"].(map[string]any); ok {
		maps.Copy(properties, kindProps)
	}
	properties["kind"] = map[string]any{"const": name}
	branch := map[string]any{"type": "object", "title": name, "properties": properties}
	if icon, ok := kind.(IconKind); ok {
		branch["x-icon"] = icon.Icon()
	}
	required := []any{"kind"}
	if kindRequired, ok := config["required"].([]any); ok {
		required = append(required, kindRequired...)
	}
	branch["required"] = required
	for _, key := range []string{"description", "anyOf", "oneOf", "allOf", "additionalProperties", "definitions", "$defs"} {
		if value, ok := config[key]; ok {
			branch[key] = value
		}
	}
	if name == "exec" || name == "eval" {
		branch["required"] = required[1:]
		constraints, _ := branch["allOf"].([]any)
		branch["allOf"] = append(constraints, map[string]any{"anyOf": []any{
			map[string]any{"required": []string{"kind"}},
			map[string]any{"required": []string{name}},
		}})
	}
	if branch["definitions"] != nil || branch["$defs"] != nil {
		branch["$id"] = "kind://" + name + ".json"
	}
	return branch, nil
}
