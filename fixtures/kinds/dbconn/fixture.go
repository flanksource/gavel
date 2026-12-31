package dbconn

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

const refPrefix = "connection://"

// Connections is a fixture's declared `connections:` layered over the
// catalog: named entries answer their name (or connection://<name>) ahead of
// the host resolver and the gavel store, and each list entry is resolved once
// as the default for its connection type.
//
// A declaration with access: temporary answers with a credential made for the
// step on first use, which Lease gives back.
type Connections struct {
	context dbcontext.Context
	// stored is context answering every declaration with its own credential.
	stored   dbcontext.Context
	set      fixtures.ConnectionSet
	redact   func(...string)
	defaults []declaredDefault
	temporary
}

type declaredDefault struct {
	ref      string
	access   connectionuse.Access
	resolved *Resolved
}

// NamedConnection is a named `connections:` entry as a picker offers it: Ref
// is the connection://<name> value the named layer answers. Connection is
// unhydrated; an inline entry's carries the credentials it was declared with.
type NamedConnection struct {
	Name       string
	Ref        string
	Connection *models.Connection
}

// StepConnections is the step's fixture connections, resolved against the
// step's directory and the host's resolver (RunOptions.Connections).
// The reserved name `records` resolves, ahead of the host, to the fixture's
// record store (StepContext.Records), opened only when a step names it.
func StepConnections(ctx context.Context, step *fixtures.StepContext, opts Options) (*Connections, error) {
	request, err := step.CatalogRequest()
	if err != nil {
		return nil, err
	}
	return OpenConnections(ctx, OpenOptions{WorkDir: request.WorkDir, Host: recordsLayer(step, request.Host), Set: request.Set, Lease: request.Lease, Redact: step.Scope.AddSecrets, Options: opts})
}

// recordsLayer answers `records` and connection://records with the step's
// record store's read-only sqlite connection, and everything else through next.
func recordsLayer(step *fixtures.StepContext, next dbcontext.ConnectionResolver) dbcontext.ConnectionResolver {
	return func(ctx dbcontext.Context, reference string) (*models.Connection, error) {
		if strings.TrimPrefix(reference, refPrefix) != records.ConnectionName {
			if next == nil {
				return nil, nil
			}
			return next(ctx, reference)
		}
		store, err := step.Records()
		if err != nil {
			return nil, fmt.Errorf("connection %q: %w", reference, err)
		}
		return store.Connection(ctx)
	}
}

// OpenOptions are where OpenConnections resolves: the fixture directory, the
// host resolver (nil for none), the fixture's declaration, rendered (nil for
// none), and who its temporary credentials are for.
type OpenOptions struct {
	WorkDir string
	Host    dbcontext.ConnectionResolver
	Set     *fixtures.ConnectionSet
	Lease   fixtures.ConnectionLease
	// Redact is told the credentials of every connection that is resolved.
	Redact func(...string)
	Options
}

// OpenConnections layers the declaration over AttachCatalog and resolves its
// defaults, failing on an inline entry that does not decode, a default that
// does not resolve, or two defaults of one type — every offender named.
func OpenConnections(ctx context.Context, open OpenOptions) (*Connections, error) {
	dbctx, err := AttachCatalog(ctx, open.WorkDir, open.Host, open.Options)
	if err != nil {
		return nil, err
	}
	c := &Connections{context: dbctx, stored: dbctx, redact: open.Redact, temporary: temporary{base: dbctx, lease: open.Lease}}
	if open.Set == nil {
		return c, nil
	}
	c.set = *open.Set
	inline, err := decodeNamed(c.set)
	if err != nil {
		return nil, err
	}
	c.stored = dbctx.WithConnectionResolver(namedLayer(c.set, inline, dbctx.ConnectionResolver()))
	c.context = c.stored.WithConnectionResolver(c.temporaryLayer(c.set, c.stored.ConnectionResolver()))
	return c, c.resolveDefaults()
}

func decodeNamed(set fixtures.ConnectionSet) (map[string]*models.Connection, error) {
	inline := map[string]*models.Connection{}
	var errs []error
	if _, ok := set.Named[records.ConnectionName]; ok {
		errs = append(errs, fmt.Errorf("connections.%s: the name is reserved for the fixture's record store (connection: %s); name the connection otherwise", records.ConnectionName, records.ConnectionName))
	}
	for _, name := range set.NamedKeys() {
		value, ok := set.Named[name].(map[string]any)
		if !ok {
			continue
		}
		if _, named := value["name"]; !named {
			value = mergedName(value, name)
		}
		connection, err := inlineConnection(value)
		if err != nil {
			errs = append(errs, fmt.Errorf("connections.%s: %w", name, err))
			continue
		}
		inline[name] = connection
	}
	return inline, errors.Join(errs...)
}

func mergedName(value map[string]any, name string) map[string]any {
	named := map[string]any{"name": name}
	for k, v := range value {
		named[k] = v
	}
	return named
}

// namedLayer answers a named entry's name and connection://<name>: an inline
// entry with its decoded connection, a string entry by resolving its
// reference through next, and one that could not be rendered with why.
func namedLayer(set fixtures.ConnectionSet, inline map[string]*models.Connection, next dbcontext.ConnectionResolver) dbcontext.ConnectionResolver {
	return func(ctx dbcontext.Context, reference string) (*models.Connection, error) {
		name := strings.TrimPrefix(reference, refPrefix)
		if err := set.Unusable[name]; err != nil {
			return nil, fmt.Errorf("connections.%s: %w", name, err)
		}
		entry, ok := set.Named[name]
		if !ok {
			return next(ctx, reference)
		}
		if connection, decoded := inline[name]; decoded {
			copied := *connection
			return &copied, nil
		}
		ref := entry.(string)
		connection, err := next(ctx, ref)
		if err == nil && connection == nil {
			err = fmt.Errorf("%q: %w", ref, ErrNotFound)
		}
		if err != nil {
			return nil, fmt.Errorf("connections.%s: %w", name, err)
		}
		return connection, nil
	}
}

