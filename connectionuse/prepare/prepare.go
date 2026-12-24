// Package prepare gives a command the connections it uses.
package prepare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/ai/tools/exectool"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/credproxy"
	"github.com/flanksource/commons-db/connection"
	"github.com/flanksource/commons-db/connection/inject"
	"github.com/flanksource/commons-db/connection/plugin"
	"github.com/flanksource/commons-db/connection/temporary"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/commons-db/types"

	"github.com/flanksource/gavel/connectionuse"
	"github.com/flanksource/gavel/internal/safefs"
)

// releaseTimeout bounds giving credentials back once a command was cancelled.
const releaseTimeout = 30 * time.Second

type Options struct {
	Target  plugin.Target
	Cluster string // see inject.Options.Cluster
	Plugins *plugin.Registry
	// Needed is how long the command may run; 0 when that is not known.
	Needed time.Duration
	// Reason and Caller are recorded by who grants a temporary credential.
	Reason, Caller string
	// Minter makes temporary credentials; nil is the one for Plugins.
	Minter *temporary.Minter
}

func (o Options) minter() *temporary.Minter {
	if o.Minter != nil {
		return o.Minter
	}
	return &temporary.Minter{Plugins: o.Plugins}
}

// Prepared is what a command is given.
type Prepared struct {
	Env map[string]string
	// PathVars are the variables of Env naming a file or directory on this
	// machine that the command needs.
	PathVars []string
	// Sensitive are the credentials in Env, to redact from output.
	Sensitive []string
	// Granted describes each connection for a report, without its credential.
	Granted []Grant

	releases []func(context.Context) error
}

// Grant is one connection a command was given.
type Grant struct {
	Connection string      `json:"connection"`
	Type       string      `json:"type,omitempty"`
	Mode       plugin.Mode `json:"mode"`
	Access     string      `json:"access"`
	// Scope and ExpiresAt are a temporary credential's; Revocable reports
	// whether it ended with the command, rather than by expiring.
	Scope     map[string]any `json:"scope,omitempty"`
	ExpiresAt *time.Time     `json:"expiresAt,omitempty"`
	Revocable bool           `json:"revocable,omitempty"`
}

// Release removes the private files, stops the proxies and gives temporary
// credentials back. It still does once ctx is cancelled, and only does once.
func (p *Prepared) Release(ctx context.Context) error {
	if p == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), releaseTimeout)
	defer cancel()
	releases := p.releases
	p.releases = nil
	var problems []error
	for _, release := range slices.Backward(releases) {
		problems = append(problems, release(ctx))
	}
	return errors.Join(problems...)
}

// Prepare gives a command uses, whose references ctx resolves. On an error
// nothing is left behind.
func Prepare(ctx dbcontext.Context, options Options, uses []connectionuse.Use) (*Prepared, error) {
	prepared := &Prepared{Env: map[string]string{}}
	if err := prepared.prepare(ctx, options, uses); err != nil {
		return nil, errors.Join(err, prepared.Release(ctx))
	}
	return prepared, nil
}

func (p *Prepared) prepare(ctx dbcontext.Context, options Options, uses []connectionuse.Use) error {
	dir, err := os.MkdirTemp("", "gavel-connections-")
	if err != nil {
		return err
	}
	p.releases = append(p.releases, func(context.Context) error {
		return safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: filepath.Dir(dir)})
	})
	var direct []inject.Use
	proxies := proxied{options: options}
	for _, use := range uses {
		if err := use.Validate(); err != nil {
			return err
		}
		injected, err := p.credential(ctx, options, use)
		if err != nil {
			return err
		}
		if use.Mode == plugin.ModeProxied {
			if err := proxies.add(ctx, dir, use, injected); err != nil {
				return err
			}
			continue
		}
		direct = append(direct, injected)
	}
	result, err := inject.Prepare(ctx, inject.Options{Dir: dir, BaseEnv: os.Environ(), Target: options.Target, Cluster: options.Cluster, Plugins: options.Plugins}, direct)
	if err != nil {
		return err
	}
	p.releases = append(p.releases, func(context.Context) error { return result.Cleanup() })
	p.PathVars, p.Sensitive = result.PathVars, result.Sensitive
	maps.Copy(p.Env, result.Env)
	return p.serve(ctx, dir, proxies)
}

