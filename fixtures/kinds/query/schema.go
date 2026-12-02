package query

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	cdbschemas "github.com/flanksource/commons-db/schemas"
)

// mustStepSchema is stepSchema over the embedded schema.json and commons-db's
// profile schema. Both ship in the binary, so a failure is a build defect and
// fails the process as it starts.
func mustStepSchema() json.RawMessage {
	built, err := stepSchema(baseSchema, cdbschemas.Profile())
	if err != nil {
		panic(fmt.Errorf("query step schema: %w", err))
	}
	return built
}

// stepSchema is the query step's config schema with commons-db's own column
// definition — the one the query UI's profile editor reads — as the step's
// `columns`, its filter definition as each `filters` entry, and both typing an
// inline profile body's `columns`. A stored profile reference
// ({profile, params}) and an inline body are told apart by anyOf, since a bare
// {profile: <name>} is both.
func stepSchema(base, profile []byte) (json.RawMessage, error) {
	var step map[string]any
	if err := json.Unmarshal(base, &step); err != nil {
		return nil, fmt.Errorf("schema.json: %w", err)
	}
	var document struct {
		Properties struct {
			Columns map[string]any `json:"columns"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(profile, &document); err != nil {
		return nil, fmt.Errorf("commons-db profile schema: %w", err)
	}
	columns := document.Properties.Columns
	items, _ := columns["items"].(map[string]any)
	itemProperties, _ := items["properties"].(map[string]any)
	filter, _ := itemProperties["filter"].(map[string]any)
	if filter == nil {
		return nil, errors.New("commons-db profile schema declares no properties.columns.items.properties.filter")
	}
	properties, _ := step["properties"].(map[string]any)
	if properties == nil {
		return nil, errors.New("schema.json declares no properties")
	}
	stepColumns := maps.Clone(columns)
	stepColumns["description"] = "The query's columns, replacing the profile's declared ones (as an importing profile's do): their order, labels, types, formats and filters. A recorded step's Records tab shows them."
	properties["columns"] = stepColumns
	properties["filters"] = map[string]any{
		"type": "object", "additionalProperties": filter,
		"description": "How each named column (declared by the profile or by columns) is filtered at the backend: the field a filter.<column> param selects, and the control the Records tab offers.",
	}
	query, _ := properties["query"].(map[string]any)
	if query == nil {
		return nil, errors.New("schema.json declares no query property")
	}
	query["oneOf"] = []any{
		map[string]any{"type": "string", "minLength": 1},
		map[string]any{"anyOf": []any{
			map[string]any{"type": "object", "title": "stored profile", "required": []any{"profile"}, "additionalProperties": false,
				"properties": map[string]any{"profile": map[string]any{"type": "string", "minLength": 1}, "params": map[string]any{"type": "object"}}},
			map[string]any{"type": "object", "title": "inline profile", "properties": map[string]any{"columns": columns}},
		}},
	}
	return json.Marshal(step)
}
