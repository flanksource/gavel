package runner

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Syncer moves the workspace to a runner and its outputs back.
type Syncer interface {
	// Name is "rsync" or "git".
	Name() string
	Up(ctx context.Context, up SyncUp) error
	Down(ctx context.Context, down SyncDown) error
	// CopyFile writes one local file to an absolute remote path with mode.
	CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error
	// RemoveAll deletes an absolute remote path.
	RemoveAll(ctx context.Context, remote string) error
}

// SyncUp mirrors LocalRoot into RemoteRoot, the src of Key's workspace.
type SyncUp struct {
	LocalRoot, RemoteRoot string
	// Key is the workspace RemoteRoot belongs to: the git syncers push into
	// its repository's shared repository.
	Key WorkspaceKey
	// Exclude are extra rsync excludes, on top of .gitignore filtering.
	Exclude []string
	// Snapshot is LocalRoot's snapshot commit, which the git syncers push;
	// rsync mirrors LocalRoot itself.
	Snapshot *remote.WorkingTreeSnapshot
	// Links are LocalRoot's linked checkouts, synced beside RemoteRoot at
	// their relative paths: rsync mirrors each Repos root and carries
	// Include despite .gitignore.
	Links linkeddeps.Links
	// LinkSnapshots are the Links' snapshots, which the git syncers push.
	LinkSnapshots []linkedCheckout
}

// SyncDown copies Paths, relative to RemoteRoot, into LocalRoot. Paths are
// plain paths or doublestar globs, expanded on the runner by its gavel
// binary at Gavel (GlobCommand).
type SyncDown struct {
	RemoteRoot, LocalRoot string
	Paths                 []string
	Gavel                 string
}

// Transport is how a syncer reaches its runner.
type Transport struct {
	Runner string
	// Exec runs commands in the runner.
	Exec Execer
	// RSH is the local argv rsync and git run as their remote shell; the
	// runner name and the remote command follow it.
	RSH []string
	// Root is a docker or kubernetes runner's work dir, holding its
	// repositories, workspaces and job workspaces (workspaceLayout).
	Root string
}

// SyncRequest is everything SelectSyncer decides from.
type SyncRequest struct {
	// Mode is auto, git or rsync.
	Mode          string
	Local, Remote Capabilities
	// IsGitRepo reports whether the local workspace root is a git work tree's top.
	IsGitRepo bool
	// Down are the paths synced back after each step.
	Down      []string
	Transport Transport
	// SSH is an ssh runner's config, which its syncer pushes with.
	SSH *verify.SSHRunner
}

// SelectSyncer picks the syncer for a runner. auto prefers rsync when both
// ends have it, then git when the runner has git and the workspace is a git
// repository. An explicit mode the capabilities cannot satisfy fails; it
// never falls back to the other syncer.
func SelectSyncer(req SyncRequest) (Syncer, error) {
	runner := req.Transport.Runner
	if req.Remote.GavelServer {
		return gavelServerSyncer(req)
	}
	switch req.Mode {
	case verify.SyncRsync:
		if missing := missingRsync(req); missing != "" {
			return nil, fmt.Errorf("remote runner %s: sync.mode rsync needs rsync on %s", runner, missing)
		}
		return rsyncSyncer{req.Transport}, nil
	case verify.SyncGit:
		return gitSyncerFor(req)
	case verify.SyncAuto:
		if missingRsync(req) == "" {
			return rsyncSyncer{req.Transport}, nil
		}
		if req.Remote.HasGit && req.Local.HasGit && req.IsGitRepo {
			return gitSyncerFor(req)
		}
		return nil, fmt.Errorf("remote runner %s cannot sync: rsync is missing on %s and git sync needs %s; install rsync or git in the image or set sync.mode",
			runner, missingRsync(req), strings.Join(missingGit(req), " and "))
	}
	return nil, fmt.Errorf("remote runner %s: sync.mode %q: want auto, git or rsync", runner, req.Mode)
}

