package provision

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
)

const (
	gavelProxy = "gavel-proxy"
	// builderDataDir holds the host key of a gavel-proxy builder's ssh listener.
	builderDataDir = "/var/lib/gavel-proxy-ssh/.gavel"
	// stepBuilder updates a gavel-proxy builder with gavel-proxy; it is not selectable.
	stepBuilder = "gavel-proxy"
	// stepDashboard saves the address of its dashboard; it is not selectable.
	stepDashboard = "dashboard"
	// upToDate is what gavel-proxy install --update prints when it changed nothing.
	upToDate = "Already up to date"
)

// refuseBuilderFlags names the flags set that only apply to a plain gavel runner.
func refuseBuilderFlags(name string, set map[string]bool) error {
	var flags []string
	for flag, isSet := range set {
		if isSet {
			flags = append(flags, "--"+flag)
		}
	}
	if len(flags) == 0 {
		return nil
	}
	slices.Sort(flags)
	return fmt.Errorf("runner %s is a gavel-proxy builder, which does not take %s: rerun without", name, strings.Join(flags, ", "))
}

// updateBuilder has the local gavel-proxy update the builder: it refuses while jobs run, and restores the
// previous version when the new one does not start.
func (p *Provisioner) updateBuilder(ctx context.Context, opts UpdateOptions, bootstrap SSH, known knownRunner) (*UpdateResult, error) {
	if known.proxy.Kubernetes {
		return nil, fmt.Errorf("runner %s is a gavel-proxy builder on Kubernetes, whose image brings its gavel: %s. Nothing was changed", opts.Name, upgradeChart)
	}
	if err := refuseBuilderFlags(opts.Name, map[string]bool{"system": opts.System, "dependencies": opts.Dependencies,
		"ssh-config": opts.SSHConfig != "", "only": len(opts.Only) > 0, "skip": len(opts.Skip) > 0}); err != nil {
		return nil, err
	}
	if err := p.requireGavelProxy(ctx, opts.Name); err != nil {
		return nil, err
	}
	login, err := bootstrap.login(ctx)
	if err != nil {
		return nil, err
	}
	s := p.newSession(bootstrap, false, opts.DryRun, map[string]bool{StepBinary: true, stepBuilder: true, stepDashboard: true})
	result := &UpdateResult{Name: opts.Name, URL: opts.Runner.URL(), Before: known.info, BeforeError: errorText(known.infoErr), DryRun: opts.DryRun, Builder: true}
	err = s.run(ctx, fmt.Sprintf("remote update %s (gavel-proxy builder %s)", opts.Name, bootstrap.Target), []step{
		s.probeStep(),
		s.buildStep(opts.Binary),
		s.updateBuilderStep(login),
		s.handshakeStep(opts.Name, &opts.Runner, &result.After, nil),
		s.saveDashboardStep(opts.Name),
	})
	proxy := known.proxy
	if result.After.Proxy != nil {
		proxy = result.After.Proxy
	}
	result.Binary, result.Steps, result.Failed = s.binary, s.steps, err != nil
	hint, hintErr := saveBuilderHint(opts.ManageOptions, proxy)
	result.Hint = hint
	return result, errors.Join(err, hintErr)
}

// requireGavelProxy fails unless this machine has a gavel-proxy that can update a builder.
func (p *Provisioner) requireGavelProxy(ctx context.Context, name string) error {
	const install = "install v0.0.26 or newer from https://flanksource.github.io/gavel-proxy/guides/install/. Nothing was changed"
	help, err := p.Runner.Run(ctx, Command{Name: gavelProxy, Args: []string{"install", "--help"}})
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return fmt.Errorf("runner %s is a gavel-proxy builder, and updating it needs gavel-proxy on this machine, which has none: %s", name, install)
	case err != nil:
		return fmt.Errorf("check this machine's gavel-proxy: %w", err)
	case !strings.Contains(string(help), "--update"):
		return fmt.Errorf("this machine's gavel-proxy is too old to update runner %s, a gavel-proxy builder: %s", name, install)
	}
	return nil
}

