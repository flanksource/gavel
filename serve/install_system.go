package serve

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"text/template"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/service"
)

// systemRunner is who a --system runner runs as, and where its files are.
type systemRunner struct{ User, DataDir, UnitPath string }

// resolveSystemRunner gives a --system runner's defaults for this host. Linux
// has a user of its own for it. A Mac runs it as a person's account, whose
// Xcode settings, tools and keychains the builds need.
func resolveSystemRunner(owner string) (systemRunner, error) {
	switch runtime.GOOS {
	case "linux":
		return systemRunner{User: cmp.Or(owner, defaultUser), DataDir: defaultDataDir, UnitPath: defaultUnitPath}, nil
	case "darwin":
		account, err := daemonAccount(owner)
		if err != nil {
			return systemRunner{}, err
		}
		return systemRunner{User: account.Name, DataDir: filepath.Join(account.Home, ".gavel"), UnitPath: service.DaemonPath(UserServiceLabel)}, nil
	}
	return systemRunner{}, fmt.Errorf("gavel ssh install --system needs Linux (systemd) or macOS (launchd); on %s drop --system to install a user-level service", runtime.GOOS)
}

// installSystem converges the root unit as installUser does the user-level
// service, except that a unit file with different content needs --force.
func installSystem(opts InstallOptions) (service.InstallResult, error) {
	if runtime.GOOS == "darwin" {
		return installDaemon(opts)
	}
	unit, err := renderUnit(opts)
	if err != nil {
		return service.InstallResult{}, err
	}
	if opts.DryRun {
		_, err := fmt.Fprintf(opts.Out, "[dry-run] would ensure system user %q and data dir %s\n[dry-run] would write unit file %s when it differs, then run: systemctl daemon-reload && systemctl enable %s\n[dry-run] would run: systemctl restart %s when the unit was written, it is not active or --restart is set\n---\n%s---\n",
			opts.User, opts.DataDir, opts.UnitPath, defaultUnitName, defaultUnitName, unit)
		return service.InstallResult{}, err
	}
	active, err := systemUnitActive()
	if err != nil {
		return service.InstallResult{}, err
	}
	if err := requirePortFree(opts, active); err != nil {
		return service.InstallResult{}, err
	}
	result, err := service.PlanInstall(opts.UnitPath, unit, active, service.InstallOptions{Force: opts.Force, Restart: opts.Restart, Check: opts.Check})
	if err != nil || opts.Check {
		return result, err
	}
	return result, applySystemUnit(opts, unit, result)
}

