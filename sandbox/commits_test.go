// Tests a run's commits on serve: a run's branch becomes the repository's, a run branch is found
// by its tip, a PR's source branch is fast-forwarded, and files are left out of a landing.
package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runCommits commits on a new branch of a clone of source and returns a bundle of the branch's
// commits since base, and its tip.
func runCommits(t *testing.T, source, base string, branches ...string) ([]byte, string) {
	t.Helper()
	work := t.TempDir()
	git(t, work, "clone", "-q", source, ".")
	var tip string
	for _, branch := range branches {
		git(t, work, "checkout", "-q", "-b", branch, base)
		tip = commitFile(t, work, "fix.txt", "fixed on "+branch)
	}
	args := append([]string{"bundle", "create", filepath.Join(work, "run.bundle")}, branches...)
	git(t, work, append(args, "^"+base)...)
	data, err := os.ReadFile(filepath.Join(work, "run.bundle"))
	require.NoError(t, err)
	return data, tip
}

func TestPushPRHeadFastForwardsTheSourceBranch(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	org, repo := uuid.New(), uuid.New()
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	remote := filepath.Join(remotes, "acme", "app.git")
	git(t, work, "clone", "-q", "--bare", work, remote)
	git(t, remote, "branch", "topic", base)
	sources := &Sources{
		DataDir:   dataDir,
		GitHubURL: "file://" + remotes,
		Token:     func(context.Context, int64) (string, error) { return "installation-token", nil },
	}
	github := Repo{ID: repo, Org: org, Source: "github", Name: "acme/app", GitHubRepoID: 42, InstallationID: 7}
	_, err := sources.Checkout(context.Background(), github)
	require.NoError(t, err)

	bundle, tip := runCommits(t, remote, base, "topic-turn")
	head, err := sources.PushPRHead(context.Background(), github, "file://"+remote, "topic", base, bytes.NewReader(bundle))
	require.NoError(t, err)
	assert.Equal(t, tip, head)
	assert.Equal(t, tip, git(t, remote, "rev-parse", "refs/heads/topic"))

	stale, _ := runCommits(t, remote, base, "another-turn")
	_, err = sources.PushPRHead(context.Background(), github, "file://"+remote, "topic", base, bytes.NewReader(stale))
	require.Error(t, err, "a branch that moved since the job saw it isn't pushed over")
	assert.Contains(t, err.Error(), "push the PR's source branch topic")
	assert.Equal(t, tip, git(t, remote, "rev-parse", "refs/heads/topic"))
}

func TestPushPRHeadRefusesABaseThatIsNotACommitSHA(t *testing.T) {
	sources := &Sources{DataDir: t.TempDir()}
	github := Repo{ID: uuid.New(), Org: uuid.New(), Source: "github", Name: "acme/app"}
	for _, base := range []string{"", "main", "HEAD~1", "--upload-pack=touch /tmp/pwned", strings.Repeat("g", 40)} {
		_, err := sources.PushPRHead(context.Background(), github, "https://github.com/acme/app", "topic", base, strings.NewReader(""))
		require.EqualError(t, err, fmt.Sprintf("the PR's base %q is not a commit SHA", base))
	}
}

// cameBack fetches the branch from of bundle into repo as branch, as a run's commits come back on
// its branch.
func cameBack(t *testing.T, repo string, bundle []byte, from, branch string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "run.bundle")
	require.NoError(t, os.WriteFile(path, bundle, 0o644))
	git(t, repo, "fetch", "-q", path, from+":refs/heads/"+branch)
}

