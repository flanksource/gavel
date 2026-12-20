package main

import (
	"github.com/flanksource/gavel/fixtures/kinds/form"
)

// fixtureEditorSchema returns the schema bundle the fixture editor
// (`gavel fixtures --ui --edit`) edits with: the `--schema` bundle, with every
// `format: connection` property a picker over the UI server's connection
// catalog and every runsOn a choice of local or a runner .gavel.yaml
// configures for workDir.
func fixtureEditorSchema(workDir string) func() (map[string]any, error) {
	return func() (map[string]any, error) {
		bundle, err := fixturesSchemaDocument()
		if err != nil {
			return nil, err
		}
		runners, err := newRunnerResolver(workDir)
		if err != nil {
			return nil, err
		}
		editorSchemaProperties(bundle, "", append([]string{"local"}, runners.Names()...))
		return bundle, nil
	}
}

// editorSchemaProperties walks a schema, name being the property node is the
// schema of ("" for any other node).
func editorSchemaProperties(node any, name string, runsOn []string) {
	switch value := node.(type) {
	case []any:
		for _, item := range value {
			editorSchemaProperties(item, "", runsOn)
		}
	case map[string]any:
		if name == "runsOn" && value["type"] == "string" {
			value["enum"] = runsOn
		}
		if _, lookup := value["x-clicky-lookup"]; value["format"] == "connection" && !lookup {
			value["x-clicky-lookup"] = form.ConnectionLookup(connectionTypeNames(value["x-connection-types"]))
		}
		for key, child := range value {
			if properties, ok := child.(map[string]any); ok && key == "properties" {
				for property, schema := range properties {
					editorSchemaProperties(schema, property, runsOn)
				}
				continue
			}
			editorSchemaProperties(child, "", runsOn)
		}
	}
}

func connectionTypeNames(raw any) []string {
	switch types := raw.(type) {
	case []string:
		return types
	case []any:
		names := make([]string, 0, len(types))
		for _, item := range types {
			if name, ok := item.(string); ok {
				names = append(names, name)
			}
		}
		return names
	}
	return nil
}
