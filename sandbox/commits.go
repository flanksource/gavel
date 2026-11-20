// Run commits: the commits a sandbox job's run made come back to serve as a git bundle, and serve
// puts them on a branch of its own naming, in the pushed repository or on GitHub.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/google/uuid"
)

// RunBranchPrefix starts the name of every branch a run's commits go on.
const RunBranchPrefix = "gavel/"

// ErrBranchExists is a run branch that is already there: a run's branch is created once, and a
// later run that continues on it moves it forward with ContinueRunBranch.
var ErrBranchExists = errors.New("the branch already exists")

// ErrNoRunBranch is a run whose commits are on no run branch.
var ErrNoRunBranch = errors.New("no run branch holds the run's commits")

// ErrInvalidLeaveOut is a choice of files to leave out of a landing that can't be made.
var ErrInvalidLeaveOut = errors.New("can't leave those files out")

// RunBranch is the branch serve puts the commits of run, a sandbox run of todo, on. A later run of
// todo that continues on it puts its commits there too.
func RunBranch(todo, run uuid.UUID) string {
	return runBranchesOf(todo) + run.String()[:8]
}

// RunBranchOf reports whether branch is one of todo's run branches.
func RunBranchOf(todo uuid.UUID, branch string) bool {
	return strings.HasPrefix(branch, runBranchesOf(todo))
}

// runBranchesOf starts the name of every run branch of todo.
func runBranchesOf(todo uuid.UUID) string {
	return RunBranchPrefix + todo.String()[:8] + "-"
}

// RunBranchTip is the commit branch, a run branch, is at in repo's git directory on serve as it was
// last brought up to date.
func (s *Sources) RunBranchTip(ctx context.Context, repo Repo, branch string) (string, error) {
	if strings.HasPrefix(branch, "-") {
		return "", fmt.Errorf("branch %q can't start with \"-\"", branch)
	}
	tip, err := (&commonsgit.Bare{Dir: s.LocalGitDir(repo)}).Resolve(ctx, "refs/heads/"+branch)
	if err != nil {
		return "", fmt.Errorf("branch %s of %s is gone, so a run can't continue on it: run the todo on a new branch", branch, repo.label())
	}
	return tip, nil
}

// RunBranchCarrying is the branch, of those todo's runs put their commits on in repo, that carries
// head, a run's recorded head, and the branch's tip: the run's head itself, or a commit on top of
// it, such as one taking files out of the branch's pull request. A branch whose tip is head is
// preferred, and two that only carry it are ambiguous.
func (s *Sources) RunBranchCarrying(ctx context.Context, repo Repo, todo uuid.UUID, head string) (string, string, error) {
	if !commitSHA.MatchString(head) {
		return "", "", fmt.Errorf("the run's head %q is not a commit SHA", head)
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", "", err
	}
	refs, err := (&commonsgit.Bare{Dir: dir}).BranchesContaining(ctx, head, "refs/heads/"+runBranchesOf(todo)+"*")
	if err != nil {
		return "", "", fmt.Errorf("list the run branches of todo %s in %s: %w", todo, repo.label(), err)
	}
	for _, ref := range refs {
		if ref.SHA == head {
			return ref.Name, ref.SHA, nil
		}
	}
	carrying := refs
	switch len(carrying) {
	case 0:
		return "", "", fmt.Errorf("%w: none of todo %s's branches in %s carries %s", ErrNoRunBranch, todo, repo.label(), head)
	case 1:
		return carrying[0].Name, carrying[0].SHA, nil
	default:
		return "", "", fmt.Errorf("%w: todo %s's branches in %s that carry %s are %d, not one", ErrNoRunBranch, todo, repo.label(), head, len(carrying))
	}
}

// CommitSubjects lists the subjects of the commits base..head in repo, oldest first.
func (s *Sources) CommitSubjects(ctx context.Context, repo Repo, base, head string) ([]string, error) {
	for _, commit := range []string{base, head} {
		if strings.HasPrefix(commit, "-") {
			return nil, fmt.Errorf("commit %q can't start with \"-\"", commit)
		}
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return nil, err
	}
	subjects, err := (&commonsgit.Bare{Dir: dir}).Subjects(ctx, base, head)
	if err != nil {
		return nil, fmt.Errorf("list the commits %s..%s of %s: %w", base, head, repo.label(), err)
	}
	return subjects, nil
}

// ForkPoint is the commit head, a run branch's tip, left base, a branch of repo, at: where a pull
// request from head to base starts, and so what the pull request carries is everything since.
func (s *Sources) ForkPoint(ctx context.Context, repo Repo, base, head string) (string, error) {
	for _, arg := range []string{base, head} {
		if strings.HasPrefix(arg, "-") {
			return "", fmt.Errorf("%q can't start with \"-\"", arg)
		}
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", err
	}
	fork, err := (&commonsgit.Bare{Dir: dir}).MergeBase(ctx, "refs/heads/"+base, head)
	if err != nil {
		return "", fmt.Errorf("find where %s left branch %s of %s: %w", head, base, repo.label(), err)
	}
	return fork, nil
}

