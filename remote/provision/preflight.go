package provision

import (
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/gavel/serve"
)

// Preflight is what add, update and rm read from the runner host before their
// steps render, so a question about it never fights the live renderer.
type Preflight struct {
	// Git is `git --version`, "" without git (the probe step reports that).
	Git                    string
	OSID, OSLike, Codename string // /etc/os-release ID, ID_LIKE, VERSION_CODENAME
	CanSudo                bool
	// SystemServicePort is the port that the active root gavel-ssh.service, or on
	// macOS the LaunchDaemon, serves; 0 when it is not active.
	SystemServicePort int
	// PortOwner is the systemd service that listens on the runner's port, "" when none does or the host cannot tell.
	PortOwner string
	// BuilderInstalled is whether the host has a gavel-proxy builder's ssh listener, running or not.
	BuilderInstalled bool
}

// hostScript prints key=value lines: git, the os-release fields, sudo,
// and the root gavel-ssh.service's ActiveState and ExecStart where systemd runs,
// or on macOS those of the LaunchDaemon, in the same form.
const hostScript = `echo "git=$(git --version 2>/dev/null)"; ` +
	`if [ -r /etc/os-release ]; then (. /etc/os-release; echo "id=$ID"; echo "id_like=$ID_LIKE"; echo "codename=$VERSION_CODENAME"); fi; ` +
	`if sudo -n true >/dev/null 2>&1; then echo sudo=yes; else echo sudo=no; fi; ` +
	`if command -v systemctl >/dev/null 2>&1; then systemctl show ` + systemUnit + ` --property=ActiveState --property=ExecStart; ` +
	`echo "builder=$(systemctl show ` + serve.BuilderUnitName + ` --property=LoadState --value)"; fi; ` +
	`if launchctl print system/` + systemDaemon + ` >/dev/null 2>&1; then echo ActiveState=active; ` +
	`echo "ExecStart=$(/usr/libexec/PlistBuddy -c 'Print :ProgramArguments' /Library/LaunchDaemons/` + systemDaemon + `.plist | tr '\n' ' ')"; fi`

// preflightScript is hostScript and who listens on the runner's port.
func preflightScript(port int) string {
	return hostScript + `; echo "portOwner=$(` + serve.PortOwnerScript(port) + `)"`
}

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
		case "builder":
			pre.BuilderInstalled = value == "loaded"
		case "portOwner":
			pre.PortOwner = value
		}
	}
	port, err := SystemServicePort(out)
	pre.SystemServicePort = port
	return pre, err
}

func (p *Provisioner) preflight(ctx context.Context, bootstrap SSH, port int) (Preflight, error) {
	out, err := bootstrap.Exec(ctx, []string{"sh", "-c", preflightScript(port)}, nil)
	if err != nil {
		return Preflight{}, fmt.Errorf("preflight %s: %w", bootstrap.Target, err)
	}
	return ParsePreflight(string(out))
}
