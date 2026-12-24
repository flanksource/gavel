package fixtures

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	dbcontext "github.com/flanksource/commons-db/context"
)

// ConnectionNeeds are the host connections a fixture run on a remote runner
// (gavel fixtures --remote) resolves there: Refs, each a reference the run
// names, and Types, whose every host connection is shipped so the runner's
// params form can offer them for a connection param left unanswered.
type ConnectionNeeds struct {
	Refs  []string
	Types []string
}

// connectionKindKeys are the setup `connections.<kind>` keys whose string
// value is a connection reference (expandConnectionShorthand).
var connectionKindKeys = []string{"kubernetes", "aws", "gcp", "azure", "opensearch"}

// FixtureConnectionNeeds reads the connections tree's run needs: its
// `format: connection` params (the value given in params, else the param's
// default, else its x-connection-types), the literal `connection:` refs of its
// steps and setup, and its `connections:` references. Templated refs and CEL
// resolve to a param, so they are covered by it. A connection param with no
// value and no types is an error: every host connection would be its options.
func FixtureConnectionNeeds(tree *FixtureNode, params map[string]any) (ConnectionNeeds, error) {
	needs := &connectionNeedSet{refs: map[string]bool{}, types: map[string]bool{}}
	var errs []error
	tree.walkTests(func(test *FixtureTest) {
		if err := needs.addTest(test, params); err != nil {
			errs = append(errs, err)
		}
	})
	if len(errs) > 0 {
		return ConnectionNeeds{}, errs[0]
	}
	return needs.sorted(), nil
}

func (n *FixtureNode) walkTests(visit func(*FixtureTest)) {
	if n == nil {
		return
	}
	if n.Type == TestNode && n.Test != nil {
		visit(n.Test)
	}
	for _, child := range n.Children {
		child.walkTests(visit)
	}
}

type connectionNeedSet struct{ refs, types map[string]bool }

func (s *connectionNeedSet) sorted() ConnectionNeeds {
	var needs ConnectionNeeds
	for ref := range s.refs {
		needs.Refs = append(needs.Refs, ref)
	}
	for t := range s.types {
		needs.Types = append(needs.Types, t)
	}
	slices.Sort(needs.Refs)
	slices.Sort(needs.Types)
	return needs
}

func (s *connectionNeedSet) addTest(test *FixtureTest, params map[string]any) error {
	if step := test.Step; step != nil && step.ID == ParamsStepID {
		var config struct {
			Schema any `json:"schema"`
		}
		if err := json.Unmarshal(step.Config, &config); err != nil {
			return fmt.Errorf("params: %w", err)
		}
		return s.addParams(config.Schema, params)
	}
	if step := test.Step; step != nil && len(step.Config) > 0 {
		if err := s.addLiteralRefs(step.Config); err != nil {
			return fmt.Errorf("step %s: %w", step.ID, err)
		}
	}
	if test.Step != nil {
		s.addUses(test.Step.Connections, test.Connections)
	}
	if test.Setup != nil {
		s.addUses(test.Setup.uses, test.Connections)
		raw, err := json.Marshal(test.Setup)
		if err != nil {
			return fmt.Errorf("setup: %w", err)
		}
		if err := s.addLiteralRefs(raw); err != nil {
			return fmt.Errorf("setup: %w", err)
		}
	}
	s.addConnectionSet(test.Connections)
	return nil
}

// addUses records the references uses name themselves; those of a name set
// declares are the declaration's.
func (s *connectionNeedSet) addUses(uses *ConnectionUses, set *ConnectionSet) {
	for _, name := range uses.names() {
		if set != nil {
			if _, declared := set.Named[strings.TrimPrefix(name, connectionScheme)]; declared {
				continue
			}
		}
		s.addRef(name)
	}
}

func (s *connectionNeedSet) addConnectionSet(set *ConnectionSet) {
	if set == nil {
		return
	}
	for _, name := range set.NamedKeys() {
		ref, isRef := set.Named[name].(string)
		if isRef && !set.RemoteResolved(name) {
			s.addRef(ref)
		}
		if object, _ := set.Named[name].(map[string]any); isRef && answeredOnRunner(strings.TrimSpace(ref)) || isComputed(object) {
			delete(s.refs, name)
			delete(s.refs, connectionScheme+name)
		}
	}
	for _, entry := range set.Defaults {
		if ref, ok := entry.Connection.(string); ok && !entry.RemoteResolved() {
			s.addRef(ref)
		}
	}
}

// addRef records ref unless it is templated or CEL, which a param answers, or
// a plugin's, which the runner's own plugin answers.
func (s *connectionNeedSet) addRef(ref string) {
	if ref = strings.TrimSpace(ref); !answeredOnRunner(ref) {
		s.refs[ref] = true
	}
}

func answeredOnRunner(ref string) bool {
	_, owned := PluginRegistry().Owns(ref)
	return owned || ref == "" || strings.Contains(ref, "{{") || strings.HasPrefix(ref, "params.") || strings.HasPrefix(ref, "$")
}

func (s *connectionNeedSet) addLiteralRefs(raw json.RawMessage) error {
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return err
	}
	s.walkLiteralRefs(tree)
	return nil
}

// walkLiteralRefs records every string `connection:` value, and every string
// under a `connections.<kind>` key, anywhere in value.
func (s *connectionNeedSet) walkLiteralRefs(value any) {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			s.walkLiteralRefs(item)
		}
	case map[string]any:
		for key, child := range v {
			if ref, ok := child.(string); ok && key == "connection" {
				s.addRef(ref)
			}
			if kinds, ok := child.(map[string]any); ok && key == "connections" {
				for kind, entry := range kinds {
					if ref, ok := entry.(string); ok && slices.Contains(connectionKindKeys, kind) {
						s.addRef(ref)
					}
				}
			}
			s.walkLiteralRefs(child)
		}
	}
}

// addParams walks a params schema, nested `allOf`/`then` included, for its
// `format: connection` properties.
func (s *connectionNeedSet) addParams(schema any, params map[string]any) error {
	switch v := schema.(type) {
	case []any:
		for _, item := range v {
			if err := s.addParams(item, params); err != nil {
				return err
			}
		}
	case map[string]any:
		if properties, ok := v["properties"].(map[string]any); ok {
			for name, property := range properties {
				if err := s.addParam(name, property, params); err != nil {
					return err
				}
			}
		}
		for key, child := range v {
			if key != "properties" {
				if err := s.addParams(child, params); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *connectionNeedSet) addParam(name string, property any, params map[string]any) error {
	schema, ok := property.(map[string]any)
	if !ok || schema["format"] != "connection" {
		return s.addParams(property, params)
	}
	for _, value := range []any{params[name], schema["default"]} {
		if ref, ok := value.(string); ok && ref != "" {
			s.addRef(ref)
			return nil
		}
	}
	types, _ := schema["x-connection-types"].([]any)
	if len(types) == 0 {
		return fmt.Errorf("connection param %s declares no x-connection-types for the runner's form to offer: pass --param %s=<connection>", name, name)
	}
	for _, t := range types {
		s.types[fmt.Sprint(t)] = true
	}
	return nil
}

// ResolveHostConnection is ref as the host's connection catalog answers it,
// hydrated, as the inline connection object a runner decodes: the same
// resolution a runsOn step's connections get (step_remote_connections.go).
func ResolveHostConnection(catalog dbcontext.Context, ref string) (map[string]any, error) {
	return inlineConnection(catalog, ref)
}
