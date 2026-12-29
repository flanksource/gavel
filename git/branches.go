package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// BranchInfo is a local branch with commits not yet in the base branch. Ahead
// and Behind count commits relative to base; Worktree is the path of the
// worktree that has it checked out, empty when none does. Diff is the
// footprint of merge-base(base, branch)..branch. LastCommitAt is the
// committer date of Head, in UTC.
type BranchInfo struct {
	Name         string    `json:"name"`
	Head         string    `json:"head"`
	Ahead        int       `json:"ahead"`
	Behind       int       `json:"behind"`
	Worktree     string    `json:"worktree"`
	Diff         DiffStat  `json:"diff"`
	LastCommitAt time.Time `json:"lastCommitAt"`
}

// BranchRef is one local branch as `git for-each-ref refs/heads` lists it:
// everything about a branch that is read from its ref alone, without
// comparing it to another commit. Upstream is the full ref the branch is
// configured to track (e.g. refs/remotes/origin/main), empty when none; the
// ref itself may no longer exist.
type BranchRef struct {
	Name         string
	Head         string
	Worktree     string
	Upstream     string
	LastCommitAt time.Time
}

// ListBranches lists every local branch of repo, sorted by name.
func ListBranches(repo string) ([]BranchRef, error) {
	out, err := gitOutput(repo, "for-each-ref", "--format=%(refname:short)%00%(objectname)%00%(worktreepath)%00%(upstream)%00%(committerdate:iso-strict)", "refs/heads")
	if err != nil {
		return nil, err
	}
	var branches []BranchRef
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\x00")
		if len(fields) != 5 {
			return nil, fmt.Errorf("git for-each-ref in %s: unexpected line %q", repo, line)
		}
		branch := BranchRef{Name: fields[0], Head: fields[1], Worktree: fields[2], Upstream: fields[3]}
		if branch.LastCommitAt, err = parseCommitTime(fields[4]); err != nil {
			return nil, fmt.Errorf("branch %s in %s: %w", branch.Name, repo, err)
		}
		branches = append(branches, branch)
	}
	return branches, nil
}

// RangeCompare is head measured against base: the commits only in head
// (Ahead) and only in base (Behind), their best common ancestor, and the
// footprint of MergeBase..head. Diff is zero when head has nothing base lacks.
// It is a pure function of the two commits, so it can be cached by them.
type RangeCompare struct {
	MergeBase string
	Ahead     int
	Behind    int
	Diff      DiffStat
}

// CompareRange compares the commit head against the commit base. Both must be
// full commit hashes; neither is resolved as a ref. A hash naming no commit in
// repo is ErrCommitNotFound.
func CompareRange(repo, base, head string) (RangeCompare, error) {
	if !IsValidCommitHash(base) {
		return RangeCompare{}, fmt.Errorf("invalid commit hash %q", base)
	}
	if !IsValidCommitHash(head) {
		return RangeCompare{}, fmt.Errorf("invalid commit hash %q", head)
	}
	for _, sha := range []string{base, head} {
		if err := requireCommit(repo, sha); err != nil {
			return RangeCompare{}, err
		}
	}
	behind, ahead, err := aheadBehind(repo, base, head)
	if err != nil {
		return RangeCompare{}, err
	}
	mergeBase, err := MergeBase(repo, base, head)
	if err != nil {
		return RangeCompare{}, fmt.Errorf("merge base of %s and %s in %s: %w", base, head, repo, err)
	}
	compare := RangeCompare{MergeBase: mergeBase, Ahead: ahead, Behind: behind}
	if ahead == 0 {
		return compare, nil
	}
	if compare.Diff, err = RangeDiffStat(repo, mergeBase, head); err != nil {
		return RangeCompare{}, err
	}
	return compare, nil
}

// CommitTime is the committer date of rev in repo, in UTC.
func CommitTime(repo, rev string) (time.Time, error) {
	if err := ValidateRevision(rev); err != nil {
		return time.Time{}, err
	}
	out, err := gitOutput(repo, "log", "-1", "--format=%cI", "--end-of-options", rev, "--")
	if err != nil {
		return time.Time{}, fmt.Errorf("commit time of %s in %s: %w", rev, repo, err)
	}
	return parseCommitTime(strings.TrimSpace(string(out)))
}

func parseCommitTime(iso string) (time.Time, error) {
	at, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse committer date %q: %w", iso, err)
	}
	return at.UTC(), nil
}

// MergeBase is the full sha of the best common ancestor of a and b. Commits
// that share no history have none: it is then git's empty tree, against which
// everything in either commit counts as added.
func MergeBase(repo, a, b string) (string, error) {
	if err := ValidateRevision(a); err != nil {
		return "", err
	}
	if err := ValidateRevision(b); err != nil {
		return "", err
	}
	out, err := gitOutput(repo, "merge-base", "--end-of-options", a, b)
	// merge-base exits 1, and only 1, when both commits exist but share no history.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return emptyTree(repo)
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// emptyTree is the sha of the tree without files, in repo's object format.
func emptyTree(repo string) (string, error) {
	out, err := gitOutput(repo, "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// RevParse resolves rev to a full commit hash.
// RequireBranch refuses dir unless it has the branch expected checked out; an
// empty expected requires nothing. It guards an operation pinned to a branch
// against the worktree having switched branches under it.
func RequireBranch(dir, expected string) error {
	if expected == "" {
		return nil
	}
	out, err := gitOutput(dir, "branch", "--show-current")
	if err != nil {
		return fmt.Errorf("resolve the branch checked out in %s: %w", dir, err)
	}
	if current := strings.TrimSpace(string(out)); current != expected {
		return fmt.Errorf("%s has %s checked out, but the operation expects branch %q", dir, describeCheckout(current), expected)
	}
	return nil
}

func describeCheckout(branch string) string {
	if branch == "" {
		return "a detached HEAD"
	}
	return fmt.Sprintf("branch %q", branch)
}

func RevParse(repo, rev string) (string, error) {
	if err := ValidateRevision(rev); err != nil {
		return "", err
	}
	out, err := gitOutput(repo, "rev-parse", "--verify", "--quiet", "--end-of-options", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("resolve %q in %s: %w", rev, repo, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// aheadBehind counts the commits only in base (behind) and only in head
// (ahead).
func aheadBehind(repo, base, head string) (behind, ahead int, err error) {
	out, err := gitOutput(repo, "rev-list", "--left-right", "--count", base+"..."+head)
	if err != nil {
		return 0, 0, err
	}
	fields := strings.Fields(string(out))
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("git rev-list --left-right --count %s...%s in %s: unexpected output %q", base, head, repo, out)
	}
	if behind, err = strconv.Atoi(fields[0]); err != nil {
		return 0, 0, fmt.Errorf("parse behind count %q: %w", fields[0], err)
	}
	if ahead, err = strconv.Atoi(fields[1]); err != nil {
		return 0, 0, fmt.Errorf("parse ahead count %q: %w", fields[1], err)
	}
	return behind, ahead, nil
}
