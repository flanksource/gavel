package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/flanksource/commons-db/connection/plugin"

	"github.com/flanksource/gavel/connectionuse"
)

// ConnectionPlugins are the plugins that add connection types; nil turns them
// off, as a server resolving for other users must. cmd/gavel sets it.
var ConnectionPlugins func() *plugin.Registry

// PluginRegistry is ConnectionPlugins' registry; nil when they are off.
func PluginRegistry() *plugin.Registry {
	if ConnectionPlugins == nil {
		return nil
	}
	return ConnectionPlugins()
}

// ConnectionUses is a `connections:` list as authored: the connections a step's
// process, or a setup's every process, is given. Its values may name params, so
// it is rendered when it is used.
type ConnectionUses struct{ entries []any }

func (u *ConnectionUses) UnmarshalJSON(data []byte) error {
	tree, err := decodeOrderedJSON(data)
	if err != nil {
		return fmt.Errorf("connections: %w", err)
	}
	return u.parse(tree)
}

func (u *ConnectionUses) parse(tree any) error {
	entries, ok := tree.([]any)
	if !ok {
		return errors.New("connections must be a list of connections to use; declare named ones at the top of the document")
	}
	for i, entry := range entries {
		if containsCEL(entry) || containsTemplate(entry) {
			continue // checked once rendered
		}
		if _, err := decodeUse(entry); err != nil {
			return fmt.Errorf("connections[%d]: %w", i, err)
		}
	}
	u.entries = entries
	return nil
}

func (u ConnectionUses) MarshalJSON() ([]byte, error) { return encodeOrderedJSON(u.entries) }

func decodeUse(entry any) (use connectionuse.Use, err error) {
	encoded, err := encodeOrderedJSON(entry)
	if err != nil {
		return use, err
	}
	return use, json.Unmarshal(encoded, &use)
}

func containsTemplate(value any) bool {
	encoded, err := encodeOrderedJSON(value)
	return err == nil && strings.Contains(string(encoded), "{{")
}

// render is the uses over vars, each named by the reference behind the name set
// declares for it.
func (u *ConnectionUses) render(vars map[string]any, set *ConnectionSet) ([]connectionuse.Use, error) {
	if u == nil {
		return nil, nil
	}
	uses := make([]connectionuse.Use, 0, len(u.entries))
	for i, entry := range u.entries {
		rendered, err := renderUse(entry, vars)
		if err == nil {
			rendered, err = set.behind(rendered)
		}
		if err != nil {
			return nil, fmt.Errorf("connections[%d]: %w", i, err)
		}
		uses = append(uses, rendered)
	}
	return uses, nil
}

func renderUse(entry any, vars map[string]any) (connectionuse.Use, error) {
	object, ok := entry.(orderedObject)
	if _, computed, err := celValueExpression(object); !ok || computed || err != nil {
		object = orderedObject{{Key: "connection", Value: entry}}
	}
	rendered := make(orderedObject, len(object))
	for i, member := range object {
		render := renderDetached
		if member.Key == "connection" {
			render = renderReference
		}
		value, err := render(member.Value, vars)
		if err != nil {
			return connectionuse.Use{}, err
		}
		rendered[i] = orderedMember{Key: member.Key, Value: value}
	}
	return decodeUse(rendered)
}

// split is the uses a runner resolves itself, since they name a connection
// declared runsOn: remote, and the others.
func (u *ConnectionUses) split(set *ConnectionSet) (host, remote *ConnectionUses) {
	if u == nil {
		return nil, nil
	}
	host, remote = &ConnectionUses{}, &ConnectionUses{}
	for _, entry := range u.entries {
		to := host
		if text, ok := usedName(entry); ok && set != nil && set.RemoteResolved(strings.TrimPrefix(text, connectionScheme)) {
			to = remote
		}
		to.entries = append(to.entries, entry)
	}
	return host, remote
}

// usedName is the connection entry names, when it is text.
func usedName(entry any) (string, bool) {
	if object, ok := entry.(orderedObject); ok {
		for _, member := range object {
			if member.Key == "connection" {
				entry = member.Value
			}
		}
	}
	name, ok := entry.(string)
	return name, ok
}

func (u *ConnectionUses) names() []string {
	if u == nil {
		return nil
	}
	var names []string
	for _, entry := range u.entries {
		if name, ok := usedName(entry); ok {
			names = append(names, name)
		}
	}
	return names
}

const connectionScheme = "connection://"

// errParamsUnanswered is a connection that reads params before the fixture's
// form was answered.
var errParamsUnanswered = errors.New("it reads params, which are not answered yet")

// celParams matches a CEL expression reading the params root.
var celParams = regexp.MustCompile(`(^|[^\w.])params\b`)

func readsParams(value any) bool {
	switch v := value.(type) {
	case string:
		return paramsTemplate.MatchString(v)
	case orderedObject:
		for _, member := range v {
			if text, ok := member.Value.(string); ok && member.Key == CELValueKey && celParams.MatchString(text) || readsParams(member.Value) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if readsParams(item) {
				return true
			}
		}
	}
	return false
}

// renderReference is what a connection value names: params.<name> or another
// step's value, a template, a $cel value, or the text itself.
func renderReference(value any, vars map[string]any) (any, error) {
	if text, ok := value.(string); ok && rootPath.MatchString(text) {
		root, _, _ := strings.Cut(text, ".")
		if _, bound := vars[root]; !bound && root == ParamsStepID {
			return nil, errParamsUnanswered
		}
	}
	if expression, ok := connectionReference(orderedMember{Key: "connection", Value: value}, vars); ok {
		found, err := EvalCELValue(expression, vars)
		if err != nil {
			return nil, err
		}
		if param, ok := found.(ConnectionParam); ok {
			found = param.Ref
		}
		if found == nil || found == "" {
			return nil, fmt.Errorf("%s is empty", expression)
		}
		return found, nil
	}
	return renderDetached(value, vars)
}

// renderDetached is renderValue leaving value itself as authored, for it to be
// rendered again.
func renderDetached(value any, vars map[string]any) (any, error) {
	if _, answered := vars[ParamsStepID]; !answered && readsParams(value) {
		return nil, errParamsUnanswered
	}
	encoded, err := encodeOrderedJSON(value)
	if err != nil {
		return nil, err
	}
	copied, err := decodeOrderedJSON(encoded)
	if err != nil {
		return nil, err
	}
	return renderValue(copied, vars)
}
