package registry

import (
	"encoding/json"
	"fmt"

	"github.com/flanksource/captain/pkg/ai/prompt"
	"github.com/flanksource/captain/pkg/api"
	"gopkg.in/yaml.v3"
)

// InputSchema is a prompt's frontmatter `input.schema` exactly as authored, as
// JSON Schema with its property order recorded as `x-order`, or nil when the
// prompt declares none. Captain's own rendering of the schema passes through
// dotprompt, which drops every `x-*` keyword (x-clicky-lookup, x-enum-labels)
// and the property order a form needs, so the form reads the authored one.
// Only a JSON Schema input (`type: object`) is returned: a picoschema
// shorthand is not a form schema, and its prompt keeps template variables.
func InputSchema(raw string) (json.RawMessage, error) {
	doc, err := prompt.Parse(raw)
	if err != nil {
		return nil, err
	}
	input, _ := doc.Frontmatter["input"].(map[string]any)
	schema, _ := input["schema"].(map[string]any)
	if schema == nil {
		return nil, nil
	}
	kind, _ := input["schemaType"].(string)
	if err := api.SchemaType(kind).ValidateInput(); err != nil {
		return nil, err
	}
	if schema["type"] != "object" {
		return nil, nil
	}
	if _, ok := schema["properties"].(map[string]any); !ok {
		return nil, fmt.Errorf("input.schema: a type: object schema must declare properties")
	}
	if _, declared := schema["x-order"]; !declared {
		order, err := inputPropertyOrder(doc.RawFrontmatter)
		if err != nil {
			return nil, err
		}
		schema["x-order"] = order
	}
	return json.Marshal(schema)
}

// InputProperties lists a JSON Schema's top-level properties in its x-order.
func InputProperties(schema json.RawMessage) ([]string, error) {
	var doc struct {
		Order []string `json:"x-order"`
	}
	if err := json.Unmarshal(schema, &doc); err != nil {
		return nil, fmt.Errorf("input schema: %w", err)
	}
	return doc.Order, nil
}

// inputPropertyOrder reads the authored order of input.schema.properties from
// the frontmatter text, which a decoded map has already lost.
func inputPropertyOrder(frontmatter string) ([]string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(frontmatter), &root); err != nil {
		return nil, fmt.Errorf("input.schema property order: %w", err)
	}
	node := &root
	if node.Kind == yaml.DocumentNode && len(node.Content) == 1 {
		node = node.Content[0]
	}
	for _, key := range []string{"input", "schema", "properties"} {
		if node = mappingValue(node, key); node == nil {
			return nil, fmt.Errorf("input.schema property order: frontmatter has no mapping at %s", key)
		}
	}
	order := make([]string, 0, len(node.Content)/2)
	for i := 0; i+1 < len(node.Content); i += 2 {
		order = append(order, node.Content[i].Value)
	}
	return order, nil
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