// PublishRunBranch makes branch, a run's branch whose commits, up to sha, came back to repo's git
// directory, the repository's own: a pushed repository's bare repository has it at sha, and a
// GitHub repository's goes to GitHub, which mustn't have it yet. The mirror isn't refreshed
// first, since a refresh prunes what GitHub doesn't have, which may be the branch; its commits
// stay in the mirror either way, which is why sha is pushed rather than the branch.
func (s *Sources) PublishRunBranch(ctx context.Context, repo Repo, branch, sha string) error {
	if err := validRunBranch(branch, sha); err != nil {
		return err
	}
	switch repo.Source {
	case "push":
		dir, err := s.sourceDir(ctx, repo)
		if err != nil {
			return err
		}
		if err := (&commonsgit.Bare{Dir: dir}).UpdateRef(ctx, "refs/heads/"+branch, sha); err != nil {
			return fmt.Errorf("put branch %s of %s at %s: %w", branch, repo.label(), sha, err)
		}
		return nil
	default:
		if !landsPRs(repo.Source) {
			return fmt.Errorf("repository %s has source %q, which has no pull requests to land a run as", repo.ID, repo.Source)
		}
		return s.pushNewBranch(ctx, repo, s.mirrorDir(repo), branch, sha)
	}
}

// ContinueRunBranch moves branch, a run's branch a later run continued on from from, forward to
// sha, the later run's head, whose commits came back to repo's git directory on the branch: a
// pushed repository's bare repository has it at sha, and a pull request repository's is pushed from
// from to sha on its remote, never over a branch that moved there since. A head that doesn't build
// on from is refused: a run's branch only moves forward.
func (s *Sources) ContinueRunBranch(ctx context.Context, repo Repo, branch, from, sha string) error {
	if err := validRunBranch(branch, sha); err != nil {
		return err
	}
	if !commitSHA.MatchString(from) {
		return fmt.Errorf("the commit the run started from %q is not a commit SHA", from)
	}
	if from == sha {
		return nil
	}
	dir := s.LocalGitDir(repo)
	bare := &commonsgit.Bare{Dir: dir}
	if builds, err := bare.IsAncestor(ctx, from, sha); err != nil || !builds {
		return fmt.Errorf("branch %s of %s is at %s, and the run's head %s doesn't build on it: a run's branch only moves forward",
			branch, repo.label(), from, sha)
	}
	switch repo.Source {
	case "push":
		if err := bare.UpdateRef(ctx, "refs/heads/"+branch, sha); err != nil {
			return fmt.Errorf("put branch %s of %s at %s: %w", branch, repo.label(), sha, err)
		}
		return nil
	default:
		if !landsPRs(repo.Source) {
			return fmt.Errorf("repository %s has source %q, which has no pull requests to land a run as", repo.ID, repo.Source)
		}
		if err := s.moveBranch(ctx, repo, dir, branch, from, sha); err != nil {
			return fmt.Errorf("move branch %s of %s on its remote from %s to %s (if the branch moved on its remote since the run started, run the todo on a new branch): %w",
				branch, repo.label(), from, sha, err)
		}
		return nil
	}
}

// validRunBranch refuses a branch that isn't a run's, or a head that isn't a commit SHA.
func validRunBranch(branch, sha string) error {
	if !strings.HasPrefix(branch, RunBranchPrefix) || strings.HasPrefix(branch, "-") {
		return fmt.Errorf("a run's commits go on a %s branch, not %q", RunBranchPrefix, branch)
	}
	if !commitSHA.MatchString(sha) {
		return fmt.Errorf("the run's head %q is not a commit SHA", sha)
	}
	return nil
}

// landsPRs reports whether a repository from source has pull requests a run lands as: one GitHub,
// GitLab or Azure DevOps keeps, not one pushed to gavel or reached as plain git.
func landsPRs(source string) bool {
	return source == "github" || source == "gitlab" || source == "azure_devops"
}

// pushNewBranch creates branch at sha on repo's remote, from source, its mirror. A branch the
// remote has already is never moved: it's ErrBranchExists.
func (s *Sources) pushNewBranch(ctx context.Context, repo Repo, source, branch, sha string) error {
	remote, err := s.remote(ctx, repo)
	if err != nil {
		return err
	}
	err = (&commonsgit.Bare{Dir: source}).CreateBranch(ctx, remote, branch, sha)
	if errors.Is(err, commonsgit.ErrBranchExists) {
		return fmt.Errorf("create branch %s of %s on its remote: %w", branch, repo.label(), ErrBranchExists)
	}
	if err != nil {
		return fmt.Errorf("create branch %s of %s on its remote: %w", branch, repo.label(), err)
	}
	return nil
}

