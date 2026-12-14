package provision

import (
	"context"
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
	Steps       []StepResult       `json:"steps"`
}

// checkReplaced fails when the runner reports the same build after its binary
// was replaced as before: the service did not restart onto the new binary.
func (r *UpdateResult) checkReplaced(installed string) error {
	if r.Before == nil || r.Before.Commit != r.After.Commit || r.Before.Built != r.After.Built {
		return nil
	}
	return fmt.Errorf("runner %s still reports commit %s built %s after its binary was replaced: check that its service restarted and runs %s",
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

// Update runs add's converge pipeline on a configured runner, by default
// without authorize and host-key: it uploads a binary only when it differs
// and restarts the service onto it, then handshakes.
func (p *Provisioner) Update(ctx context.Context, opts UpdateOptions) (*UpdateResult, error) {
	if ssh := opts.Runner.SSH; ssh != nil && ssh.Proxy {
		return nil, fmt.Errorf("runner %s is managed by gavel-proxy: %s", opts.Name, ssh.UpdateHint(opts.Name))
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	selected, err := SelectSteps(updateSteps, opts.Only, opts.Skip)
	if err != nil {
		return nil, err
	}
	bootstrap, port, err := opts.bootstrap()
	if err != nil {
		return nil, err
	}
	var key ClientKey
	if selected[StepAuthorize] {
		if key, err = FindClientKey(ctx, p.Runner, p.LocalHome, opts.Runner.SSH.Identity); err != nil {
			return nil, err
		}
	}
	bootstrap.Runner = p.Runner
	pre, dependencies, err := p.preflight(ctx, bootstrap, selected, opts.DryRun, opts.Dependencies)
	if err != nil {
		return nil, err
	}
	if err := pre.checkProxy(port, opts.System); err != nil {
		return nil, err
	}
	s := p.newSession(bootstrap, opts.System, opts.DryRun, selected)
	s.dependencies = dependencies
	result := &UpdateResult{Name: opts.Name, URL: opts.Runner.URL(), DryRun: opts.DryRun}
	err = s.run(ctx, fmt.Sprintf("remote update %s (%s)", opts.Name, bootstrap.Target), []step{
		s.currentBuildStep(opts.Name, opts.Runner, result),
		s.probeStep(),
		s.buildStep(opts.Binary),
		s.binaryStep(),
		s.authorizeStep(key),
		s.hostKeyStep(bootstrap.Target.Host, port, expandHome(p.LocalHome, opts.Runner.SSH.KnownHosts)),
		s.installStep(port),
		s.configStep(opts.Name, &opts.Runner),
		s.handshakeStep(opts.Name, &opts.Runner, &result.After),
	})
	result.Binary, result.Steps = s.binary, s.steps
	if err != nil || s.dryRun || !s.binaryChanged {
		return result, err
	}
	return result, result.checkReplaced(s.bin)
}

// currentBuildStep records the runner's build before the update. A runner
// that does not answer is recorded, not fatal: update is how a broken runner is repaired.
func (s *session) currentBuildStep(name string, runner verify.RemoteRunner, result *UpdateResult) step {
	return step{title: "read runner " + name + "'s current build", run: func(ctx context.Context, _ *StepResult) error {
		if s.dryRun {
			s.skip("dry run")
			return nil
		}
		info, err := s.p.Handshake(ctx, runner)
		if err != nil {
			result.BeforeError = err.Error()
			s.task.SetDescription("no answer: " + err.Error())
			return nil
		}
		result.Before = &info
		s.task.SetDescription("gavel " + info.Version)
		return nil
	}}
}

// RemoveOptions drops a runner from the selected file, and with Uninstall also
// removes its service.
type RemoveOptions struct {
	ManageOptions
	Uninstall bool
}

// RemoveResult is what `gavel remote rm` reports.
type RemoveResult struct {
	Name        string       `json:"name"`
	Path        string       `json:"path,omitempty"`
	Uninstalled bool         `json:"uninstalled"`
	DryRun      bool         `json:"dryRun,omitempty"`
	Steps       []StepResult `json:"steps"`
}

// Remove uninstalls the service first (when asked), so a failed uninstall keeps the config for a retry.
func (p *Provisioner) Remove(ctx context.Context, opts RemoveOptions) (*RemoveResult, error) {
	if opts.Uninstall && opts.Runner.SSH != nil && opts.Runner.SSH.Proxy {
		return nil, fmt.Errorf("runner %s is managed by gavel-proxy: omit --uninstall to remove only the registration", opts.Name)
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	bootstrap, _, err := opts.bootstrap()
	if err != nil {
		return nil, err
	}
	s := p.newSession(bootstrap, opts.System, opts.DryRun, map[string]bool{stepUninstall: true, StepConfig: true})
	var steps []step
	if opts.Uninstall {
		steps = append(steps, s.probeStep(), s.uninstallStep())
	}
	steps = append(steps, step{name: StepConfig, title: "remove runner " + opts.Name + " from " + p.Store.Path(), run: func(_ context.Context, res *StepResult) error {
		if !s.dryRun {
			if err := p.Store.Remove(opts.Name); err != nil {
				return err
			}
		}
		return res.changed(s.did("removed", "remove") + " remote.runners." + opts.Name)
	}})
	err = s.run(ctx, "remote rm "+opts.Name, steps)
	return &RemoveResult{Name: opts.Name, Path: p.Store.Path(), Uninstalled: opts.Uninstall && err == nil && !s.dryRun, DryRun: opts.DryRun, Steps: s.steps}, err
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
