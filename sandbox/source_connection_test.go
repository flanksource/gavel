// Tests the mirrors of repositories git connections bring: each is cloned and fetched with its
// connection's remote wherever it moved, kept under the repository's id, and replaces the mirrors
// once named by GitHub repository id.
package sandbox

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	cdbgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAConnectionsRepositoryIsMirroredThroughItsConnection(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	work := newWork(t)
	commitFile(t, work, "README.md", "first")
	git(t, work, "clone", "-q", "--bare", work, filepath.Join(remotes, "api.git"))
	connection := uuid.New()
	var asked []string
	sources := &Sources{DataDir: dataDir, Connection: func(_ context.Context, repo Repo) (*cdbgit.Repository, error) {
		asked = append(asked, repo.RemoteURL)
		return cdbgit.NewRepository(cdbgit.RepositoryOptions{URL: repo.RemoteURL, ProviderType: models.ConnectionTypeGitlab})
	}}
	gitlab := Repo{ID: uuid.New(), Org: uuid.New(), Source: "gitlab", Name: "acme/api", ConnectionID: &connection, RemoteURL: "file://" + filepath.Join(remotes, "api.git")}

	var bundle bytes.Buffer
	_, err := sources.Bundle(context.Background(), gitlab, "refs/heads/main", &bundle)
	require.NoError(t, err)
	assert.Equal(t, "first", unbundle(t, bundle.Bytes(), "README.md"))
	mirror := filepath.Join(dataDir, "mirrors", gitlab.Org.String(), gitlab.ID.String()+".git")
	assert.DirExists(t, mirror, "kept under the repository's id")

	// A new commit on the remote: the mirror fetches it through the connection.
	second := commitFile(t, work, "README.md", "second")
	git(t, work, "push", "-q", filepath.Join(remotes, "api.git"), "main")
	bundle.Reset()
	got, err := sources.Bundle(context.Background(), gitlab, "refs/heads/main", &bundle)
	require.NoError(t, err)
	assert.Equal(t, second, got)
	assert.Equal(t, []string{gitlab.RemoteURL, gitlab.RemoteURL}, asked, "the clone and the fetch each reach the remote through the connection")

	// The project is renamed: the mirror fetches from where the connection now lists it.
	before := gitlab.RemoteURL
	renamed := filepath.Join(remotes, "api-v2.git")
	require.NoError(t, os.Rename(filepath.Join(remotes, "api.git"), renamed))
	third := commitFile(t, work, "README.md", "third")
	git(t, work, "push", "-q", renamed, "main")
	gitlab.RemoteURL = "file://" + renamed
	bundle.Reset()
	got, err = sources.Bundle(context.Background(), gitlab, "refs/heads/main", &bundle)
	require.NoError(t, err)
	assert.Equal(t, third, got)
	assert.Equal(t, []string{before, before, gitlab.RemoteURL}, asked)
}

func TestARepositoryWithoutItsConnectionIsNotMirrored(t *testing.T) {
	sources := &Sources{DataDir: t.TempDir()}
	orphan := Repo{ID: uuid.New(), Org: uuid.New(), Source: "gitlab", Name: "acme/api"}
	_, err := sources.Bundle(context.Background(), orphan, "refs/heads/main", &bytes.Buffer{})
	require.EqualError(t, err, "repository acme/api comes from no git connection any more; add one that brings it")

	connection := uuid.New()
	orphan.ConnectionID = &connection
	_, err = sources.Bundle(context.Background(), orphan, "refs/heads/main", &bytes.Buffer{})
	require.EqualError(t, err, "repository acme/api comes from a git connection, which this server doesn't serve")
}

func TestMirrorsNamedByGitHubRepositoryIDAreRemoved(t *testing.T) {
	dataDir := t.TempDir()
	org := uuid.New().String()
	byGitHubID := filepath.Join(dataDir, "mirrors", org, "42.git")
	byRepo := filepath.Join(dataDir, "mirrors", org, uuid.NewString()+".git")
	for _, dir := range []string{byGitHubID, byRepo} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "objects"), 0o755))
	}

	require.NoError(t, (&Sources{DataDir: dataDir}).RemoveGitHubIDMirrors())
	assert.NoDirExists(t, byGitHubID)
	assert.DirExists(t, byRepo)
	require.NoError(t, (&Sources{DataDir: t.TempDir()}).RemoveGitHubIDMirrors(), "a server with no mirrors yet")
}

func TestAConnectionsRepositoryLandsARunOnItsOwnRemote(t *testing.T) {
	dataDir, remotes := t.TempDir(), t.TempDir()
	work := newWork(t)
	base := commitFile(t, work, "README.md", "first")
	remote := filepath.Join(remotes, "rules.git")
	git(t, work, "clone", "-q", "--bare", work, remote)
	git(t, remote, "branch", "topic", base)
	connection := uuid.New()
	sources := &Sources{DataDir: dataDir, Connection: func(_ context.Context, repo Repo) (*cdbgit.Repository, error) {
		return cdbgit.NewRepository(cdbgit.RepositoryOptions{URL: repo.RemoteURL, ProviderType: models.ConnectionTypeGitlab})
	}}
	azure := Repo{ID: uuid.New(), Org: uuid.New(), Source: "azure_devops", Name: "Platform/rules", ConnectionID: &connection, RemoteURL: "file://" + remote}
	mirror, err := sources.GitDir(context.Background(), azure)
	require.NoError(t, err)

	bundle, tip := runCommits(t, remote, base, "worktree-run")
	bundlePath := filepath.Join(t.TempDir(), "run.bundle")
	require.NoError(t, os.WriteFile(bundlePath, bundle, 0o644))
	git(t, mirror, "fetch", "-q", bundlePath, "worktree-run:refs/heads/gavel/todo-run")
	require.NoError(t, sources.PublishRunBranch(context.Background(), azure, "gavel/todo-run", tip))
	assert.Equal(t, tip, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"), "the run's branch is on the repository's remote")
	require.ErrorIs(t, sources.PublishRunBranch(context.Background(), azure, "gavel/todo-run", tip), ErrBranchExists)

	// A later run continued on the branch: its commits came back on top of the first run's.
	later, laterTip := runCommits(t, mirror, tip, "later-run")
	cameBack(t, mirror, later, "later-run", "gavel/todo-run")
	require.NoError(t, sources.ContinueRunBranch(context.Background(), azure, "gavel/todo-run", tip, laterTip))
	assert.Equal(t, laterTip, git(t, remote, "rev-parse", "refs/heads/gavel/todo-run"), "the run's branch moves forward on the repository's remote")

	turn, turnTip := runCommits(t, remote, base, "topic-turn")
	head, err := sources.PushPRHead(context.Background(), azure, "file://"+remote, "topic", base, bytes.NewReader(turn))
	require.NoError(t, err)
	assert.Equal(t, turnTip, head)
	assert.Equal(t, turnTip, git(t, remote, "rev-parse", "refs/heads/topic"), "the PR's source branch moves on the remote")
}
