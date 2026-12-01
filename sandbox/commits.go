// Run commits: the commits a sandbox job's run made come back to serve as a git bundle, and serve
// puts them on a branch of its own naming, in the pushed repository or on GitHub.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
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
	tip, err := runGit(ctx, nil, "-C", s.LocalGitDir(repo), "rev-parse", "--verify", "--quiet", "refs/heads/"+branch+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("branch %s of %s is gone, so a run can't continue on it: run the todo on a new branch", branch, repo.label())
	}
	return strings.TrimSpace(tip), nil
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
	refs, err := runGit(ctx, nil, "-C", dir, "for-each-ref", "--contains="+head, "--format=%(objectname) %(refname:strip=2)",
		"refs/heads/"+runBranchesOf(todo)+"*")
	if err != nil {
		return "", "", fmt.Errorf("list the run branches of todo %s in %s: %w", todo, repo.label(), err)
	}
	var carrying []string
	for _, line := range strings.Split(strings.TrimSpace(refs), "\n") {
		sha, branch, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		if sha == head {
			return branch, sha, nil
		}
		carrying = append(carrying, line)
	}
	switch len(carrying) {
	case 0:
		return "", "", fmt.Errorf("%w: none of todo %s's branches in %s carries %s", ErrNoRunBranch, todo, repo.label(), head)
	case 1:
		sha, branch, _ := strings.Cut(carrying[0], " ")
		return branch, sha, nil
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
	log, err := runGit(ctx, nil, "-C", dir, "log", "--reverse", "--format=%s", base+".."+head, "--")
	if err != nil {
		return nil, fmt.Errorf("list the commits %s..%s of %s: %w", base, head, repo.label(), err)
	}
	if strings.TrimSpace(log) == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSpace(log), "\n"), nil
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
	fork, err := runGit(ctx, nil, "-C", dir, "merge-base", "refs/heads/"+base, head)
	if err != nil {
		return "", fmt.Errorf("find where %s left branch %s of %s: %w", head, base, repo.label(), err)
	}
	return strings.TrimSpace(fork), nil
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
		if _, err := runGit(ctx, nil, "-C", dir, "update-ref", "refs/heads/"+branch, sha); err != nil {
			return fmt.Errorf("put branch %s of %s at %s: %w", branch, repo.label(), sha, err)
		}
		return nil
	case "github":
		return s.pushNewBranch(ctx, repo, s.mirrorDir(repo), branch, sha)
	default:
		return fmt.Errorf("repository %s has source %q, not push or github", repo.ID, repo.Source)
	}
}

