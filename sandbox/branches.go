// Branch lookups on serve's copy of a repository: the branches a member can pick to run a job on,
// and the commit a picked branch is at.
package sandbox

import (
	"context"
	"errors"
	"fmt"

	commonsgit "github.com/flanksource/commons-db/git"
)

// ErrUnknownBranch is a branch name that doesn't name one of the repository's branches.
var ErrUnknownBranch = errors.New("unknown branch")

// Branches are a repository's branch names, sorted, and its default branch.
type Branches struct {
	Default string   `json:"default"`
	Names   []string `json:"names"`
}

// Branches lists repo's branches, fetching its GitHub mirror first.
func (s *Sources) Branches(ctx context.Context, repo Repo) (Branches, error) {
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return Branches{}, err
	}
	bare := &commonsgit.Bare{Dir: dir}
	names, err := bare.Branches(ctx)
	if err != nil {
		return Branches{}, fmt.Errorf("list the branches of %s: %w", repo.label(), err)
	}
	branches := Branches{Names: names}
	if branches.Names == nil {
		branches.Names = []string{}
	}
	if head, err := bare.DefaultBranch(ctx); err == nil {
		branches.Default = head
	}
	return branches, nil
}

// BranchCommit is the commit repo's branch is at.
func (s *Sources) BranchCommit(ctx context.Context, repo Repo, branch string) (string, error) {
	if err := commonsgit.ValidateBranchName(branch); err != nil {
		return "", fmt.Errorf("%w %q: not a valid branch name", ErrUnknownBranch, branch)
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", err
	}
	sha, err := (&commonsgit.Bare{Dir: dir}).Resolve(ctx, "refs/heads/"+branch)
	if err != nil {
		return "", fmt.Errorf("%w %q: %s has no such branch", ErrUnknownBranch, branch, repo.label())
	}
	return sha, nil
}
