package provision

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"reflect"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/verify"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func stdinReader(stdin string) io.Reader {
	if stdin == "" {
		return nil
	}
	return strings.NewReader(stdin)
}

// check runs a read-only runner command, for real even in a dry run, decoding its JSON output into into.
func (s *session) check(ctx context.Context, argv []string, stdin string, into any) error {
	out, err := s.read.Exec(ctx, argv, stdinReader(stdin))
	if err != nil {
		return err
	}
	return decodeOutput(argv, out, into)
}

// change runs a runner command that changes it, recorded in the step, and
// decodes its JSON output into into; a dry run only records it.
func (s *session) change(ctx context.Context, argv []string, stdin string, into any) error {
	out, err := s.ssh.Exec(ctx, argv, stdinReader(stdin))
	if err != nil || s.dryRun {
		return err
	}
	return decodeOutput(argv, out, into)
}

func decodeOutput(argv []string, out []byte, into any) error {
	if err := json.Unmarshal(out, into); err != nil {
		return fmt.Errorf("read the JSON output of %s: %w: %q", shellJoin(argv), err, out)
	}
	return nil
}

func (s *session) authorizeArgv(check bool) []string {
	argv := append([]string{"ssh", "authorize"}, s.systemArgs()...)
	if check {
		argv = append(argv, "--check")
	}
	return s.gavel(append(argv, "--format", "json", "-")...)
}

// authorizeStep pipes the client's public key into `gavel ssh authorize -`,
// which adds it only when missing; a dry run asks with --check instead.
func (s *session) authorizeStep(key ClientKey) step {
	return step{name: StepAuthorize, title: "authorize the client key", run: func(ctx context.Context, res *StepResult) error {
		if key.Planned {
			if !s.dryRun {
				return fmt.Errorf("provision: the planned client key %s was never created", key.Identity)
			}
			return res.changed("would create ~/.ssh/id_ed25519 with ssh-keygen -t ed25519 -N '' (no passphrase) and authorize it" + s.notChecked())
		}
		description, err := key.Describe()
		if err != nil {
			return err
		}
		stdin := key.PublicKey + "\n"
		if s.dryRun && s.unchecked == "" {
			var found remote.AuthorizeResult
			if err := s.check(ctx, s.authorizeArgv(true), stdin, &found); err != nil {
				return err
			}
			if found.Authorized {
				return res.unchanged(found.Fingerprint + " is already authorized in " + found.Path)
			}
		}
		var done remote.AuthorizeResult
		if err := s.change(ctx, s.authorizeArgv(false), stdin, &done); err != nil {
			return err
		}
		if !s.dryRun && !done.Added {
			return res.unchanged(done.Fingerprint + " is already authorized in " + done.Path)
		}
		return res.changed(s.did("authorized ", "authorize ") + description + s.notChecked())
	}}
}

// hostKeyStep trusts the runner's host key, read over the trusted bootstrap
// ssh, in knownHosts for host:port, the address the runner url dials. An
// identical entry is left alone; a dry run reads the key with --check, which never generates one.
func (s *session) hostKeyStep(host string, port int, knownHosts string) step {
	return step{name: StepHostKey, title: "trust the runner host key", run: func(ctx context.Context, res *StepResult) error {
		if knownHosts == "" {
			return errors.New("the runner config names no knownHosts file to trust its host key in: re-run gavel remote add")
		}
		address := knownhosts.Normalize(net.JoinHostPort(host, strconv.Itoa(port)))
		if s.unchecked != "" {
			return res.changed("trust " + address + "'s host key in " + knownHosts + s.notChecked())
		}
		argv := s.gavel(append([]string{"ssh", "host-key"}, s.systemArgs()...)...)
		if s.dryRun {
			argv = append(argv, "--check")
		}
		out, err := s.read.Exec(ctx, argv, nil)
		if err != nil {
			return err
		}
		keyLine := strings.TrimSpace(string(out))
		switch {
		case keyLine == "" && s.dryRun:
			return res.changed("trust " + address + "'s host key in " + knownHosts + " once the runner generates it")
		case keyLine == "":
			return errors.New("gavel ssh host-key printed no key")
		}
		return s.trust(res, host, port, knownHosts, keyLine)
	}}
}

func (s *session) trust(res *StepResult, host string, port int, knownHosts, keyLine string) error {
	address := knownhosts.Normalize(net.JoinHostPort(host, strconv.Itoa(port)))
	current, err := KnownHostCurrent(knownHosts, host, port, keyLine)
	if err != nil {
		return err
	}
	if current {
		return res.unchanged(address + " is already trusted in " + knownHosts)
	}
	key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(keyLine))
	if err != nil {
		return fmt.Errorf("runner host key %q: %w", keyLine, err)
	}
	if !s.dryRun {
		if err := ReplaceKnownHost(knownHosts, host, port, keyLine); err != nil {
			return err
		}
	}
	return res.changed(s.did("trusted ", "trust ") + address + " " + ssh.FingerprintSHA256(key) + " in " + knownHosts)
}

