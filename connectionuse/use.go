// Package connectionuse is a connection as a command is given it: which one,
// who holds its credential, and whether that is the stored one or one made for
// the occasion. Fixture steps, setups and hooks all declare it alike.
package connectionuse

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/flanksource/commons-db/connection/plugin"
)

const (
	// AccessStored uses the connection's own credential.
	AccessStored = "stored"
	// AccessTemporary makes a new, short-lived one.
	AccessTemporary = "temporary"
)

// Access is which credential of a connection is used.
type Access struct {
	Access string `json:"access,omitempty" yaml:"access,omitempty"`
	// TTL is how long a temporary credential lasts, such as 30m; empty is the
	// command's timeout and a margin.
	TTL string `json:"ttl,omitempty" yaml:"ttl,omitempty"`
	// Scope narrows a temporary credential, in its connection type's terms.
	Scope map[string]any `json:"scope,omitempty" yaml:"scope,omitempty"`
}

// Temporary reports whether a new credential is made.
func (a Access) Temporary() bool { return a.Access == AccessTemporary }

// Lifetime is TTL; 0 when unset.
func (a Access) Lifetime() (time.Duration, error) {
	if a.TTL == "" {
		return 0, nil
	}
	ttl, err := time.ParseDuration(a.TTL)
	if err != nil || ttl <= 0 {
		return 0, fmt.Errorf("ttl %q is not a duration such as 30m", a.TTL)
	}
	return ttl, nil
}

// Validate refuses an access that says one thing and means another.
func (a Access) Validate() error {
	switch a.Access {
	case AccessTemporary:
	case "", AccessStored:
		if a.TTL != "" || len(a.Scope) > 0 {
			return errors.New("ttl and scope are for a temporary credential: set access: temporary")
		}
	default:
		return fmt.Errorf("access must be %s or %s, got %q", AccessStored, AccessTemporary, a.Access)
	}
	_, err := a.Lifetime()
	return err
}

// Use is one connection a command uses: a reference alone, or an object.
type Use struct {
	// Connection is a declared connection's name or a connection:// reference.
	Connection string `json:"connection" yaml:"connection"`
	// Mode is who holds the credential; empty is direct, the command itself.
	Mode   plugin.Mode `json:"mode,omitempty" yaml:"mode,omitempty"`
	Access `yaml:",inline"`
	// Env sets variables to the connection's fields (url, username, password,
	// properties.<name>, ...) in place of those its type sets by itself.
	Env map[string]string `json:"env,omitempty" yaml:"env,omitempty"`
}

// Validate checks what can be known without resolving the connection.
func (u Use) Validate() error {
	if u.Connection == "" {
		return errors.New("a connection is a name, a connection:// reference or {connection: <ref>, mode, access, ttl, scope, env}")
	}
	if u.Mode != "" && u.Mode != plugin.ModeDirect && u.Mode != plugin.ModeProxied {
		return fmt.Errorf("connection %s: mode must be %s or %s, got %q", u.Connection, plugin.ModeDirect, plugin.ModeProxied, u.Mode)
	}
	if err := u.Access.Validate(); err != nil {
		return fmt.Errorf("connection %s: %w", u.Connection, err)
	}
	return nil
}

// RequireTTL refuses a temporary credential with no ttl for a user, such as a
// hook, that has no timeout to take one from.
func RequireTTL(uses []Use, user string) error {
	for _, use := range uses {
		if use.Temporary() && use.TTL == "" {
			return fmt.Errorf("connection %s: set ttl: how long %s runs is not known", use.Connection, user)
		}
	}
	return nil
}

func (u *Use) UnmarshalJSON(data []byte) error {
	type object Use
	var decoded object
	if err := json.Unmarshal(data, &decoded.Connection); err != nil {
		strict := json.NewDecoder(bytes.NewReader(data))
		strict.DisallowUnknownFields()
		if err := strict.Decode(&decoded); err != nil {
			return fmt.Errorf("connection: %w", err)
		}
	}
	*u = Use(decoded)
	return u.Validate()
}

func (u *Use) UnmarshalYAML(unmarshal func(any) error) error {
	var raw any
	if err := unmarshal(&raw); err != nil {
		return err
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("connection: %w", err)
	}
	return u.UnmarshalJSON(encoded)
}

// Schema is the JSON schema of a `connections:` list of uses. computed are the
// other ways its reader spells a connection's name.
func Schema(computed ...any) map[string]any {
	names := append([]any{map[string]any{"type": "string", "minLength": 1}}, computed...)
	properties := AccessProperties()
	properties["connection"] = map[string]any{"oneOf": names}
	properties["mode"] = map[string]any{"enum": []string{string(plugin.ModeDirect), string(plugin.ModeProxied)},
		"description": "Who holds the credential: direct (default) gives it to the command; proxied gives the command a placeholder and a proxy that swaps it in, for https connections with a header credential and Kubernetes."}
	properties["env"] = map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"},
		"description": "Variables to set from the connection's fields (url, username, password, certificate, properties.<name>), in place of those its type sets by itself."}
	return map[string]any{
		"type":        "array",
		"description": "Connections the command is given, as the variables and private files its tools read: a connection's name, a connection:// reference, or an object naming one.",
		"items": map[string]any{"oneOf": append(slices.Clone(names),
			map[string]any{"type": "object", "additionalProperties": false, "required": []string{"connection"}, "properties": properties})},
	}
}

// AccessProperties are the schema properties of an Access.
func AccessProperties() map[string]any {
	return map[string]any{
		"access": map[string]any{"enum": []string{AccessStored, AccessTemporary},
			"description": "stored (default) uses the connection's own credential; temporary makes a new, short-lived one, and fails if its type cannot."},
		"ttl":   map[string]any{"type": "string", "description": "How long a temporary credential lasts, such as 30m; by default the timeout of what uses it, and a margin."},
		"scope": map[string]any{"type": "object", "description": "What a temporary credential may do, in its type's terms: {serviceAccount, namespace} for kubernetes, {role} for aws, {repositories, permissions} for github."},
	}
}
