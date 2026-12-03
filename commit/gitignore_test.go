package commit

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/gavel/verify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestResolveGitRoot_FromSubdir confirms a subdirectory resolves to the
// repository top-level, which the commit flow relies on to normalize WorkDir.
func TestResolveGitRoot_FromSubdir(t *testing.T) {
	repo := initCommitRepo(t)
	sub := filepath.Join(repo, "a", "b")
	require.NoError(t, os.MkdirAll(sub, 0o755))

	got, err := resolveGitRoot(sub)
	require.NoError(t, err)

	wantRoot, err := filepath.EvalSymlinks(repo)
	require.NoError(t, err)
	gotRoot, err := filepath.EvalSymlinks(got)
	require.NoError(t, err)
	assert.Equal(t, wantRoot, gotRoot)
}

// TestResolveGitRoot_NotARepo fails loudly outside a git repository rather than
// returning a silent empty/zero value.
func TestResolveGitRoot_NotARepo(t *testing.T) {
	_, err := resolveGitRoot(t.TempDir())
	require.Error(t, err)
}

// TestUnstageGitIgnored_InWorktree is the headline regression: a tracked file
// that the repo's .gitignore excludes must be stripped from the commit even when
// gavel runs inside a linked git worktree (where .git is a file, not a dir).
func TestUnstageGitIgnored_InWorktree(t *testing.T) {
	main := initCommitRepo(t)
	writeFileInDir(t, main, "dist/bundle.js", "old\n")
	writeFile(t, main, ".gitignore", "dist/\n")
	gitRun(t, main, "add", "-f", "dist/bundle.js")
	gitRun(t, main, "add", ".gitignore")
	gitRun(t, main, "commit", "-m", "seed tracked-but-ignored bundle")

	wt := filepath.Join(t.TempDir(), "wt")
	gitRun(t, main, "worktree", "add", wt, "HEAD")
	require.FileExists(t, filepath.Join(wt, ".git"), "worktree records .git as a file")

	writeFileInDir(t, wt, "dist/bundle.js", "new\n")

	require.NoError(t, stageFiles(context.Background(), wt, StageUnstaged, verify.CommitConfig{}))

	assert.NotContains(t, mustStagedFiles(t, wt), "dist/bundle.js",
		"tracked-but-gitignored file must be stripped from the commit inside a worktree")
}
