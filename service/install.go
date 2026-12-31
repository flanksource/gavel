package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Spec names one user-level gavel service: the systemd --user unit stem, the
// launchd label, the gavel arguments it runs and where launchd sends output.
type Spec struct {
	// Name is the systemd user unit stem (<Name>.service).
	Name string
	// Label is the launchd label and plist file stem.
	Label string
	// Description is the systemd unit Description=.
	Description string
	// Args follow the gavel binary on the service command line.
	Args []string
	// LogPath receives the launchd agent's stdout and stderr.
	LogPath string
	// WithoutDesktop runs the launchd agent in the user's background session,
	// which exists while nobody is logged in to the Mac's desktop.
	WithoutDesktop bool
	// LegacyName is a previous Name whose service Install and Uninstall remove.
	LegacyName string
	// Env is set before the user's shell starts (launchd EnvironmentVariables,
	// systemd Environment=).
	Env map[string]string
}

// NonInteractiveEnv is the environment of a service that runs through the
// user's interactive shell: launchd and systemd set no TERM, so rc files that
// call tput would print "No value for $TERM" into the service log on every start.
func NonInteractiveEnv() map[string]string {
	return map[string]string{"TERM": "dumb"}
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Validate fails when a field every platform needs is missing.
func (s Spec) Validate() error {
	if s.Name == "" || s.Label == "" || len(s.Args) == 0 || s.LogPath == "" {
		return fmt.Errorf("service spec %q: name, label, args and log path are required", s.Name)
	}
	for name := range s.Env {
		if !envName.MatchString(name) {
			return fmt.Errorf("service spec %q: environment variable name %q must match [A-Za-z_][A-Za-z0-9_]*", s.Name, name)
		}
	}
	return nil
}

// SystemSpec is the `gavel system install` service: the pr UI daemon.
func SystemSpec() (Spec, error) {
	logPath, err := LogFile()
	if err != nil {
		return Spec{}, err
	}
	return systemSpec(logPath), nil
}

func systemSpec(logPath string) Spec {
	return Spec{
		Name:        ServiceName,
		Label:       "com.flanksource." + ServiceName,
		Description: "Gavel PR UI (pr list --all --ui)",
		Args:        []string{"pr", "list", "--all", "--ui", "--menu-bar", "--port=0", "--persist-port"},
		LogPath:     logPath,
		LegacyName:  legacyServiceName,
		Env:         NonInteractiveEnv(),
	}
}

// InstallOptions configures the user-level service-file installer.
type InstallOptions struct {
	// BinaryPath overrides os.Executable() when writing the service file.
	BinaryPath string
	// DryRun renders the service file to Out without touching disk.
	DryRun bool
	// Out receives the dry-run plan; required when DryRun is set.
	Out io.Writer
	// Force overwrites an existing service file whose content differs.
	Force bool
	// Restart restarts a running service whose file is unchanged, so a new
	// binary at the same path takes effect.
	Restart bool
	// Check reports what Install would do without writing, loading or
	// restarting anything.
	Check bool
	// RequireLinger fails a systemd --user install while linger is off, since
	// the service would otherwise stop at logout. Ignored on macOS.
	RequireLinger bool
	// EnableLinger runs `sudo loginctl enable-linger <user>` when linger is off.
	EnableLinger bool
}

// InstallResult is what converging a service did, or with Check would do.
type InstallResult struct {
	Path string `json:"path"`
	// Checked is a read-only check: Wrote and Restarted are what an install would do.
	Checked    bool `json:"checked,omitempty"`
	Wrote      bool `json:"wrote"`
	WasRunning bool `json:"wasRunning"`
	Restarted  bool `json:"restarted"`
	// Dependencies is what the install changed (with Check: would change) on the host besides the service.
	Dependencies []string `json:"dependencies,omitempty"`
}

// PlanInstall decides how to converge the service file at path to contents:
// write it only when it differs (a different existing file needs Force), and
// restart only when it was written, the service is not running, or Restart is set.
func PlanInstall(path, contents string, running bool, opts InstallOptions) (InstallResult, error) {
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return InstallResult{}, fmt.Errorf("read %s: %w", path, err)
	}
	exists := err == nil
	differs := !exists || !bytes.Equal(existing, []byte(contents))
	if exists && differs && !opts.Force {
		return InstallResult{}, fmt.Errorf("service file %s already exists with different content (use --force to overwrite)", path)
	}
	return InstallResult{Path: path, Checked: opts.Check, Wrote: differs, WasRunning: running, Restarted: differs || !running || opts.Restart}, nil
}

// invocation is what a service file needs besides the Spec: the user's
// login shell, the gavel binary, and the working directory.
type invocation struct {
	Shell  string
	Binary string
	Home   string
}

func resolveInvocation(binaryPath string) (invocation, error) {
	if binaryPath == "" {
		b, err := BinaryPath()
		if err != nil {
			return invocation{}, err
		}
		binaryPath = b
	}
	shell, err := userShellPath()
	if err != nil {
		return invocation{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return invocation{}, fmt.Errorf("resolve home dir: %w", err)
	}
	return invocation{Shell: shell, Binary: binaryPath, Home: home}, nil
}

// userShellInvocation runs gavel through the user's login and interactive
// shell so the service gets the same PATH (go, node, linters) as a terminal.
func userShellInvocation(spec Spec, inv invocation) []string {
	return append([]string{inv.Shell, "-l", "-i", "-c", `exec "$@"`, "gavel-system", inv.Binary}, spec.Args...)
}

func userShellPath() (string, error) {
	shell := strings.TrimSpace(os.Getenv("SHELL"))
	if shell == "" {
		return "", fmt.Errorf("resolve user shell: SHELL is not set")
	}
	resolved, err := exec.LookPath(shell)
	if err != nil {
		return "", fmt.Errorf("resolve user shell %q: %w", shell, err)
	}
	absolute, err := filepath.Abs(resolved)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path of user shell %s: %w", resolved, err)
	}
	return absolute, nil
}

// writeServiceFile writes contents to path; PlanInstall decides whether it may.
func writeServiceFile(path, contents string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create service dir %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		return fmt.Errorf("write service file %s: %w", path, err)
	}
	return nil
}

func printDryRun(out io.Writer, steps []string, contents string) error {
	if out == nil {
		return errors.New("service install: dry-run needs an output writer")
	}
	for _, step := range steps {
		if _, err := fmt.Fprintf(out, "[dry-run] %s\n", step); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(out, "---\n%s---\n", contents)
	return err
}

// Install converges the platform-specific user-level service file (launchd
// plist on macOS, systemd --user unit on Linux) for spec, see PlanInstall:
// it writes and reloads the file only when it differs, and (re)starts the
// service only when the file changed, it is not running, or Restart is set.
// With DryRun it prints the file and returns a zero result.
func Install(spec Spec, opts InstallOptions) (InstallResult, error) {
	if err := spec.Validate(); err != nil {
		return InstallResult{}, err
	}
	inv, err := resolveInvocation(opts.BinaryPath)
	if err != nil {
		return InstallResult{}, err
	}
	if needsLinger && opts.RequireLinger && !opts.DryRun && !opts.Check {
		if err := ensureLinger(opts.EnableLinger); err != nil {
			return InstallResult{}, err
		}
	}
	return installService(spec, inv, opts)
}