// ContinueRunBranch moves branch, a run's branch a later run continued on from from, forward to
// sha, the later run's head, whose commits came back to repo's git directory on the branch: a
// pushed repository's bare repository has it at sha, and a GitHub repository's is pushed from from
// to sha, never over a branch that moved on GitHub since. A head that doesn't build on from is
// refused: a run's branch only moves forward.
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
	if _, err := runGit(ctx, nil, "-C", dir, "merge-base", "--is-ancestor", from, sha); err != nil {
		return fmt.Errorf("branch %s of %s is at %s, and the run's head %s doesn't build on it: a run's branch only moves forward",
			branch, repo.label(), from, sha)
	}
	switch repo.Source {
	case "push":
		if _, err := runGit(ctx, nil, "-C", dir, "update-ref", "refs/heads/"+branch, sha); err != nil {
			return fmt.Errorf("put branch %s of %s at %s: %w", branch, repo.label(), sha, err)
		}
		return nil
	case "github":
		if err := s.moveBranch(ctx, repo, dir, branch, from, sha); err != nil {
			return fmt.Errorf("move branch %s of %s on GitHub from %s to %s (if the branch moved on GitHub since the run started, run the todo on a new branch): %w",
				branch, repo.label(), from, sha, err)
		}
		return nil
	default:
		return fmt.Errorf("repository %s has source %q, not push or github", repo.ID, repo.Source)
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

// pushNewBranch creates branch at sha on GitHub, from source, repo's mirror. A branch GitHub has
// already is never moved: it's ErrBranchExists.
func (s *Sources) pushNewBranch(ctx context.Context, repo Repo, source, branch, sha string) error {
	header, err := s.authHeader(ctx, repo)
	if err != nil {
		return err
	}
	existing, err := runGit(ctx, nil, "-c", header, "ls-remote", s.githubURL(repo), "refs/heads/"+branch)
	if err != nil {
		return fmt.Errorf("look for branch %s of %s on GitHub: %w", branch, repo.label(), err)
	}
	if strings.TrimSpace(existing) != "" {
		return fmt.Errorf("create branch %s of %s on GitHub: %w", branch, repo.label(), ErrBranchExists)
	}
	// The mirror's origin pushes everything; this pushes the one branch, to its URL. The lease
	// refuses a branch created since the check above.
	if _, err := runGit(ctx, nil, "-c", header, "-C", source, "push", "--quiet",
		"--force-with-lease=refs/heads/"+branch+":", s.githubURL(repo), sha+":refs/heads/"+branch); err != nil {
		return fmt.Errorf("create branch %s of %s on GitHub: %w", branch, repo.label(), err)
	}
	return nil
}

// LeaveOut adds a commit to branch, a GitHub repository's run branch at head, that puts paths
// back as they were at base, the commit the branch's pull request starts from, so a landing from
// branch leaves them out. Each path must be one the branch changed, and at least one changed file
// must stay. It returns the branch's new tip.
func (s *Sources) LeaveOut(ctx context.Context, repo Repo, branch, base, head string, paths []string) (string, error) {
	for _, arg := range append([]string{branch, base, head}, paths...) {
		if strings.HasPrefix(arg, "-") {
			return "", fmt.Errorf("%q can't start with \"-\"", arg)
		}
	}
	if repo.Source != "github" {
		return "", fmt.Errorf("repository %s has source %q; only a GitHub repository's runs land", repo.label(), repo.Source)
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", err
	}
	diff, err := runGit(ctx, nil, "-C", dir, "diff", "--name-only", "-z", "--no-renames", base, head, "--")
	if err != nil {
		return "", fmt.Errorf("list the files run %s..%s of %s changed: %w", base, head, repo.label(), err)
	}
	changed := strings.Split(strings.TrimSuffix(diff, "\x00"), "\x00")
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

	index, err := os.MkdirTemp("", "gavel-leave-out-")
	if err != nil {
		return "", fmt.Errorf("make an index to leave out files: %w", err)
	}
	defer safefs.SafeRemove(index, safefs.RemoveContext{AllowedRoot: os.TempDir()}) //nolint:errcheck
	// update-index refuses to run without a work tree; an empty one is never read.
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(index, "index"), "GIT_WORK_TREE=" + index}
	git := func(args ...string) (string, error) {
		out, err := runGitEnv(ctx, env, nil, append([]string{"-C", dir}, args...)...)
		return strings.TrimSpace(out), err
	}
	if _, err := git("read-tree", head); err != nil {
		return "", fmt.Errorf("read the tree of %s: %w", head, err)
	}
	for _, path := range paths {
		entry, err := git("ls-tree", base, "--", path)
		if err != nil {
			return "", fmt.Errorf("read %s at %s: %w", path, base, err)
		}
		if entry == "" {
			_, err = git("update-index", "--force-remove", "--", path)
		} else {
			// "<mode> blob <object>\t<path>"
			fields := strings.Fields(entry)
			_, err = git("update-index", "--add", "--cacheinfo", fields[0]+","+fields[2]+","+path)
		}
		if err != nil {
			return "", fmt.Errorf("put %s back as it was at %s: %w", path, base, err)
		}
	}
	tree, err := git("write-tree")
	if err != nil {
		return "", fmt.Errorf("write the tree leaving out %s: %w", strings.Join(paths, ", "), err)
	}
	tip, err := git("-c", "user.name=gavel", "-c", "user.email=gavel@gavel.invalid",
		"commit-tree", tree, "-p", head, "-m", "Leave out "+strings.Join(paths, ", "))
	if err != nil {
		return "", fmt.Errorf("commit leaving out %s: %w", strings.Join(paths, ", "), err)
	}

	if err := s.moveBranch(ctx, repo, dir, branch, head, tip); err != nil {
		return "", fmt.Errorf("leave out files on branch %s of %s: %w", branch, repo.label(), err)
	}
	return tip, nil
}

