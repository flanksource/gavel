package fixtures

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/common/types/traits"
)

// ConnectionParam is a `format: connection` param once the params step has
// resolved it: `params.<name>` in CEL. A step names it directly
// (`connection: params.aws`), and an expression reads its non-secret children
// (`params.aws.account`, `params.k8s.namespace`, `params.db.database`).
// Wherever a value leaves CEL — JSON, a `$cel` result, a template — it is the
// committed reference, so reports, prefills and resumes keep the name.
type ConnectionParam struct {
	// Ref is the committed connection name or connection:// reference.
	Ref string
	// Children are the connection's non-secret fields, by name.
	Children map[string]any
	// Load, when set, is asked for Children once one is read: a connection
	// that is itself a child of another is only resolved then.
	Load func() (map[string]any, error)
	// Err is why the reference did not resolve: reading a child fails with it.
	Err error
}

var (
	_ ref.Val            = ConnectionParam{}
	_ traits.Indexer     = ConnectionParam{}
	_ traits.FieldTester = ConnectionParam{}
)

// String renders the reference, so a template that prints the param prints
// the name it was committed as.
func (c ConnectionParam) String() string { return c.Ref }

func (c ConnectionParam) MarshalJSON() ([]byte, error) { return json.Marshal(c.Ref) }

// Get is a child by name; an unresolved connection, or a child its type does
// not have, is an error naming what it does have.
func (c ConnectionParam) Get(key ref.Val) ref.Val {
	name, ok := key.Value().(string)
	if !ok {
		return types.NewErr("connection %s: a child is read by name, got %v", c.Ref, key.Value())
	}
	c = c.loaded()
	if c.Err != nil {
		return types.NewErr("connection %s: %s is unavailable: %v", c.Ref, name, c.Err)
	}
	value, ok := c.Children[name]
	if !ok {
		return types.NewErr("connection %s has no %s; it has %s", c.Ref, name, strings.Join(c.childNames(), ", "))
	}
	return types.DefaultTypeAdapter.NativeToValue(value)
}

func (c ConnectionParam) loaded() ConnectionParam {
	if c.Load != nil {
		c.Children, c.Err = c.Load()
	}
	return c
}

// IsSet is has(params.<name>.<child>): whether the resolved connection has it.
func (c ConnectionParam) IsSet(key ref.Val) ref.Val {
	c = c.loaded()
	if c.Err != nil {
		return types.NewErr("connection %s: %v", c.Ref, c.Err)
	}
	name, _ := key.Value().(string)
	_, ok := c.Children[name]
	return types.Bool(ok)
}

func (c ConnectionParam) ConvertToNative(typeDesc reflect.Type) (any, error) {
	if typeDesc.Kind() == reflect.String || typeDesc.Kind() == reflect.Interface {
		return c.Ref, nil
	}
	return nil, fmt.Errorf("connection %s converts only to its reference, not %s", c.Ref, typeDesc)
}

func (c ConnectionParam) ConvertToType(typeVal ref.Type) ref.Val {
	if typeVal == types.StringType {
		return types.String(c.Ref)
	}
	return types.NewErr("connection %s converts only to string, not %s", c.Ref, typeVal.TypeName())
}

// Equal compares the reference, so `params.db == "lab"` keeps working (with
// the param on the left: a string's own Equal accepts only strings).
func (c ConnectionParam) Equal(other ref.Val) ref.Val {
	switch value := other.(type) {
	case ConnectionParam:
		return types.Bool(value.Ref == c.Ref)
	case types.String:
		return types.Bool(string(value) == c.Ref)
	}
	return types.False
}

func (c ConnectionParam) Type() ref.Type { return types.MapType }

// Value is the reference: what a `$cel` expression that ends at the param yields.
func (c ConnectionParam) Value() any { return c.Ref }

// rootPath is a dotted path of CEL identifiers, such as params.aws.
var rootPath = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)+$`)

// connectionReference reports whether a step's `connection:` names a bound
// value — `connection: params.aws`, `connection: lookup.target` — rather than a
// catalog name or connection:// reference, returning the expression to
// evaluate. Only a dotted path whose first segment is a root the step sees
// qualifies, so a catalog name is never read as an expression.
func connectionReference(member orderedMember, vars map[string]any) (string, bool) {
	text, ok := member.Value.(string)
	if member.Key != "connection" || !ok || !rootPath.MatchString(text) {
		return "", false
	}
	_, bound := vars[strings.SplitN(text, ".", 2)[0]]
	return text, bound
}

func (c ConnectionParam) childNames() []string {
	names := make([]string, 0, len(c.Children))
	for name := range c.Children {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
