package branchrebase

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func abort(ctx context.Context, op *Operation) error {
	if op.Phase == "restore" || op.Phase == "restore-conflict" || op.Phase == "restore-applying" || op.Phase == "restored" {
		return errors.New("rebase already completed; finish saved-edit recovery instead of aborting")
	}
	if err := abortRebase(ctx, op); err != nil {
		return err
	}
	head, err := git(ctx, op.Worktree, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if op.Phase == "stash" {
		if err := recoverStash(ctx, op); err != nil {
			return err
		}
	}
	if head != op.OriginalHead {
		if op.StashSHA != "" {
			return fmt.Errorf("HEAD %s no longer matches the original commit %s; saved edits stay in stash %s: check out %s and abort again, or finish the rebase on %s", head, op.OriginalHead, op.StashSHA, op.OriginalHead, op.Branch)
		}
		op.Aborted, op.Phase, op.Error, op.Conflicts = true, "aborted", "", []string{}
		return save(op)
	}
	op.Aborted, op.Phase = true, "aborting"
	if err := save(op); err != nil {
		return err
	}
	return restore(ctx, op)
}

func abortRebase(ctx context.Context, op *Operation) error {
	paused, err := pausedByOperation(ctx, op)
	if err != nil {
		return err
	}
	if !paused {
		return idle(ctx, op.Worktree)
	}
	_, err = git(ctx, op.Worktree, string(op.Strategy), "--abort")
	return err
}

// pausedByOperation reports whether git holds the operation's own rebase or
// merge paused, and refuses one that belongs to something else: a rebase must
// replay the original commit onto the pinned target for the branch, a merge
// must have MERGE_HEAD at the pinned target and ORIG_HEAD at the original commit.
func pausedByOperation(ctx context.Context, op *Operation) (bool, error) {
	if op.Strategy == StrategyMerge {
		mergeHead, err := git(ctx, op.Worktree, "rev-parse", "--path-format=absolute", "--git-path", "MERGE_HEAD")
		if err != nil {
			return false, err
		}
		if _, err := os.Stat(mergeHead); errors.Is(err, os.ErrNotExist) {
			return false, nil
		} else if err != nil {
			return false, err
		}
		for file, expected := range map[string]string{"MERGE_HEAD": op.TargetSHA, "ORIG_HEAD": op.OriginalHead} {
			path, err := git(ctx, op.Worktree, "rev-parse", "--path-format=absolute", "--git-path", file)
			if err != nil {
				return false, err
			}
			if err := expectFile(path, expected, "merge"); err != nil {
				return false, err
			}
		}
		return true, nil
	}
	for _, name := range []string{"rebase-merge", "rebase-apply"} {
		dir, err := git(ctx, op.Worktree, "rev-parse", "--path-format=absolute", "--git-path", name)
		if err != nil {
			return false, err
		}
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return false, err
		}
		for file, expected := range map[string]string{"orig-head": op.OriginalHead, "onto": op.TargetSHA, "head-name": "refs/heads/" + op.Branch} {
			if err := expectFile(filepath.Join(dir, file), expected, "rebase"); err != nil {
				return false, err
			}
		}
		return true, nil
	}
	return false, nil
}

func expectFile(path, expected, kind string) error {
	actual, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(actual)) != expected {
		return fmt.Errorf("refusing to act on an unrelated %s: %s does not match", kind, filepath.Base(path))
	}
	return nil
}

func recoverStash(ctx context.Context, op *Operation) error {
	list, err := git(ctx, op.Worktree, "stash", "list", "--format=%H%x00%gs")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(list, "\n") {
		sha, msg, ok := strings.Cut(line, "\x00")
		if ok && strings.HasSuffix(msg, ": gavel-rebase:"+op.ID) {
			op.StashSHA = sha
			return nil
		}
	}
	return nil
}
