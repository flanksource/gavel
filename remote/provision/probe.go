package provision

import (
	"context"
	"fmt"
	"strings"
)

// Platform is what Probe learns about a runner host.
type Platform struct {
	OS, Arch, Home                          string
	HasGit, HasSystemd, HasLaunchd, CanSudo bool
}

// probeScript prints uname -s, uname -m, $HOME, then yes/no for git,
// systemctl, launchctl and non-interactive sudo, one per line.
const probeScript = `uname -s; uname -m; echo "$HOME"; ` +
	`for c in git systemctl launchctl; do if command -v "$c" >/dev/null 2>&1; then echo yes; else echo no; fi; done; ` +
	`if sudo -n true >/dev/null 2>&1; then echo yes; else echo no; fi`

// Probe runs one script on the target and maps its output to a Platform.
func Probe(ctx context.Context, s SSH) (Platform, error) {
	out, err := s.Exec(ctx, []string{"sh", "-c", probeScript}, nil)
	if err != nil {
		return Platform{}, fmt.Errorf("probe %s: %w", s.Target, err)
	}
	platform, err := ParseProbe(string(out))
	if err != nil {
		return Platform{}, fmt.Errorf("probe %s: %w", s.Target, err)
	}
	return platform, nil
}

// ParseProbe maps the probe script's output to a Platform; an unsupported
// OS or arch, or a missing git, is an error.
func ParseProbe(out string) (Platform, error) {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 7 {
		return Platform{}, fmt.Errorf("unexpected probe output (want 7 lines, got %d): %q", len(lines), out)
	}
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	goos, err := mapOS(lines[0])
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
	p := Platform{OS: goos, Arch: arch, Home: lines[2], HasGit: lines[3] == "yes", HasSystemd: lines[4] == "yes", HasLaunchd: lines[5] == "yes", CanSudo: lines[6] == "yes"}
	if !p.HasGit {
		return Platform{}, fmt.Errorf("git is not installed on the runner: install git, which gavel ssh serve needs to receive pushes")
	}
	return p, nil
}

func mapOS(uname string) (string, error) {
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
