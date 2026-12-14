package provision

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
)

// AddOptions installs, authorizes, trusts and configures one runner.
type AddOptions struct {
	Name      string
	Target    Target // bootstrap ssh; may be an ~/.ssh/config alias
	SSHConfig string // bootstrap ssh -F file; "" uses ~/.ssh/config
	Port      int    // the runner's gavel ssh port
	System    bool
	Identity  string
	// CreateKey creates ~/.ssh/id_ed25519 without a passphrase or prompt when no key the runner accepts is found.
	CreateKey bool
	// Dependencies has the runner upgrade an old git (Debian and Ubuntu) without asking.
	Dependencies bool
	Binary       BinaryOptions // Binary and Version; the rest comes from the Provisioner
	DryRun       bool
	// Only and Skip select StepNames; the default is every step.
	Only, Skip []string
}

// AddResult is what `gavel remote add` reports.
type AddResult struct {
	Name        string              `json:"name"`
	Bootstrap   string              `json:"bootstrap"` // the bootstrap target as ssh -G resolves it
	Runner      verify.RemoteRunner `json:"runner"`
	Binary      Binary              `json:"binary,omitzero"` // zero when the binary step is not selected
	Info        *remote.RunnerInfo  `json:"info,omitempty"`  // nil in dry-run and when the handshake did not complete
	ExampleRule string              `json:"exampleRule"`
	DryRun      bool                `json:"dryRun,omitempty"`
	Steps       []StepResult        `json:"steps"`
}

func (o AddOptions) validate() error {
	switch {
	case o.Name == "" || strings.ContainsAny(o.Name, " .:/"):
		return fmt.Errorf("runner name %q: must be non-empty without spaces, '.', ':' or '/'", o.Name)
	case o.Port < 1 || o.Port > 65535:
		return fmt.Errorf("runner port %d: must be 1-65535", o.Port)
	}
	return nil
}

// Add converges every selected step of `gavel remote add`: each checks the
// runner and this client first and changes only what differs, so running it
// again repairs a runner and reports the rest as unchanged.
func (p *Provisioner) Add(ctx context.Context, opts AddOptions) (*AddResult, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}
	selected, err := SelectSteps(StepNames, opts.Only, opts.Skip)
	if err != nil {
		return nil, err
	}
	// The key comes first: creating one may prompt, which must happen before any ssh call or rendered step.
	key, err := p.resolveClientKey(ctx, opts)
	if err != nil {
		return nil, err
	}
	bootstrap := SSH{Runner: p.Runner, Target: opts.Target, ConfigFile: opts.SSHConfig}
	// ssh -G only reads, so it runs in dry-run too.
	resolved, err := bootstrap.Resolve(ctx)
	if err != nil {
		return nil, err
	}
	pre, dependencies, err := p.preflight(ctx, bootstrap, selected, opts.DryRun, opts.Dependencies)
	if err != nil {
		return nil, err
	}
	if err := p.resolvePortConflict(pre, &opts, selected); err != nil {
		return nil, err
	}
	if err := pre.checkProxy(opts.Port, opts.System); err != nil {
		return nil, err
	}
	s := p.newSession(bootstrap, opts.System, opts.DryRun, selected)
	s.dependencies = dependencies
	result := &AddResult{Name: opts.Name, Bootstrap: resolved.String(), ExampleRule: ExampleRule(opts.Name), DryRun: opts.DryRun}
	result.Runner = verify.RemoteRunner{SSH: &verify.SSHRunner{URL: runnerURL(resolved, opts.Port), Identity: key.Identity, KnownHosts: p.KnownHostsPath()}}
	var info remote.RunnerInfo
	// The service reads authorized_keys and the host key at start, so both exist before it is installed.
	err = s.run(ctx, fmt.Sprintf("remote add %s (%s)", opts.Name, opts.Target), []step{
		s.probeStep(),
		s.buildStep(opts.Binary),
		s.binaryStep(),
		s.authorizeStep(key),
		s.hostKeyStep(resolved.Host, opts.Port, p.KnownHostsPath()),
		s.installStep(opts.Port),
		s.configStep(opts.Name, &result.Runner),
		s.handshakeStep(opts.Name, &result.Runner, &info),
	})
	result.Binary, result.Steps = s.binary, s.steps
	if err == nil && !s.dryRun {
		result.Info = &info
	}
	return result, err
}

// ExampleRule is a one-line remote rule to paste into a repository's .gavel.yaml.
func ExampleRule(name string) string {
	return fmt.Sprintf("remote: {rules: [{runner: %s, frameworks: [go]}]}", name)
}
