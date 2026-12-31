package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrPRAlreadyUpstream is a conflict rebase that leaves nothing to publish
// because every commit of the PR already landed in its base: the PR is
// superseded, and publishing the base would only empty it.
var ErrPRAlreadyUpstream = errors.New("PR is already upstream")

func (t RunTarget) validateUpdate(ctx context.Context, dir, head string) error {
	if head == t.HeadSHA || t.Rebase {
		return nil
	}
	common, err := targetGit(ctx, dir, "merge-base", t.HeadSHA, head)
	if err != nil {
		return fmt.Errorf("compare PR head %s to %s: %w", t.HeadSHA, head, err)
	}
	if common == t.HeadSHA {
		return nil
	}
	if t.RebaseBase != "" {
		return t.validateConflictRebase(ctx, dir, head)
	}
	missing, err := targetGit(ctx, dir, "rev-list", "--cherry-pick", "--right-only", head+"..."+t.HeadSHA)
	if err != nil {
		return err
	}
	if missing != "" {
		return fmt.Errorf("PR push must fast-forward or rebase %s without dropping or changing commits: %s", t.HeadSHA, missing)
	}
	return nil
}

func (t RunTarget) validateConflictRebase(ctx context.Context, dir, head string) error {
	if !commitSHA.MatchString(t.RebaseBase) {
		return fmt.Errorf("invalid PR rebase base SHA %q", t.RebaseBase)
	}
	if head == t.RebaseBase {
		unlanded, err := targetGit(ctx, dir, "rev-list", "--cherry-pick", "--right-only", t.RebaseBase+"..."+t.HeadSHA)
		if err != nil {
			return err
		}
		if unlanded == "" {
			return fmt.Errorf("%w: every commit of %s is already in base %s, so the rebase leaves nothing to publish; close the PR as superseded", ErrPRAlreadyUpstream, t.HeadSHA, t.RebaseBase)
		}
		return fmt.Errorf("PR rebase must replay the published branch, got only its base %s", head)
	}
	if _, err := targetGit(ctx, dir, "merge-base", "--is-ancestor", t.RebaseBase, head); err != nil {
		return fmt.Errorf("PR rebase must include base %s: %w", t.RebaseBase, err)
	}
	merges, err := targetGit(ctx, dir, "rev-list", "--merges", t.RebaseBase+".."+head)
	if err != nil {
		return err
	}
	if merges != "" {
		return fmt.Errorf("PR rebase contains merges: %s", merges)
	}
	// A conflict can change a patch or make it empty. Compare the net
	// changes so a mixed commit cannot silently lose a branch-only file.
	paths := func(revisions string) (map[string]bool, error) {
		out, err := targetGit(ctx, dir, "diff", "--no-renames", "--name-only", "-z", revisions)
		if err != nil {
			return nil, err
		}
		files := make(map[string]bool)
		for path := range strings.SplitSeq(out, "\x00") {
			if path != "" {
				files[path] = true
			}
		}
		return files, nil
	}
	original, err := paths(t.RebaseBase + "..." + t.HeadSHA)
	if err != nil {
		return err
	}
	upstream, err := paths(t.HeadSHA + "..." + t.RebaseBase)
	if err != nil {
		return err
	}
	rebased, err := paths(t.RebaseBase + ".." + head)
	if err != nil {
		return err
	}
	retained := false
	for path := range original {
		if rebased[path] {
			retained = true
		} else if !upstream[path] {
			return fmt.Errorf("PR rebase drops the branch's change to %q", path)
		}
	}
	if !retained {
		return fmt.Errorf("PR rebase retains no changes from %s", t.HeadSHA)
	}
	return nil
}