// resolveDefaults resolves the list form's entries, skipping runsOn: remote
// ones: those are a remote step's target's to resolve, and reach it without
// their runsOn.
func (c *Connections) resolveDefaults() error {
	var errs []error
	for i, entry := range c.set.Defaults {
		if entry.RemoteResolved() {
			continue
		}
		ref := entry.Label()
		resolved, err := c.Resolve(entry.Connection)
		if err != nil {
			errs = append(errs, fmt.Errorf("connections[%d] %q: %w", i, ref, err))
			continue
		}
		if prior, ok := c.defaultEntry(resolved.Connection.Type); ok {
			errs = append(errs, fmt.Errorf("connections %q and %q are both %s connections: a type has one default", prior.ref, ref, resolved.Connection.Type))
			continue
		}
		c.defaults = append(c.defaults, declaredDefault{ref: ref, access: entry.Access, resolved: resolved})
	}
	return errors.Join(errs...)
}

func (c *Connections) defaultEntry(connectionType string) (declaredDefault, bool) {
	for _, d := range c.defaults {
		if d.resolved.Connection.Type == connectionType {
			return d, true
		}
	}
	return declaredDefault{}, false
}

// Resolve resolves ref — a string reference or an inline connection object —
// through the named layer, the host resolver and the gavel store.
func (c *Connections) Resolve(ref any) (*Resolved, error) {
	var connection *models.Connection
	var err error
	switch value := ref.(type) {
	case string:
		connection, err = resolveReference(c.context, value)
	case map[string]any:
		connection, err = inlineConnection(value)
	case nil:
		return nil, errors.New("no connection given: set a connection name, connection:// reference or inline connection")
	default:
		return nil, fmt.Errorf("connection must be a name, connection:// reference or object, got %T", ref)
	}
	if err != nil {
		return nil, err
	}
	hydrated, err := dbcontext.HydrateConnection(c.context, connection)
	if err != nil {
		return nil, fmt.Errorf("hydrate connection %q: %w", connection.Name, err)
	}
	if c.redact != nil {
		c.redact(Credentials(hydrated)...)
	}
	return answering(c.context, hydrated), nil
}

// Context is the commons-db context resolving references through the named
// layer, the host resolver and the gavel store.
func (c *Connections) Context() dbcontext.Context { return c.context }

// Unbound is a Resolved with no connection: the context alone, for a provider
// that reads no database (an exec profile) yet may still reference
// connection://… in its options.
func (c *Connections) Unbound() *Resolved { return &Resolved{Context: c.context} }

// DefaultFor is the declared default of connectionType.
func (c *Connections) DefaultFor(connectionType string) (*Resolved, bool) {
	d, ok := c.defaultEntry(connectionType)
	return d.resolved, ok
}

// ErrNoDefault is wrapped when a step that names no connection declares none
// it could use.
var ErrNoDefault = errors.New("no default connection")

// SingleDefault is the one declared connection of types, listed or named, for
// a step that names none; none or several is an error listing what was
// declared.
func (c *Connections) SingleDefault(types ...string) (*Resolved, error) {
	var declared []string
	var resolve func() (*Resolved, error)
	for _, d := range c.defaults {
		if slices.Contains(types, d.resolved.Connection.Type) {
			declared = append(declared, fmt.Sprintf("%q (%s)", d.ref, d.resolved.Connection.Type))
			resolve = func() (*Resolved, error) { return c.use(d) }
		}
	}
	named, err := c.NamedOfTypes(types)
	if err != nil {
		return nil, err
	}
	for _, entry := range named {
		declared = append(declared, fmt.Sprintf("%q (%s)", entry.Name, entry.Connection.Type))
		resolve = func() (*Resolved, error) { return c.Resolve(entry.Name) }
	}
	switch len(declared) {
	case 1:
		return resolve()
	case 0:
		err := fmt.Errorf("%w of type %s: name the step's connection or declare one under the fixture's connections: [<ref>]", ErrNoDefault, strings.Join(types, " or "))
		for _, name := range slices.Sorted(maps.Keys(c.set.Unusable)) {
			err = fmt.Errorf("%w; connections.%s: %w", err, name, c.set.Unusable[name])
		}
		return nil, err
	}
	return nil, fmt.Errorf("%d connections declared that it could use (%s): name the step's connection", len(declared), strings.Join(declared, ", "))
}

// Named resolves the named entry name.
func (c *Connections) Named(name string) (*Resolved, error) {
	if _, ok := c.set.Named[name]; !ok {
		return nil, fmt.Errorf("connection %q: %w among the fixture's connections (%s)", name, ErrNotFound, strings.Join(c.set.NamedKeys(), ", "))
	}
	return c.Resolve(name)
}

// NamedOfTypes is every named entry, sorted by name, whose connection type is
// one of types (every entry when types is empty).
func (c *Connections) NamedOfTypes(types []string) ([]NamedConnection, error) {
	var out []NamedConnection
	for _, name := range c.set.NamedKeys() {
		connection, err := c.stored.ConnectionResolver()(c.stored, name)
		if err != nil {
			return nil, err
		}
		if connection == nil {
			return nil, fmt.Errorf("connections.%s: %w", name, ErrNotFound)
		}
		if len(types) > 0 && !slices.Contains(types, connection.Type) {
			continue
		}
		out = append(out, NamedConnection{Name: name, Ref: refPrefix + name, Connection: connection})
	}
	return out, nil
}