// credential is use with the credential it asked for: a new one when it is
// temporary, else what its reference resolves to.
func (p *Prepared) credential(ctx dbcontext.Context, options Options, use connectionuse.Use) (inject.Use, error) {
	grant := Grant{Connection: use.Connection, Mode: use.Mode, Access: connectionuse.AccessStored}
	if grant.Mode == "" {
		grant.Mode = plugin.ModeDirect
	}
	injected := inject.Use{Reference: use.Connection, Mode: use.Mode, Env: use.Env}
	if use.Temporary() {
		needed := options.Needed
		if use.Mode == plugin.ModeProxied {
			needed = 0 // the proxy renews it
		}
		credential, err := Mint(ctx, options, MintRequest{Reference: use.Connection, Access: use.Access, Needed: needed})
		if err != nil {
			return inject.Use{}, err
		}
		p.releases = append(p.releases, credential.Release)
		injected.Connection = credential.Connection
		grant.Access, grant.Scope, grant.Type = connectionuse.AccessTemporary, use.Scope, credential.Connection.Type
		grant.ExpiresAt, grant.Revocable = &credential.ExpiresAt, credential.Revocable()
	}
	p.Granted = append(p.Granted, grant)
	return injected, nil
}

type MintRequest struct {
	Reference string
	connectionuse.Access
	Needed time.Duration
}

// Mint makes a temporary credential.
func Mint(ctx dbcontext.Context, options Options, request MintRequest) (*temporary.Credential, error) {
	ttl, err := request.Lifetime()
	if err != nil {
		return nil, err
	}
	var scope json.RawMessage
	if len(request.Scope) > 0 {
		if scope, err = json.Marshal(request.Scope); err != nil {
			return nil, fmt.Errorf("scope: %w", err)
		}
	}
	return options.minter().Request(ctx, temporary.Request{Reference: request.Reference, Needed: request.Needed, TTL: ttl, Scope: scope,
		Reason: options.Reason, Caller: options.Caller})
}

// proxied are the connections a proxy holds for the command.
type proxied struct {
	options    Options
	grants     []credproxy.Grant
	held       map[string]*heldHeader
	kubernetes *connection.KubernetesConnection
}

func (x *proxied) add(ctx dbcontext.Context, dir string, use connectionuse.Use, injected inject.Use) error {
	result, err := inject.Prepare(ctx, inject.Options{Dir: dir, Target: x.options.Target, Plugins: x.options.Plugins}, []inject.Use{injected})
	if err != nil {
		return err
	}
	if result.Kubernetes != nil {
		if x.kubernetes != nil {
			return errors.New("only one kubernetes connection can be proxied to a command")
		}
		if use.Temporary() && !injected.Connection.ExpiresAt.After(time.Now().Add(x.options.Needed)) {
			return fmt.Errorf("connection %s: its temporary credential ends at %s, before the command may: a proxied kubernetes connection does not renew one", use.Connection, injected.Connection.ExpiresAt.Format(time.RFC3339))
		}
		x.kubernetes = result.Kubernetes
		return nil
	}
	if x.held == nil {
		x.held = map[string]*heldHeader{}
	}
	for i, header := range result.Headers {
		name := grantName(use.Connection)
		if i > 0 {
			name = fmt.Sprintf("%s-%d", name, i+1)
		}
		if _, taken := x.held[name]; taken {
			return fmt.Errorf("connection %s: another proxied connection of the command is also called %s", use.Connection, name)
		}
		x.held[name] = &heldHeader{ctx: ctx, options: x.options, use: use, index: i, header: header}
		x.grants = append(x.grants, credproxy.Grant{Name: name, URL: header.Origin,
			Headers: []credproxy.HeaderGrant{{Name: header.Name, Value: types.EnvVar{Name: name}}}})
	}
	return nil
}

