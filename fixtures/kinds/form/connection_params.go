package form

import (
	"fmt"
	"slices"

	"github.com/flanksource/gavel/fixtures"
)

// connectionParams replaces each answered `format: connection` param in the
// params step's outputs with its resolved fixtures.ConnectionParam, so a step
// names it (`connection: params.aws`) and an expression reads its children
// (`params.aws.account`). A reference that does not resolve keeps why, and
// fails only the expression that reads a child of it.
func (f *form) connectionParams(outputs map[string]any) {
	for name, prop := range f.shape.declared() {
		ref, ok := outputs[name].(string)
		if prop["format"] != "connection" || !ok || ref == "" {
			continue
		}
		conns, err := f.low.connections()
		if err != nil {
			outputs[name] = fixtures.ConnectionParam{Ref: ref, Err: err}
			continue
		}
		outputs[name] = conns.Param(ref)
	}
}

// expandNames spells out, in values, the connections of a plugin given by
// their short name: uat as connection://acme/uat for a param whose
// x-connection-types has acme.
func (l *lowering) expandNames(shape formSchema, values map[string]any) error {
	added := fixtures.PluginRegistry().Types()
	for name, prop := range shape.declared() {
		value, ok := values[name].(string)
		if prop["format"] != "connection" || !ok || value == "" || prop["x-connection-types"] == nil {
			continue
		}
		types, err := connectionTypes(prop["x-connection-types"])
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(types, func(typ string) bool { return slices.Contains(added, typ) }) {
			continue
		}
		conns, err := l.connections()
		if err != nil {
			return err
		}
		if values[name], err = conns.Canonical(value, types); err != nil {
			values[name] = value
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}
