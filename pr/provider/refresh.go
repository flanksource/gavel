package provider

import (
	"context"
	"fmt"
)

// Refresh adopts the PR source branch's current head as t.HeadSHA. The head must continue the
// one the target held, or be dir's own HEAD: a push this run already made through another copy of
// the target. It returns the head the target held before, so a caller can replay onto the new one.
func (t *RunTarget) Refresh(ctx context.Context, dir string) (string, error) {
	head, err := t.liveHead(ctx, dir)
	if err != nil {
		return "", err
	}
	previous := t.HeadSHA
	if head == previous {
		return previous, nil
	}
	if _, err := targetGit(ctx, dir, "cat-file", "-e", head+"^{commit}"); err != nil {
		return "", fmt.Errorf("PR source branch moved from %s to %s, which this checkout doesn't have: %w", previous, head, err)
	}
	local, err := Revision(ctx, dir, "HEAD")
	if err != nil {
		return "", err
	}
	if head == local {
		// The run's own push: a rebase it published no longer has a conflict to resolve.
		t.RebaseBase = ""
	} else if _, err := targetGit(ctx, dir, "merge-base", "--is-ancestor", previous, head); err != nil {
		return "", fmt.Errorf("PR source branch was rewritten from %s to %s; it no longer continues the head this run started from", previous, head)
	}
	t.HeadSHA = head
	return previous, nil
}

// Replay puts dir's commits since from, the head Refresh replaced, on top of t.HeadSHA. A checkout
// that already holds the head is left alone and one behind it fast-forwards. A replay that
// conflicts is aborted, leaving dir as it was.
func (t *RunTarget) Replay(ctx context.Context, dir, from string) error {
	if from == t.HeadSHA {
		return nil
	}
	if _, err := targetGit(ctx, dir, "merge-base", "--is-ancestor", t.HeadSHA, "HEAD"); err == nil {
		return nil
	}
	if _, err := targetGit(ctx, dir, "merge-base", "--is-ancestor", "HEAD", t.HeadSHA); err == nil {
		_, err := targetGit(ctx, dir, "merge", "--ff-only", "--quiet", t.HeadSHA)
		return err
	}
	if _, err := targetGit(ctx, dir, "merge-base", "--is-ancestor", from, "HEAD"); err != nil {
		return fmt.Errorf("PR source branch moved from %s to %s while the checkout rewrote it; refusing to replay a rewritten branch", from, t.HeadSHA)
	}
	if _, err := targetGit(ctx, dir, "rebase", "--quiet", "--onto", t.HeadSHA, from); err != nil {
		if _, abortErr := targetGit(context.WithoutCancel(ctx), dir, "rebase", "--abort"); abortErr != nil {
			return fmt.Errorf("replay the turn's commits onto PR head %s: %w (abort: %v)", t.HeadSHA, err, abortErr)
		}
		return fmt.Errorf("replay the turn's commits onto PR head %s, which moved from %s: %w", t.HeadSHA, from, err)
	}
	return nil
}
