// Package targetapi is the contract between fixtures, which run steps on a
// remote target, and remote/target, which launches and drives the target's
// container or pod. It holds no docker or kubernetes code, so fixtures can
// depend on it without importing either.
package targetapi

import (
	"context"
	"io"
	"os"
)

// Local is the runsOn value that runs a step or resolves a connection on the
// host; the empty string means the same.
const Local = "local"

// IsRemote reports whether runsOn names a remote target.
func IsRemote(runsOn string) bool {
	return runsOn != "" && runsOn != Local
}

// ExecRequest is one command run inside a target. Env is added to the
// target's own environment and never travels in a command line; Dir is a
// remote path, empty for the target's source root.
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

// Platform is the GOOS/GOARCH a target runs.
type Platform struct {
	OS   string
	Arch string
}

// Target is a started, probed and provisioned target, ready to sync and run
// steps: Resolver.Resolve returns one only after the target is running, its
// gavel binary matches the host's and its syncer is chosen.
type Target interface {
	Name() string
	Platform() Platform
	// SourceDir is the remote directory the workspace syncs to.
	SourceDir() string
	// GavelPath is the remote gavel binary.
	GavelPath() string
	// Syncer names the sync strategy chosen for this target: "rsync" or "git".
	Syncer() string
	// SyncUp mirrors localRoot into SourceDir, then uploads any extra paths.
	SyncUp(ctx context.Context, localRoot string, extra []string) error
	// SyncDown copies paths from SourceDir into localRoot. Nil uses the target defaults.
	SyncDown(ctx context.Context, localRoot string, paths []string) error
	// CopyFile writes one local file to an absolute remote path with mode.
	CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error
	// RemoveAll deletes a remote path.
	RemoveAll(ctx context.Context, remote string) error
	// Exec runs a command in the target and returns its exit code; err is a
	// transport failure, not a non-zero exit.
	Exec(ctx context.Context, req ExecRequest) (int, error)
}

// Resolver returns the named target, starting and provisioning it on first
// use; later calls in the same run return the same Target.
type Resolver interface {
	Resolve(ctx context.Context, name string) (Target, error)
	// Has reports whether name is a configured target, for validation.
	Has(name string) bool
}
