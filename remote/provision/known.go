package provision

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
)

// knownRunner is what add, update and rm learn about a runner before their steps run.
type knownRunner struct {
	// info is what the runner answers, nil when it is not saved yet or infoErr says why it does not.
	info    *remote.RunnerInfo
	infoErr error
	// pre is what its host says; reached is false in a dry run that cannot reach the host.
	pre     Preflight
	reached bool
	// proxy is the gavel-proxy builder there, nil for a plain gavel runner.
	proxy *remote.ProxyInfo
}

// lookup is a runner to learn about. runner is its saved config, zero for one that add has not saved at this address yet.
type lookup struct {
	name      string
	runner    verify.RemoteRunner
	bootstrap SSH
	port      int
	dryRun    bool
}

// learn asks the runner, then its host. A builder whose gavel is older than remote.RunnerInfo.Proxy does not
// say it is one, so its systemd unit is looked for too.
func (p *Provisioner) learn(ctx context.Context, l lookup) (knownRunner, error) {
	var known knownRunner
	if l.runner.SSH != nil {
		known.info, known.infoErr = p.ask(ctx, l.runner)
		if known.info != nil && known.info.Proxy != nil {
			known.proxy = known.info.Proxy
			return known, nil
		}
	}
	marked := l.runner.SSH != nil && l.runner.SSH.Proxy
	pre, err := p.preflight(ctx, l.bootstrap, l.port)
	switch {
	case err != nil && marked:
		return known, fmt.Errorf("%w\nrunner %s is saved as a gavel-proxy builder. If it runs on Kubernetes, %s", err, l.name, upgradeChart)
	case err != nil && l.dryRun:
		return known, nil
	case err != nil:
		return known, err
	}
	known.pre, known.reached = pre, true
	switch {
	case pre.PortOwner == serve.BuilderUnitName, marked && pre.BuilderInstalled:
		known.proxy = &remote.ProxyInfo{}
	case marked:
		return known, fmt.Errorf("runner %s is saved as a gavel-proxy builder, but %s has no %s. If it runs on Kubernetes, %s. If the host has a plain gavel now, "+
			"run gavel remote rm %s, then add it again", l.name, l.bootstrap.Target, serve.BuilderUnitName, upgradeChart, l.name)
	}
	return known, nil
}

const upgradeChart = "upgrade the gavel-proxy Helm chart on its cluster instead"

// ask handshakes with a runner that may not answer, for at most HandshakeWait.
func (p *Provisioner) ask(ctx context.Context, runner verify.RemoteRunner) (*remote.RunnerInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, p.HandshakeWait)
	defer cancel()
	info, err := p.Handshake(ctx, runner)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// checkHost refuses an install that the host has no room for: another service listens on the port, or --system
// would replace the gavel that a gavel-proxy builder runs.
func (pre Preflight) checkHost(target Target, port int, system bool, selected map[string]bool) error {
	switch {
	case selected[StepBinary] && system && pre.BuilderInstalled:
		return fmt.Errorf("%s has a gavel-proxy builder, which runs the %s that --system would replace: leave out --system, or use the builder by adding it with its own --port",
			target, systemBinary)
	case !selected[StepInstall]:
		return nil
	case pre.SystemServicePort == port && !system:
		return fmt.Errorf("port %d on %s is served by the system %s: rerun with --system", port, target, systemUnit)
	case pre.PortOwner != "" && pre.PortOwner != systemUnit:
		return fmt.Errorf("port %d on %s is used by %s, so gavel's ssh service cannot listen on it: stop %s there, or add the runner on another port with gavel remote add --port",
			port, target, pre.PortOwner, pre.PortOwner)
	}
	return nil
}

// sameAddress is whether two ssh urls name the same host and port.
func sameAddress(a, b string) bool {
	left, leftErr := url.Parse(a)
	right, rightErr := url.Parse(b)
	return leftErr == nil && rightErr == nil && strings.EqualFold(left.Hostname(), right.Hostname()) && sshPort(left) == sshPort(right)
}

func sshPort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	return "22"
}
