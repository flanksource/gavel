package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"path"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/utils"
)

// A docker or kubernetes runner keeps the layout of an ssh runner's server
// under its work dir (Transport.Root):
//
//	<root>/repos/<repo>.git                     shared bare repository (git syncer)
//	<root>/workspaces/<repo dir>/<name>/src     stable workspace, one per origin and branch
//	<root>/jobs/<repo dir>/pool-<n>/src         leased to one offload job at a time, reused by the next
//	<root>/locks/                               the locks of the leases and of the commands running in them
//
// <repo dir> is serve.WorkspaceRepoDir: always two segments, so a one-segment
// repository's workspace never collides with an <owner>/<repo>'s.
func repoPath(root, repo string) string { return path.Join(root, "repos", repo+".git") }

func workspaceDir(root string, key WorkspaceKey) string {
	return path.Join(root, "workspaces", serve.WorkspaceRepoDir(key.Repo), key.Name)
}

// containerGavel runs the `gavel __workspace` of a container runner, which has
// no gavel server: it gives the command the directories a server would.
type containerGavel struct {
	t     Transport
	gavel string
}

func (c containerGavel) request(args ...string) runnerapi.ExecRequest {
	return runnerapi.ExecRequest{
		Argv: append([]string{c.gavel, serve.WorkspaceCommand}, args...),
		Env:  map[string]string{serve.RepoDirEnv: path.Join(c.t.Root, "repos"), serve.WorkRootEnv: c.t.Root},
	}
}

// job checks req.Ref, already pushed into the repository's bare repository,
// out into a worktree leased to this job, and returns its src with the lease
// that holds it. The ref's base is not retained: nothing on a container
// runner would expire it.
func (c containerGavel) job(ctx context.Context, req WorkspaceRequest) (string, *workspaceLease, error) {
	return leaseWorkspace(ctx, c.t.Exec, c.t.Runner, c.request("lease", req.Key.Repo, req.Ref))
}

// sweep removes the leased worktrees no job has used for a while, as an ssh
// runner's server does. It is upkeep before a job, so a failure is logged as
// a warning rather than failing the job.
func (c containerGavel) sweep(ctx context.Context) {
	var stderr bytes.Buffer
	req := c.request("gc")
	req.Stdout, req.Stderr = io.Discard, &stderr
	if code, err := c.t.Exec.Exec(ctx, req); err != nil || code != 0 {
		logger.Warnf("remote runner %s: sweep unused job workspaces: exited %d: %v %s", c.t.Runner, code, err, strings.TrimSpace(stderr.String()))
	}
}

// heldDriver runs every command holding src's worktree, as gavel-exec does on
// an ssh runner: once a client is gone its lease ends at once, but the
// worktree is not free until its commands have ended too.
type heldDriver struct {
	Driver
	gavel containerGavel
	src   string
}

func (d heldDriver) Exec(ctx context.Context, req runnerapi.ExecRequest) (int, error) {
	held := d.gavel.request(append([]string{"hold", d.src}, req.Argv...)...)
	env := maps.Clone(req.Env)
	if env == nil {
		env = map[string]string{}
	}
	maps.Copy(env, held.Env)
	req.Argv, req.Env = held.Argv, env
	return d.Driver.Exec(ctx, req)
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
