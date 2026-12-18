package provision

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

type ProxyRegistration struct {
	DashboardPort                uint16
	Name, URL, Identity, HostKey string
	DryRun                       bool
}

func (p *Provisioner) RegisterProxy(ctx context.Context, o ProxyRegistration) error {
	if err := verify.ValidateRunnerName(o.Name); err != nil {
		return err
	}
	runner, found, err := p.Store.Read(o.Name)
	if err != nil {
		return err
	}
	endpoint, err := url.Parse(o.URL)
	if err != nil || endpoint.Scheme != "ssh" || endpoint.Hostname() == "" {
		return fmt.Errorf("invalid proxy SSH URL %q", o.URL)
	}
	cfg := verify.SSHRunner{URL: o.URL}
	if found {
		current, err := url.Parse(runner.URL())
		if err != nil || runner.SSH == nil || current.Host != endpoint.Host || current.User.String() != endpoint.User.String() {
			return fmt.Errorf("runner %s already names another endpoint in %s", o.Name, p.Store.Path())
		}
		cfg = *runner.SSH
	}
	if o.Identity != "" {
		cfg.Identity = o.Identity
	}
	cfg.Proxy = true
	if o.DashboardPort != 0 {
		cfg.DashboardPort = o.DashboardPort
	}
	runner.SSH = &cfg
	if err := runner.Validate(); err != nil || o.DryRun {
		return err
	}
	if err := p.verifyProxy(ctx, runner, o.HostKey); err != nil {
		return err
	}
	if err := p.pinProxy(&cfg, o.HostKey); err != nil {
		return err
	}
	return p.Store.Upsert(o.Name, runner)
}

func (p *Provisioner) pinProxy(cfg *verify.SSHRunner, key string) error {
	host, port, _, err := cfg.Parse()
	if err != nil {
		return err
	}
	if cfg.KnownHosts != "" {
		current, err := KnownHostCurrent(expandHome(p.LocalHome, cfg.KnownHosts), host, port, key)
		if err != nil || current {
			return err
		}
	}
	cfg.KnownHosts = p.KnownHostsPath()
	return ReplaceKnownHost(cfg.KnownHosts, host, port, key)
}

// Test the administrator-provided key in isolation before changing persistent trust.
func (p *Provisioner) verifyProxy(ctx context.Context, runner verify.RemoteRunner, key string) error {
	host, port, _, err := runner.SSH.Parse()
	if err != nil {
		return err
	}
	dir := filepath.Dir(p.KnownHostsPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	stage, err := os.CreateTemp(dir, ".proxy-key-")
	if err != nil {
		return err
	}
	defer os.Remove(stage.Name())
	if err := stage.Close(); err != nil {
		return err
	}
	cfg := *runner.SSH
	cfg.KnownHosts = stage.Name()
	runner.SSH = &cfg
	if err := ReplaceKnownHost(cfg.KnownHosts, host, port, key); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	info, err := p.Handshake(ctx, runner)
	if err != nil {
		return fmt.Errorf("verify proxy listener %s: %w", runner.URL(), err)
	}
	if info.Protocol != job.ProtocolVersion {
		return fmt.Errorf("proxy protocol %d differs from client protocol %d", info.Protocol, job.ProtocolVersion)
	}
	return nil
}
