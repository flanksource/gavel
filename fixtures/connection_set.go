package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/goccy/go-yaml"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// ConnectionSet is a fixture's `connections:` declaration. The list form names
// connections (catalog names or connection:// references) that each become the
// default for their resolved type (Defaults); the map form declares named
// connections, each a string reference or an inline commons-db connection
// object (Named). A declaration is one form or the other. A value may read the
// answered params: params.<name>, a template or {$cel: ...} (Render).
//
// An entry of either form may say where a remote step resolves it: `local`,
// the default, resolves it on the host and sends it to the runner resolved;
// `remote` sends the reference for the runner's gavel to resolve. A reference
// that sets runsOn, or access, is spelled {connection: <ref>, runsOn: remote}.
type ConnectionSet struct {
	Defaults []ConnectionDefault
	Named    map[string]any
	// RunsOn is the runsOn of the named entries that declare one, by name.
	RunsOn map[string]string
	// Access is the access of the named entries that declare one, by name.
	Access map[string]connectionuse.Access
	// Unusable is why Render could not say what a named entry is, by name:
	// using it fails with that, and nothing else does.
	Unusable map[string]error
}

// ConnectionDefault is one list-form entry: a catalog name or connection://
// reference — or, as a remote step's runner receives a runsOn: local entry
// the host resolved, an inline connection object — and its runsOn ("" when
// it declares none).
type ConnectionDefault struct {
	Connection any
	RunsOn     string
	connectionuse.Access
}

// RemoteResolved reports whether a remote step's runner resolves the entry
// itself (runsOn: remote) rather than receiving it resolved.
func (d ConnectionDefault) RemoteResolved() bool { return d.RunsOn == ConnectionRunsOnRemote }

// Label names the entry in messages: its reference, or an inline object's
// name.
func (d ConnectionDefault) Label() string {
	if ref, ok := d.Connection.(string); ok {
		return ref
	}
	object, _ := d.Connection.(map[string]any)
	if expression, computed := object[CELValueKey]; computed {
		return fmt.Sprint(expression)
	}
	return fmt.Sprintf("inline %v", object["name"])
}

func (d ConnectionDefault) declared() any {
	return declaredEntry(d.Connection, d.RunsOn, d.Access)
}

// declaredEntry is a reference or inline connection as it is authored with a
// runsOn and access.
func declaredEntry(connection any, runsOn string, access connectionuse.Access) any {
	if runsOn == "" && access.Access == "" && !isObject(connection) {
		return connection
	}
	entry := map[string]any{"connection": connection}
	if runsOn != "" {
		entry[connectionRunsOnKey] = runsOn
	}
	if access.Access != "" {
		entry["access"] = access.Access
	}
	if access.TTL != "" {
		entry["ttl"] = access.TTL
	}
	if len(access.Scope) > 0 {
		entry["scope"] = access.Scope
	}
	return entry
}

// ConnectionRunsOnRemote is the connection runsOn that leaves a remote step's
// connection for the runner to resolve.
const ConnectionRunsOnRemote = "remote"

// connectionRunsOnKey is the key a connection entry declares its runsOn with.
const connectionRunsOnKey = "runsOn"

// RemoteResolved reports whether a remote step's runner resolves the named
// entry name itself (runsOn: remote) rather than receiving it resolved.
func (s *ConnectionSet) RemoteResolved(name string) bool {
	return s.RunsOn[name] == ConnectionRunsOnRemote
}

// NamedKeys are the map form's names, sorted.
func (s *ConnectionSet) NamedKeys() []string {
	keys := make([]string, 0, len(s.Named))
	for key := range s.Named {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Render is the set over a step's template and CEL roots. A named entry that
// does not render is Unusable, so it fails only what uses it, and a default
// that reads params before the form was answered is left out.
func (s *ConnectionSet) Render(vars map[string]any) (*ConnectionSet, error) {
	if s == nil {
		return nil, nil
	}
	rendered := *s
	rendered.Defaults = nil
	for i, entry := range s.Defaults {
		connection, err := renderDeclared(entry.Connection, vars)
		if errors.Is(err, errParamsUnanswered) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("connections[%d]: %w", i, err)
		}
		entry.Connection = connection
		rendered.Defaults = append(rendered.Defaults, entry)
	}
	if s.Named == nil {
		return &rendered, nil
	}
	rendered.Named, rendered.Unusable = map[string]any{}, maps.Clone(s.Unusable)
	for name, entry := range s.Named {
		connection, err := renderDeclared(entry, vars)
		if err != nil {
			if rendered.Unusable == nil {
				rendered.Unusable = map[string]error{}
			}
			rendered.Unusable[name] = err
			continue
		}
		rendered.Named[name] = connection
	}
	return &rendered, nil
}

// renderDeclared is a declared reference, or inline connection, rendered.
func renderDeclared(entry any, vars map[string]any) (any, error) {
	encoded, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}
	tree, err := decodeOrderedJSON(encoded)
	if err != nil {
		return nil, err
	}
	rendered, err := renderReference(tree, vars)
	if err != nil {
		return nil, err
	}
	if encoded, err = encodeOrderedJSON(rendered); err != nil {
		return nil, err
	}
	var plain any
	if err := json.Unmarshal(encoded, &plain); err != nil {
		return nil, err
	}
	if ref, ok := plain.(string); !isObject(plain) && (!ok || ref == "") {
		return nil, fmt.Errorf("%s is not a connection, got %T %v", encodedText(tree), plain, plain)
	}
	return plain, nil
}

