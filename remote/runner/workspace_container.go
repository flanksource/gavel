package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/utils"
)

// A docker or kubernetes runner keeps the layout of an ssh runner's server
// under its work dir (Transport.Root):
//
//	<root>/repos/<repo>.git                     shared bare repository (git syncer)
//	<root>/workspaces/<repo dir>/<name>/src     stable workspace, one per origin and branch
//	<root>/jobs/<repo dir>/<id>/src             one per offload job, removed when it ends
//
// <repo dir> is serve.WorkspaceRepoDir: always two segments, so a one-segment
// repository's workspace never collides with an <owner>/<repo>'s.
func repoPath(root, repo string) string { return path.Join(root, "repos", repo+".git") }

func workspaceDir(root string, key WorkspaceKey) string {
	return path.Join(root, "workspaces", serve.WorkspaceRepoDir(key.Repo), key.Name)
}

func jobDir(root, repo, id string) string {
	return path.Join(root, "jobs", serve.WorkspaceRepoDir(repo), id)
}

// containerJobWorkspace adds a job worktree at req.Ref, already pushed into
// the repository's bare repository, and returns its src with the release
// that removes it.
func containerJobWorkspace(ctx context.Context, t Transport, req WorkspaceRequest) (string, func(context.Context) error, error) {
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return "", nil, fmt.Errorf("remote runner %s: job id: %w", t.Runner, err)
	}
	bare, dir := repoPath(t.Root, req.Key.Repo), jobDir(t.Root, req.Key.Repo, hex.EncodeToString(id))
	src := path.Join(dir, "src")
	if _, err := runScript(ctx, t.Exec, gitJobScript(bare, src, req.Ref), nil); err != nil {
		return "", nil, fmt.Errorf("remote runner %s: add job workspace %s: %w", t.Runner, src, err)
	}
	linked := make([]string, 0, len(req.Links))
	for _, l := range req.Links {
		linked = append(linked, repoPath(t.Root, l.Link.Repo))
	}
	release := func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), workspaceReleaseTimeout)
		defer cancel()
		if _, err := runScript(ctx, t.Exec, gitRemoveWorktreeScript(bare, dir, linked), nil); err != nil {
			return fmt.Errorf("remote runner %s: release job workspace %s: %w", t.Runner, dir, err)
		}
		return nil
	}
	if err := addJobLinks(ctx, t, src, req); err != nil {
		return "", nil, errors.Join(err, release(ctx))
	}
	return src, release, nil
}

// addJobLinks adds a detached worktree of each link's bare repository beside
// the job's src, at its pushed ref, which is dropped on any outcome, then
// links req.Alias to src.
func addJobLinks(ctx context.Context, t Transport, src string, req WorkspaceRequest) error {
	if len(req.Links) == 0 {
		return nil
	}
	if req.Alias == "" {
		return fmt.Errorf("remote runner %s: a job workspace with linked checkouts needs the main checkout's name", t.Runner)
	}
	for _, l := range req.Links {
		dir := path.Join(src, l.Link.Path)
		if _, err := runScript(ctx, t.Exec, gitJobScript(repoPath(t.Root, l.Link.Repo), dir, l.Ref), nil); err != nil {
			return fmt.Errorf("remote runner %s: add linked checkout %s at %s: %w", t.Runner, l.Link, dir, err)
		}
	}
	if _, err := runScript(ctx, t.Exec, mainAliasScript(path.Dir(src), req.Alias), nil); err != nil {
		return fmt.Errorf("remote runner %s: link the main checkout beside its linked checkouts: %w", t.Runner, err)
	}
	return nil
}

// containerJobLifetime is how long a container runner keeps a job workspace
// no release removed (the host died mid-job), as an ssh runner's server does.
const containerJobLifetime = 48 * time.Hour

