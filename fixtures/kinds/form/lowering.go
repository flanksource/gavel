package form

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/fixtures/kinds/lookup"
	"github.com/flanksource/gavel/fixtures/kinds/query"
)

// QueryLookupFilter names an `x-query` field's lookup.
const QueryLookupFilter = "query"

// lowering is one form step's schema lowering: the fixture connections it
// resolves `x-query` and connection pickers through (opened on first use), the
// lookup bindings it registered for the step's lifetime, and the connection
// defaults it prefills the prompt with.
type lowering struct {
	ctx     context.Context
	step    *fixtures.StepContext
	conns   *dbconn.Connections
	tokens  []string
	prefill []prefill
}

// prefill is a value the prompt starts from at path when nothing set it.
type prefill struct {
	path  []string
	value string
}

func (l *lowering) connections() (*dbconn.Connections, error) {
	if l.conns != nil {
		return l.conns, nil
	}
	conns, err := dbconn.StepConnections(l.ctx, l.step, dbconn.Options{})
	if err != nil {
		return nil, fmt.Errorf("fixture connections: %w", err)
	}
	l.conns = conns
	return conns, nil
}

// lookupSpec registers binding for the field at path and is its
// `x-clicky-lookup`.
func (l *lowering) lookupSpec(path []string, filter string, binding lookup.Binding) (map[string]any, error) {
	pointer := lookup.Pointer(path)
	token, err := lookup.Register(pointer, binding)
	if err != nil {
		return nil, err
	}
	l.tokens = append(l.tokens, token)
	return map[string]any{"url": lookup.URL(token, pointer), "filter": filter, "searchParam": "__lookup_q", "multi": false}, nil
}

// release drops every binding the step registered.
func (l *lowering) release() {
	for _, token := range l.tokens {
		lookup.Release(token)
	}
	l.tokens = nil
}

// connectionLookup is a `format: connection` picker's lookup in a fixture
// that declares `connections:` — its named connections listed beside the
// catalog's — and, for a picker of one type, the type's declared default as
// its prefill. Without a declaration it is nil: the global catalog lookup.
func (l *lowering) connectionLookup(prop map[string]any, path, types []string) (map[string]any, error) {
	if l.step.Test.Connections == nil {
		return nil, nil
	}
	conns, err := l.connections()
	if err != nil {
		return nil, err
	}
	if _, explicit := prop["default"]; !explicit && len(types) == 1 {
		if resolved, ok := conns.DefaultFor(types[0]); ok {
			l.prefill = append(l.prefill, prefill{path: path, value: resolved.Ref})
		}
	}
	return l.lookupSpec(path, ConnectionLookupFilter, lookup.ConnectionBinding{Types: types, Connections: conns, WorkDir: l.step.WorkDir})
}

// lowerQuery rewrites an `x-query: {connection?, sql | profile, params?,
// columns?}` property into a lookup bound to its SQL or stored profile.
// connection names a sibling `format: connection` property (the lookup is
// scoped to its value), else a named or catalog connection resolved now;
// omitted, a SQL query takes the fixture's single default and a profile runs
// on whatever connection it names itself, else none.
func (l *lowering) lowerQuery(prop map[string]any, path []string, siblings map[string]map[string]any) error {
	raw, ok := prop["x-query"]
	if !ok {
		return nil
	}
	delete(prop, "x-query")
	name := strings.Join(path, ".")
	binding, profileName, err := queryBinding(raw, prop)
	if err != nil {
		return fmt.Errorf("schema property %s: %w", name, err)
	}
	if profileName != "" {
		profile, err := query.ResolveStoredProfile(l.ctx, l.step, profileName)
		if err != nil {
			return fmt.Errorf("schema property %s: x-query.profile: %w", name, err)
		}
		binding.Profile = &profile
	}
	conns, err := l.connections()
	if err != nil {
		return fmt.Errorf("schema property %s: x-query: %w", name, err)
	}
	if binding.Profile != nil {
		binding.Connections = conns
	}
	from, err := l.bindConnection(&binding, conns, raw.(map[string]any)["connection"], siblings)
	if err != nil {
		return fmt.Errorf("schema property %s: x-query.connection: %w", name, err)
	}
	if from != "" {
		binding.From = append(slices.Clone(path[:len(path)-1]), from)
	}
	if rawFilter, ok := raw.(map[string]any)["filterBy"]; ok {
		field, _ := rawFilter.(string)
		if field == "" || field == path[len(path)-1] || siblings[field]["type"] != "string" {
			return fmt.Errorf("schema property %s: x-query.filterBy must name a sibling string property, got %v", name, rawFilter)
		}
		if from != "" {
			return fmt.Errorf("schema property %s: x-query.filterBy cannot share scope with a linked connection", name)
		}
		binding.FilterBy = append(slices.Clone(path[:len(path)-1]), field)
	}
	spec, err := l.lookupSpec(path, QueryLookupFilter, binding)
	if err != nil {
		return err
	}
	if from != "" {
		spec["scope"] = map[string]any{"param": "connection", "from": from}
	}
	if len(binding.FilterBy) > 0 {
		spec["scope"] = map[string]any{"param": "filterBy", "from": strings.Join(binding.FilterBy, ".")}
	}
	prop["type"] = "string"
	prop["x-clicky-lookup"] = spec
	return nil
}