// grantName is the last part of a reference as an identifier: its variable is
// <NAME>_<HEADER>.
func grantName(reference string) string {
	name := reference[strings.LastIndex(reference, "/")+1:]
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, name)
}

func (p *Prepared) serve(ctx dbcontext.Context, dir string, proxies proxied) error {
	var endpoints exectool.ProxyEndpoints
	if proxies.kubernetes != nil {
		kube, stop, err := exectool.ServeToolProxies(ctx, api.InlineTool{Setup: shell.Setup{Connections: connection.ExecConnections{Kubernetes: proxies.kubernetes}}}, dir)
		if err != nil {
			return err
		}
		p.releases = append(p.releases, func(context.Context) error { return stop() })
		endpoints = kube
	}
	if len(proxies.grants) > 0 {
		egress, stop, err := exectool.ServeEgressProxy(proxies.grants, proxies.resolve)
		if err != nil {
			return err
		}
		p.releases = append(p.releases, func(ctx context.Context) error { return errors.Join(stop(), proxies.release(ctx)) })
		endpoints.Egress, endpoints.EgressSecret, endpoints.CAPEM = egress.Egress, egress.EgressSecret, egress.CAPEM
	}
	if endpoints.Egress == "" && endpoints.KubeURL == "" {
		return nil
	}
	env, err := exectool.ProxiedEnv(dir, endpoints, proxies.grants)
	if err != nil {
		return err
	}
	if endpoints.EgressSecret != "" {
		p.Sensitive = append(p.Sensitive, endpoints.EgressSecret)
	}
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		if _, set := p.Env[name]; set {
			return fmt.Errorf("%s is set by both a direct and a proxied connection of the command", name)
		}
		p.Env[name] = value
	}
	return nil
}

func (x *proxied) resolve(value types.EnvVar) (string, error) {
	held, ok := x.held[value.Name]
	if !ok {
		return "", fmt.Errorf("no credential is held for %q", value.Name)
	}
	return held.current()
}

func (x *proxied) release(ctx context.Context) error {
	var problems []error
	for _, held := range x.held {
		problems = append(problems, held.renewed.Release(ctx))
	}
	return errors.Join(problems...)
}

// heldHeader is a header the proxy sends, renewed when its credential is about
// to expire.
type heldHeader struct {
	ctx     dbcontext.Context
	options Options
	use     connectionuse.Use
	index   int

	mu      sync.Mutex
	header  inject.Header
	renewed *temporary.Credential
}

// renewBefore is how long before its credential expires a header is renewed.
const renewBefore = time.Minute

func (h *heldHeader) current() (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.use.Temporary() && time.Now().Add(renewBefore).After(h.header.ExpiresAt) {
		if err := h.renew(); err != nil {
			return "", err
		}
	}
	return h.header.Prefix + h.header.Value, nil
}

func (h *heldHeader) renew() error {
	credential, err := Mint(h.ctx, h.options, MintRequest{Reference: h.use.Connection, Access: h.use.Access})
	if err != nil {
		return err
	}
	headers, err := h.headers(credential.Connection)
	if err != nil {
		return errors.Join(err, credential.Release(h.ctx))
	}
	previous := h.renewed
	h.header, h.renewed = headers[h.index], credential
	return previous.Release(h.ctx)
}

func (h *heldHeader) headers(minted *models.Connection) ([]inject.Header, error) {
	hydrated, err := dbcontext.HydrateConnection(h.ctx, minted)
	if err != nil {
		return nil, err
	}
	headers, err := inject.Headers(hydrated)
	if err == nil && h.index >= len(headers) {
		err = fmt.Errorf("connection %s has fewer addresses than when the command started", h.use.Connection)
	}
	return headers, err
}
