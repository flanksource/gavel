package dbconn

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/commons-db/connection/plugin"
	dbcontext "github.com/flanksource/commons-db/context"

	"github.com/flanksource/gavel/fixtures"
)

// Param is ref as an expression reads it: its non-secret fields and, for a
// connection of a plugin, the connections it offers, each resolved when a
// field of it is read. A reference that does not resolve keeps why.
func (c *Connections) Param(ref string) fixtures.ConnectionParam {
	param := fixtures.ConnectionParam{Ref: ref}
	param.Children, param.Err = c.children(ref)
	return param
}

func (c *Connections) children(ref string) (map[string]any, error) {
	if reference, owned := fixtures.PluginRegistry().Owns(ref); owned && reference.Child == "" {
		return c.pluginChildren(reference)
	}
	resolved, err := c.Resolve(ref)
	if err != nil {
		return nil, err
	}
	if reference, answered := plugin.ReferenceOf(resolved.Connection); answered && reference.Child == "" {
		return c.pluginChildren(reference)
	}
	return Children(resolved)
}

func (c *Connections) pluginChildren(reference plugin.Reference) (map[string]any, error) {
	entry, err := fixtures.PluginRegistry().Describe(c.context, reference)
	if err != nil {
		return nil, err
	}
	later := c.outliving()
	children := map[string]any{}
	for name, value := range entry.Properties {
		children[name] = value
	}
	for _, child := range entry.Children {
		children[child.Name] = fixtures.ConnectionParam{Ref: child.Ref,
			Load: sync.OnceValues(func() (map[string]any, error) { return later.children(child.Ref) })}
	}
	children["name"], children["type"], children["ref"] = reference.Name, reference.Type, reference.String()
	return children, nil
}

// outliving is c for a param's fields, which later steps read once the step that
// resolved the param has ended. Reading a field makes no temporary credential.
func (c *Connections) outliving() *Connections {
	inner := c.stored.Context
	inner.Context = context.WithoutCancel(c.stored.Context)
	stored := dbcontext.Context{Context: inner}
	return &Connections{context: stored, stored: stored, set: c.set}
}

// Canonical is the reference of the connection that name is to a picker of
// types: name itself when something is stored or declared under it, else
// connection://<type>/<name> when a plugin of one of types has it, so that a
// plugin's connection can be given by its short name.
func (c *Connections) Canonical(name string, types []string) (string, error) {
	plugins := fixtures.PluginRegistry()
	owned := slices.DeleteFunc(slices.Clone(types), func(typ string) bool { return !slices.Contains(plugins.Types(), typ) })
	if name == "" || len(owned) == 0 || strings.Contains(name, "/") {
		return name, nil
	}
	if connection, err := c.stored.ConnectionResolver()(c.stored, name); err != nil || connection != nil {
		return name, err
	}
	var problems []error
	for _, typ := range owned {
		reference := plugin.Reference{Type: typ, Name: name}
		if _, err := plugins.Describe(c.context, reference); err != nil {
			problems = append(problems, err)
			continue
		}
		return reference.String(), nil
	}
	return "", errors.Join(problems...)
}
