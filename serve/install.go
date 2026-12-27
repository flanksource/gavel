package serve

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/service"
)

const (
	// UserServiceName is the systemd --user unit stem of the runner service.
	UserServiceName = "gavel-ssh"
	// UserServiceLabel is the launchd label of the runner service.
	UserServiceLabel = "com.flanksource.gavel-ssh"

	defaultPort     = 2222
	defaultHost     = "0.0.0.0"
	defaultUnitName = UserServiceName + ".service"
	defaultUnitPath = "/etc/systemd/system/" + defaultUnitName
	defaultDataDir  = "/var/lib/gavel"
	defaultUser     = "gavel"
)

// InstallOptions configures `gavel ssh install`. The default is a user-level
// service (launchd on macOS, systemd --user on Linux) with its data in
// ~/.gavel. System installs one that starts at boot instead: a root systemd
// unit with its data in /var/lib/gavel, or on macOS a LaunchDaemon that runs as
// a person's account, with that account's ~/.gavel.
type InstallOptions struct {
	Port              int
	Host              string
	DataDir           string
	BinaryPath        string
	RepoCacheMaxBytes int64
	// System installs the root systemd unit, or on macOS the LaunchDaemon.
	System bool
	// User and UnitPath only apply with System.
	User     string
	UnitPath string
	// EnableLinger runs `sudo loginctl enable-linger` when a Linux user-level
	// install finds linger off.
	EnableLinger bool
	DryRun       bool
	// Out receives the dry-run plan.
	Out io.Writer
	// Force overwrites a --system unit file with different content; a
	// user-level service file is rewritten whenever it differs.
	Force bool
	// Restart restarts the service even when its file is unchanged and it is
	// running, so a new binary at the same path takes effect.
	Restart bool
	// Check reports what an install would do, changing nothing.
	Check bool
	// Dependencies upgrades this host's git first when it is older than the
	// release commons-db recommends (Debian and Ubuntu, via apt-get).
	Dependencies bool
}

func (o *InstallOptions) applyDefaults() error {
	if o.RepoCacheMaxBytes < 0 {
		return errors.New("repository cache max size cannot be negative")
	}
	if o.Port == 0 {
		o.Port = defaultPort
	}
	if o.Host == "" {
		o.Host = defaultHost
	}
	if !o.System && (o.User != "" || o.UnitPath != "") {
		return errors.New("--user and --unit-path only apply with --system")
	}
	if !o.System && o.Force {
		return errors.New("--force only applies with --system: a user-level service file is rewritten whenever it differs")
	}
	if err := o.applyModeDefaults(); err != nil {
		return err
	}
	if o.BinaryPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("resolve current executable: %w", err)
		}
		if o.BinaryPath, err = filepath.Abs(exe); err != nil {
			return fmt.Errorf("resolve absolute path of %s: %w", exe, err)
		}
	}
	return nil
}

func (o *InstallOptions) applyModeDefaults() error {
	if o.System {
		defaults, err := resolveSystemRunner(o.User)
		if err != nil {
			return err
		}
		o.User = defaults.User
		o.DataDir = cmp.Or(o.DataDir, defaults.DataDir)
		o.UnitPath = cmp.Or(o.UnitPath, defaults.UnitPath)
		return nil
	}
	dataDir, err := userDataDir(o.DataDir)
	o.DataDir = dataDir
	return err
}

// userDataDir is a user-level runner's data dir: dataDir when set, else ~/.gavel.
func userDataDir(dataDir string) (string, error) {
	if dataDir != "" {
		return dataDir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir for the runner data dir (set --data-dir): %w", err)
	}
	return filepath.Join(home, ".gavel"), nil
}

// requireAuthorizedKeys fails when the service would start without the
// authorized keys file its argv names.
func requireAuthorizedKeys(dataDir string) error {
	path := filepath.Join(dataDir, AuthorizedKeysFile)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("the runner service needs %s: %w (create it first with `gavel ssh authorize <pubkey-file>`)", path, err)
	}
	return nil
}

// serveArgs is the `gavel ssh serve` argv (after the binary) both service
// flavours run.
func serveArgs(opts InstallOptions) []string {
	args := []string{"ssh", "serve",
		"--host", opts.Host,
		"--port", strconv.Itoa(opts.Port),
		"--host-key", filepath.Join(opts.DataDir, HostKeyFile),
		"--repo-dir", filepath.Join(opts.DataDir, "repos"),
		"--authorized-keys", filepath.Join(opts.DataDir, AuthorizedKeysFile),
	}
	if opts.RepoCacheMaxBytes > 0 {
		args = append(args, "--repo-cache-max-size", strconv.FormatInt(opts.RepoCacheMaxBytes, 10))
	}
	return args
}