// gavelServerSyncer is an ssh runner's syncer: git only, since its server
// runs gavel subcommands and no rsync. It moves files only once bound to a
// workspace (Remote.Workspace).
func gavelServerSyncer(req SyncRequest) (Syncer, error) {
	runner := req.Transport.Runner
	switch {
	case req.Mode != verify.SyncAuto && req.Mode != verify.SyncGit:
		return nil, fmt.Errorf("remote runner %s: sync.mode %q: ssh runners sync with git", runner, req.Mode)
	case !req.Local.HasGit || !req.IsGitRepo:
		return nil, fmt.Errorf("remote runner %s: ssh runners sync with git, which needs git on the host and a workspace that is a git repository root", runner)
	case req.SSH == nil:
		return nil, fmt.Errorf("remote runner %s: a gavel server runner needs its ssh config", runner)
	}
	return sshSyncer{t: req.Transport, cfg: *req.SSH}, nil
}

func gitSyncerFor(req SyncRequest) (Syncer, error) {
	if missing := missingGit(req); len(missing) > 0 {
		return nil, fmt.Errorf("remote runner %s: git sync needs %s", req.Transport.Runner, strings.Join(missing, " and "))
	}
	if len(req.Down) > 0 && !req.Remote.HasTar {
		return nil, fmt.Errorf("remote runner %s: git sync copies sync.down %v back with tar, which the runner lacks; install tar or set sync.down to []", req.Transport.Runner, req.Down)
	}
	return gitSyncer{req.Transport}, nil
}

// missingRsync names the ends without rsync, "" when both have it.
func missingRsync(req SyncRequest) string {
	switch {
	case !req.Local.HasRsync && !req.Remote.HasRsync:
		return "the host and the runner"
	case !req.Local.HasRsync:
		return "the host"
	case !req.Remote.HasRsync:
		return "the runner"
	}
	return ""
}

// missingGit lists what git sync lacks.
func missingGit(req SyncRequest) []string {
	var missing []string
	if !req.Remote.HasGit {
		missing = append(missing, "git on the runner")
	}
	if !req.Local.HasGit {
		missing = append(missing, "git on the host")
	}
	if !req.IsGitRepo {
		missing = append(missing, "a workspace that is a git repository root")
	}
	return missing
}

// shellRemoveAll deletes an absolute remote path other than / with rm.
func shellRemoveAll(ctx context.Context, t Transport, remote string) error {
	if clean := path.Clean(remote); !path.IsAbs(clean) || clean == "/" {
		return fmt.Errorf("remote runner %s: refuse to remove %q: want an absolute path below /", t.Runner, remote)
	}
	_, err := run(ctx, t.Exec, []string{"rm", "-rf", "--", remote}, nil)
	return err
}

// streamCopy writes local to the absolute remote path through Exec stdin:
// into a temporary file beside it, chmod, then rename, so a reader never sees
// a partial file.
func streamCopy(ctx context.Context, t Transport, local, remote string, mode os.FileMode) error {
	if !path.IsAbs(remote) {
		return fmt.Errorf("remote runner %s: copy to %q: want an absolute path", t.Runner, remote)
	}
	file, err := os.Open(local)
	if err != nil {
		return fmt.Errorf("remote runner %s: copy %s: %w", t.Runner, local, err)
	}
	defer file.Close()
	if _, err := runScript(ctx, t.Exec, copyScript(remote, mode), file); err != nil {
		return fmt.Errorf("remote runner %s: copy %s to %s: %w", t.Runner, local, remote, err)
	}
	return nil
}

func copyScript(remote string, mode os.FileMode) string {
	dst, tmp := utils.ShellQuote(remote), utils.ShellQuote(remote+".gavel-tmp")
	return fmt.Sprintf("mkdir -p %s && cat > %s && chmod %04o %s && mv -f %s %s",
		utils.ShellQuote(path.Dir(remote)), tmp, mode.Perm(), tmp, tmp, dst)
}
