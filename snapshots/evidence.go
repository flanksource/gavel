package snapshots

import (
	"context"
	"github.com/flanksource/commons-db/git"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/utils"
	"path/filepath"
)

func CaptureScope(ctx context.Context, dir string, paths []string) *testui.Revision {
	root := utils.FindGitRoot(dir)
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		if utils.FindGitRoot(p) != root {
			return &testui.Revision{Error: "selection spans a different repository"}
		}
	}
	return CaptureRevision(ctx, dir)
}

func CaptureRevision(ctx context.Context, dir string) *testui.Revision {
	info := GitInfo(dir)
	if info == nil || info.SHA == "" {
		return nil
	}
	r := &testui.Revision{SHA: info.SHA}
	trees, err := git.LocalWorktreeTree(ctx, git.LocalWorktreeTreeOptions{Directory: info.Root})
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.HeadTree, r.Tree = trees.Head, trees.Worktree
	return r
}

func RecordRevision(s *testui.Snapshot, start *testui.Revision, code int) {
	if s.Git != nil && start != nil {
		s.Git.Start = start
		s.Git.End = CaptureRevision(context.Background(), s.Git.Root)
	}
	s.Metadata.ExitCode = &code
}

func Attribution(start, end *testui.Revision, head, tree string) string {
	if start == nil || end == nil || start.Tree == "" || end.Tree == "" || tree == "" || start.Error != "" || end.Error != "" {
		return "unknown"
	}
	if start.Tree != end.Tree || start.SHA != end.SHA {
		return "changed_during_run"
	}
	if start.Tree != tree {
		return "stale"
	}
	if start.SHA == head && start.HeadTree == tree && end.HeadTree == tree {
		return "exact"
	}
	return "content_match"
}