func TestARunBranchIsFoundByTheRunsHeadItCarries(t *testing.T) {
	dataDir := t.TempDir()
	org, repo, todo, run := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	bare := filepath.Join(dataDir, "repos", org.String(), repo.String()+".git")
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	git(t, work, "clone", "-q", "--bare", work, bare)
	sources := &Sources{DataDir: dataDir}
	pushed := Repo{ID: repo, Org: org, Source: "push", Name: "app"}

	branch := RunBranch(todo, run)
	assert.Equal(t, "gavel/"+todo.String()[:8]+"-"+run.String()[:8], branch)
	bundle, tip := runCommits(t, bare, base, "worktree-run")
	cameBack(t, bare, bundle, "worktree-run", branch)
	other, _ := runCommits(t, bare, base, "other-run")
	cameBack(t, bare, other, "other-run", RunBranch(todo, uuid.New()))

	found, at, err := sources.RunBranchCarrying(context.Background(), pushed, todo, tip)
	require.NoError(t, err)
	assert.Equal(t, branch, found, "the run branch whose tip is the run's head")
	assert.Equal(t, tip, at)

	// A commit on top of the run's, such as one taking files out of its pull request.
	removal := t.TempDir()
	git(t, removal, "clone", "-q", "--branch", branch, bare, ".")
	moved := commitFile(t, removal, "notes.md", "put back")
	git(t, removal, "push", "-q", "origin", "HEAD:refs/heads/"+branch)
	found, at, err = sources.RunBranchCarrying(context.Background(), pushed, todo, tip)
	require.NoError(t, err)
	assert.Equal(t, branch, found, "the run branch that moved on past the run's head")
	assert.Equal(t, moved, at)

	second := RunBranch(todo, uuid.New())
	git(t, removal, "push", "-q", "origin", "HEAD:refs/heads/"+second)
	_, _, err = sources.RunBranchCarrying(context.Background(), pushed, todo, tip)
	require.ErrorIs(t, err, ErrNoRunBranch)
	require.EqualError(t, err, fmt.Sprintf("no run branch holds the run's commits: todo %s's branches in app that carry %s are 2, not one", todo, tip))
	found, _, err = sources.RunBranchCarrying(context.Background(), pushed, todo, moved)
	require.NoError(t, err, "a branch whose tip is the run's head is the run's, whatever else carries it")
	assert.Contains(t, []string{branch, second}, found)
	git(t, removal, "push", "-q", "origin", "--delete", second)

	stranger := uuid.New()
	_, _, err = sources.RunBranchCarrying(context.Background(), pushed, stranger, tip)
	require.ErrorIs(t, err, ErrNoRunBranch)
	require.EqualError(t, err, fmt.Sprintf("no run branch holds the run's commits: none of todo %s's branches in app carries %s", stranger, tip))

	subjects, err := sources.CommitSubjects(context.Background(), pushed, base, tip)
	require.NoError(t, err)
	assert.Len(t, subjects, 1)
	_, err = sources.CommitSubjects(context.Background(), pushed, "--output=/tmp/x", tip)
	require.EqualError(t, err, `commit "--output=/tmp/x" can't start with "-"`)
}

