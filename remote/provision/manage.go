package provision

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
)

// ManageOptions names a configured runner and how to reach its host over the bootstrap ssh.
type ManageOptions struct {
	Name      string
	Runner    verify.RemoteRunner
	SSHPort   int    // the bootstrap ssh port; the runner url's port is gavel's
	SSHConfig string // bootstrap ssh -F file; "" uses ~/.ssh/config
	System    bool
	DryRun    bool
}

// UpdateOptions converges the runner's binary, service and config entry.
type UpdateOptions struct {
	ManageOptions
	Binary BinaryOptions
	// Dependencies has the runner upgrade an old git (Debian and Ubuntu) without asking.
	Dependencies bool
	// Only and Skip select StepNames; the default is updateSteps.
	Only, Skip []string
}

// updateSteps are update's default steps: authorize and host-key run only when selected.
var updateSteps = []string{StepBinary, StepInstall, StepConfig}

// UpdateResult is what `gavel remote update` reports: each step's state and
// the runner's build before and after. Before is nil when the runner did not
// answer before the update, BeforeError says why, and the binary replacement went unchecked.
type UpdateResult struct {
	Name        string             `json:"name"`
	URL         string             `json:"url"`
	Binary      Binary             `json:"binary,omitzero"` // zero when the binary step is not selected
	Before      *remote.RunnerInfo `json:"before,omitempty"`
	BeforeError string             `json:"beforeError,omitempty"`
	After       remote.RunnerInfo  `json:"after"`
	DryRun      bool               `json:"dryRun,omitempty"`
	// Failed is set when a step failed. After is then zero unless the runner answered.
	Failed bool         `json:"failed,omitempty"`
	Steps  []StepResult `json:"steps"`
	// Builder is a gavel-proxy builder, which gavel-proxy updated.
	Builder bool `json:"builder,omitempty"`
	// Hint is the command that saves what the builder says about itself.
	Hint string `json:"hint,omitempty"`
}

// checkReplaced fails when the runner reports the same build after an update that
// had to change it: the service did not restart onto the installed binary.
func (r *UpdateResult) checkReplaced(installed string) error {
	if r.Before == nil || r.Before.Commit != r.After.Commit || r.Before.Built != r.After.Built {
		return nil
	}
	return fmt.Errorf("runner %s still reports commit %s built %s after the update: check that its service restarted and runs %s",
		r.Name, r.After.Commit, r.After.Built, installed)
}

// bootstrap derives the bootstrap ssh and the gavel port from the runner url.
func (o ManageOptions) bootstrap() (SSH, int, error) {
	if o.Runner.SSH == nil {
		return SSH{}, 0, fmt.Errorf("runner %s is %s: only ssh runners are provisioned over ssh", o.Name, o.Runner.Kind())
	}
	host, port, _, err := o.Runner.SSH.Parse()
	if err != nil {
		return SSH{}, 0, fmt.Errorf("runner %s: %w", o.Name, err)
	}
	if o.SSHPort < 1 || o.SSHPort > 65535 {
		return SSH{}, 0, fmt.Errorf("runner %s: ssh port %d: must be 1-65535", o.Name, o.SSHPort)
	}
	target := Target{Host: host, Port: o.SSHPort}
	if u, err := url.Parse(o.Runner.SSH.URL); err == nil && u.User != nil {
		target.User = u.User.Username()
	}
	return SSH{Target: target, ConfigFile: o.SSHConfig}, port, nil
}

// learn finds out what the managed runner is.
func (o ManageOptions) learn(ctx context.Context, p *Provisioner) (SSH, int, knownRunner, error) {
	bootstrap, port, err := o.bootstrap()
	if err != nil {
		return SSH{}, 0, knownRunner{}, err
	}
	bootstrap.Runner = p.Runner
	known, err := p.learn(ctx, lookup{name: o.Name, runner: o.Runner, bootstrap: bootstrap, port: port, dryRun: o.DryRun})
	return bootstrap, port, known, err
}

// Update runs add's converge pipeline on a configured runner, by default
// without authorize and host-key: it uploads a binary only when it differs
// and restarts the service onto it, then handshakes. When that fails the
// previous gavel is put back. A gavel-proxy builder is updated with gavel-proxy.
func (p *Provisioner) Update(ctx context.Context, opts UpdateOptions) (*UpdateResult, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	selected, err := SelectSteps(updateSteps, opts.Only, opts.Skip)
	if err != nil {
		return nil, err
	}
	bootstrap, port, known, err := opts.learn(ctx, p)
	switch {
	case err != nil:
		return nil, err
	case known.proxy != nil:
		return p.updateBuilder(ctx, opts, bootstrap, known)
	case errors.Is(known.infoErr, remote.ErrNotAuthorized) && !selected[StepAuthorize]:
		return nil, fmt.Errorf("%w\nThe updated runner could not be checked. Authorize the key first with gavel remote update %s --only authorize", known.infoErr, opts.Name)
	}
	s, err := p.updateSession(opts, bootstrap, port, known, selected)
	if err != nil {
		return nil, err
	}
	return p.updateRunner(ctx, opts, s, known)
}

