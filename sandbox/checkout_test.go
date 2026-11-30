// Tests workspace checkouts: serve keeps a read-only working tree of a repository's default
// branch, refreshed on each call (a GitHub one's mirror at most once a minute), with symlinks
// written as plain files.
package sandbox

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckoutKeepsTheDefaultBranchCurrent(t *testing.T) {
	dataDir := t.TempDir()
	org, repo := uuid.New(), uuid.New()
	bare := filepath.Join(dataDir, "repos", org.String(), repo.String()+".git")
	work := newWork(t)
	commitFile(t, work, ".gavel.yaml", "todos: {}\n")
	require.NoError(t, os.Symlink("/etc/hostname", filepath.Join(work, "leak.yaml")))
	git(t, work, "add", "leak.yaml")
	git(t, work, "commit", "-q", "-m", "a symlink out of the tree")
	git(t, work, "clone", "-q", "--bare", work, bare)
	sources := &Sources{DataDir: dataDir}
	target := Repo{ID: repo, Org: org, Source: "push"}

	checkout, err := sources.Checkout(context.Background(), target)
	require.NoError(t, err)
	dir := checkout.Dir
	assert.Equal(t, filepath.Join(dataDir, "workspaces", org.String(), repo.String()), dir)
	assert.Equal(t, git(t, work, "rev-parse", "HEAD"), checkout.SHA)
	config, err := os.ReadFile(filepath.Join(dir, ".gavel.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "todos: {}\n", string(config))

	info, err := os.Lstat(filepath.Join(dir, "leak.yaml"))
	require.NoError(t, err)
	assert.True(t, info.Mode().IsRegular(), "a committed symlink is a plain file holding its target")
	leak, err := os.ReadFile(filepath.Join(dir, "leak.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "/etc/hostname", string(leak))

	commitFile(t, work, ".gavel.yaml", "todos: {lifecycle: custom}\n")
	git(t, work, "push", "-q", bare, "main")
	checkout, err = sources.Checkout(context.Background(), target)
	require.NoError(t, err)
	assert.Equal(t, git(t, work, "rev-parse", "HEAD"), checkout.SHA)
	config, err = os.ReadFile(filepath.Join(checkout.Dir, ".gavel.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "todos: {lifecycle: custom}\n", string(config), "the checkout follows the default branch")
}

func TestCheckoutRemovesTheLocksOfAKilledGit(t *testing.T) {
	dataDir := t.TempDir()
	org, repo := uuid.New(), uuid.New()
	bare := filepath.Join(dataDir, "repos", org.String(), repo.String()+".git")
	work := newWork(t)
	commitFile(t, work, ".gavel.yaml", "todos: {}\n")
	git(t, work, "clone", "-q", "--bare", work, bare)
	sources := &Sources{DataDir: dataDir}
	target := Repo{ID: repo, Org: org, Source: "push"}
	checkout, err := sources.Checkout(context.Background(), target)
	require.NoError(t, err)

	// A git killed mid-checkout leaves the index locked, and one killed mid-fetch a ref.
	locks := []string{
		filepath.Join(checkout.Dir, ".git", "index.lock"),
		filepath.Join(checkout.Dir, ".git", "refs", "remotes", "origin", "main.lock"),
	}
	for _, lock := range locks {
		require.NoError(t, os.MkdirAll(filepath.Dir(lock), 0o755))
		require.NoError(t, os.WriteFile(lock, nil, 0o644))
	}
	commitFile(t, work, ".gavel.yaml", "todos: {lifecycle: custom}\n")
	git(t, work, "push", "-q", bare, "main")

	checkout, err = sources.Checkout(context.Background(), target)
	require.NoError(t, err)
	assert.Equal(t, git(t, work, "rev-parse", "HEAD"), checkout.SHA)
	config, err := os.ReadFile(filepath.Join(checkout.Dir, ".gavel.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "todos: {lifecycle: custom}\n", string(config))
	for _, lock := range locks {
		assert.NoFileExists(t, lock)
	}
}

func TestCheckoutOfAnEmptyRepository(t *testing.T) {
	dataDir := t.TempDir()
	org, repo := uuid.New(), uuid.New()
	bare := filepath.Join(dataDir, "repos", org.String(), repo.String()+".git")
	git(t, t.TempDir(), "init", "-q", "--bare", bare)

	_, err := (&Sources{DataDir: dataDir}).Checkout(context.Background(), Repo{ID: repo, Org: org, Source: "push", Name: "demo"})
	require.EqualError(t, err, "repository demo has no default branch yet: push a branch to it first")
}

func TestCheckoutFetchesAGitHubRepositoryAtMostOnceAMinute(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	org, repo := uuid.New(), uuid.New()
	work := newWork(t)
	first := commitFile(t, work, ".gavel.yaml", "todos: {}\n")
	remote := filepath.Join(remotes, "acme", "app.git")
	git(t, work, "clone", "-q", "--bare", work, remote)

	var fetches int
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	sources := &Sources{
		DataDir:   dataDir,
		GitHubURL: "file://" + remotes,
		Token: func(context.Context, int64) (string, error) {
			fetches++
			return "installation-token", nil
		},
		now: func() time.Time { return now },
	}
	github := Repo{ID: repo, Org: org, Source: "github", Name: "acme/app", GitHubRepoID: 42, InstallationID: 7}

	checkout, err := sources.Checkout(context.Background(), github)
	require.NoError(t, err)
	assert.Equal(t, first, checkout.SHA)
	assert.Equal(t, 1, fetches)

	second := commitFile(t, work, ".gavel.yaml", "todos: {lifecycle: custom}\n")
	git(t, work, "push", "-q", remote, "main")
	now = now.Add(59 * time.Second)
	checkout, err = sources.Checkout(context.Background(), github)
	require.NoError(t, err)
	assert.Equal(t, first, checkout.SHA, "a checkout within a minute of the last fetch reads the mirror as it is")
	assert.Equal(t, 1, fetches)

	now = now.Add(2 * time.Second)
	checkout, err = sources.Checkout(context.Background(), github)
	require.NoError(t, err)
	assert.Equal(t, second, checkout.SHA, "a minute after the last fetch, a checkout fetches again")
	assert.Equal(t, 2, fetches)
}