// bindConnection points binding at its connection, returning the sibling
// property name when it is linked to one.
func (l *lowering) bindConnection(binding *lookup.QueryBinding, conns *dbconn.Connections, ref any, siblings map[string]map[string]any) (string, error) {
	if ref == nil {
		if binding.Profile != nil {
			return "", nil
		}
		resolved, err := conns.SingleDefault(query.SQLConnectionTypes()...)
		binding.Connection = resolved
		return "", err
	}
	name, ok := ref.(string)
	if !ok || strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("must name a sibling connection property or a connection, got %v", ref)
	}
	if sibling, linked := siblings[name]; linked {
		if sibling["format"] != "connection" {
			return "", fmt.Errorf("sibling property %s is not format: connection", name)
		}
		binding.Connections = conns
		return name, nil
	}
	resolved, err := conns.Resolve(name)
	binding.Connection = resolved
	return "", err
}

// queryBinding reads an x-query declaration on prop, which must otherwise be
// a plain string property. The stored profile it names, if any, is returned by
// name: the caller resolves it.
func queryBinding(raw any, prop map[string]any) (binding lookup.QueryBinding, profile string, err error) {
	spec, ok := raw.(map[string]any)
	if !ok {
		return binding, "", fmt.Errorf("x-query must be an object {connection?, sql | profile, params?, columns?}, got %T", raw)
	}
	for key := range spec {
		if !slices.Contains([]string{"connection", "sql", "profile", "params", "columns", "filterBy"}, key) {
			return binding, "", fmt.Errorf("x-query: unknown key %q (connection, sql, profile, params, columns, filterBy)", key)
		}
	}
	for _, conflict := range []string{"x-clicky-lookup", "enum", "format"} {
		if _, declared := prop[conflict]; declared {
			return binding, "", fmt.Errorf("x-query lists the options itself; drop %s", conflict)
		}
	}
	if t, ok := prop["type"]; ok && t != "string" {
		return binding, "", fmt.Errorf("an x-query value is a string, got type %v", t)
	}
	if binding.SQL, profile, err = querySource(spec); err != nil {
		return binding, "", err
	}
	if binding.Params, err = queryParams(spec["params"], profile != ""); err != nil {
		return binding, "", err
	}
	binding.Columns, err = queryColumns(spec["columns"])
	return binding, profile, err
}

// querySource is the x-query's SQL or the name of its stored profile: exactly one.
func querySource(spec map[string]any) (sql, profile string, err error) {
	sql, _ = spec["sql"].(string)
	if rawProfile, present := spec["profile"]; present {
		if profile, _ = rawProfile.(string); strings.TrimSpace(profile) == "" {
			return "", "", fmt.Errorf("x-query.profile must name a stored profile, got %v", rawProfile)
		}
	}
	switch {
	case strings.TrimSpace(sql) != "" && profile != "":
		return "", "", errors.New("x-query.sql and x-query.profile are mutually exclusive")
	case strings.TrimSpace(sql) == "" && profile == "":
		return "", "", fmt.Errorf("x-query.sql is required unless x-query.profile names a stored profile, got %v", spec["sql"])
	}
	return sql, profile, nil
}

// queryParams are the params a profile x-query binds beside the search text.
func queryParams(raw any, hasProfile bool) (map[string]any, error) {
	if raw == nil {
		return nil, nil
	}
	params, ok := raw.(map[string]any)
	switch {
	case !ok:
		return nil, fmt.Errorf("x-query.params must map param names to values, got %T", raw)
	case !hasProfile:
		return nil, errors.New("x-query.params needs x-query.profile")
	}
	if _, shadowed := params[lookup.SearchParam]; shadowed {
		return nil, fmt.Errorf("x-query.params.%s is the search text: drop it", lookup.SearchParam)
	}
	return params, nil
}

func queryColumns(raw any) (map[string]string, error) {
	if raw == nil {
		return nil, nil
	}
	object, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("x-query.columns must map option fields to columns, got %T", raw)
	}
	columns := make(map[string]string, len(object))
	for role, column := range object {
		name, ok := column.(string)
		if !ok || name == "" {
			return nil, fmt.Errorf("x-query.columns.%s must be a column name, got %v", role, column)
		}
		columns[role] = name
	}
	return columns, nil
}

// withPrefill is values with each connection default set where nothing is.
func (l *lowering) withPrefill(values map[string]any) map[string]any {
	out := maps.Clone(values)
	if out == nil {
		out = map[string]any{}
	}
	for _, p := range l.prefill {
		object := out
		for _, key := range p.path[:len(p.path)-1] {
			next, ok := object[key].(map[string]any)
			if !ok {
				next = map[string]any{}
				object[key] = next
			}
			object = next
		}
		if _, set := object[p.path[len(p.path)-1]]; !set {
			object[p.path[len(p.path)-1]] = p.value
		}
	}
	return out
}

// scopeProps is every property an object schema declares, its conditional
// and combinator branches' included: the siblings an x-query may link to.
func scopeProps(doc map[string]any) map[string]map[string]any {
	scope := map[string]map[string]any{}
	props, _ := doc["properties"].(map[string]any)
	for name, raw := range props {
		if prop, ok := raw.(map[string]any); ok {
			scope[name] = prop
		}
	}
	for _, branch := range branches(doc) {
		maps.Copy(scope, scopeProps(branch))
	}
	return scope
}

// branches are doc's then/else and allOf/anyOf/oneOf members.
func branches(doc map[string]any) []map[string]any {
	var out []map[string]any
	for _, key := range []string{"then", "else"} {
		if branch, ok := doc[key].(map[string]any); ok {
			out = append(out, branch)
		}
	}
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		items, _ := doc[key].([]any)
		for _, item := range items {
			if branch, ok := item.(map[string]any); ok {
				out = append(out, branch)
			}
		}
	}
	return out
}
