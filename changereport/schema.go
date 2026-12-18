package changereport

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"

	"github.com/invopop/jsonschema"
	validator "github.com/santhosh-tekuri/jsonschema/v6"
)

// SchemaID identifies the change report schema.
const SchemaID = "urn:gavel:change-report:v1"

// committedSchema is regenerated with `go run gen_schema.go` in this
// directory; TestSchema fails when it drifts from Report.
//
//go:embed change-report.schema.json
var committedSchema []byte

// Schema is the committed change-report.schema.json.
func Schema() []byte { return committedSchema }

// GenerateSchema reflects the JSON Schema of Report.
func GenerateSchema() ([]byte, error) {
	reflector := jsonschema.Reflector{Namer: func(t reflect.Type) string { return t.Name() }}
	schema := reflector.Reflect(&Report{})
	schema.ID = SchemaID
	schema.Title = "Change report"
	schema.Description = "Classified changes between two revisions, rendered as a pull request description or change log."
	raw, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal change report schema: %w", err)
	}
	return append(raw, '\n'), nil
}

var compiled = sync.OnceValues(func() (*validator.Schema, error) {
	document, err := validator.UnmarshalJSON(bytes.NewReader(committedSchema))
	if err != nil {
		return nil, fmt.Errorf("decode change report schema: %w", err)
	}
	compiler := validator.NewCompiler()
	if err := compiler.AddResource(SchemaID, document); err != nil {
		return nil, err
	}
	return compiler.Compile(SchemaID)
})

// Parse validates data against the schema and decodes it.
func Parse(data []byte) (Report, error) {
	schema, err := compiled()
	if err != nil {
		return Report{}, err
	}
	instance, err := validator.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return Report{}, fmt.Errorf("decode change report: %w", err)
	}
	if err := schema.Validate(instance); err != nil {
		return Report{}, fmt.Errorf("change report does not match %s: %w", SchemaID, err)
	}
	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		return Report{}, fmt.Errorf("decode change report: %w", err)
	}
	return report, nil
}