// applySystemUnit hands the data dir to the service user, writes, reloads and
// enables a changed unit, and restarts it when the plan says to.
func applySystemUnit(opts InstallOptions, unit string, result service.InstallResult) error {
	if err := ensureRoot(); err != nil {
		return err
	}
	uid, gid, err := osOwnership.ensureUser(opts.User, opts.DataDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(opts.DataDir, 0o750); err != nil {
		return fmt.Errorf("create data dir %s: %w", opts.DataDir, err)
	}
	if err := osOwnership.chownAll(uid, gid, opts.DataDir); err != nil {
		return err
	}
	var commands [][]string
	if result.Wrote {
		if err := writeUnit(opts.UnitPath, unit); err != nil {
			return err
		}
		commands = append(commands, []string{"daemon-reload"}, []string{"enable", defaultUnitName})
	}
	// restart, not `enable --now`, which leaves an active unit on the old binary.
	if result.Restarted {
		commands = append(commands, []string{"restart", defaultUnitName})
	}
	for _, args := range commands {
		if err := systemctl(args...); err != nil {
			return err
		}
	}
	logger.Infof("%s is installed and active (listening on %s:%d); check it with: systemctl status %s", defaultUnitName, opts.Host, opts.Port, defaultUnitName)
	return nil
}

// systemUnitActive reports whether the root unit is active. systemctl
// is-active prints the state and exits non-zero for any state but active;
// no state at all is an error.
func systemUnitActive() (bool, error) {
	out, err := exec.Command("systemctl", "is-active", defaultUnitName).Output()
	state := strings.TrimSpace(string(out))
	if err != nil && state == "" {
		return false, fmt.Errorf("systemctl is-active %s: %w", defaultUnitName, err)
	}
	return state == "active", nil
}

func uninstallSystem(opts InstallOptions) error {
	if err := ensureRoot(); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		return service.UninstallDaemon(opts.UnitPath, userSpec(opts))
	}
	if _, err := os.Stat(opts.UnitPath); errors.Is(err, fs.ErrNotExist) {
		logger.Infof("No unit at %s; nothing to uninstall", opts.UnitPath)
		return nil
	}
	if err := systemctl("disable", "--now", defaultUnitName); err != nil {
		return err
	}
	if err := os.Remove(opts.UnitPath); err != nil {
		return fmt.Errorf("remove %s: %w", opts.UnitPath, err)
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	logger.Infof("Removed %s (data in %s kept)", opts.UnitPath, opts.DataDir)
	return nil
}

func ensureRoot() error {
	if os.Geteuid() != 0 {
		return errors.New("gavel ssh install --system must be run as root (try sudo)")
	}
	return nil
}

// ownership finds, creates and hands files to a --system runner's service
// user; tests replace osOwnership's system calls.
type ownership struct {
	lookup  func(name string) (*user.User, error)
	addUser func(name, home string) error
	chown   func(path string, uid, gid int) error
}

var osOwnership = ownership{lookup: user.Lookup, addUser: useradd, chown: os.Chown}

// ensureUser returns name's uid and gid, creating it as a system user with
// home as its home dir when it does not exist.
func (o ownership) ensureUser(name, home string) (int, int, error) {
	u, err := o.lookup(name)
	if errors.As(err, new(user.UnknownUserError)) {
		logger.Infof("Creating system user %q", name)
		if err := o.addUser(name, home); err != nil {
			return 0, 0, err
		}
		u, err = o.lookup(name)
	}
	if err != nil {
		return 0, 0, fmt.Errorf("lookup user %q: %w", name, err)
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return 0, 0, fmt.Errorf("parse uid %q of %q: %w", u.Uid, name, err)
	}
	gid, err := strconv.Atoi(u.Gid)
	if err != nil {
		return 0, 0, fmt.Errorf("parse gid %q of %q: %w", u.Gid, name, err)
	}
	return uid, gid, nil
}

func (o ownership) chownAll(uid, gid int, paths ...string) error {
	for _, path := range paths {
		if err := o.chown(path, uid, gid); err != nil {
			return fmt.Errorf("chown %s to %d:%d: %w", path, uid, gid, err)
		}
	}
	return nil
}

func useradd(name, home string) error {
	cmd := exec.Command("useradd", "--system", "--home-dir", home, "--shell", "/usr/sbin/nologin", "--user-group", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("useradd %s failed: %w: %s", name, err, bytes.TrimSpace(out))
	}
	return nil
}

// unitTemplate intentionally omits systemd hardening directives
// (NoNewPrivileges, ProtectSystem, ProtectHome, ReadWritePaths, PrivateTmp).
// Gavel's post-receive hook spawns go build / go test subprocesses that
// need a real /tmp and read/write access to $HOME/go/pkg/mod and
// $HOME/.cache/go-build. User-level isolation via the dedicated `gavel`
// system user is still in place.
const unitTemplate = `[Unit]
Description=Gavel SSH git-push backend
After=network.target
Wants=network.target

[Service]
Type=simple
User={{.User}}
Group={{.User}}
WorkingDirectory={{.DataDir}}
{{- range .Environment}}
Environment={{.}}
{{- end}}
ExecStart={{.ExecStart}}
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
`

func renderUnit(opts InstallOptions) (string, error) {
	tmpl, err := template.New("unit").Parse(unitTemplate)
	if err != nil {
		return "", fmt.Errorf("parse unit template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]any{
		"User":        opts.User,
		"DataDir":     opts.DataDir,
		"Environment": service.SystemdEnvironment(service.NonInteractiveEnv()),
		"ExecStart":   strings.Join(append([]string{opts.BinaryPath}, serveArgs(opts)...), " "),
	}); err != nil {
		return "", fmt.Errorf("render unit template: %w", err)
	}
	return buf.String(), nil
}

// writeUnit writes the unit; service.PlanInstall decides whether it may.
func writeUnit(path, contents string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create unit dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		return fmt.Errorf("write unit %s: %w", path, err)
	}
	logger.Infof("Wrote systemd unit to %s", path)
	return nil
}

func systemctl(args ...string) error {
	cmd := exec.Command("systemctl", args...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	logger.V(1).Infof("running: systemctl %v", args)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl %v: %w", args, err)
	}
	return nil
}
