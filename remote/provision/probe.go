package provision

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// Platform is what Probe learns about a runner host, container or pod.
type Platform struct {
	OS, Arch, Home                          string
	HasGit, HasSystemd, HasLaunchd, CanSudo bool
	HasRsync, HasTar                        bool
}

// Execer runs one command on a runner and returns its exit code; err is a
// transport failure, not a non-zero exit.
type Execer interface {
	Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error)
}

// probeScript prints uname -s, uname -m, $HOME, then yes/no for git,
// systemctl, launchctl, non-interactive sudo, rsync and tar, one per line.
const probeScript = `uname -s; uname -m; echo "$HOME"; ` +
	`for c in git systemctl launchctl; do if command -v "$c" >/dev/null 2>&1; then echo yes; else echo no; fi; done; ` +
	`if sudo -n true >/dev/null 2>&1; then echo yes; else echo no; fi; ` +
	`for c in rsync tar; do if command -v "$c" >/dev/null 2>&1; then echo yes; else echo no; fi; done`

// Probe runs one script on the runner and maps its output to a Platform.
func Probe(ctx context.Context, e Execer) (Platform, error) {
	out, err := output(ctx, e, probeScript)
	if err != nil {
		return Platform{}, err
	}
	return ParseProbe(out)
}

// RunnerSHA256 is the sha256 of the file at path on the runner, "" when it
// has none.
func RunnerSHA256(ctx context.Context, e Execer, path string) (string, error) {
	out, err := output(ctx, e, runnerHashScript(path))
	if err != nil {
		return "", err
	}
	return parseRunnerHash(path, out)
}

// output runs a POSIX sh script and returns its stdout; a non-zero exit is
// an error carrying its stderr.
func output(ctx context.Context, e Execer, script string) (string, error) {
	var stdout, stderr bytes.Buffer
	code, err := e.Exec(ctx, runnerapi.ExecRequest{Argv: []string{"sh", "-c", script}, Stdout: &stdout, Stderr: &stderr})
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", fmt.Errorf("sh -c %q exited %d: %s", script, code, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// sshExecer runs commands on an SSH target as an Execer. SSH reports a
// non-zero exit as an error, so Exec never returns a non-zero code.
type sshExecer struct{ ssh SSH }

func (e sshExecer) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	if req.Dir != "" || len(req.Env) > 0 || req.TTY {
		return 0, fmt.Errorf("ssh %s: exec takes no dir, env or tty", e.ssh.Target)
	}
	out, err := e.ssh.Exec(ctx, req.Argv, req.Stdin)
	if err != nil || req.Stdout == nil {
		return 0, err
	}
	_, err = req.Stdout.Write(out)
	return 0, err
}

// ParseProbe maps the probe script's output to a Platform; an unsupported
// OS or arch is an error.
func ParseProbe(out string) (Platform, error) {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 9 {
		return Platform{}, fmt.Errorf("unexpected probe output (want 9 lines, got %d): %q", len(lines), out)
	}
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	goos, err := MapOS(lines[0])
	if err != nil {
		return Platform{}, err
	}
	arch, err := MapArch(lines[1])
	if err != nil {
		return Platform{}, err
	}
	if !strings.HasPrefix(lines[2], "/") {
		return Platform{}, fmt.Errorf("remote $HOME %q is not an absolute path", lines[2])
	}
	return Platform{OS: goos, Arch: arch, Home: lines[2], HasGit: lines[3] == "yes", HasSystemd: lines[4] == "yes", HasLaunchd: lines[5] == "yes",
		CanSudo: lines[6] == "yes", HasRsync: lines[7] == "yes", HasTar: lines[8] == "yes"}, nil
}

// probeSSHHost probes an SSH runner host, which gavel ssh serve needs git on.
func probeSSHHost(ctx context.Context, s SSH) (Platform, error) {
	platform, err := Probe(ctx, sshExecer{ssh: s})
	if err != nil {
		return Platform{}, fmt.Errorf("probe %s: %w", s.Target, err)
	}
	if !platform.HasGit {
		return Platform{}, fmt.Errorf("probe %s: git is not installed on the runner: install git, which gavel ssh serve needs to receive pushes", s.Target)
	}
	return platform, nil
}

// MapOS maps `uname -s` to GOOS.
func MapOS(uname string) (string, error) {
	switch uname {
	case "Linux":
		return "linux", nil
	case "Darwin":
		return "darwin", nil
	}
	return "", fmt.Errorf("unsupported runner OS %q: want Linux or Darwin", uname)
}

// MapArch maps `uname -m` to GOARCH.
func MapArch(uname string) (string, error) {
	switch uname {
	case "x86_64", "amd64":
		return "amd64", nil
	case "aarch64", "arm64":
		return "arm64", nil
	}
	return "", fmt.Errorf("unsupported runner architecture %q: want x86_64/amd64 or aarch64/arm64", uname)
}
