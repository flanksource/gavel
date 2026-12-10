package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"sort"

	"github.com/flanksource/commons/logger"
	"github.com/goccy/go-yaml"

	"github.com/flanksource/gavel/remote/targetapi"
)

// ConnectionSet is a fixture's `connections:` declaration. The list form names
// connections (catalog names or connection:// references) that each become the
// default for their resolved type (Defaults); the map form declares named
// connections, each a string reference or an inline commons-db connection
// object (Named). A declaration is one form or the other.
//
// An entry of either form may say where a remote step resolves it: `local`,
// the default, resolves it on the host and sends it to the target resolved;
// `remote` sends the reference for the target's gavel to resolve. A reference
// that sets runsOn is spelled {connection: <ref>, runsOn: remote}.
type ConnectionSet struct {
	Defaults []ConnectionDefault
	Named    map[string]any
	// RunsOn is the runsOn of the named entries that declare one, by name.
	RunsOn map[string]string
}

// ConnectionDefault is one list-form entry: a catalog name or connection://
// reference — or, as a remote step's target receives a runsOn: local entry
// the host resolved, an inline connection object — and its runsOn ("" when
// it declares none).
type ConnectionDefault struct {
	Connection any
	RunsOn     string
}

// RemoteResolved reports whether a remote step's target resolves the entry
// itself (runsOn: remote) rather than receiving it resolved.
func (d ConnectionDefault) RemoteResolved() bool { return d.RunsOn == ConnectionRunsOnRemote }

// Label names the entry in messages: its reference, or an inline object's
// name.
func (d ConnectionDefault) Label() string {
	if ref, ok := d.Connection.(string); ok {
		return ref
	}
	object, _ := d.Connection.(map[string]any)
	return fmt.Sprintf("inline %v", object["name"])
}

func (d ConnectionDefault) declared() any {
	if ref, ok := d.Connection.(string); ok && d.RunsOn == "" {
		return ref
	}
	entry := map[string]any{"connection": d.Connection}
	if d.RunsOn != "" {
		entry[connectionRunsOnKey] = d.RunsOn
	}
	return entry
}

// ConnectionRunsOnRemote is the connection runsOn that leaves a remote step's
// connection for the target to resolve.
const ConnectionRunsOnRemote = "remote"

// connectionRunsOnKey is the key a connection entry declares its runsOn with.
const connectionRunsOnKey = "runsOn"

// RemoteResolved reports whether a remote step's target resolves the named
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
	if len(s.RunsOn) == 0 {
		return s.Named
	}
	named := make(map[string]any, len(s.Named))
	for name, entry := range s.Named {
		runsOn, placed := s.RunsOn[name]
		switch value := entry.(type) {
		case string:
			if placed {
				entry = map[string]any{"connection": value, connectionRunsOnKey: runsOn}
			}
		case map[string]any:
			if placed {
				entry = maps.Clone(value)
				entry.(map[string]any)[connectionRunsOnKey] = runsOn
			}
		}
		named[name] = entry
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
			entry, runsOn, err := namedEntry(name, entry)
			if err != nil {
				return err
			}
			set.Named[name] = entry
			if runsOn != "" {
				if set.RunsOn == nil {
					set.RunsOn = map[string]string{}
				}
				set.RunsOn[name] = runsOn
			}
		}
		*s = set
	default:
		return fmt.Errorf("connections must be a list of connection references or a map of name to reference or inline connection, got %T %v", raw, raw)
	}
	return nil
}

// listEntry is one list-form entry: a reference, or {connection: <ref or
// inline object>, runsOn: local|remote} with nothing else.
func listEntry(entry any) (ConnectionDefault, error) {
	if ref, ok := entry.(string); ok && ref != "" {
		return ConnectionDefault{Connection: ref}, nil
	}
	object, ok := entry.(map[string]any)
	if !ok {
		return ConnectionDefault{}, errors.New("not a reference or object")
	}
	var parsed ConnectionDefault
	for key, value := range object {
		switch key {
		case "connection":
			if ref, isRef := value.(string); (!isRef || ref == "") && !isObject(value) {
				return ConnectionDefault{}, fmt.Errorf("connection must be a reference or inline connection, got %T %v", value, value)
			}
			parsed.Connection = value
		case connectionRunsOnKey:
			if value != targetapi.Local && value != ConnectionRunsOnRemote {
				return ConnectionDefault{}, fmt.Errorf("runsOn must be local or remote, got %v", value)
			}
			parsed.RunsOn = value.(string)
		default:
			return ConnectionDefault{}, fmt.Errorf("unknown key %q", key)
		}
	}
	if parsed.Connection == nil {
		return ConnectionDefault{}, errors.New("no connection: key")
	}
	return parsed, nil
}

func isObject(value any) bool {
	_, ok := value.(map[string]any)
	return ok
}

// namedEntry is a map entry without its runsOn, and that runsOn; a
// {connection: <ref>} left once runsOn is taken out is the reference itself.
func namedEntry(name string, entry any) (any, string, error) {
	object, ok := entry.(map[string]any)
	if !ok {
		return entry, "", checkNamedConnection(name, entry)
	}
	raw, placed := object[connectionRunsOnKey]
	if !placed {
		return entry, "", nil
	}
	runsOn, _ := raw.(string)
	if runsOn != targetapi.Local && runsOn != ConnectionRunsOnRemote {
		return nil, "", fmt.Errorf("connections.%s.runsOn must be local or remote, got %v", name, raw)
	}
	rest := maps.Clone(object)
	delete(rest, connectionRunsOnKey)
	if ref, isRef := rest["connection"].(string); isRef && len(rest) == 1 {
		return ref, runsOn, checkNamedConnection(name, ref)
	}
	return rest, runsOn, nil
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
