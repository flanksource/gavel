// Tests branch lookups: a repository's branches and its default, and the commit a branch a member
// picked is at, refusing names that aren't branches of the repository.
package sandbox

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBranchesListTheRepositorysBranches(t *testing.T) {
	dataDir := t.TempDir()
	org, repo := uuid.New(), uuid.New()
	bare := filepath.Join(dataDir, "repos", org.String(), repo.String()+".git")
	work := newWork(t)
	commitFile(t, work, "README.md", "main\n")
	git(t, work, "checkout", "-q", "-b", "feat/x")
	commitFile(t, work, "README.md", "feature\n")
	git(t, work, "checkout", "-q", "main")
	git(t, work, "clone", "-q", "--bare", work, bare)
	sources := &Sources{DataDir: dataDir}
	target := Repo{ID: repo, Org: org, Source: "push", Name: "app"}

	branches, err := sources.Branches(context.Background(), target)
	require.NoError(t, err)
	assert.Equal(t, Branches{Default: "main", Names: []string{"feat/x", "main"}}, branches)

	sha, err := sources.BranchCommit(context.Background(), target, "feat/x")
	require.NoError(t, err)
	assert.Equal(t, git(t, work, "rev-parse", "feat/x"), sha)

	_, err = sources.BranchCommit(context.Background(), target, "nope")
	require.EqualError(t, err, `unknown branch "nope": app has no such branch`)
	require.ErrorIs(t, err, ErrUnknownBranch)
	_, err = sources.BranchCommit(context.Background(), target, "--upload-pack=x")
	require.EqualError(t, err, `unknown branch "--upload-pack=x": not a valid branch name`)
	_, err = sources.BranchCommit(context.Background(), target, "")
	require.EqualError(t, err, `unknown branch "": not a valid branch name`)
}

func TestCommitResolvesWhatAMemberNames(t *testing.T) {
	dataDir := t.TempDir()
	org, repo := uuid.New(), uuid.New()
	bare := filepath.Join(dataDir, "repos", org.String(), repo.String()+".git")
	work := newWork(t)
	commitFile(t, work, "README.md", "main\n")
	commitFile(t, work, ".gavel.yaml", "test: {shards: 2}\n")
	main := git(t, work, "rev-parse", "HEAD")
	git(t, work, "tag", "-a", "v1", "-m", "v1")
	git(t, work, "checkout", "-q", "-b", "feat/x")
	commitFile(t, work, "README.md", "feature\n")
	feature := git(t, work, "rev-parse", "HEAD")
	git(t, work, "checkout", "-q", "--detach")
	commitFile(t, work, "README.md", "fork\n")
	fork := git(t, work, "rev-parse", "HEAD")
	git(t, work, "checkout", "-q", "main")
	git(t, work, "clone", "-q", "--bare", work, bare)
	git(t, work, "push", "-q", bare, feature+":refs/pull/1/head", fork+":refs/pull/2/head")
	sources := &Sources{DataDir: dataDir}
	target := Repo{ID: repo, Org: org, Source: "push", Name: "app"}

	for ref, want := range map[string]Commit{
		"main":              {"refs/heads/main", main},
		"feat/x":            {"refs/heads/feat/x", feature},
		"refs/heads/feat/x": {"refs/heads/feat/x", feature},
		"v1":                {"refs/tags/v1", main},
		"refs/tags/v1":      {"refs/tags/v1", main},
		feature:             {"refs/heads/feat/x", feature},
		feature[:8]:         {"refs/heads/feat/x", feature},
		"pull/1/head":       {"refs/heads/feat/x", feature},
		"refs/pull/1/head":  {"refs/heads/feat/x", feature},
	} {
		got, err := sources.Commit(context.Background(), target, ref)
		require.NoError(t, err, ref)
		assert.Equal(t, want, got, ref)
	}
	for ref, message := range map[string]string{
		"":                      "has no such branch or tag",
		"nope":                  "has no such branch or tag",
		"main~1":                "has no such branch or tag",
		"--output=/tmp/x":       "has no such branch or tag",
		"refs/heads/v1":         "has no such branch or tag",
		"pull/9/head":           "has no such commit",
		strings.Repeat("0", 40): "has no such commit",
		"pull/2/head":           "is on no branch or tag of app",
		fork:                    "is on no branch or tag of app",
	} {
		_, err := sources.Commit(context.Background(), target, ref)
		require.ErrorIs(t, err, ErrUnknownRef, ref)
		assert.ErrorContains(t, err, message, ref)
	}

	data, err := sources.File(context.Background(), target, feature, ".gavel.yaml")
	require.NoError(t, err)
	assert.Equal(t, "test: {shards: 2}\n", string(data))
	data, err = sources.File(context.Background(), target, feature, "missing")
	require.NoError(t, err)
	assert.Nil(t, data)
	_, err = sources.File(context.Background(), target, "main", ".gavel.yaml")
	require.ErrorContains(t, err, "is not a commit SHA")
}
