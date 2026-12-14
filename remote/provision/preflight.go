package provision

import (
	"context"
	"fmt"
	"strings"
)

// Preflight is what add and update read from the runner host before their
// steps render, so a question about it never fights the live renderer.
type Preflight struct {
	// Git is `git --version`, "" without git (the probe step reports that).
	Git                    string
	OSID, OSLike, Codename string // /etc/os-release ID, ID_LIKE, VERSION_CODENAME
	CanSudo                bool
	// SystemServicePort is the port the active root gavel-ssh.service serves, 0 when it is not active.
	SystemServicePort     int
	ProxyPort             int
	ProxyUsesSystemBinary bool
}

// preflightScript prints key=value lines: git, the os-release fields, sudo,
// and the root gavel-ssh.service's ActiveState and ExecStart where systemd runs.
const preflightScript = `echo "git=$(git --version 2>/dev/null)"; ` +
	`if [ -r /etc/os-release ]; then (. /etc/os-release; echo "id=$ID"; echo "id_like=$ID_LIKE"; echo "codename=$VERSION_CODENAME"); fi; ` +
	`if sudo -n true >/dev/null 2>&1; then echo sudo=yes; else echo sudo=no; fi; ` +
	`if command -v systemctl >/dev/null 2>&1; then systemctl show ` + systemUnit + ` --property=ActiveState --property=ExecStart; ` +
	`if [ -f /etc/systemd/system/gavel-proxy-ssh.service ]; then proxy=$(systemctl show gavel-proxy-ssh.service --property=ExecStart --value) || exit 1; echo "proxy=$proxy"; fi; fi`

// ParsePreflight maps preflightScript's output to a Preflight.
func ParsePreflight(out string) (Preflight, error) {
	var pre Preflight
	for line := range strings.SplitSeq(out, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		value = strings.Trim(value, `"`)
		switch key {
		case "git":
			pre.Git = value
		case "id":
			pre.OSID = value
		case "id_like":
			pre.OSLike = value
		case "codename":
			pre.Codename = value
		case "sudo":
			pre.CanSudo = value == "yes"
		case "proxy":
			if !strings.Contains(value, " ssh serve ") {
				return pre, fmt.Errorf("cannot identify the gavel-proxy-ssh.service command")
			}
			port, err := servicePort("gavel-proxy-ssh.service", value)
			if err != nil {
				return pre, err
			}
			pre.ProxyPort = port
			pre.ProxyUsesSystemBinary = strings.Contains(value, "path="+systemBinary+" ")
		}
	}
	port, err := SystemServicePort(out)
	pre.SystemServicePort = port
	return pre, err
}

// preflight checks service ownership before changing a binary or listener and
// decides whether it passes --dependencies. A dry run that cannot reach the
// runner returns a zero Preflight: the probe step then plans its steps statically.
func (p *Provisioner) preflight(ctx context.Context, bootstrap SSH, selected map[string]bool, dryRun, dependencies bool) (Preflight, bool, error) {
	if !selected[StepInstall] && !selected[StepHostKey] && !selected[StepBinary] {
		return Preflight{}, false, nil
	}
	out, err := bootstrap.Exec(ctx, []string{"sh", "-c", preflightScript}, nil)
	switch {
	case err != nil && dryRun:
		return Preflight{}, false, nil
	case err != nil:
		return Preflight{}, false, fmt.Errorf("preflight %s: %w", bootstrap.Target, err)
	}
	pre, err := ParsePreflight(string(out))
	if err != nil || !selected[StepInstall] {
		return pre, false, err
	}
	upgrade, err := p.planDependencies(pre, bootstrap.Target, dependencies, dryRun)
	return pre, upgrade, err
}
