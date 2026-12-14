package runner

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// A workspace's linked checkouts (linkeddeps.Discover) land on the runner at
// their path relative to the workspace's src, so `../clicky` is
// `<dir>/clicky` beside `<dir>/src`. Each is a snapshot of its working tree
// pushed into its own shared repository on the runner, keyed like any
// workspace's (workspaceRepo).

// linkedCheckout is a linked checkout's snapshot, ready to push: link names
// where it goes and what it holds, tree its content.
type linkedCheckout struct {
	root     string
	link     job.Link
	snapshot remote.WorkingTreeSnapshot
	tree     string
}

// LinkedSnapshot is a linked checkout pushed to a runner: Ref is the offload
// ref holding Link.SHA in Link.Repo's repository.
type LinkedSnapshot struct {
	Link job.Link
	Ref  string
}

// discoverLinks finds localRoot's linked checkouts when the runner syncs
// them (sync.links), and nothing otherwise. env is the jobs' environment
// (verify.RemoteConfig.ResolveEnv): under GOWORK=off go.work wires nothing.
func discoverLinks(runner string, cfg verify.RemoteRunner, localRoot string, env map[string]string) (linkeddeps.Links, error) {
	if !cfg.SyncLinks() {
		return linkeddeps.Links{}, nil
	}
	links, err := linkeddeps.Discover(localRoot, linkeddeps.DiscoverOptions{GoWorkOff: env[verify.GoWorkEnv] == verify.GoWorkOff})
	if err != nil {
		return linkeddeps.Links{}, linksError(runner, err)
	}
	return links, nil
}

func linksError(runner string, err error) error {
	return fmt.Errorf("remote runner %s: linked checkouts: %w; set sync.links: false on the runner to build against released versions", runner, err)
}

// snapshotLinks snapshots each linked checkout's working tree as a
// parentless commit: a runner checks out its tree alone, and a shallow clone's
// history is one it refuses to receive.
func snapshotLinks(ctx context.Context, runner string, repos []linkeddeps.LinkedRepo) ([]linkedCheckout, error) {
	checkouts := make([]linkedCheckout, 0, len(repos))
	for _, repo := range repos {
		snapshot, tree, err := snapshotWithTree(ctx, remote.SnapshotOptions{GitRoot: repo.Root, Rewrite: repo.Rewrite, Orphan: true})
		if err != nil {
			return nil, linksError(runner, err)
		}
		key, err := workspaceRepo(ctx, repo.Root, "")
		if err != nil {
			return nil, linksError(runner, fmt.Errorf("repository of %s: %w", repo.Root, err))
		}
		link := job.Link{Path: repo.Rel, Repo: key, SHA: snapshot.SHA}
		if err := link.Validate(); err != nil {
			return nil, linksError(runner, err)
		}
		checkouts = append(checkouts, linkedCheckout{root: repo.Root, link: link, snapshot: snapshot, tree: tree})
	}
	return checkouts, nil
}

// pushLinks pushes each linked checkout into its repository on the runner as
// a stored snapshot (remote.PushOptionStore).
func pushLinks(ctx context.Context, pusher snapshotPusher, checkouts []linkedCheckout) ([]LinkedSnapshot, error) {
	pushed := make([]LinkedSnapshot, 0, len(checkouts))
	for _, c := range checkouts {
		snapshot, err := pusher.push(ctx, pushRequest{LocalRoot: c.root, Repo: c.link.Repo, Snapshot: c.snapshot, Store: true})
		if err != nil {
			return nil, fmt.Errorf("linked checkout %s: %w", c.link.Path, err)
		}
		pushed = append(pushed, LinkedSnapshot{Link: c.link, Ref: snapshot.ref})
	}
	return pushed, nil
}

// syncedTreeKey names what a stable workspace holds once synced: the main
// snapshot's tree and each linked checkout's.
func syncedTreeKey(tree string, checkouts []linkedCheckout) string {
	parts := []string{tree}
	for _, c := range checkouts {
		parts = append(parts, c.link.Path+"="+c.tree)
	}
	return strings.Join(parts, " ")
}

// linkArgs are `__workspace job|sync` arguments naming each pushed link.
func linkArgs(links []LinkedSnapshot) []string {
	args := make([]string, 0, 2*len(links))
	for _, l := range links {
		args = append(args, "--link", l.Link.String())
	}
	return args
}

// mainAliasScript links <dir>/<name> to src unless something holds the name,
// so a linked checkout's own ../<name> refs reach the main checkout.
func mainAliasScript(dir, name string) string {
	alias := utils.ShellQuote(path.Join(dir, name))
	return "if [ ! -e " + alias + " ] && [ ! -L " + alias + " ]; then ln -s src " + alias + "; fi"
}
