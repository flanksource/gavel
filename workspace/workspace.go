// Package workspace resolves, once per invocation, every directory gavel
// reads or writes: the invocation dir, the git root, the dir holding the
// repo-local .gavel state, and the user-level gavel dirs. The result travels in
// the context so every command and library agrees on the same locations.
package workspace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/utils"
)

// StateDirName is the repo-local state directory: snapshots, run history,
// traces, task history, process state and installed lint tools.
const StateDirName = ".gavel"

// ErrNoDirs is returned by From when the context was never given Dirs.
var ErrNoDirs = errors.New("workspace: context carries no resolved directories")

type Dirs struct {
	// Invocation is the absolute directory the command runs in: --cwd, a
	// command's own --work-dir, or the process working directory.
	Invocation string
	// GitRoot is the root of the working tree holding Invocation; "" outside one.
	GitRoot string
	// StateRoot is the directory that holds .gavel: the nearest one at or above
	// Invocation within GitRoot, else GitRoot, else Invocation.
	StateRoot string
	User      UserDirs
}

type UserDirs struct {
	Home   string // ~
	Gavel  string // ~/.gavel
	Config string // ~/.config/gavel
	Cache  string // <user cache dir>/gavel
}

// Resolve resolves every directory for an invocation in dir.
func Resolve(dir string) (Dirs, error) {
	if dir == "" {
		return Dirs{}, errors.New("workspace.Resolve: dir is required")
	}
	abs, err := safefs.AbsolutePath(dir)
	if err != nil {
		return Dirs{}, fmt.Errorf("working directory: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Dirs{}, fmt.Errorf("working directory %s: %w", abs, err)
	}
	if !info.IsDir() {
		return Dirs{}, fmt.Errorf("working directory %s is not a directory", abs)
	}
	user, err := resolveUserDirs()
	if err != nil {
		return Dirs{}, err
	}
	gitRoot := utils.FindGitRoot(abs)
	return Dirs{Invocation: abs, GitRoot: gitRoot, StateRoot: findStateRoot(abs, gitRoot), User: user}, nil
}

// findStateRoot walks up from dir to the first directory holding a .gavel
// directory, never past gitRoot, so a user-level ~/.gavel above the repo is
// never taken for repo state.
func findStateRoot(dir, gitRoot string) string {
	if gitRoot == "" {
		return dir
	}
	for current := dir; ; current = filepath.Dir(current) {
		if info, err := os.Stat(filepath.Join(current, StateDirName)); err == nil && info.IsDir() {
			return current
		}
		if current == gitRoot || filepath.Dir(current) == current {
			return gitRoot
		}
	}
}

func resolveUserDirs() (UserDirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return UserDirs{}, fmt.Errorf("resolve home directory: %w", err)
	}
	cache, err := status.CacheDir()
	if err != nil {
		return UserDirs{}, err
	}
	return UserDirs{
		Home:   home,
		Gavel:  filepath.Join(home, StateDirName),
		Config: filepath.Join(home, ".config", "gavel"),
		Cache:  cache,
	}, nil
}

// Root is the git root, or the invocation dir outside a working tree.
func (d Dirs) Root() string {
	if d.GitRoot != "" {
		return d.GitRoot
	}
	return d.Invocation
}

// State joins parts under the repo-local .gavel directory.
func (d Dirs) State(parts ...string) string {
	return filepath.Join(append([]string{d.StateRoot, StateDirName}, parts...)...)
}

type contextKey struct{}

func With(ctx context.Context, d Dirs) context.Context {
	return context.WithValue(ctx, contextKey{}, d)
}

// From returns the Dirs the entry point resolved, ErrNoDirs when it resolved none.
func From(ctx context.Context) (Dirs, error) {
	if ctx == nil {
		return Dirs{}, ErrNoDirs
	}
	d, ok := ctx.Value(contextKey{}).(Dirs)
	if !ok {
		return Dirs{}, ErrNoDirs
	}
	return d, nil
}
