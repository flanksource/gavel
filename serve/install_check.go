package serve

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/service"
)

// BuilderUnitName is the systemd unit of a gavel-proxy builder's ssh listener, which gavel-proxy installs.
const BuilderUnitName = "gavel-proxy-ssh.service"

// problems is what would stop a real install although a plain check passes, nil when nothing would.
func (o InstallOptions) problems() error {
	errs := []error{requireAuthorizedKeys(o.DataDir)}
	switch {
	case o.System:
		errs = append(errs, ensureRoot())
	case runtime.GOOS == "linux" && !o.EnableLinger:
		current, err := user.Current()
		if err != nil {
			return errors.Join(append(errs, fmt.Errorf("resolve current user: %w", err))...)
		}
		errs = append(errs, requireLinger(current.Username))
	}
	return errors.Join(errs...)
}

func requireLinger(username string) error {
	out, err := exec.Command("loginctl", "show-user", username, "-p", "Linger").CombinedOutput()
	if err != nil {
		return fmt.Errorf("loginctl show-user %s -p Linger: %w: %s", username, err, strings.TrimSpace(string(out)))
	}
	if strings.TrimSpace(string(out)) != "Linger=yes" {
		return fmt.Errorf("linger is off for %s, so systemd stops its user services at logout; run: sudo loginctl enable-linger %s (or pass --enable-linger)", username, username)
	}
	return nil
}

// portOwnerScript asks the units that gavel and gavel-proxy install, which any user can read, then the
// listening process, which only root sees when it belongs to another user.
const portOwnerScript = `port=PORT; owner=; ` +
	`for unit in ` + defaultUnitName + ` ` + BuilderUnitName + `; do ` +
	`if systemctl is-active --quiet "$unit" 2>/dev/null; then ` +
	`case "$(systemctl show "$unit" --property=ExecStart) " in (*"--port $port "*) owner=$unit;; esac; fi; done; ` +
	`if [ -z "$owner" ] && command -v ss >/dev/null 2>&1; then ` +
	`pid=$( (sudo -n ss -Hltnp "sport = :$port" 2>/dev/null || ss -Hltnp "sport = :$port") | sed -n 's/.*pid=\([0-9]*\).*/\1/p' | head -n 1); ` +
	`if [ -n "$pid" ]; then owner=$(cat "/proc/$pid/cgroup" | sed -n 's|.*/\([^/]*\.service\)$|\1|p' | head -n 1); fi; fi; ` +
	`echo "$owner"`

// PortOwnerScript is an sh script that prints the systemd service that listens on port, or an empty line when
// none does or it cannot tell. gavel remote runs it on runners too.
func PortOwnerScript(port int) string {
	return strings.Replace(portOwnerScript, "PORT", strconv.Itoa(port), 1)
}

func portOwner(port int) (string, error) {
	out, err := exec.Command("sh", "-c", PortOwnerScript(port)).Output()
	if err != nil {
		return "", fmt.Errorf("find the service that listens on port %d: %w", port, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// portInUse says what holds the port the service needs, and what to do about it.
func portInUse(opts InstallOptions) error {
	owner, ownerErr := portOwner(opts.Port)
	hint := "stop it, or install on another port with --port"
	switch {
	case owner == BuilderUnitName:
		hint = "a gavel-proxy builder runs there, whose gavel is updated with gavel remote update from a client, or gavel-proxy install --update on this host"
	case !opts.System && runtime.GOOS == "linux":
		if active, err := systemUnitActive(); err == nil && active {
			hint = "the system " + defaultUnitName + " is active and serves it: use that with --system (gavel remote add --system from a client), or install on another port with --port"
		}
	case !opts.System && runtime.GOOS == "darwin":
		if _, err := os.Stat(service.DaemonPath(UserServiceLabel)); err == nil {
			hint = "the LaunchDaemon " + UserServiceLabel + " serves it: use that with --system (gavel remote add or update --system from a client), or install on another port with --port"
		}
	}
	return errors.Join(fmt.Errorf("port %d is already in use by %s, so the %s service could not listen on it: %s",
		opts.Port, cmp.Or(owner, "another process"), UserServiceName, hint), ownerErr)
}