// login is user@host as gavel-proxy takes it, with the user ssh would pick when the target names none.
func (s SSH) login(ctx context.Context) (string, error) {
	if s.Target.User != "" {
		return s.Target.destination(), nil
	}
	resolved, err := s.Resolve(ctx)
	if err != nil {
		return "", err
	}
	return resolved.User + "@" + s.Target.Host, nil
}

func (s *session) updateBuilderStep(login string) step {
	return step{name: stepBuilder, title: "update the gavel-proxy builder " + s.ssh.Target.String(), run: func(ctx context.Context, res *StepResult) error {
		argv := []string{"install", "--remote", login, "--update"}
		if s.ssh.Target.Port != 22 {
			argv = append(argv, "--port", strconv.Itoa(s.ssh.Target.Port))
		}
		if s.dryRun {
			return s.previewBuilder(ctx, res, argv)
		}
		out, err := s.ssh.Runner.Run(ctx, Command{Name: gavelProxy, Args: append(argv, "--gavel", s.binary.Path, "-y")})
		if err != nil {
			return err
		}
		res.Output = outputLines(out)
		if strings.Contains(string(out), upToDate) {
			return res.unchanged("the builder already runs these versions")
		}
		return res.changed("gavel-proxy updated the builder")
	}}
}

// previewBuilder runs gavel-proxy's own dry run. That checks the gavel it is given, so a checkout is passed as
// the source to build, and a release that is not downloaded yet is left out.
func (s *session) previewBuilder(ctx context.Context, res *StepResult, argv []string) error {
	reason := "gavel-proxy would update the builder"
	gavel := s.binary.Path
	_, err := os.Stat(gavel)
	switch {
	case s.binary.Source == SourceCheckout:
		if gavel, err = GavelCheckout(s.p.WorkDir); err != nil {
			return err
		}
	case s.binary.Source == SourceRelease && errors.Is(err, os.ErrNotExist):
		gavel, reason = "", reason+", also with gavel "+s.binary.Tag+", which is not downloaded yet and so not in this preview"
	}
	if gavel != "" {
		argv = append(argv, "--gavel", gavel)
	}
	argv = append(argv, "--dry-run")
	out, err := s.p.Runner.Run(ctx, Command{Name: gavelProxy, Args: argv, OnLine: s.log})
	if err != nil {
		return err
	}
	res.Commands, res.Output = append(res.Commands, shellJoin(append([]string{gavelProxy}, argv...))), outputLines(out)
	return res.changed(reason)
}