// LeaveOut adds a commit to branch, a pull request repository's run branch at head, that puts paths
// back as they were at base, the commit the branch's pull request starts from, so a landing from
// branch leaves them out. Each path must be one the branch changed, and at least one changed file
// must stay. It returns the branch's new tip.
func (s *Sources) LeaveOut(ctx context.Context, repo Repo, branch, base, head string, paths []string) (string, error) {
	for _, arg := range append([]string{branch, base, head}, paths...) {
		if strings.HasPrefix(arg, "-") {
			return "", fmt.Errorf("%q can't start with \"-\"", arg)
		}
	}
	if !landsPRs(repo.Source) {
		return "", fmt.Errorf("repository %s has source %q, which has no pull requests to land a run as", repo.label(), repo.Source)
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", err
	}
	bare := &commonsgit.Bare{Dir: dir}
	changed, err := bare.ChangedPaths(ctx, base, head)
	if err != nil {
		return "", fmt.Errorf("list the files run %s..%s of %s changed: %w", base, head, repo.label(), err)
	}
	leftOut := map[string]bool{}
	for _, path := range paths {
		if !slices.Contains(changed, path) {
			return "", fmt.Errorf("%w: the branch didn't change %s", ErrInvalidLeaveOut, path)
		}
		leftOut[path] = true
	}
	if len(leftOut) == len(changed) {
		return "", fmt.Errorf("%w: that is every file the branch changed, leaving nothing to land", ErrInvalidLeaveOut)
	}
	tip, err := bare.Restore(ctx, commonsgit.RestoreOptions{
		Head: head, Base: base, Paths: paths, Message: "Leave out " + strings.Join(paths, ", "),
		Author: commonsgit.Signature{Name: "gavel", Email: "gavel@gavel.invalid"},
	})
	if err != nil {
		return "", fmt.Errorf("commit leaving out %s: %w", strings.Join(paths, ", "), err)
	}

	if err := s.moveBranch(ctx, repo, dir, branch, head, tip); err != nil {
		return "", fmt.Errorf("leave out files on branch %s of %s: %w", branch, repo.label(), err)
	}
	return tip, nil
}

// ResetRunBranch moves branch, a pull request repository's run branch at tip, back to head, undoing
// a LeaveOut whose landing failed.
func (s *Sources) ResetRunBranch(ctx context.Context, repo Repo, branch, tip, head string) error {
	for _, arg := range []string{branch, tip, head} {
		if strings.HasPrefix(arg, "-") {
			return fmt.Errorf("%q can't start with \"-\"", arg)
		}
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return err
	}
	if err := s.moveBranch(ctx, repo, dir, branch, tip, head); err != nil {
		return fmt.Errorf("move branch %s of %s back to %s: %w", branch, repo.label(), head, err)
	}
	return nil
}

// moveBranch pushes branch of repo on its remote from one commit to another, from dir, the
// repository's mirror. A branch that isn't at from is left where it is.
func (s *Sources) moveBranch(ctx context.Context, repo Repo, dir, branch, from, to string) error {
	remote, err := s.remote(ctx, repo)
	if err != nil {
		return err
	}
	return (&commonsgit.Bare{Dir: dir}).MoveBranch(ctx, remote, branch, from, to)
}

// commitSHA is a full SHA-1 or SHA-256 commit id, which is all a PR's base can be.
var commitSHA = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// PushPRHead fast-forwards the PR's source branch, branch of the repository at headURL, from base,
// the head the run started its turn at, to the one branch bundle holds. The push fails if the
// branch has moved since. It returns the branch's new commit.
func (s *Sources) PushPRHead(ctx context.Context, repo Repo, headURL, branch, base string, bundle io.Reader) (string, error) {
	if err := commonsgit.ValidateBranchName(branch); err != nil {
		return "", fmt.Errorf("%q is not a branch name: %w", branch, err)
	}
	if !commitSHA.MatchString(base) {
		return "", fmt.Errorf("the PR's base %q is not a commit SHA", base)
	}
	if !landsPRs(repo.Source) {
		return "", fmt.Errorf("repository %s has source %q, which has no pull requests", repo.label(), repo.Source)
	}
	source, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", err
	}
	sha, done, err := receiveCommits(ctx, source, base, bundle)
	if err != nil {
		return "", err
	}
	defer done()
	remote, err := s.forkRemote(ctx, repo, headURL)
	if err != nil {
		return "", err
	}
	if err := (&commonsgit.Bare{Dir: source}).MoveBranch(ctx, remote, branch, base, sha); err != nil {
		return "", fmt.Errorf("push the PR's source branch %s: %w", branch, err)
	}
	return sha, nil
}

// receiveCommits reads the one branch bundle holds into source under a temporary ref, after
// checking it continues from base, and returns its commit and a func that drops the ref.
func receiveCommits(ctx context.Context, source, base string, bundle io.Reader) (string, func(), error) {
	bare := &commonsgit.Bare{Dir: source}
	head, drop, err := bare.FetchBundle(ctx, bundle)
	if err != nil {
		return "", nil, fmt.Errorf("read the run's commits: %w", err)
	}
	done := func() { _ = drop() }
	if builds, err := bare.IsAncestor(ctx, base, head.SHA); err != nil || !builds {
		done()
		return "", nil, fmt.Errorf("the run's commits on %s don't continue from %s, the commit it started at", head.Name, base)
	}
	return head.SHA, done, nil
}
