package fixtures

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/flanksource/commons-db/connection"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// takeConnectionRunsOn is setup without the runsOn of its `connections.<kind>`
// objects, and those runsOn by kind. shell.Setup has no runsOn, so gavel
// keeps it beside the setup (SetupSpec.connectionRunsOn). The tree is copied,
// never changed.
func takeConnectionRunsOn(setup any) (any, map[string]string, error) {
	root, ok := setup.(orderedObject)
	if !ok {
		return setup, nil, nil
	}
	runsOn := map[string]string{}
	out := make(orderedObject, len(root))
	for i, member := range root {
		out[i] = member
		connections, ok := member.Value.(orderedObject)
		if member.Key != "connections" || !ok {
			continue
		}
		stripped := make(orderedObject, len(connections))
		for j, entry := range connections {
			value, placed, err := takeRunsOn(entry)
			if err != nil {
				return nil, nil, err
			}
			stripped[j] = orderedMember{Key: entry.Key, Value: value}
			if placed != "" {
				runsOn[entry.Key] = placed
			}
		}
		out[i].Value = stripped
	}
	return out, runsOn, nil
}

// takeRunsOn is one `connections.<kind>` entry without its runsOn, and that
// runsOn ("" when it declares none).
func takeRunsOn(entry orderedMember) (any, string, error) {
	object, ok := entry.Value.(orderedObject)
	if !ok || !connectionKinds()[entry.Key] {
		return entry.Value, "", nil
	}
	var runsOn string
	rest := orderedObject{}
	for _, member := range object {
		if member.Key != connectionRunsOnKey {
			rest = append(rest, member)
			continue
		}
		runsOn, _ = member.Value.(string)
		if runsOn != runnerapi.Local && runsOn != ConnectionRunsOnRemote {
			return nil, "", fmt.Errorf("connections.%s.runsOn must be local or remote, got %v", entry.Key, member.Value)
		}
	}
	return rest, runsOn, nil
}

// splitConnections is connections without the object connections runsOn
// places remote (host), and those alone (remote).
func splitConnections(connections connection.ExecConnections, runsOn map[string]string) (host, remote connection.ExecConnections) {
	host = connections
	hostValue, remoteValue := reflect.ValueOf(&host).Elem(), reflect.ValueOf(&remote).Elem()
	typ := hostValue.Type()
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		if connectionKinds()[name] && runsOn[name] == ConnectionRunsOnRemote {
			remoteValue.Field(i).Set(hostValue.Field(i))
			hostValue.Field(i).SetZero()
		}
	}
	return host, remote
}

// withConnectionRunsOn is an encoded setup with runsOn put back on the
// connections that declared one, so a worker decodes the setup as authored.
func withConnectionRunsOn(encoded []byte, runsOn map[string]string) ([]byte, error) {
	if len(runsOn) == 0 {
		return encoded, nil
	}
	var setup map[string]any
	if err := json.Unmarshal(encoded, &setup); err != nil {
		return nil, fmt.Errorf("setup: %w", err)
	}
	connections, _ := setup["connections"].(map[string]any)
	for kind, placed := range runsOn {
		entry, ok := connections[kind].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("setup: connections.%s declares runsOn: %s but is not configured", kind, placed)
		}
		entry[connectionRunsOnKey] = placed
	}
	return json.Marshal(setup)
}