// ResetRunBranch moves branch, a GitHub repository's run branch at tip, back to head, undoing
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

// moveBranch pushes branch of repo on GitHub from one commit to another, from dir, the
// repository's mirror. The lease refuses a branch that isn't at from.
func (s *Sources) moveBranch(ctx context.Context, repo Repo, dir, branch, from, to string) error {
	header, err := s.authHeader(ctx, repo)
	if err != nil {
		return err
	}
	_, err = runGit(ctx, nil, "-c", header, "-C", dir, "push", "--quiet", "--force-with-lease=refs/heads/"+branch+":"+from,
		"--", s.githubURL(repo), to+":refs/heads/"+branch)
	return err
}

// commitSHA is a full SHA-1 or SHA-256 commit id, which is all a PR's base can be.
var commitSHA = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// PushPRHead fast-forwards the PR's source branch, branch of the repository at headURL, from base,
// the head the run started its turn at, to the one branch bundle holds. The push fails if the
// branch has moved since. It returns the branch's new commit.
func (s *Sources) PushPRHead(ctx context.Context, repo Repo, headURL, branch, base string, bundle io.Reader) (string, error) {
	if _, err := runGit(ctx, nil, "check-ref-format", "refs/heads/"+branch); err != nil || strings.HasPrefix(branch, "-") {
		return "", fmt.Errorf("%q is not a branch name: %v", branch, err)
	}
	if !commitSHA.MatchString(base) {
		return "", fmt.Errorf("the PR's base %q is not a commit SHA", base)
	}
	if repo.Source != "github" {
		return "", fmt.Errorf("repository %s has source %q; only GitHub repositories have PRs", repo.label(), repo.Source)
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
	header, err := s.authHeader(ctx, repo)
	if err != nil {
		return "", err
	}
	if _, err := runGit(ctx, nil, "-c", header, "-C", source, "push", "--quiet",
		"--force-with-lease=refs/heads/"+branch+":"+base, "--", headURL, sha+":refs/heads/"+branch); err != nil {
		return "", fmt.Errorf("push the PR's source branch %s: %w", branch, err)
	}
	return sha, nil
}

// receiveCommits reads the one branch bundle holds into source under a temporary ref, after
// checking it continues from base, and returns its commit and a func that drops the ref.
func receiveCommits(ctx context.Context, source, base string, bundle io.Reader) (string, func(), error) {
	file, err := os.CreateTemp("", "gavel-run-*.bundle")
	if err != nil {
		return "", nil, fmt.Errorf("save the run's commits: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := io.Copy(file, bundle); err != nil {
		_ = file.Close()
		return "", nil, fmt.Errorf("save the run's commits: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", nil, fmt.Errorf("save the run's commits: %w", err)
	}
	heads, err := runGit(ctx, nil, "bundle", "list-heads", file.Name())
	if err != nil {
		return "", nil, fmt.Errorf("read the run's bundle: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(heads), "\n")
	if len(lines) != 1 || lines[0] == "" {
		return "", nil, fmt.Errorf("the run's bundle has %d branches; a run's commits are on one", len(lines))
	}
	sha, ref, _ := strings.Cut(lines[0], " ")
	name := strings.TrimPrefix(ref, "refs/heads/")

	incoming := "refs/gavel/incoming/" + uuid.NewString()
	if _, err := runGit(ctx, nil, "-C", source, "fetch", "--quiet", file.Name(), ref+":"+incoming); err != nil {
		return "", nil, fmt.Errorf("read the run's commits on %s: %w", name, err)
	}
	done := func() { _, _ = runGit(context.WithoutCancel(ctx), nil, "-C", source, "update-ref", "-d", incoming) }
	if _, err := runGit(ctx, nil, "-C", source, "merge-base", "--is-ancestor", base, sha); err != nil {
		done()
		return "", nil, fmt.Errorf("the run's commits on %s don't continue from %s, the commit it started at", name, base)
	}
	return sha, done, nil
}
