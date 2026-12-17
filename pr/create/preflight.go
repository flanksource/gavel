package prcreate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	gavelgit "github.com/flanksource/gavel/git"
)

// preflight validates the source repo and base ref and resolves every SHA to
// its full form, preserving order. It returns the validated base target, whose
// Ref is the only form of the base later git commands may use.
func preflight(repoRoot string, in Input) (baseTarget, []string, error) {
	if len(in.SHAs) == 0 {
		return baseTarget{}, nil, errors.New("prcreate: at least one SHA is required")
	}
	if err := gavelgit.ValidateRevision(in.Base); err != nil {
		return baseTarget{}, nil, fmt.Errorf("prcreate: base ref: %w", err)
	}
	base := in.Base
	if err := runGitQuiet(repoRoot, "rev-parse", "--git-dir"); err != nil {
		return baseTarget{}, nil, fmt.Errorf("not a git repository: %s", repoRoot)
	}
	if err := runGitQuiet(repoRoot, "rev-parse", "--verify", "--end-of-options", base); err != nil {
		return baseTarget{}, nil, fmt.Errorf("base ref %q not resolvable", base)
	}
	if err := RefuseInProgressOps(repoRoot); err != nil {
		return baseTarget{}, nil, err
	}
	full := make([]string, 0, len(in.SHAs))
	for _, sha := range in.SHAs {
		resolved, err := resolveCommit(repoRoot, sha, in.Mainline)
		if err != nil {
			return baseTarget{}, nil, err
		}
		full = append(full, resolved)
	}
	target, err := resolveBaseTarget(repoRoot, base)
	if err != nil {
		return baseTarget{}, nil, err
	}
	return target, full, nil
}

func resolveCommit(repoRoot, sha string, mainline int) (string, error) {
	if err := gavelgit.ValidateRevision(sha); err != nil {
		return "", fmt.Errorf("prcreate: commit: %w", err)
	}
	if err := runGitQuiet(repoRoot, "cat-file", "-e", sha+"^{commit}"); err != nil {
		return "", fmt.Errorf("commit %q not found in %s", sha, repoRoot)
	}
	full, err := captureGit(repoRoot, "rev-parse", "--verify", "--end-of-options", sha)
	if err != nil {
		return "", fmt.Errorf("resolve SHA %q: %w", sha, err)
	}
	if len(full) < 8 {
		return "", fmt.Errorf("git rev-parse returned unexpectedly short SHA %q", full)
	}
	parents, err := captureGit(repoRoot, "rev-list", "--parents", "-n", "1", full)
	if err != nil {
		return "", fmt.Errorf("rev-list parents: %w", err)
	}
	if len(strings.Fields(parents)) > 2 && mainline == 0 {
		return "", fmt.Errorf("commit %s is a merge commit; pass --mainline 1 (or 2) to choose the parent", full[:8])
	}
	return full, nil
}

// RefuseInProgressOps fails when the repo at repoRoot has a rebase,
// cherry-pick or merge in progress.
func RefuseInProgressOps(repoRoot string) error {
	gitDir, err := captureGit(repoRoot, "rev-parse", "--git-dir")
	if err != nil {
		return fmt.Errorf("locate .git: %w", err)
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(repoRoot, gitDir)
	}
	for _, m := range []string{"REBASE_HEAD", "CHERRY_PICK_HEAD", "MERGE_HEAD"} {
		if _, err := os.Stat(filepath.Join(gitDir, m)); err == nil {
			return fmt.Errorf("%s has %s in progress; finish or abort it first", repoRoot, m)
		}
	}
	return nil
}

// baseTarget is where a PR goes: Ref is the git revision its commits are
// replayed onto, Remote the git remote its topic is pushed to and its PR
// opened in, and Branch the PR's base branch there.
type baseTarget struct {
	Ref, Remote, Branch string
}

// resolveBaseTarget reads "<remote>/<branch>" (optionally under
// refs/remotes/) of a configured remote as that remote's branch; any other
// ref (main, refs/heads/main, feature/foo) is origin's branch of that name.
func resolveBaseTarget(repoRoot, base string) (baseTarget, error) {
	listed, err := captureGit(repoRoot, "remote")
	if err != nil {
		return baseTarget{}, fmt.Errorf("list git remotes: %w", err)
	}
	return splitBaseRef(base, strings.Fields(listed))
}

func splitBaseRef(base string, remotes []string) (baseTarget, error) {
	if remote, branch, ok := strings.Cut(strings.TrimPrefix(base, "refs/remotes/"), "/"); ok && slices.Contains(remotes, remote) {
		if branch == "" || branch == "HEAD" {
			return baseTarget{}, fmt.Errorf("base ref %q names no branch of remote %s", base, remote)
		}
		return baseTarget{Ref: base, Remote: remote, Branch: branch}, nil
	}
	if strings.HasPrefix(base, "refs/remotes/") {
		return baseTarget{}, fmt.Errorf("base ref %q names a remote that is not configured", base)
	}
	return baseTarget{Ref: base, Remote: "origin", Branch: strings.TrimPrefix(base, "refs/heads/")}, nil
}
