// Package runnerapi is the contract between fixtures, which run steps on a
// remote runner, and remote/runner, which launches and drives the runner's
// container or pod. It holds no docker or kubernetes code, so fixtures can
// depend on it without importing either.
package runnerapi

import (
	"context"
	"io"
	"net"
	"os"
	"strings"
)

// Local is the runsOn value that runs a step or resolves a connection on the
// host; the empty string means the same.
const Local = "local"

// IsRemote reports whether runsOn names a remote runner.
func IsRemote(runsOn string) bool {
	return runsOn != "" && runsOn != Local
}

// ExecRequest is one command run on a runner. Env is added to the runner's
// own environment and never travels in a command line; Dir is a remote path,
// empty for the runner's source root.
type ExecRequest struct {
	Argv   []string
	Env    map[string]string
	Dir    string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// TTY runs the command on a remote terminal; Stdin and Stdout are then the
	// local terminal, already in raw mode, and Stderr merges into Stdout.
	TTY bool
	// Resize delivers the local terminal's size, first its current size and
	// then each change, for a TTY request; nil keeps the remote default.
	Resize <-chan TerminalSize
}

// TerminalSize is a terminal's size in character cells.
type TerminalSize struct {
	Width, Height uint16
}

// Platform is the GOOS/GOARCH a runner runs.
type Platform struct {
	OS   string
	Arch string
}

// Runner is a started, probed and provisioned runner, ready to sync and run
// steps: Resolver.Resolve returns one only after the runner is running, its
// gavel binary matches the host's and its syncer is chosen.
type Runner interface {
	Name() string
	Platform() Platform
	// SourceDir is the remote directory the workspace syncs to.
	SourceDir() string
	// GavelPath is the remote gavel binary.
	GavelPath() string
	// Syncer names the sync strategy chosen for this runner: "rsync" or "git".
	Syncer() string
	// SyncUp mirrors localRoot into SourceDir, then overlays the extra paths.
	SyncUp(ctx context.Context, localRoot string, extra []string) error
	// SyncDown copies paths from SourceDir into localRoot. Nil uses runner defaults.
	SyncDown(ctx context.Context, localRoot string, paths []string) error
	// CopyFile writes one local file to an absolute remote path with mode.
	CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error
	// RemoveAll deletes a remote path.
	RemoveAll(ctx context.Context, remote string) error
	// Exec runs a command on the runner and returns its exit code; err is a
	// transport failure, not a non-zero exit.
	Exec(ctx context.Context, req ExecRequest) (int, error)
	// Dial connects to a port a job listens on on the runner's loopback, such
	// as its live test UI; closing the connection releases whatever relays it.
	Dial(ctx context.Context, port int) (net.Conn, error)
}

// RebasePath rewrites p from a runner's remoteRoot to the host's localRoot:
// p equal to remoteRoot becomes localRoot, and every path below remoteRoot
// that p holds, anywhere in it, moves below localRoot. Text that carries a
// path (an error message, a command line) is rebased alike.
func RebasePath(p, remoteRoot, localRoot string) string {
	if remoteRoot == "" || remoteRoot == localRoot {
		return p
	}
	if p == remoteRoot {
		return localRoot
	}
	return strings.ReplaceAll(p, strings.TrimSuffix(remoteRoot, "/")+"/", strings.TrimSuffix(localRoot, "/")+"/")
}

// Resolver returns the named runner, starting and provisioning it on first
// use; later calls in the same run return the same Runner.
type Resolver interface {
	Resolve(ctx context.Context, name string) (Runner, error)
	// Has reports whether name is a configured runner, for validation.
	Has(name string) bool
}

// WorkspaceInput identifies the checkout and inputs requested by a fixture step.
type WorkspaceInput struct {
	Root, Private string
	Up, Down      []string
}
