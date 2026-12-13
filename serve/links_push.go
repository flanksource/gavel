package serve

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/remote/job"
)

// checkoutPushLinks checks each link out at root/<path>, beside a push's
// root/src, from its repository in req.RepoDir, borrowing its objects as
// checkoutPush does the source's. The returned release deletes the links'
// store refs and lets their repositories' leases go: call it once the run no
// longer reads their objects.
func checkoutPushLinks(ctx context.Context, req HookRequest, root string, links []job.Link) (release func(), err error) {
	var undo []func()
	releaseAll := func() {
		for _, f := range slices.Backward(undo) {
			f()
		}
	}
	if len(links) == 0 {
		return releaseAll, nil
	}
	if req.RepoDir == "" {
		return nil, fmt.Errorf("the push links checkouts, but the hook does not know the server's repository directory (%s)", RepoDirEnv)
	}
	for _, l := range links {
		done, err := checkoutPushLink(ctx, req, root, l)
		if err != nil {
			releaseAll()
			return nil, fmt.Errorf("link %s: %w", l, err)
		}
		undo = append(undo, done)
	}
	if err := linkSourceAsRepo(root, strings.TrimSuffix(filepath.Base(req.GitDir), ".git"), links); err != nil {
		releaseAll()
		return nil, err
	}
	return releaseAll, nil
}

func checkoutPushLink(ctx context.Context, req HookRequest, root string, l job.Link) (release func(), err error) {
	dir, err := linkDir(root, l)
	if err != nil {
		return nil, err
	}
	repo, err := checkedRepo(l.Repo)
	if err != nil {
		return nil, err
	}
	bare := filepath.Join(req.RepoDir, repo+".git")
	if _, err := os.Stat(filepath.Join(bare, "HEAD")); err != nil {
		return nil, fmt.Errorf("repository %s: push to it first: %w", bare, err)
	}
	lease, err := leaseOffloadRepo(ctx, bare, false, 0)
	if err != nil {
		return nil, err
	}
	ref, err := storeRef(ctx, bare, l.SHA)
	if err == nil {
		err = checkoutPush(bare, dir, l.SHA, withoutGitEnv(req.Env))
	}
	if err != nil {
		releaseOffloadRepo(lease)
		return nil, err
	}
	return func() {
		deleteOffloadRef(req.Out, bare, ref)
		releaseOffloadRepo(lease)
	}, nil
}
