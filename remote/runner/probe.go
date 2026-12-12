package target

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/targetapi"
)

// Capabilities are what one end of a sync has.
type Capabilities struct {
	Platform                 targetapi.Platform
	Home                     string
	HasRsync, HasGit, HasTar bool
}

// probeScript prints uname -s, uname -m, $HOME, then yes/no for rsync, git
// and tar, one per line.
const probeScript = `uname -s; uname -m; echo "$HOME"; ` +
	`for c in rsync git tar; do if command -v "$c" >/dev/null 2>&1; then echo yes; else echo no; fi; done`

// Probe learns a target's platform and sync tools with one script.
func Probe(ctx context.Context, e Execer) (Capabilities, error) {
	out, err := runScript(ctx, e, probeScript, nil)
	if err != nil {
		return Capabilities{}, fmt.Errorf("probe: %w", err)
	}
	return ParseProbe(out)
}

// ParseProbe maps probeScript's output to Capabilities.
func ParseProbe(out string) (Capabilities, error) {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 6 {
		return Capabilities{}, fmt.Errorf("unexpected probe output (want 6 lines, got %d): %q", len(lines), out)
	}
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	goos, err := provision.MapOS(lines[0])
	if err != nil {
		return Capabilities{}, err
	}
	arch, err := provision.MapArch(lines[1])
	if err != nil {
		return Capabilities{}, err
	}
	return Capabilities{Platform: targetapi.Platform{OS: goos, Arch: arch}, Home: lines[2],
		HasRsync: lines[3] == "yes", HasGit: lines[4] == "yes", HasTar: lines[5] == "yes"}, nil
}

// LocalCapabilities are the host's. The host extracts tar streams itself, so
// only rsync and git are looked up.
func LocalCapabilities() Capabilities {
	return Capabilities{Platform: targetapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH},
		HasRsync: onPath("rsync"), HasGit: onPath("git"), HasTar: true}
}

func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