func (p *Provisioner) updateRunner(ctx context.Context, opts UpdateOptions, s *session, known knownRunner) (*UpdateResult, error) {
	var key ClientKey
	if s.selected[StepAuthorize] {
		var err error
		if key, err = FindClientKey(ctx, p.Runner, p.LocalHome, opts.Runner.SSH.Identity); err != nil {
			return nil, err
		}
	}
	target := s.ssh.Target
	result := &UpdateResult{Name: opts.Name, URL: opts.Runner.URL(), Before: known.info, BeforeError: errorText(known.infoErr), DryRun: opts.DryRun}
	err := s.run(ctx, fmt.Sprintf("remote update %s (%s)", opts.Name, target), []step{
		s.probeStep(),
		s.buildStep(opts.Binary),
		s.binaryStep(),
		s.authorizeStep(key),
		s.hostKeyStep(target.Host, s.port, expandHome(p.LocalHome, opts.Runner.SSH.KnownHosts)),
		s.installStep(&opts.Runner),
		s.configStep(opts.Name, &opts.Runner),
		s.handshakeStep(opts.Name, &opts.Runner, &result.After, func() error {
			if !s.installs() || !s.binaryChanged && s.stale == "" {
				return nil
			}
			return result.checkReplaced(s.bin)
		}),
	})
	err = s.undo(ctx, &opts.Runner, err)
	result.Binary, result.Steps, result.Failed = s.binary, s.steps, err != nil
	return result, err
}

// updateSession checks the host has room for the install, and asks about its git, before any step renders.
func (p *Provisioner) updateSession(opts UpdateOptions, bootstrap SSH, port int, known knownRunner, selected map[string]bool) (*session, error) {
	if err := known.pre.checkHost(bootstrap.Target, port, opts.System, selected); err != nil {
		return nil, err
	}
	s := p.newSession(bootstrap, opts.System, opts.DryRun, selected)
	s.port, s.before = port, known.info
	if known.reached && selected[StepInstall] {
		var err error
		if s.dependencies, err = p.planDependencies(known.pre, bootstrap.Target, opts.Dependencies, opts.DryRun); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// RemoveOptions drops a runner from ~/.gavel.yaml, and with Uninstall also
// removes its service.
type RemoveOptions struct {
	ManageOptions
	Uninstall bool
}

// RemoveResult is what `gavel remote rm` reports.
type RemoveResult struct {
	Name        string       `json:"name"`
	Uninstalled bool         `json:"uninstalled"`
	DryRun      bool         `json:"dryRun,omitempty"`
	Steps       []StepResult `json:"steps"`
}

// Remove uninstalls the service first (when asked), so a failed uninstall keeps the config for a retry.
func (p *Provisioner) Remove(ctx context.Context, opts RemoveOptions) (*RemoveResult, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	bootstrap, _, err := opts.bootstrap()
	if err != nil {
		return nil, err
	}
	if opts.Uninstall {
		if err := p.refuseBuilderUninstall(ctx, opts.ManageOptions); err != nil {
			return nil, err
		}
	}
	s := p.newSession(bootstrap, opts.System, opts.DryRun, map[string]bool{stepUninstall: true, StepConfig: true})
	var steps []step
	if opts.Uninstall {
		steps = append(steps, s.probeStep(), s.uninstallStep())
	}
	steps = append(steps, step{name: StepConfig, title: "remove runner " + opts.Name + " from ~/.gavel.yaml", run: func(_ context.Context, res *StepResult) error {
		if !s.dryRun {
			if err := p.Store.RemoveHomeRunner(opts.Name); err != nil {
				return err
			}
		}
		return res.changed(s.did("removed", "remove") + " remote.runners." + opts.Name)
	}})
	err = s.run(ctx, "remote rm "+opts.Name, steps)
	return &RemoveResult{Name: opts.Name, Uninstalled: opts.Uninstall && err == nil && !s.dryRun, DryRun: opts.DryRun, Steps: s.steps}, err
}

// refuseBuilderUninstall fails for a gavel-proxy builder, whose gavel and service gavel-proxy installed.
func (p *Provisioner) refuseBuilderUninstall(ctx context.Context, opts ManageOptions) error {
	if !opts.Runner.SSH.Proxy {
		_, _, known, err := opts.learn(ctx, p)
		if err != nil || known.proxy == nil {
			return err
		}
	}
	return fmt.Errorf("runner %s is a gavel-proxy builder, whose gavel is not removed with --uninstall. Run gavel remote rm %s without it to only forget the runner", opts.Name, opts.Name)
}

func (s *session) uninstallStep() step {
	return step{name: stepUninstall, title: "uninstall the gavel ssh service", run: func(ctx context.Context, res *StepResult) error {
		argv := s.gavel(append([]string{"ssh", "install", "--uninstall"}, s.systemArgs()...)...)
		if _, err := s.ssh.Exec(ctx, argv, nil); err != nil {
			return err
		}
		return res.changed(s.did("stopped and removed", "stop and remove") + " the gavel ssh service")
	}}
}