func TestLeaveOutPutsFilesBackAsTheRunFoundThem(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	org, repo := uuid.New(), uuid.New()
	work := newWork(t)
	commitFile(t, work, "README.md", "first")
	base := commitFile(t, work, "go.mod", "module app")
	remote := filepath.Join(remotes, "acme", "app.git")
	git(t, work, "clone", "-q", "--bare", work, remote)
	sources := &Sources{
		DataDir:   dataDir,
		GitHubURL: "file://" + remotes,
		Token:     func(context.Context, int64) (string, error) { return "installation-token", nil },
	}
	github := Repo{ID: repo, Org: org, Source: "github", Name: "acme/app", GitHubRepoID: 42, InstallationID: 7}
	_, err := sources.Checkout(context.Background(), github)
	require.NoError(t, err)

	// The run edits go.mod, adds fix.go and notes.md, and deletes README.md.
	run := t.TempDir()
	git(t, run, "clone", "-q", remote, ".")
	git(t, run, "checkout", "-q", "-b", "run")
	commitFile(t, run, "go.mod", "module app\n\ngo 1.25")
	commitFile(t, run, "fix.go", "package app")
	commitFile(t, run, "notes.md", "scratch")
	commitFile(t, run, "my notes.md", "more scratch")
	git(t, run, "rm", "-q", "README.md")
	git(t, run, "commit", "-q", "-m", "drop the readme")
	head := git(t, run, "rev-parse", "HEAD")
	git(t, run, "push", "-q", "origin", "HEAD:refs/heads/gavel/todo-run")

	pushed := Repo{ID: uuid.New(), Org: org, Source: "push", Name: "tool"}
	_, err = sources.LeaveOut(context.Background(), pushed, "gavel/todo-run", base, head, []string{"notes.md"})
	require.EqualError(t, err, `repository tool has source "push", which has no pull requests to land a run as`)
	_, err = sources.LeaveOut(context.Background(), github, "gavel/todo-run", base, head, []string{"main.go"})
	require.ErrorIs(t, err, ErrInvalidLeaveOut)
	require.EqualError(t, err, `can't leave those files out: the branch didn't change main.go`)
	_, err = sources.LeaveOut(context.Background(), github, "gavel/todo-run", base, head, []string{"go.mod", "fix.go", "notes.md", "my notes.md", "README.md"})
	require.ErrorIs(t, err, ErrInvalidLeaveOut)
	require.EqualError(t, err, "can't leave those files out: that is every file the branch changed, leaving nothing to land")

	tip, err := sources.LeaveOut(context.Background(), github, "gavel/todo-run", base, head, []string{"notes.md", "my notes.md", "README.md", "go.mod"})
	require.NoError(t, err)
	assert.Equal(t, tip, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"), "the branch on GitHub carries it")
	assert.Equal(t, head, git(t, remote, "rev-parse", tip+"^"), "on top of the run's commits")
	assert.Equal(t, "Leave out notes.md, my notes.md, README.md, go.mod", git(t, remote, "log", "-1", "--format=%s", tip))
	assert.Equal(t, "fix.go", git(t, remote, "diff", "--name-only", base, tip), "only the kept file differs from where the run started")

	_, err = sources.LeaveOut(context.Background(), github, "gavel/todo-run", base, head, []string{"notes.md"})
	require.Error(t, err, "a branch that moved past head isn't pushed over")
	assert.Contains(t, err.Error(), "leave out files on branch gavel/todo-run of acme/app")
	assert.Equal(t, tip, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"))

	require.Error(t, sources.ResetRunBranch(context.Background(), github, "gavel/todo-run", head, base), "a branch not at the given tip isn't moved")
	require.NoError(t, sources.ResetRunBranch(context.Background(), github, "gavel/todo-run", tip, head))
	assert.Equal(t, head, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"), "back at the run's head")
}

func TestPublishRunBranchPutsARunsBranchOnGitHub(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	org, repo := uuid.New(), uuid.New()
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	remote := filepath.Join(remotes, "acme", "app.git")
	git(t, work, "clone", "-q", "--bare", work, remote)
	sources := &Sources{
		DataDir:   dataDir,
		GitHubURL: "file://" + remotes,
		Token:     func(context.Context, int64) (string, error) { return "installation-token", nil },
	}
	github := Repo{ID: repo, Org: org, Source: "github", Name: "acme/app", GitHubRepoID: 42, InstallationID: 7}
	mirror, err := sources.GitDir(context.Background(), github)
	require.NoError(t, err)
	bundle, tip := runCommits(t, remote, base, "worktree-run")
	bundlePath := filepath.Join(t.TempDir(), "run.bundle")
	require.NoError(t, os.WriteFile(bundlePath, bundle, 0o644))
	// The run's commits came back to the mirror on the run's branch, as captain's substrate
	// sandbox brings them back.
	git(t, mirror, "fetch", "-q", bundlePath, "worktree-run:refs/heads/gavel/todo-run")

	// A refresh of the mirror by another run prunes the branch GitHub doesn't have yet; its commits
	// stay.
	git(t, mirror, "update-ref", "-d", "refs/heads/gavel/todo-run")

	require.NoError(t, sources.PublishRunBranch(context.Background(), github, "gavel/todo-run", tip))
	assert.Equal(t, tip, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"), "the branch is on GitHub")

	err = sources.PublishRunBranch(context.Background(), github, "gavel/todo-run", tip)
	require.ErrorIs(t, err, ErrBranchExists, "a branch already on GitHub is never moved")
}

func TestPublishRunBranchPutsAPushedRepositorysBranchAtTheRunsHead(t *testing.T) {
	sources := &Sources{DataDir: t.TempDir()}
	pushed := Repo{ID: uuid.New(), Org: uuid.New(), Source: "push", Name: "app"}
	dir, err := sources.GitDir(context.Background(), pushed)
	require.NoError(t, err)
	work := newWork(t)
	tip := commitFile(t, work, "README.md", "first")
	git(t, work, "clone", "-q", "--bare", work, dir)

	require.NoError(t, sources.PublishRunBranch(context.Background(), pushed, "gavel/todo-run", tip))
	assert.Equal(t, tip, git(t, dir, "rev-parse", "refs/heads/gavel/todo-run"))
}

func TestRunBranchOfIsATodosRunBranch(t *testing.T) {
	todo := uuid.New()
	assert.True(t, RunBranchOf(todo, RunBranch(todo, uuid.New())))
	assert.False(t, RunBranchOf(todo, RunBranch(uuid.New(), uuid.New())), "another todo's run branch")
	assert.False(t, RunBranchOf(todo, "main"))
}

// A later run of a todo that continued on a run's branch moves it forward on GitHub from where the
// run found it. A branch that moved on GitHub since, or a run that didn't build on it, is never
// pushed over.
func TestContinueRunBranchFastForwardsARunsBranchOnGitHub(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	org, repo := uuid.New(), uuid.New()
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	remote := filepath.Join(remotes, "acme", "app.git")
	git(t, work, "clone", "-q", "--bare", work, remote)
	sources := &Sources{
		DataDir:   dataDir,
		GitHubURL: "file://" + remotes,
		Token:     func(context.Context, int64) (string, error) { return "installation-token", nil },
	}
	github := Repo{ID: repo, Org: org, Source: "github", Name: "acme/app", GitHubRepoID: 42, InstallationID: 7}
	mirror, err := sources.GitDir(context.Background(), github)
	require.NoError(t, err)
	first, tip := runCommits(t, mirror, base, "first-run")
	cameBack(t, mirror, first, "first-run", "gavel/todo-run")
	require.NoError(t, sources.PublishRunBranch(context.Background(), github, "gavel/todo-run", tip))

	// The later run's commits came back on the same branch, on top of the first run's.
	second, head := runCommits(t, mirror, tip, "second-run")
	cameBack(t, mirror, second, "second-run", "gavel/todo-run")
	require.NoError(t, sources.ContinueRunBranch(context.Background(), github, "gavel/todo-run", tip, head))
	assert.Equal(t, head, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"), "the branch moved forward on GitHub")
	require.NoError(t, sources.ContinueRunBranch(context.Background(), github, "gavel/todo-run", head, head), "a run that committed nothing leaves the branch")

	stale, staleHead := runCommits(t, mirror, tip, "stale-run")
	cameBack(t, mirror, stale, "stale-run", "gavel/stale-run")
	err = sources.ContinueRunBranch(context.Background(), github, "gavel/todo-run", tip, staleHead)
	require.Error(t, err, "a branch that moved past where the run found it isn't pushed over")
	assert.Contains(t, err.Error(), "move branch gavel/todo-run of acme/app on its remote from "+tip+" to "+staleHead+
		" (if the branch moved on its remote since the run started, run the todo on a new branch)")
	assert.Equal(t, head, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"))

	sideways, sidewaysHead := runCommits(t, mirror, base, "sideways-run")
	cameBack(t, mirror, sideways, "sideways-run", "gavel/sideways-run")
	err = sources.ContinueRunBranch(context.Background(), github, "gavel/todo-run", head, sidewaysHead)
	require.EqualError(t, err, "branch gavel/todo-run of acme/app is at "+head+", and the run's head "+sidewaysHead+
		" doesn't build on it: a run's branch only moves forward")
	assert.Equal(t, head, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"))
}

func TestContinueRunBranchMovesAPushedRepositorysBranchForward(t *testing.T) {
	sources := &Sources{DataDir: t.TempDir()}
	pushed := Repo{ID: uuid.New(), Org: uuid.New(), Source: "push", Name: "app"}
	dir, err := sources.GitDir(context.Background(), pushed)
	require.NoError(t, err)
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	git(t, work, "clone", "-q", "--bare", work, dir)
	first, tip := runCommits(t, dir, base, "first-run")
	cameBack(t, dir, first, "first-run", "gavel/todo-run")
	second, head := runCommits(t, dir, tip, "second-run")
	cameBack(t, dir, second, "second-run", "gavel/todo-run")

	require.NoError(t, sources.ContinueRunBranch(context.Background(), pushed, "gavel/todo-run", tip, head))
	assert.Equal(t, head, git(t, dir, "rev-parse", "refs/heads/gavel/todo-run"))

	sideways, sidewaysHead := runCommits(t, dir, base, "sideways-run")
	cameBack(t, dir, sideways, "sideways-run", "gavel/sideways-run")
	err = sources.ContinueRunBranch(context.Background(), pushed, "gavel/todo-run", head, sidewaysHead)
	require.EqualError(t, err, "branch gavel/todo-run of app is at "+head+", and the run's head "+sidewaysHead+
		" doesn't build on it: a run's branch only moves forward")
	assert.Equal(t, head, git(t, dir, "rev-parse", "refs/heads/gavel/todo-run"))
}

func TestRunBranchTipIsWhereTheRepositoryHasTheBranch(t *testing.T) {
	sources := &Sources{DataDir: t.TempDir()}
	pushed := Repo{ID: uuid.New(), Org: uuid.New(), Source: "push", Name: "app"}
	dir, err := sources.GitDir(context.Background(), pushed)
	require.NoError(t, err)
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	git(t, work, "clone", "-q", "--bare", work, dir)
	run, tip := runCommits(t, dir, base, "first-run")
	cameBack(t, dir, run, "first-run", "gavel/todo-run")

	got, err := sources.RunBranchTip(context.Background(), pushed, "gavel/todo-run")
	require.NoError(t, err)
	assert.Equal(t, tip, got)

	_, err = sources.RunBranchTip(context.Background(), pushed, "gavel/gone")
	require.EqualError(t, err, "branch gavel/gone of app is gone, so a run can't continue on it: run the todo on a new branch")
}