func outputLines(out []byte) []string {
	text := strings.TrimRight(string(out), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// addBuilder saves a running gavel-proxy builder as a runner. It installs nothing, since gavel-proxy did.
func (p *Provisioner) addBuilder(ctx context.Context, a adding) (*AddResult, error) {
	if err := refuseBuilderFlags(a.Name, map[string]bool{"system": a.System, "dependencies": a.Dependencies, "binary": a.Binary.Binary != "",
		"version": a.Binary.Version != "", "only": len(a.Only) > 0, "skip": len(a.Skip) > 0}); err != nil {
		return nil, err
	}
	s := p.newSession(a.bootstrap, false, a.DryRun, map[string]bool{StepHostKey: true, StepConfig: true})
	result := &AddResult{Name: a.Name, Bootstrap: a.resolved.String(), Runner: a.runner(p.KnownHostsPath()), ExampleRule: ExampleRule(a.Name), DryRun: a.DryRun, Builder: true}
	var steps []step
	switch {
	case a.known.info == nil:
		steps = append(steps, s.builderHostKeyStep(a.resolved.Host, a.Port))
	case a.Identity == "":
		// It already answers as it is saved.
		result.Runner = a.saved
	default:
		result.Runner.SSH.KnownHosts = a.saved.SSH.KnownHosts
	}
	var info remote.RunnerInfo
	err := s.run(ctx, fmt.Sprintf("remote add %s (gavel-proxy builder %s)", a.Name, a.Target), append(steps,
		s.handshakeStep(a.Name, &result.Runner, &info, nil),
		s.saveBuilderStep(a.Name, &result.Runner, &info, a.known.proxy)))
	result.Steps, result.Runner = s.steps, result.Runner.Masked()
	if errors.Is(err, syscall.ECONNREFUSED) {
		err = fmt.Errorf("%w\nA builder only accepts connections from its own host unless gavel-proxy install was given --listen-host", err)
	}
	if err == nil && !a.DryRun {
		result.Info = &info
	}
	return result, err
}

// builderHostKeyStep trusts the host key of the builder's listener, which only root can read.
func (s *session) builderHostKeyStep(host string, port int) step {
	return step{name: StepHostKey, title: "trust the builder's host key", run: func(ctx context.Context, res *StepResult) error {
		argv := []string{"sudo", "-n", systemBinary, "ssh", "host-key", "--check", "--data-dir", builderDataDir}
		out, err := s.read.Exec(ctx, argv, nil)
		if err != nil {
			return err
		}
		keyLine := strings.TrimSpace(string(out))
		if keyLine == "" {
			return fmt.Errorf("the builder on %s has no host key in %s", s.ssh.Target, builderDataDir)
		}
		return s.trust(res, host, port, s.p.KnownHostsPath(), keyLine)
	}}
}

// saveBuilderStep is configStep for a builder, with what its handshake says about it. Its API is on the host of its ssh url.
func (s *session) saveBuilderStep(name string, runner *verify.RemoteRunner, info *remote.RunnerInfo, proxy *remote.ProxyInfo) step {
	save := s.configStep(name, runner)
	run := save.run
	save.run = func(ctx context.Context, res *StepResult) error {
		if info.Proxy != nil {
			proxy = info.Proxy
		}
		ssh := *runner.SSH
		ssh.Proxy = true
		if ssh.API == "" && proxy.APIPort != 0 {
			host, _, _, err := ssh.Parse()
			if err != nil {
				return err
			}
			ssh.API = "https://" + net.JoinHostPort(host, strconv.Itoa(proxy.APIPort))
		}
		if !proxy.Kubernetes {
			address, err := s.readDashboard(ctx)
			if ctx.Err() != nil {
				return context.Cause(ctx)
			}
			if err != nil {
				s.log("no links to the builder's dashboard: " + err.Error())
			}
			ssh.Dashboard = cmp.Or(address, ssh.Dashboard)
		}
		runner.SSH = &ssh
		return run(ctx, res)
	}
	return save
}

// SaveBuilderHint is the command that saves what a builder answered about itself, "" when the runner has it all.
func SaveBuilderHint(name string, runner verify.RemoteRunner, proxy *remote.ProxyInfo) (string, error) {
	return saveBuilderHint(ManageOptions{Name: name, Runner: runner, SSHPort: 22}, proxy)
}

func saveBuilderHint(opts ManageOptions, proxy *remote.ProxyInfo) (string, error) {
	ssh := opts.Runner.SSH
	if proxy == nil || ssh == nil || ssh.Proxy && (ssh.API != "" || proxy.APIPort == 0) {
		return "", nil
	}
	command, err := addCommand(opts)
	if err != nil {
		return "", err
	}
	missing := "that it is a gavel-proxy builder"
	if ssh.Proxy {
		missing = "its API"
	}
	return "to save " + missing + ", run " + command, nil
}

// addCommand is the command that adds a saved runner again.
func addCommand(opts ManageOptions) (string, error) {
	bootstrap, port, err := opts.bootstrap()
	if err != nil {
		return "", err
	}
	target := bootstrap.Target
	if target.Port == 22 {
		target.Port = 0
	}
	return fmt.Sprintf("gavel remote add %s %s --port %d", opts.Name, target, port), nil
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
