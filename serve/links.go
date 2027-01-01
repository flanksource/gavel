package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
)

// A link (job.Link) is a linked checkout a source needs beside it. Its client
// pushes it to its own repository as an offload ref ending in -<sha[:12]>,
// with -o gavel.store=true, and the push or __workspace call that needs it
// names it; it lands at <root>/<path without ../>, beside <root>/src.

// linkedReposFile records, in a workspace or job directory, the repositories
// whose worktrees its links are, one per line, so removal can prune them.
const linkedReposFile = ".gavel-links"

// linkDir is where l lands for the source root/src.
func linkDir(root string, l job.Link) (string, error) {
	if err := l.Validate(); err != nil {
		return "", err
	}
	src := filepath.Join(root, "src")
	dir := filepath.Join(src, filepath.FromSlash(l.Path))
	reserved := filepath.Dir(dir) == root && slices.Contains([]string{workspaceMarker, linkedReposFile}, filepath.Base(dir))
	if !isWithin(root, dir) || dir == src || isWithin(src, dir) || reserved {
		return "", fmt.Errorf("link %s: %s escapes %s or overlaps its source", l, dir, root)
	}
	return dir, nil
}

// storeRef is the offload ref of bare that stores sha: named for sha's short
// form and pointing at it.
func storeRef(ctx context.Context, bare, sha string) (string, error) {
	out, err := offloadRepoGit(ctx, bare, "for-each-ref", "--format=%(objectname) %(refname)", remote.OffloadRefPrefix)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		if obj, ref, _ := strings.Cut(line, " "); obj == sha && strings.HasSuffix(ref, "-"+sha[:12]) {
			return ref, nil
		}
	}
	return "", fmt.Errorf("commit %s is not stored in %s: push it to a %s<id>-%s ref with -o %s=true first",
		sha, bare, remote.OffloadRefPrefix, sha[:12], remote.PushOptionStore)
}

// checkoutLinks checks each link out into dir, a workspace or job of repo,
// as a detached worktree of the link's repository, updating one already
// there in place, then links dir/<repo's name> to src for the links' own
// ../<repo> references.
func (w workspaces) checkoutLinks(ctx context.Context, repo, dir string, links []job.Link) error {
	if len(links) == 0 {
		return nil
	}
	if err := recordLinkedRepos(dir, links); err != nil {
		return err
	}
	for _, l := range links {
		if err := w.checkoutLink(ctx, dir, l); err != nil {
			return fmt.Errorf("link %s: %w", l, err)
		}
	}
	return linkSourceAsRepo(dir, filepath.Base(filepath.FromSlash(repo)), links)
}

// checkoutLink checks l out at its place in dir under its repository's
// worktree lock, consuming its store ref.
func (w workspaces) checkoutLink(ctx context.Context, dir string, l job.Link) error {
	target, err := linkDir(dir, l)
	if err != nil {
		return err
	}
	repo, err := checkedRepo(l.Repo)
	if err != nil {
		return err
	}
	bare := w.bareRepo(repo)
	unlock, err := lockWorktrees(ctx, bare)
	if err != nil {
		return err
	}
	defer unlock()
	ref, err := storeRef(ctx, bare, l.SHA)
	if err != nil {
		return err
	}
	if isWorktree(target) {
		err = syncLinkWorktree(ctx, bare, target, l.SHA)
	} else if err = os.MkdirAll(filepath.Dir(target), 0o755); err == nil {
		_, err = offloadRepoGit(ctx, bare, "worktree", "add", "--detach", target, l.SHA)
	}
	if err != nil {
		return err
	}
	_, err = offloadRepoGit(ctx, bare, "update-ref", "-d", ref, l.SHA)
	return err
}

// syncLinkWorktree updates the link worktree target in place, refusing one
// another repository holds.
func syncLinkWorktree(ctx context.Context, bare, target, sha string) error {
	common, err := worktreeGit(ctx, target, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	if !sameDir(common, bare) {
		return fmt.Errorf("%s is a worktree of %s, not %s: remove the workspace to relink it", target, common, bare)
	}
	return syncWorktree(ctx, bare, target, sha)
}

func sameDir(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// linkSourceAsRepo links root/<name> to src unless a link or anything else
// already holds it.
func linkSourceAsRepo(root, name string, links []job.Link) error {
	path := filepath.Join(root, name)
	for _, l := range links {
		if dir, err := linkDir(root, l); err == nil && dir == path {
			return nil
		}
	}
	if _, err := os.Lstat(path); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Symlink("src", path)
}

// recordLinkedRepos adds the links' repositories to dir's linkedReposFile.
func recordLinkedRepos(dir string, links []job.Link) error {
	repos, err := linkedRepos(dir)
	if err != nil {
		return err
	}
	for _, l := range links {
		if !slices.Contains(repos, l.Repo) {
			repos = append(repos, l.Repo)
		}
	}
	return os.WriteFile(filepath.Join(dir, linkedReposFile), []byte(strings.Join(repos, "\n")+"\n"), 0o600)
}

// linkedRepos are the repositories dir's links were checked out of.
func linkedRepos(dir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, linkedReposFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the linked repositories of %s: %w", dir, err)
	}
	repos := strings.Fields(string(data))
	for _, repo := range repos {
		if _, err := checkedRepo(repo); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(dir, linkedReposFile), err)
		}
	}
	return repos, nil
}

// pruneLinkedRepos drops the worktree records repos hold for removed link
// worktrees. A repository removed from the server holds none.
func (w workspaces) pruneLinkedRepos(ctx context.Context, repos []string) error {
	var errs []error
	for _, repo := range repos {
		bare := w.bareRepo(repo)
		if _, err := os.Stat(filepath.Join(bare, "HEAD")); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		errs = append(errs, pruneWorktrees(ctx, bare))
	}
	return errors.Join(errs...)
}