// installArgs is `gavel ssh install` for the runner: --force with --system,
// where a different unit file needs it.
func (s *session) installArgs(restart bool) []string {
	argv := []string{"ssh", "install", "--port", strconv.Itoa(s.port)}
	if s.system {
		argv = append(argv, "--system", "--force")
	}
	if !s.system && s.platform.OS == "linux" && s.platform.CanSudo {
		argv = append(argv, "--enable-linger")
	}
	if restart {
		argv = append(argv, "--restart")
	}
	if s.dependencies {
		argv = append(argv, dependenciesFlag)
	}
	return argv
}

// installStep converges the runner's gavel ssh service; a dry run asks the gavel already installed with --check.
func (s *session) installStep(runner *verify.RemoteRunner) step {
	return step{name: StepInstall, title: "install the gavel ssh service on port " + strconv.Itoa(s.port), run: func(ctx context.Context, res *StepResult) error {
		if err := s.findStale(ctx, runner); err != nil {
			return err
		}
		argv := s.gavel(s.installArgs(s.binaryChanged || s.stale != "")...)
		var result service.InstallResult
		if s.dryRun && s.unchecked == "" {
			if err := s.checkInstall(ctx, argv, s.check, &result); err != nil {
				return err
			}
			if !result.Wrote && !result.Restarted && len(result.Dependencies) == 0 {
				return res.unchanged(s.describeInstall(result))
			}
		}
		if err := s.change(ctx, append(argv, "--format", "json"), "", &result); err != nil {
			return err
		}
		s.started = !s.dryRun && result.Restarted && !result.WasRunning
		switch {
		case s.dryRun && s.unchecked != "":
			return res.changed("install and start the service" + s.notChecked())
		case !result.Wrote && !result.Restarted && len(result.Dependencies) == 0:
			return res.unchanged(s.describeInstall(result))
		}
		return res.changed(s.describeInstall(result))
	}}
}

func (s *session) describeInstall(r service.InstallResult) string {
	prefix := ""
	if len(r.Dependencies) > 0 {
		prefix = strings.Join(r.Dependencies, ", ") + ", "
	}
	if !r.Wrote && !r.Restarted {
		return prefix + r.Path + " is up to date and the service is running"
	}
	file := r.Path + " is up to date"
	if r.Wrote {
		file = s.did("wrote ", "write ") + r.Path
	}
	run := "the service is running"
	switch {
	case r.Restarted && r.WasRunning:
		run = s.did("restarted the service", "restart the service")
	case r.Restarted:
		run = s.did("started the service", "start the service")
	}
	if s.stale != "" {
		run += ", because " + s.stale
	}
	if s.dryRun && s.binaryChanged {
		run += " (checked with the gavel installed now)"
	}
	return prefix + file + ", " + run
}

// configStep saves the runner in ~/.gavel.yaml unless it already holds exactly that entry.
func (s *session) configStep(name string, runner *verify.RemoteRunner) step {
	return step{name: StepConfig, title: "save runner " + name + " to ~/.gavel.yaml", run: func(_ context.Context, res *StepResult) error {
		got, found, err := s.p.Store.HomeRunner(name)
		if err != nil {
			return err
		}
		if found {
			// Provisioning owns the connection fields; env and sync are hand-written config.
			runner.Env, runner.Sync = got.Env, got.Sync
			keepSSHSettings(runner, got)
		}
		if found && reflect.DeepEqual(got, *runner) {
			return res.unchanged("remote.runners." + name + " in ~/.gavel.yaml is up to date")
		}
		if !s.dryRun {
			if err := s.p.Store.UpsertHomeRunner(name, *runner); err != nil {
				return err
			}
		}
		identity := runner.SSH.Identity
		if identity == "" {
			identity = "<ssh-agent>"
		}
		builder := ""
		if runner.SSH.Proxy {
			builder = ", proxy: true"
		}
		if runner.SSH.API != "" {
			builder += ", api: " + runner.SSH.API
		}
		if runner.SSH.Dashboard != "" {
			builder += ", dashboard: " + verify.MaskDashboard(runner.SSH.Dashboard)
		}
		return res.changed(fmt.Sprintf("set remote.runners.%s = {url: %s, identity: %s, knownHosts: %s%s}", name, runner.SSH.URL, identity, runner.SSH.KnownHosts, builder))
	}}
}

// keepSSHSettings carries over what provisioning does not set. Whether a gavel-proxy builder is there, its API
// and dashboard only hold for the address they were saved with.
func keepSSHSettings(runner *verify.RemoteRunner, got verify.RemoteRunner) {
	if runner.SSH == nil || got.SSH == nil {
		return
	}
	ssh := *runner.SSH
	ssh.DashboardPort = cmp.Or(ssh.DashboardPort, got.SSH.DashboardPort)
	if sameAddress(ssh.URL, got.SSH.URL) {
		ssh.Proxy = ssh.Proxy || got.SSH.Proxy
		ssh.API = cmp.Or(ssh.API, got.SSH.API)
		ssh.Dashboard = cmp.Or(ssh.Dashboard, got.SSH.Dashboard)
	}
	runner.SSH = &ssh
}