func encodedText(tree any) string {
	encoded, err := encodeOrderedJSON(tree)
	if err != nil {
		return fmt.Sprint(tree)
	}
	return string(encoded)
}

// behind is use naming the reference its declared name stands for, with the
// access declared for that name unless the use has its own. A use of an inline
// declaration, or of no declared name, is returned as it is.
func (s *ConnectionSet) behind(use connectionuse.Use) (connectionuse.Use, error) {
	if s == nil {
		return use, nil
	}
	name := strings.TrimPrefix(use.Connection, connectionScheme)
	if err := s.Unusable[name]; err != nil {
		return use, fmt.Errorf("connections.%s: %w", name, err)
	}
	entry, declared := s.Named[name]
	if !declared {
		return use, nil
	}
	if use.Access.Access == "" {
		use.Access = s.Access[name]
	}
	if ref, ok := entry.(string); ok {
		use.Connection = ref
	}
	return use, nil
}

func (s *ConnectionSet) UnmarshalJSON(b []byte) error {
	var raw any
	if err := json.Unmarshal(b, &raw); err != nil {
		return fmt.Errorf("connections: %w", err)
	}
	return s.parse(raw)
}

func (s *ConnectionSet) UnmarshalYAML(unmarshal func(any) error) error {
	var raw any
	if err := unmarshal(&raw); err != nil {
		return fmt.Errorf("connections: %w", err)
	}
	return s.parse(raw)
}

func (s ConnectionSet) MarshalJSON() ([]byte, error) { return json.Marshal(s.declared()) }

func (s ConnectionSet) MarshalYAML() (any, error) { return s.declared(), nil }

// declared is the set in the form it was declared in.
func (s ConnectionSet) declared() any {
	if s.Named == nil {
		defaults := make([]any, len(s.Defaults))
		for i, entry := range s.Defaults {
			defaults[i] = entry.declared()
		}
		return defaults
	}
	named := make(map[string]any, len(s.Named))
	for name, entry := range s.Named {
		runsOn, access := s.RunsOn[name], s.Access[name]
		inline, isInline := entry.(map[string]any)
		switch {
		case isInline && !isComputed(inline):
			if runsOn != "" {
				inline = maps.Clone(inline)
				inline[connectionRunsOnKey] = runsOn
			}
			named[name] = inline
		case isInline && runsOn == "" && access.Access == "":
			named[name] = inline
		default:
			named[name] = declaredEntry(entry, runsOn, access)
		}
	}
	return named
}

func (s *ConnectionSet) parse(raw any) error {
	switch value := raw.(type) {
	case []any:
		defaults := make([]ConnectionDefault, 0, len(value))
		for i, entry := range value {
			parsed, err := listEntry(entry)
			if err != nil {
				return fmt.Errorf("connections[%d] must be a connection name, connection:// reference or {connection: <ref>, runsOn: local|remote}, got %T %v: %w", i, entry, entry, err)
			}
			defaults = append(defaults, parsed)
		}
		*s = ConnectionSet{Defaults: defaults}
	case map[string]any:
		set := ConnectionSet{Named: make(map[string]any, len(value))}
		for name, entry := range value {
			parsed, err := namedEntry(name, entry)
			if err != nil {
				return err
			}
			set.Named[name] = parsed.Connection
			if parsed.RunsOn != "" {
				if set.RunsOn == nil {
					set.RunsOn = map[string]string{}
				}
				set.RunsOn[name] = parsed.RunsOn
			}
			if parsed.Access.Access != "" {
				if set.Access == nil {
					set.Access = map[string]connectionuse.Access{}
				}
				set.Access[name] = parsed.Access
			}
		}
		*s = set
	default:
		return fmt.Errorf("connections must be a list of connection references or a map of name to reference or inline connection, got %T %v", raw, raw)
	}
	return nil
}

