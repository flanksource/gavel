package runner

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// Capabilities are what one end of a sync has.
type Capabilities struct {
	Platform                 runnerapi.Platform
	Home                     string
	HasRsync, HasGit, HasTar bool
	// GavelServer is a runner reached through its gavel ssh server: it syncs
	// by git push and runs gavel subcommands only.
	GavelServer bool
}

// Probe learns a runner's platform and sync tools with provision's probe.
func Probe(ctx context.Context, e Execer) (Capabilities, error) {
	platform, err := provision.Probe(ctx, e)
	if err != nil {
		return Capabilities{}, fmt.Errorf("probe: %w", err)
	}
	return Capabilities{Platform: runnerapi.Platform{OS: platform.OS, Arch: platform.Arch}, Home: platform.Home,
		HasRsync: platform.HasRsync, HasGit: platform.HasGit, HasTar: platform.HasTar}, nil
}

// LocalCapabilities are the host's. The host extracts tar streams itself, so
// only rsync and git are looked up.
func LocalCapabilities() Capabilities {
	return Capabilities{Platform: runnerapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH},
		HasRsync: onPath("rsync"), HasGit: onPath("git"), HasTar: true}
}

func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
