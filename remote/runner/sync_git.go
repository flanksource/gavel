package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/utils"
)

// gitSyncer pushes a snapshot commit of the working tree to the origin's
// shared bare repository on the runner and checks it out into a worktree of
// it; outputs come back as a tar stream, since git cannot carry them.
type gitSyncer struct{ t Transport }

func (gitSyncer) Name() string { return "git" }

// extArg escapes one argv element of a git ext:: command: '%' and ' ' are
// its metacharacters.
func extArg(arg string) string {
	return strings.NewReplacer("%", "%%", " ", "% ").Replace(arg)
}

// gitPushArgs push sha to ref in the runner's bare repository over ext::,
// with the rsh running git-receive-pack (%S) in the runner.
func gitPushArgs(t Transport, localRoot, repo, sha, ref string) []string {
	ext := make([]string, 0, len(t.RSH)+3)
	for _, arg := range t.RSH {
		ext = append(ext, extArg(arg))
	}
	ext = append(ext, extArg(t.Runner), "%S", extArg(utils.ShellQuote(repo)))
	return []string{"-C", localRoot, "-c", "protocol.ext.allow=always", "push", "-q", "--force",
		"ext::" + strings.Join(ext, " "), sha + ":" + ref}
}

// gitInitScript creates the bare repository the first push needs.
func gitInitScript(repo string) string {
	r := utils.ShellQuote(repo)
	return "test -d " + r + " || git init -q --bare " + r
}

// repoLockWaitSeconds bounds how long a script waits for another process's
// hold on a bare repository's lock.
const repoLockWaitSeconds = 300

// repoLockFunctions are the POSIX sh functions every script that changes a
// bare repository's worktrees runs under. lock_repo serializes them per bare
// repository with each other and with the leases of the runner's gavel, by the
// lock file those take (serve.WorktreeLock); it needs flock, and polls because
// busybox's has no -w. clear_stale_index_locks removes the index.lock files a
// killed git left in the bare repository or its worktrees' records, once older
// than 30s. The signal traps turn a hang-up or kill into an exit, so the EXIT
// trap runs.
var repoLockFunctions = fmt.Sprintf(`lock_repo() {
  command -v flock >/dev/null 2>&1 || {
    echo "gavel: git sync needs flock on the runner, to stay clear of running jobs: install util-linux in the image or set sync.mode to rsync" >&2
    exit 1
  }
  exec 9>"$1/%[2]s"
  gavel_waited=0
  until flock -n 9; do
    if [ "$gavel_waited" -ge %[1]d ]; then
      echo "gavel: timed out after %[1]ds waiting for $1/%[2]s" >&2
      exit 1
    fi
    sleep 1
    gavel_waited=$((gavel_waited + 1))
  done
}
clear_stale_index_locks() {
  gavel_now=$(date +%%s)
  find "$1" -maxdepth 3 -name index.lock | while IFS= read -r gavel_l; do
    gavel_m=$(stat -c %%Y "$gavel_l" 2>/dev/null || stat -f %%m "$gavel_l")
    if [ $((gavel_now - gavel_m)) -gt 30 ]; then
      echo "gavel: removing the stale $gavel_l" >&2
      rm -f -- "$gavel_l"
    fi
  done
}
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM`, repoLockWaitSeconds, serve.WorktreeLock)

// lockedRepoScript runs body holding the bare repo's lock, once its stale
// index locks are cleared; a repo that does not exist yet is not locked.
// onExit runs in the EXIT trap whatever body's outcome, and its failure fails
// a script body did not; the lock goes with the process, after it.
func lockedRepoScript(repo, onExit string, body ...string) string {
	r := utils.ShellQuote(repo)
	return strings.Join(append([]string{
		"set -e",
		repoLockFunctions,
		"gavel_exit() {",
		"  gavel_status=$?",
		"  " + onExit + " || [ \"$gavel_status\" -ne 0 ] || gavel_status=1",
		"  exit \"$gavel_status\"",
		"}",
		"trap gavel_exit EXIT",
		"if [ -d " + r + " ]; then lock_repo " + r + "; clear_stale_index_locks " + r + "; fi",
	}, body...), "\n")
}