// listEntry is one list-form entry: a reference, or {connection: <ref or
// inline object>, runsOn: local|remote, access, ttl, scope} with nothing else.
func listEntry(entry any) (ConnectionDefault, error) {
	if ref, ok := entry.(string); ok && ref != "" {
		return ConnectionDefault{Connection: ref}, nil
	}
	object, ok := entry.(map[string]any)
	if !ok {
		return ConnectionDefault{}, errors.New("not a reference or object")
	}
	if isComputed(object) {
		return ConnectionDefault{Connection: object}, nil
	}
	parsed, rest, err := takePlacement(object)
	if err != nil {
		return ConnectionDefault{}, err
	}
	connection, declared := rest["connection"]
	if !declared {
		for key := range rest {
			return ConnectionDefault{}, fmt.Errorf("unknown key %q", key)
		}
		return ConnectionDefault{}, errors.New("no connection: key")
	}
	for key := range rest {
		if key != "connection" {
			return ConnectionDefault{}, fmt.Errorf("unknown key %q", key)
		}
	}
	if ref, isRef := connection.(string); (!isRef || ref == "") && !isObject(connection) {
		return ConnectionDefault{}, fmt.Errorf("connection must be a reference or inline connection, got %T %v", connection, connection)
	}
	parsed.Connection = connection
	return parsed, nil
}

// accessKeys are the keys a declared reference sets its access with.
var accessKeys = []string{"access", "ttl", "scope"}

// takePlacement is an entry's runsOn, and its access when it names a
// connection, and the keys left once they are taken out.
func takePlacement(object map[string]any) (ConnectionDefault, map[string]any, error) {
	var parsed ConnectionDefault
	rest := maps.Clone(object)
	if raw, placed := object[connectionRunsOnKey]; placed {
		parsed.RunsOn, _ = raw.(string)
		if parsed.RunsOn != runnerapi.Local && parsed.RunsOn != ConnectionRunsOnRemote {
			return parsed, nil, fmt.Errorf("runsOn must be local or remote, got %v", raw)
		}
		delete(rest, connectionRunsOnKey)
	}
	if _, reference := object["connection"]; !reference {
		return parsed, rest, nil
	}
	access := map[string]any{}
	maps.DeleteFunc(rest, func(key string, value any) bool {
		taken := slices.Contains(accessKeys, key)
		if taken {
			access[key] = value
		}
		return taken
	})
	if len(access) == 0 {
		return parsed, rest, nil
	}
	encoded, err := json.Marshal(access)
	if err != nil {
		return parsed, nil, err
	}
	if err := json.Unmarshal(encoded, &parsed.Access); err != nil {
		return parsed, nil, err
	}
	return parsed, rest, parsed.Validate()
}

func isObject(value any) bool {
	_, ok := value.(map[string]any)
	return ok
}

// isComputed reports whether object is a {$cel: ...} value.
func isComputed(object map[string]any) bool {
	_, computed := object[CELValueKey]
	return computed && len(object) == 1
}

// namedEntry is a map entry without its runsOn and access, and those; a
// {connection: <ref>} left once they are taken out is the reference itself.
func namedEntry(name string, entry any) (ConnectionDefault, error) {
	object, ok := entry.(map[string]any)
	if !ok || isComputed(object) {
		return ConnectionDefault{Connection: entry}, checkNamedConnection(name, entry)
	}
	parsed, rest, err := takePlacement(object)
	if err != nil {
		return parsed, fmt.Errorf("connections.%s.%w", name, err)
	}
	parsed.Connection = rest
	if reference, named := rest["connection"]; named && len(rest) == 1 {
		if computed, ok := reference.(map[string]any); !ok || isComputed(computed) {
			parsed.Connection = reference
			return parsed, checkNamedConnection(name, reference)
		}
	}
	if parsed.Access.Access != "" {
		return parsed, fmt.Errorf("connections.%s: access is for a connection it names, and this one is declared here", name)
	}
	return parsed, nil
}

func checkNamedConnection(name string, entry any) error {
	switch value := entry.(type) {
	case string:
		if value != "" {
			return nil
		}
	case map[string]any:
		return nil
	}
	return fmt.Errorf("connections.%s must be a connection name, connection:// reference or inline connection object, got %T %v", name, entry, entry)
}

// legacyConnectionKey is the retired single-connection front-matter key.
const legacyConnectionKey = "connection"

// unmarshalFrontMatter decodes a markdown document's front matter, reading the
// retired `connection: <ref>` key as `connections: [<ref>]`.
func unmarshalFrontMatter(data []byte) (*FrontMatter, error) {
	var frontMatter FrontMatter
	if err := yaml.Unmarshal(data, &frontMatter); err != nil {
		return nil, fmt.Errorf("failed to parse YAML front-matter: %w", err)
	}
	legacy, ok := frontMatter.Metadata[legacyConnectionKey]
	if !ok {
		return &frontMatter, nil
	}
	ref, isString := legacy.(string)
	switch {
	case !isString || ref == "":
		return nil, fmt.Errorf("front-matter connection: must be a connection name or connection:// reference, got %T %v; declare an inline connection under connections: {<name>: {...}}", legacy, legacy)
	case frontMatter.Connections != nil:
		return nil, fmt.Errorf("front matter declares both connection: and connections: (move %q into connections)", ref)
	}
	logger.Warnf("front-matter connection: %s is deprecated, use connections: [%s]", ref, ref)
	frontMatter.Connections = &ConnectionSet{Defaults: []ConnectionDefault{{Connection: ref}}}
	delete(frontMatter.Metadata, legacyConnectionKey)
	return &frontMatter, nil
}
