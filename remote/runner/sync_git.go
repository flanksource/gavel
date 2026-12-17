package runner

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runnerapi"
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
	return []string{"-C", localRoot, "-c", "protocol.ext.allow=always", "push", "--progress", "--force",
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
// repository across processes in the runner: flock on <bare>.gavel-lock
// when the runner's flock takes a timeout (-w; BusyBox's does not), else the
// lock directory <bare>.gavel-lock.d.
// clear_stale_index_locks removes the index.lock files a killed git left in
// the bare repository or its worktrees' records, once older than 30s. The
// signal traps turn a hang-up or kill into an exit, so the EXIT trap runs.
var repoLockFunctions = fmt.Sprintf(`gavel_lockdir=
lock_repo() {
  if command -v flock >/dev/null 2>&1 && case "$(flock --help 2>&1)" in *-w*) true;; *) false;; esac; then
    exec 9>"$1.gavel-lock"
    flock -w %[1]d 9 || { echo "gavel: timed out after %[1]ds waiting for $1.gavel-lock" >&2; exit 1; }
    return 0
  fi
  gavel_waited=0
  until mkdir "$1.gavel-lock.d" 2>/dev/null; do
    if [ "$gavel_waited" -ge %[1]d ]; then
      echo "gavel: timed out after %[1]ds waiting for $1.gavel-lock.d; remove it if no gavel sync or job is running" >&2
      exit 1
    fi
    sleep 1
    gavel_waited=$((gavel_waited + 1))
  done
  gavel_lockdir="$1.gavel-lock.d"
}
unlock_repo() {
  if [ -n "$gavel_lockdir" ]; then rmdir "$gavel_lockdir"; gavel_lockdir=; else exec 9>&-; fi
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
trap 'exit 143' TERM`, repoLockWaitSeconds)

// lockedRepoScript runs body holding the bare repo's lock, once its stale
// index locks are cleared; a repo that does not exist yet, or "", is not
// locked (body locks itself with lock_repo). onExit runs in the EXIT trap
// whatever body's outcome, and its failure fails a script body did not; the
// lock is released after it.
func lockedRepoScript(repo, onExit string, body ...string) string {
	r := utils.ShellQuote(repo)
	lock := "if [ -d " + r + " ]; then lock_repo " + r + "; clear_stale_index_locks " + r + "; fi"
	if repo == "" {
		lock = ":"
	}
	return strings.Join(append([]string{
		"set -e",
		repoLockFunctions,
		"gavel_exit() {",
		"  gavel_status=$?",
		"  " + onExit + " || [ \"$gavel_status\" -ne 0 ] || gavel_status=1",
		"  if [ -n \"$gavel_lockdir\" ]; then rmdir \"$gavel_lockdir\" || gavel_status=1; fi",
		"  exit \"$gavel_status\"",
		"}",
		"trap gavel_exit EXIT",
		lock,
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

// gitJobScript adds the job worktree src of the bare repo at ref; ref is
// dropped on any outcome.
func gitJobScript(repo, src, ref string) string {
	r, q := utils.ShellQuote(repo), utils.ShellQuote(ref)
	return lockedRepoScript(repo, "git -C "+r+" update-ref -d "+q,
		"mkdir -p "+utils.ShellQuote(path.Dir(src)),
		"git -C "+r+" worktree add -q --detach "+utils.ShellQuote(src)+" "+q,
	)
}

// gitRemoveWorktreeScript removes the workspace or job directory dir whose
// src may be a worktree of the bare repo, then prunes the repo's worktrees
// and, each under its own lock, those of the linked bare repos whose
// worktrees dir held beside src.
func gitRemoveWorktreeScript(repo, dir string, linked []string) string {
	r, d, s := utils.ShellQuote(repo), utils.ShellQuote(dir), utils.ShellQuote(path.Join(dir, "src"))
	body := []string{
		"test -d " + d + " || { echo 'no such workspace: '" + d + " >&2; exit 1; }",
		"if [ -e " + s + "/.git ]; then git -C " + r + " worktree remove --force " + s + "; fi",
		"rm -rf -- " + d,
		"if [ -d " + r + " ]; then git -C " + r + " worktree prune; fi",
	}
	if len(linked) > 0 {
		body = append(body, "unlock_repo")
	}
	for _, bare := range linked {
		b := utils.ShellQuote(bare)
		body = append(body, "if [ -d "+b+" ]; then lock_repo "+b+"; git -C "+b+" worktree prune; unlock_repo; fi")
	}
	return lockedRepoScript(repo, ":", body...)
}

// snapshotWithTree is opts.GitRoot's snapshot commit and its tree, which
// names the snapshot's content whatever commit it builds on.
func snapshotWithTree(ctx context.Context, opts remote.SnapshotOptions) (remote.WorkingTreeSnapshot, string, error) {
	snapshot, err := remote.SnapshotCommit(ctx, opts)
	if err != nil {
		return snapshot, "", err
	}
	tree, err := exec.CommandContext(ctx, "git", "-C", opts.GitRoot, "rev-parse", snapshot.SHA+"^{tree}").Output()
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

// push pushes req's snapshot into its repository's shared bare repository.
// req.Store needs nothing here: the bare repository runs no push hook, and
// offers no push options to carry it.
func (s gitSyncer) push(ctx context.Context, req pushRequest) (pushedSnapshot, error) {
	ref, err := newOffloadRef(req.Snapshot.SHA)
	if err != nil {
		return pushedSnapshot{}, err
	}
	bare := repoPath(s.t.Root, req.Repo)
	if _, err := runScript(ctx, s.t.Exec, gitInitScript(bare), nil); err != nil {
		return pushedSnapshot{}, fmt.Errorf("remote runner %s: init %s: %w", s.t.Runner, bare, err)
	}
	cmd := exec.CommandContext(ctx, "git", gitPushArgs(s.t, req.LocalRoot, bare, req.Snapshot.SHA, ref)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	if err := runGitPush(ctx, req.Repo, nil, func(out io.Writer) error {
		cmd.Stdout, cmd.Stderr = out, out
		runnerapi.ToolOutputFrom(ctx).Tee(cmd)
		return cmd.Run()
	}); err != nil {
		return pushedSnapshot{}, fmt.Errorf("remote runner %s: git push %s: %w", s.t.Runner, req.Snapshot.SHA, err)
	}
	return pushedSnapshot{ref: ref, sha: req.Snapshot.SHA, base: req.Snapshot.Base}, nil
}

func (s gitSyncer) Up(ctx context.Context, up SyncUp) error {
	snapshot, err := up.snapshot(s.t.Runner)
	if err != nil {
		return err
	}
	pushed, err := s.push(ctx, pushRequest{LocalRoot: up.LocalRoot, Repo: up.Key.Repo, Snapshot: snapshot})
	if err != nil {
		return err
	}
	if err := s.checkout(ctx, up.Key.Repo, up.RemoteRoot, pushed.sha, pushed.ref); err != nil {
		return err
	}
	links, err := pushLinks(ctx, s, up.LinkSnapshots)
	if err != nil || len(links) == 0 {
		return err
	}
	for _, l := range links {
		if err := s.checkout(ctx, l.Link.Repo, path.Join(up.RemoteRoot, l.Link.Path), l.Link.SHA, l.Ref); err != nil {
			return fmt.Errorf("linked checkout %s: %w", l.Link.Path, err)
		}
	}
	if _, err := runScript(ctx, s.t.Exec, mainAliasScript(path.Dir(up.RemoteRoot), filepath.Base(up.LocalRoot)), nil); err != nil {
		return fmt.Errorf("remote runner %s: link the main checkout beside its linked checkouts: %w", s.t.Runner, err)
	}
	return nil
}

// checkout syncs src, a worktree of repo's bare repository, to sha.
func (s gitSyncer) checkout(ctx context.Context, repo, src, sha, ref string) error {
	if _, err := runScript(ctx, s.t.Exec, gitWorktreeSyncScript(repoPath(s.t.Root, repo), src, sha, ref), nil); err != nil {
		return fmt.Errorf("remote runner %s: check out %s: %w", s.t.Runner, sha, err)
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
