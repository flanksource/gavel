package form

import (
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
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
		param := fixtures.ConnectionParam{Ref: ref}
		conns, err := f.low.connections()
		if err == nil {
			var resolved *dbconn.Resolved
			if resolved, err = conns.Resolve(ref); err == nil {
				param.Children, err = dbconn.Children(resolved)
			}
		}
		param.Err = err
		outputs[name] = param
	}
}
