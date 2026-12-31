package fixtures

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/commons-db/connection/plugin"
	dbcontext "github.com/flanksource/commons-db/context"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/connectionuse/prepare"
)

// connectionsMetadata is Metadata["connections"] on a step that was given
// connections: what each was, never its credential.
const connectionsMetadata = "connections"

// connecting gives a process connections: which, and how they resolve.
type connecting struct {
	uses    []connectionuse.Use
	catalog CatalogRequest
	// target and cluster are where the process runs.
	target  plugin.Target
	cluster string
	// reason and caller are recorded by who grants a temporary credential.
	reason, caller string
}

func (c connecting) prepare(ctx context.Context) (*prepare.Prepared, error) {
	if len(c.uses) == 0 {
		return nil, nil
	}
	if StepConnectionCatalog == nil {
		return nil, errors.New("connections: no step connection catalog is registered to resolve them (import fixtures/kinds/dbconn)")
	}
	request := c.catalog
	if request.Set != nil {
		// Each use carries the access it was declared with.
		set := *request.Set
		set.Access = nil
		request.Set = &set
	}
	catalog, err := StepConnectionCatalog(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("connections: %w", err)
	}
	var needed time.Duration
	if deadline, bounded := ctx.Deadline(); bounded {
		needed = max(time.Until(deadline), 0)
	}
	return prepare.Prepare(catalog, prepare.Options{Target: c.target, Cluster: c.cluster, Plugins: PluginRegistry(),
		Needed: needed, Reason: c.reason, Caller: c.caller}, c.uses)
}

// Connections is the fixture's `connections:` as the step sees it: rendered
// over the answered params, the earlier steps and, in a foreach, its item.
func (s *StepContext) Connections() (*ConnectionSet, error) {
	if s.Test.Connections == nil {
		return nil, nil
	}
	return s.Test.Connections.Render(s.vars())
}

// CatalogRequest is how the step's connection references resolve.
func (s *StepContext) CatalogRequest() (CatalogRequest, error) {
	set, err := s.Connections()
	return CatalogRequest{WorkDir: s.WorkDir, Host: s.Opts.Connections, Set: set, Lease: s.Lease()}, err
}

// Lease is for a temporary credential the step uses.
func (s *StepContext) Lease() ConnectionLease {
	needed := time.Duration(0)
	if timeout := s.Test.DeclaredTimeout(); timeout != nil {
		needed = *timeout
	}
	return ConnectionLease{Needed: needed, Reason: s.connectionReason(), Release: s.onDone}
}

func (s *StepContext) connectionReason() string {
	return fmt.Sprintf("fixture step %s", stepLabel(s))
}

// onDone runs release once the step is done with what it was given.
func (s *StepContext) onDone(release func(context.Context) error) {
	given := s.connections()
	given.mu.Lock()
	defer given.mu.Unlock()
	given.releases = append(given.releases, release)
}

// given is what a step holds of its connections. Copies of a step's context
// share it; each foreach item has its own.
type given struct {
	prepared *prepare.Prepared
	// secrets are the values the step's `env:` was read as.
	secrets []string

	mu       sync.Mutex
	releases []func(context.Context) error
}

func (s *StepContext) connections() *given {
	if s.given == nil {
		s.given = &given{}
	}
	return s.given
}

// finish releases what the step was given, once: now, or at teardown while
// something it started keeps running.
func (s *StepContext) finish(ctx context.Context) error {
	given := s.connections()
	given.mu.Lock()
	releases := given.releases
	given.releases = nil
	given.mu.Unlock()
	var problems []error
	for _, release := range slices.Backward(releases) {
		problems = append(problems, release(context.WithoutCancel(ctx)))
	}
	return errors.Join(problems...)
}

// connecting is the step's uses, for a process on target.
func (s *StepContext) connecting(uses *ConnectionUses, target plugin.Target) (connecting, error) {
	request, err := s.CatalogRequest()
	if err != nil {
		return connecting{}, err
	}
	rendered, err := uses.render(s.vars(), request.Set)
	return connecting{uses: rendered, catalog: request, target: target, reason: s.connectionReason(), caller: s.Opts.RunID}, err
}

// connect gives the step's processes its connections and what its `env:` reads
// from elsewhere (ConnectionEnv), beside
// those the host sent with a remote step. An attempt after the first keeps
// what the first was given, unless a credential would end before it does.
func (s *StepContext) connect(ctx context.Context) error {
	if s.Spec.Connections == nil && s.Opts.SentConnections == nil && len(s.envReferences()) == 0 {
		return nil
	}
	given := s.connections()
	if given.prepared != nil {
		if lasts(ctx, given.prepared) {
			return nil
		}
		if err := given.prepared.Release(ctx); err != nil {
			return fmt.Errorf("release connections before a retry: %w", err)
		}
	}
	prepared, env, err := s.newConnections(ctx)
	if err != nil {
		return err
	}
	if prepared != nil {
		given.prepared = prepared
		s.onDone(prepared.Release)
	}
	s.Opts.ConnectionEnv = env
	return nil
}

