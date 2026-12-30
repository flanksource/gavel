package serve

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
)

// A workspace is a git worktree of a repository's shared bare repo,
// <RepoDir>/<repo>.git, checked out at <dir>/src:
//
//	<WorkRoot>/workspaces/<repo-dir>/<name>/  stable, one per origin and branch
//	<WorkRoot>/jobs/<repo-dir>/pool-<n>/      leased to one offload job at a time, reused by the next
//	<WorkRoot>/jobs/<repo-dir>/<job-id>/      one per offload job of a client that takes no leases
//
// where <repo-dir> is WorkspaceRepoDir(repo), always two segments.
//
// Its marker records the repository and its mtime the last use; its locks
// (workspace_lock.go) live under <WorkRoot>/locks/. A pool worktree's directory
// also holds the client it is leased to (clientMarker) and what the jobs of its
// lease have prepared (prepare.LeaseDirName).
const (
	workspacesDir   = "workspaces"
	jobsDir         = "jobs"
	workspaceMarker = ".gavel-workspace"
)

var (
	// WorkspaceNamePattern is a stable workspace's name; clients key with it.
	WorkspaceNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,99}$`)
	jobIDPattern         = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
)

// workspaces is a server's workspace layout. wait bounds how long sync waits
// for another sync and release for running gavel-exec children.
type workspaces struct {
	repoDir, workRoot string
	wait              time.Duration
}

// workspacesFromEnv is the layout a gavel-exec child gets from its server.
func workspacesFromEnv() (workspaces, error) {
	w := workspaces{repoDir: os.Getenv(RepoDirEnv), workRoot: os.Getenv(WorkRootEnv), wait: job.ChildStopGrace}
	if w.repoDir == "" || w.workRoot == "" {
		return w, fmt.Errorf("gavel %s needs the server's repository and work directories (%s, %s): run it through gavel ssh serve's %s", WorkspaceCommand, RepoDirEnv, WorkRootEnv, remote.ExecCommand)
	}
	return w, nil
}

// NoOwnerDir is the owner directory of a repository path without an owner,
// so no repository may have it as its owner.
const NoOwnerDir = "_"

// WorkspaceRepoDir is the slash-separated directory, relative to the
// workspaces or jobs root, that holds a clean repository path's workspaces:
// <owner>/<repo> as is, and <repo> as _/<repo>. Every repository's
// workspaces sit at the same depth, so no workspace nests inside another
// repository's directory.
func WorkspaceRepoDir(repo string) string {
	if strings.Contains(repo, "/") {
		return repo
	}
	return NoOwnerDir + "/" + repo
}

// checkedRepo is the clean repository path of repo. The owner _ is refused:
// its directory holds the repositories without an owner. So is an uppercase
// letter: two paths differing only in case would share a workspace on a
// case-insensitive filesystem.
func checkedRepo(repo string) (string, error) {
	repo, err := cleanRepoPath(repo)
	if err != nil {
		return "", err
	}
	if repo != strings.ToLower(repo) {
		return "", fmt.Errorf("repository path %q has uppercase letters: lowercase it (%q)", repo, strings.ToLower(repo))
	}
	if owner, _, ok := strings.Cut(repo, "/"); ok && owner == NoOwnerDir {
		return "", fmt.Errorf("repository path %q: the owner %q is reserved for repositories without an owner", repo, NoOwnerDir)
	}
	return repo, nil
}

func (w workspaces) workspaceDir(repo, name string) string {
	return filepath.Join(w.workRoot, workspacesDir, filepath.FromSlash(WorkspaceRepoDir(repo)), name)
}

func (w workspaces) jobDir(repo, id string) string {
	return filepath.Join(w.workRoot, jobsDir, filepath.FromSlash(WorkspaceRepoDir(repo)), id)
}

func (w workspaces) bareRepo(repo string) string {
	return filepath.Join(w.repoDir, repo+".git")
}

// markWorkspace creates dir for repo and marks it used at now. A directory
// another repository holds is refused.
func markWorkspace(dir, repo string, now time.Time) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create workspace %s: %w", filepath.Base(dir), err)
	}
	marker := filepath.Join(dir, workspaceMarker)
	held, err := os.ReadFile(marker)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := os.WriteFile(marker, []byte(repo), 0o600); err != nil {
			return fmt.Errorf("mark workspace %s: %w", filepath.Base(dir), err)
		}
	case err != nil:
		return fmt.Errorf("read workspace %s: %w", filepath.Base(dir), err)
	case string(held) != repo:
		return fmt.Errorf("workspace %s belongs to repository %q, not %q", filepath.Base(dir), held, repo)
	}
	return os.Chtimes(marker, now, now)
}

// workspaceRepo is the repository dir's marker records; ok is false when dir
// is no workspace.
func workspaceRepo(dir string) (repo string, ok bool) {
	marker := filepath.Join(dir, workspaceMarker)
	if info, err := os.Lstat(marker); err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	data, err := os.ReadFile(marker)
	return string(data), err == nil
}

// readMarker is the repository dir's marker records and when dir was last
// used, to the second.
func readMarker(dir string) (repo string, used time.Time, err error) {
	marker := filepath.Join(dir, workspaceMarker)
	info, err := os.Stat(marker)
	if err != nil {
		return "", time.Time{}, err
	}
	data, err := os.ReadFile(marker)
	return string(data), info.ModTime().UTC().Truncate(time.Second), err
}

// isWorktree reports whether src is a checked-out worktree.
func isWorktree(src string) bool {
	info, err := os.Lstat(filepath.Join(src, ".git"))
	return err == nil && info.Mode().IsRegular()
}

// resolveInWorkspace resolves p, following symlinks, and returns the
// workspace or job whose src holds it, with the resolved path.
func resolveInWorkspace(workRoot, p string) (dir, resolved string, err error) {
	notInside := fmt.Errorf("%s is not inside a workspace or job under %s", p, workRoot)
	root, err := filepath.EvalSymlinks(workRoot)
	if err != nil {
		return "", "", errors.Join(notInside, err)
	}
	if resolved, err = filepath.EvalSymlinks(p); errors.Is(err, fs.ErrNotExist) {
		return "", "", unsyncedWorkspace(root, p, errors.Join(notInside, err))
	}
	if err != nil {
		return "", "", errors.Join(notInside, err)
	}
	dir, ok := enclosingWorkspace(root, resolved)
	if src := filepath.Join(dir, "src"); !ok || resolved != src && !isWithin(src, resolved) {
		return "", "", notInside
	}
	return dir, resolved, nil
}

// unsyncedWorkspace explains a missing p: a workspace's src that was never
// synced, or notInside.
func unsyncedWorkspace(root, p string, notInside error) error {
	parent, err := filepath.EvalSymlinks(filepath.Dir(p))
	if err != nil || filepath.Base(p) != "src" {
		return notInside
	}
	if dir, ok := enclosingWorkspace(root, parent); ok && dir == parent {
		return fmt.Errorf("workspace %s is not synced: run gavel remote sync", filepath.Base(dir))
	}
	return notInside
}

// enclosingWorkspace is the nearest workspace or job directory at or above
// the resolved path under root: one whose marker names the repository its
// path does.
func enclosingWorkspace(root, resolved string) (string, bool) {
	for _, kind := range []struct {
		dir     string
		pattern *regexp.Regexp
	}{{workspacesDir, WorkspaceNamePattern}, {jobsDir, jobIDPattern}} {
		base := filepath.Join(root, kind.dir)
		for dir := resolved; isWithin(base, dir); dir = filepath.Dir(dir) {
			if _, ok := workspaceRepo(dir); ok {
				return dir, markedDir(base, dir, kind.pattern)
			}
		}
	}
	return "", false
}

// markedDir reports whether dir is a workspace or job under base: its name
// matches pattern and its marker names the repository its path does.
func markedDir(base, dir string, pattern *regexp.Regexp) bool {
	repo, ok := workspaceRepo(dir)
	rel, err := filepath.Rel(base, dir)
	return ok && err == nil && rel == filepath.Join(filepath.FromSlash(WorkspaceRepoDir(repo)), filepath.Base(dir)) && pattern.MatchString(filepath.Base(dir))
}

// markedDirs is every workspace or job under base (markedDir), or repo's
// when it is set. A missing base has none.
func markedDirs(base string, pattern *regexp.Regexp, repo string) ([]string, error) {
	var dirs []string
	var walk func(dir string, levels int) error
	walk = func(dir string, levels int) error {
		entries, err := os.ReadDir(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			path := filepath.Join(dir, entry.Name())
			switch {
			case !entry.IsDir():
			case markedDir(base, path, pattern):
				dirs = append(dirs, path)
			case levels > 1:
				if err := walk(path, levels-1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if repo != "" {
		return dirs, walk(filepath.Join(base, filepath.FromSlash(WorkspaceRepoDir(repo))), 1)
	}
	// <owner>/<repo>/<name>
	return dirs, walk(base, 3)
}

// isWithin reports whether path lies strictly below root.
func isWithin(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}
