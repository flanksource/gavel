package fixtures

// partialSchemaProperties are the document schema's properties a FixturePartial
// keeps; the rest belong to one runnable document.
var partialSchemaProperties = []string{"name", "include", "env", "defaults", "hooks", "runsOn", "traces", "connections"}

// IncludeSchema is the JSON schema of a document's or partial's `include:`.
func IncludeSchema() map[string]any {
	return map[string]any{
		"type": "array", "items": map[string]any{"type": "string", "minLength": 1},
		"description": "Partial fixture files merged under this document, lowest first: file paths relative to this file, or gavel:<name> for a partial registered in code. A caller's includes (--include, RunnerOptions.Includes, ParseOptions.Includes) come before these; the document itself wins over all of them.",
	}
}

// attachPartialSchema adds the FixturePartial document schema to the document
// schema's $defs as "partial": the partial-able subset of the document's own
// properties, so the two cannot drift. The root then accepts either kind: a
// FixturePartial validates against $defs.partial, anything else must be a
// Fixture with steps.
func attachPartialSchema(document map[string]any) {
	properties := document["properties"].(map[string]any)
	partial := map[string]any{}
	for _, name := range partialSchemaProperties {
		if schema, ok := properties[name]; ok {
			partial[name] = schema
		}
	}
	partial["kind"] = map[string]any{"const": FixturePartialKind}
	document["$defs"].(map[string]any)["partial"] = map[string]any{
		"title": "gavel fixture partial", "type": "object", "additionalProperties": false,
		"required": []string{"kind"}, "properties": partial,
		"description": "A document of kind: FixturePartial holds the env, defaults, hooks, runsOn, traces and connections other fixtures include; it is never run itself.",
	}
	allOf, _ := document["allOf"].([]any)
	document["allOf"] = append(allOf, map[string]any{
		"if":   map[string]any{"required": []string{"kind"}, "properties": map[string]any{"kind": map[string]any{"const": FixturePartialKind}}},
		"then": map[string]any{"$ref": "#/$defs/partial"},
		"else": map[string]any{"required": []string{"steps"}, "properties": map[string]any{"kind": map[string]any{"const": FixtureDocumentKind}}},
	})
}