// gitWorktreeSyncScript checks sha out into the worktree src of the bare
// repo, removing untracked files but keeping ignored ones (as rsync's
// .gitignore filter does). The first sync replaces whatever src held (an
// rsync mirror, files an exec wrote) with a new worktree. ref is dropped on
// any outcome, so a failed checkout strands no offload ref.
func gitWorktreeSyncScript(repo, src, sha, ref string) string {
	r, s, c := utils.ShellQuote(repo), utils.ShellQuote(src), utils.ShellQuote(sha)
	return lockedRepoScript(repo, "git -C "+r+" update-ref -d "+utils.ShellQuote(ref),
		"if [ -e "+s+"/.git ]; then",
		"git -C "+s+" checkout -q --detach -f "+c,
		"git -C "+s+" clean -fdq",
		"else",
		"rm -rf -- "+s,
		"mkdir -p "+utils.ShellQuote(path.Dir(src)),
		"git -C "+r+" worktree prune",
		"git -C "+r+" worktree add -q --detach "+s+" "+c,
		"fi",
	)
}

// gitRemoveWorktreeScript removes the workspace directory dir whose
// src may be a worktree of the bare repo, then prunes the repo's worktrees.
func gitRemoveWorktreeScript(repo, dir string) string {
	r, d, s := utils.ShellQuote(repo), utils.ShellQuote(dir), utils.ShellQuote(path.Join(dir, "src"))
	return lockedRepoScript(repo, ":",
		"test -d "+d+" || { echo 'no such workspace: '"+d+" >&2; exit 1; }",
		"if [ -e "+s+"/.git ]; then git -C "+r+" worktree remove --force "+s+"; fi",
		"rm -rf -- "+d,
		"if [ -d "+r+" ]; then git -C "+r+" worktree prune; fi",
	)
}

// snapshotWithTree is localRoot's snapshot commit and its tree, which names
// the snapshot's content whatever commit it builds on.
func snapshotWithTree(ctx context.Context, localRoot string) (remote.WorkingTreeSnapshot, string, error) {
	snapshot, err := remote.SnapshotCommit(ctx, localRoot)
	if err != nil {
		return snapshot, "", err
	}
	tree, err := exec.CommandContext(ctx, "git", "-C", localRoot, "rev-parse", snapshot.SHA+"^{tree}").Output()
	if err != nil {
		return snapshot, "", fmt.Errorf("tree of snapshot %s: %w", snapshot.SHA, err)
	}
	return snapshot, strings.TrimSpace(string(tree)), nil
}

// snapshot is the snapshot a git syncer pushes, which SyncUp's caller takes.
func (up SyncUp) snapshot(runner string) (remote.WorkingTreeSnapshot, error) {
	if up.Snapshot == nil {
		return remote.WorkingTreeSnapshot{}, fmt.Errorf("remote runner %s: a git sync of %s needs its snapshot commit", runner, up.LocalRoot)
	}
	return *up.Snapshot, nil
}

// push pushes localRoot's snapshot into repo's shared bare repository.
func (s gitSyncer) push(ctx context.Context, localRoot, repo string, snapshot remote.WorkingTreeSnapshot) (pushedSnapshot, error) {
	ref, err := newOffloadRef(snapshot.SHA)
	if err != nil {
		return pushedSnapshot{}, err
	}
	bare := repoPath(s.t.Root, repo)
	if _, err := runScript(ctx, s.t.Exec, gitInitScript(bare), nil); err != nil {
		return pushedSnapshot{}, fmt.Errorf("remote runner %s: init %s: %w", s.t.Runner, bare, err)
	}
	cmd := exec.CommandContext(ctx, "git", gitPushArgs(s.t, localRoot, bare, snapshot.SHA, ref)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return pushedSnapshot{}, fmt.Errorf("remote runner %s: git push %s: %w: %s", s.t.Runner, snapshot.SHA, err, strings.TrimSpace(stderr.String()))
	}
	return pushedSnapshot{ref: ref, sha: snapshot.SHA, base: snapshot.Base}, nil
}

func (s gitSyncer) Up(ctx context.Context, up SyncUp) error {
	snapshot, err := up.snapshot(s.t.Runner)
	if err != nil {
		return err
	}
	pushed, err := s.push(ctx, up.LocalRoot, up.Key.Repo, snapshot)
	if err != nil {
		return err
	}
	if _, err := runScript(ctx, s.t.Exec, gitWorktreeSyncScript(repoPath(s.t.Root, up.Key.Repo), up.RemoteRoot, pushed.sha, pushed.ref), nil); err != nil {
		return fmt.Errorf("remote runner %s: check out %s: %w", s.t.Runner, pushed.sha, err)
	}
	return nil
}

func (s gitSyncer) Down(ctx context.Context, down SyncDown) error {
	return tarDown(ctx, s.t, down)
}

func (s gitSyncer) RemoveAll(ctx context.Context, remote string) error {
	return shellRemoveAll(ctx, s.t, remote)
}

func (s gitSyncer) CopyFile(ctx context.Context, local, remote string, mode os.FileMode) error {
	return streamCopy(ctx, s.t, local, remote, mode)
}