// userSpec is the user-level runner service for opts.
func userSpec(opts InstallOptions) service.Spec {
	return service.Spec{
		Name:        UserServiceName,
		Label:       UserServiceLabel,
		Description: "Gavel SSH git-push backend",
		Args:        serveArgs(opts),
		LogPath:     filepath.Join(opts.DataDir, UserServiceName+".log"),
		Env:         service.NonInteractiveEnv(),
		// A runner is set up over ssh, often on a Mac that nobody is logged in to.
		WithoutDesktop: true,
	}
}

// Install converges the runner service: it writes the service file only when
// it differs and restarts the service only when the file changed, it is not
// running, or Restart is set (how a new binary takes effect). With Check it
// reports what it would do; with DryRun it prints the plan and returns a zero result.
func Install(opts InstallOptions) (service.InstallResult, error) {
	if err := opts.applyDefaults(); err != nil {
		return service.InstallResult{}, err
	}
	switch {
	case opts.DryRun:
		if opts.Out == nil {
			return service.InstallResult{}, errors.New("gavel ssh install: dry-run needs an output writer")
		}
		argv := append([]string{opts.BinaryPath}, serveArgs(opts)...)
		if _, err := fmt.Fprintf(opts.Out, "[dry-run] argv: %s\n", strings.Join(argv, " ")); err != nil {
			return service.InstallResult{}, err
		}
	case !opts.Check:
		if err := requireAuthorizedKeys(opts.DataDir); err != nil {
			return service.InstallResult{}, err
		}
	}
	var dependencies []string
	if opts.Dependencies {
		var err error
		if dependencies, err = ensureDependencies(opts.Check || opts.DryRun); err != nil {
			return service.InstallResult{}, err
		}
		if opts.DryRun {
			for _, change := range dependencies {
				if _, err := fmt.Fprintf(opts.Out, "[dry-run] would %s\n", change); err != nil {
					return service.InstallResult{}, err
				}
			}
		}
	}
	install := installUser
	if opts.System {
		install = installSystem
	}
	result, err := install(opts)
	result.Dependencies = dependencies
	return result, err
}

func installUser(opts InstallOptions) (service.InstallResult, error) {
	if !opts.DryRun && !opts.Check {
		if err := os.MkdirAll(opts.DataDir, 0o700); err != nil {
			return service.InstallResult{}, fmt.Errorf("create runner data dir %s: %w", opts.DataDir, err)
		}
	}
	if !opts.DryRun {
		running, err := service.Running(userSpec(opts))
		if err != nil {
			return service.InstallResult{}, err
		}
		if err := requirePortFree(opts, running); err != nil {
			return service.InstallResult{}, err
		}
	}
	// The user-level service file belongs to gavel ssh install, so a file that
	// differs is rewritten (converged) rather than refused.
	result, err := service.Install(userSpec(opts), service.InstallOptions{
		BinaryPath:    opts.BinaryPath,
		DryRun:        opts.DryRun,
		Out:           opts.Out,
		Force:         true,
		Restart:       opts.Restart,
		Check:         opts.Check,
		RequireLinger: true,
		EnableLinger:  opts.EnableLinger,
	})
	if err == nil && !opts.DryRun && !opts.Check {
		logger.Infof("gavel ssh runner listening on %s:%d (data in %s)", opts.Host, opts.Port, opts.DataDir)
	}
	return result, err
}

// requirePortFree fails when the service is not running yet another process
// listens on its port: the (re)started service could never bind it and would
// exit at once, while clients reach the other listener instead.
func requirePortFree(opts InstallOptions, running bool) error {
	if running {
		return nil
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(opts.Host, strconv.Itoa(opts.Port)))
	switch {
	case err == nil:
		return listener.Close()
	case !errors.Is(err, syscall.EADDRINUSE):
		return fmt.Errorf("check that port %d is free: %w", opts.Port, err)
	}
	hint := "stop it, or install on another port with --port"
	if !opts.System && runtime.GOOS == "linux" {
		if active, err := systemUnitActive(); err == nil && active {
			hint = "the system " + defaultUnitName + " is active and serves it: use that with --system (gavel remote add --system from a client), or install on another port with --port"
		}
	}
	if _, err := os.Stat(service.DaemonPath(UserServiceLabel)); !opts.System && runtime.GOOS == "darwin" && err == nil {
		hint = "the LaunchDaemon " + UserServiceLabel + " serves it: use that with --system (gavel remote add or update --system from a client), or install on another port with --port"
	}
	return fmt.Errorf("port %d is already in use by another process, so the %s service could not listen on it: %s", opts.Port, UserServiceName, hint)
}

// Uninstall stops and removes the runner service installed by Install.
func Uninstall(opts InstallOptions) error {
	if err := opts.applyDefaults(); err != nil {
		return err
	}
	if opts.DryRun {
		if opts.Out == nil {
			return errors.New("gavel ssh install --uninstall: dry-run needs an output writer")
		}
		_, err := fmt.Fprintf(opts.Out, "[dry-run] would stop and remove the %s service (system=%t)\n", UserServiceName, opts.System)
		return err
	}
	if opts.System {
		return uninstallSystem(opts)
	}
	return service.Uninstall(userSpec(opts))
}
