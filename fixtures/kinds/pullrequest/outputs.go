package pullrequest

import (
	"github.com/flanksource/gavel/pr/readiness"
	"github.com/invopop/jsonschema"
)

// OutputSchemas exposes the wire contract used by CEL and stored fixture results.
func OutputSchemas() map[string]*jsonschema.Schema {
	r := jsonschema.Reflector{DoNotReference: true, ExpandedStruct: true, Anonymous: true}
	return map[string]*jsonschema.Schema{
		"pr-status":  r.Reflect(readiness.Status{}),
		"pr-commit":  r.Reflect(committed{}),
		"pr-push":    r.Reflect(published{}),
		"pr-resolve": r.Reflect(resolution{}),
	}
}