// CommandConnections is what the file's connections and the step's own set, the
// step's winning, for a kind whose command sees no other variable of the run.
// secrets are the credentials among them; the host does not say which it sent
// hold one, so those all count.
func (s *StepContext) CommandConnections() (env map[string]string, secrets []string) {
	env = map[string]string{}
	if setup := s.Opts.Setup; setup != nil && setup.given != nil {
		for name := range setup.given.Env {
			env[name] = setup.Env[name]
		}
		secrets = append(secrets, setup.given.Sensitive...)
	}
	maps.Copy(env, s.Opts.ConnectionEnv)
	for _, sent := range s.Opts.SentConnections {
		secrets = slices.AppendSeq(secrets, maps.Values(sent))
	}
	if own := s.connections().prepared; own != nil {
		secrets = append(secrets, own.Sensitive...)
	}
	return env, append(secrets, s.connections().secrets...)
}

func (s *StepContext) newConnections(ctx context.Context) (*prepare.Prepared, map[string]string, error) {
	env := map[string]string{}
	if s.Opts.SentConnections != nil {
		index := 0
		if s.Iteration != nil {
			index = s.Iteration.Index
		}
		if index >= len(s.Opts.SentConnections) {
			return nil, nil, fmt.Errorf("the host sent connections for %d item(s), and this is number %d: its foreach list differs here", len(s.Opts.SentConnections), index+1)
		}
		maps.Copy(env, s.Opts.SentConnections[index])
	}
	connecting, err := s.connecting(s.Spec.Connections, plugin.TargetHost)
	if err != nil {
		return nil, nil, err
	}
	prepared, err := connecting.prepare(ctx)
	if err != nil {
		return nil, nil, err
	}
	if prepared != nil {
		s.Scope.AddSecrets(prepared.Sensitive...)
		for name, value := range prepared.Env {
			if _, sent := env[name]; sent {
				return nil, nil, errors.Join(fmt.Errorf("connections: %s is set both by a connection resolved on the host and by one resolved on the runner", name), prepared.Release(ctx))
			}
			env[name] = value
		}
	}
	own, err := s.ResolveEnv(ctx, s.envReferences())
	if err != nil {
		return nil, nil, errors.Join(err, prepared.Release(ctx))
	}
	maps.Copy(env, own)
	s.connections().secrets = slices.Collect(maps.Values(own))
	return prepared, env, nil
}

// lasts reports whether what was prepared is still good until ctx ends.
func lasts(ctx context.Context, prepared *prepare.Prepared) bool {
	until := time.Now()
	if deadline, bounded := ctx.Deadline(); bounded {
		until = deadline
	}
	for _, grant := range prepared.Granted {
		if grant.ExpiresAt != nil && grant.Mode != plugin.ModeProxied && grant.ExpiresAt.Before(until) {
			return false
		}
	}
	return true
}

// Reconnected is the step's options with connections of their own, for a
// command that runs after the step gave its back.
func (s *StepContext) Reconnected(ctx context.Context) (RunOptions, func(context.Context) error, error) {
	opts := s.Opts
	prepared, env, err := s.newConnections(ctx)
	if err != nil {
		return opts, nil, err
	}
	opts.ConnectionEnv = env
	return opts, prepared.Release, nil
}

// stampConnections records what the step was given on its result.
func (s *StepContext) stampConnections(result *FixtureResult) {
	prepared := s.connections().prepared
	if prepared == nil {
		return
	}
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	result.Metadata[connectionsMetadata] = prepared.Granted
}

// CatalogRequest is what StepConnectionCatalog resolves references for.
type CatalogRequest struct {
	WorkDir string
	// Host answers references ahead of gavel's store; nil for none.
	Host dbcontext.ConnectionResolver
	// Set is the fixture's declared connections, rendered; nil for none.
	Set *ConnectionSet
	// Lease is for the temporary credentials Set declares.
	Lease ConnectionLease
}

// ConnectionLease is who uses a temporary credential, and until when.
type ConnectionLease struct {
	// Needed is how long it will be used; 0 when that is not known.
	Needed time.Duration
	Reason string
	// Release registers what gives the credential back. Nil refuses one, since
	// nothing would.
	Release func(func(context.Context) error)
}