// containerSweepScript removes every job workspace under root not modified
// for lifetime, printing each, and prunes its repository's worktree records,
// both under the repository's lock. Once it removed any, it prunes every
// bare repository's records, each under its lock: a job workspace also held
// worktrees of its linked checkouts' repositories.
func containerSweepScript(root string, lifetime time.Duration) string {
	repos := utils.ShellQuote(path.Join(root, "repos"))
	return lockedRepoScript("", ":",
		"cd "+utils.ShellQuote(path.Join(root, "jobs"))+" 2>/dev/null || exit 0",
		"gavel_swept=",
		fmt.Sprintf("for d in $(find . -mindepth 3 -maxdepth 3 -type d -mmin +%d); do", int(lifetime.Minutes())),
		`d=${d#./}; gavel_owner=${d%%/*}; gavel_rest=${d#*/}; gavel_repo=${gavel_rest%%/*}`,
		`if [ "$gavel_owner" = `+utils.ShellQuote(serve.NoOwnerDir)+` ]; then gavel_bare=`+repos+`/"$gavel_repo".git; else gavel_bare=`+repos+`/"$gavel_owner/$gavel_repo".git; fi`,
		`if [ -d "$gavel_bare" ]; then lock_repo "$gavel_bare"; fi`,
		`rm -rf -- "$d"`,
		`echo "$d"`,
		`gavel_swept=1`,
		`if [ -d "$gavel_bare" ]; then git -C "$gavel_bare" worktree prune; unlock_repo; fi`,
		"done",
		`if [ -n "$gavel_swept" ] && [ -d `+repos+` ]; then`,
		`for gavel_bare in $(find `+repos+` -mindepth 1 -maxdepth 2 -type d -name '*.git' -prune); do`,
		`lock_repo "$gavel_bare"; git -C "$gavel_bare" worktree prune; unlock_repo`,
		"done",
		"fi",
	)
}

// sweepContainerJobs removes the runner's job workspaces older than
// containerJobLifetime. It is upkeep before a job, so a failure is logged as
// a warning rather than failing the job.
func sweepContainerJobs(ctx context.Context, t Transport) {
	out, err := runScript(ctx, t.Exec, containerSweepScript(t.Root, containerJobLifetime), nil)
	if err != nil {
		logger.Warnf("remote runner %s: sweep job workspaces unused for %s: %v", t.Runner, containerJobLifetime, err)
		return
	}
	for line := range strings.Lines(out) {
		logger.Infof("remote runner %s: removed job workspace %s, unused for %s", t.Runner, strings.TrimSpace(line), containerJobLifetime)
	}
}

// containerWorkspacesScript prints "<repo dir>/<name>\t<synced>" for every
// stable workspace under root; synced is 1 once its src holds files.
func containerWorkspacesScript(root string) string {
	return "cd " + utils.ShellQuote(path.Join(root, "workspaces")) + " 2>/dev/null || exit 0\n" +
		`find . -mindepth 4 -maxdepth 4 -type d -name src | while read -r d; do
if [ -n "$(ls -A "$d")" ]; then s=1; else s=0; fi
printf '%s\t%s\n' "$(dirname "${d#./}")" "$s"
done`
}

// listContainerWorkspaces lists the stable workspaces under t.Root, of repo
// alone when set. A container runner keeps no use times or locks.
func listContainerWorkspaces(ctx context.Context, t Transport, repo string) ([]WorkspaceInfo, error) {
	out, err := runScript(ctx, t.Exec, containerWorkspacesScript(t.Root), nil)
	if err != nil {
		return nil, fmt.Errorf("remote runner %s: list workspaces: %w", t.Runner, err)
	}
	return parseContainerWorkspaces(t.Root, out, repo)
}

func parseContainerWorkspaces(root, out, repo string) ([]WorkspaceInfo, error) {
	var infos []WorkspaceInfo
	for line := range strings.Lines(out) {
		rel, synced, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		segments := strings.Split(rel, "/")
		if !ok || len(segments) != 3 {
			return nil, fmt.Errorf("unexpected workspace listing line %q", line)
		}
		key := WorkspaceKey{Repo: path.Join(segments[0], segments[1]), Name: segments[2]}
		if serve.WorkspaceRepoDir(segments[1]) == path.Join(segments[0], segments[1]) {
			key.Repo = segments[1]
		}
		if repo != "" && key.Repo != repo {
			continue
		}
		infos = append(infos, WorkspaceInfo{Repo: key.Repo, Name: key.Name, Path: path.Join(workspaceDir(root, key), "src"), Synced: synced == "1"})
	}
	return infos, nil
}
