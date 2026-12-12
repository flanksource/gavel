package target

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Syncer moves the workspace to a target and its outputs back.
type Syncer interface {
	// Name is "rsync" or "git".
	Name() string
	Up(ctx context.Context, up SyncUp) error
	Down(ctx context.Context, down SyncDown) error
	// CopyFile writes one local file to an absolute remote path with mode.
	CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error
}

// SyncUp mirrors LocalRoot into RemoteRoot.
type SyncUp struct {
	LocalRoot, RemoteRoot string
	// Exclude are extra rsync excludes, on top of .gitignore filtering.
	Exclude []string
}

// SyncDown copies Paths, relative to RemoteRoot, into LocalRoot. Paths are
// plain paths or doublestar globs, expanded on the target by its gavel
// binary at Gavel (GlobCommand).
type SyncDown struct {
	RemoteRoot, LocalRoot string
	Paths                 []string
	Gavel                 string
}

// Transport is how a syncer reaches its target.
type Transport struct {
	Target string
	// Exec runs commands in the target.
	Exec Execer
	// RSH is the local argv rsync and git run as their remote shell; the
	// target name and the remote command follow it.
	RSH []string
	// Root is the target's work dir; the git syncer keeps its bare repository
	// at <Root>/repo.git.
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
}

// SelectSyncer picks the syncer for a target. auto prefers rsync when both
// ends have it, then git when the target has git and the workspace is a git
// repository. An explicit mode the capabilities cannot satisfy fails; it
// never falls back to the other syncer.
func SelectSyncer(req SyncRequest) (Syncer, error) {
	target := req.Transport.Target
	switch req.Mode {
	case verify.SyncRsync:
		if missing := missingRsync(req); missing != "" {
			return nil, fmt.Errorf("remote target %s: sync.mode rsync needs rsync on %s", target, missing)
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
		return nil, fmt.Errorf("remote target %s cannot sync: rsync is missing on %s and git sync needs %s; install rsync or git in the image or set sync.mode",
			target, missingRsync(req), strings.Join(missingGit(req), " and "))
	}
	return nil, fmt.Errorf("remote target %s: sync.mode %q: want auto, git or rsync", target, req.Mode)
}

func gitSyncerFor(req SyncRequest) (Syncer, error) {
	if missing := missingGit(req); len(missing) > 0 {
		return nil, fmt.Errorf("remote target %s: git sync needs %s", req.Transport.Target, strings.Join(missing, " and "))
	}
	if len(req.Down) > 0 && !req.Remote.HasTar {
		return nil, fmt.Errorf("remote target %s: git sync copies sync.down %v back with tar, which the target lacks; install tar or set sync.down to []", req.Transport.Target, req.Down)
	}
	return gitSyncer{req.Transport}, nil
}

// missingRsync names the ends without rsync, "" when both have it.
func missingRsync(req SyncRequest) string {
	switch {
	case !req.Local.HasRsync && !req.Remote.HasRsync:
		return "the host and the target"
	case !req.Local.HasRsync:
		return "the host"
	case !req.Remote.HasRsync:
		return "the target"
	}
	return ""
}

// missingGit lists what git sync lacks.
func missingGit(req SyncRequest) []string {
	var missing []string
	if !req.Remote.HasGit {
		missing = append(missing, "git on the target")
	}
	if !req.Local.HasGit {
		missing = append(missing, "git on the host")
	}
	if !req.IsGitRepo {
		missing = append(missing, "a workspace that is a git repository root")
	}
	return missing
}

// streamCopy writes local to the absolute remote path through Exec stdin:
// into a temporary file beside it, chmod, then rename, so a reader never sees
// a partial file.
func streamCopy(ctx context.Context, t Transport, local, remote string, mode os.FileMode) error {
	if !path.IsAbs(remote) {
		return fmt.Errorf("remote target %s: copy to %q: want an absolute path", t.Target, remote)
	}
	file, err := os.Open(local)
	if err != nil {
		return fmt.Errorf("remote target %s: copy %s: %w", t.Target, local, err)
	}
	defer file.Close()
	if _, err := runScript(ctx, t.Exec, copyScript(remote, mode), file); err != nil {
		return fmt.Errorf("remote target %s: copy %s to %s: %w", t.Target, local, remote, err)
	}
	return nil
}

func copyScript(remote string, mode os.FileMode) string {
	dst, tmp := utils.ShellQuote(remote), utils.ShellQuote(remote+".gavel-tmp")
	return fmt.Sprintf("mkdir -p %s && cat > %s && chmod %04o %s && mv -f %s %s",
		utils.ShellQuote(path.Dir(remote)), tmp, mode.Perm(), tmp, tmp, dst)
}
