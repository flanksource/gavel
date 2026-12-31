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
	// Builder is a gavel-proxy builder that was already there, so nothing was installed.
	Builder bool `json:"builder,omitempty"`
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

// adding is a runner being added: what add found out before it changes anything.
type adding struct {
	AddOptions
	selected  map[string]bool
	key       ClientKey
	bootstrap SSH
	// resolved is the bootstrap target as ssh -G resolves it.
	resolved Target
	// saved is the runner already saved with this name and address, else zero.
	saved verify.RemoteRunner
	known knownRunner
}

// Add converges every selected step of `gavel remote add`: each checks the
// runner and this client first and changes only what differs, so running it
// again repairs a runner and reports the rest as unchanged. A gavel-proxy
// builder is only saved.
func (p *Provisioner) Add(ctx context.Context, opts AddOptions) (*AddResult, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}
	a := adding{AddOptions: opts, bootstrap: SSH{Runner: p.Runner, Target: opts.Target, ConfigFile: opts.SSHConfig}}
	var err error
	if a.selected, err = SelectSteps(StepNames, opts.Only, opts.Skip); err != nil {
		return nil, err
	}
	// The key comes first: creating one may prompt, which must happen before any ssh call or rendered step.
	if a.key, err = p.resolveClientKey(ctx, opts); err != nil {
		return nil, err
	}
	// ssh -G only reads, so it runs in dry-run too.
	if a.resolved, err = a.bootstrap.Resolve(ctx); err != nil {
		return nil, err
	}
	if a.saved, err = p.savedAt(opts.Name, runnerURL(a.resolved, opts.Port)); err != nil {
		return nil, err
	}
	if a.known, err = p.learn(ctx, lookup{name: opts.Name, runner: a.saved, bootstrap: a.bootstrap, port: opts.Port, dryRun: opts.DryRun}); err != nil {
		return nil, err
	}
	if a.known.proxy != nil {
		return p.addBuilder(ctx, a)
	}
	return p.addRunner(ctx, a)
}

// savedAt is the runner saved as name when it is at url, else a zero runner.
func (p *Provisioner) savedAt(name, url string) (verify.RemoteRunner, error) {
	saved, found, err := p.Store.HomeRunner(name)
	if err != nil || !found || saved.SSH == nil || !sameAddress(saved.SSH.URL, url) {
		return verify.RemoteRunner{}, err
	}
	return saved, nil
}

// runner is the config of the added runner.
func (a adding) runner(knownHosts string) verify.RemoteRunner {
	return verify.RemoteRunner{SSH: &verify.SSHRunner{URL: runnerURL(a.resolved, a.Port), Identity: a.key.Identity, KnownHosts: knownHosts}}
}

func (p *Provisioner) addRunner(ctx context.Context, a adding) (*AddResult, error) {
	s, err := p.addSession(&a)
	if err != nil {
		return nil, err
	}
	result := &AddResult{Name: a.Name, Bootstrap: a.resolved.String(), Runner: a.runner(p.KnownHostsPath()), ExampleRule: ExampleRule(a.Name), DryRun: a.DryRun}
	var info remote.RunnerInfo
	// The service reads authorized_keys and the host key at start, so both exist before it is installed.
	err = s.run(ctx, fmt.Sprintf("remote add %s (%s)", a.Name, a.Target), []step{
		s.probeStep(),
		s.buildStep(a.Binary),
		s.binaryStep(),
		s.authorizeStep(a.key),
		s.hostKeyStep(a.resolved.Host, a.Port, p.KnownHostsPath()),
		s.installStep(&result.Runner),
		s.configStep(a.Name, &result.Runner),
		s.handshakeStep(a.Name, &result.Runner, &info, nil),
	})
	err = s.undo(ctx, &result.Runner, err)
	result.Binary, result.Steps = s.binary, s.steps
	if err == nil && !s.dryRun {
		result.Info = &info
	}
	return result, err
}

// addSession settles who gets the port and whether git is upgraded, which may ask, before any step renders.
func (p *Provisioner) addSession(a *adding) (*session, error) {
	port := a.Port
	if err := p.resolvePortConflict(a.known.pre, &a.AddOptions, a.selected); err != nil {
		return nil, err
	}
	pre, before := a.known.pre, a.known.info
	if a.Port != port {
		// Both describe the port that was asked for first.
		pre.PortOwner, before = "", nil
	}
	if err := pre.checkHost(a.Target, a.Port, a.System, a.selected); err != nil {
		return nil, err
	}
	s := p.newSession(a.bootstrap, a.System, a.DryRun, a.selected)
	s.port, s.before = a.Port, before
	if a.known.reached && a.selected[StepInstall] {
		var err error
		if s.dependencies, err = p.planDependencies(pre, a.Target, a.Dependencies, a.DryRun); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// ExampleRule is a one-line remote rule to paste into a repository's .gavel.yaml.
func ExampleRule(name string) string {
	return fmt.Sprintf("remote: {rules: [{runner: %s, frameworks: [go]}]}", name)
}
