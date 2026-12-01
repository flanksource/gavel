// Tests that serve clears the lock files gits killed with its previous process left in every
// repository it keeps.
package sandbox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveStaleLocksClearsEveryRepositoryServeKeeps(t *testing.T) {
	dataDir := t.TempDir()
	org := uuid.NewString()
	mirror := filepath.Join(dataDir, "mirrors", org, "1.git")
	pushed := filepath.Join(dataDir, "repos", org, uuid.NewString()+".git")
	workspace := filepath.Join(dataDir, "workspaces", org, uuid.NewString())
	git(t, dataDir, "init", "-q", "--bare", mirror)
	git(t, dataDir, "init", "-q", "--bare", pushed)
	git(t, dataDir, "init", "-q", workspace)
	// What gits killed with serve's last process leave: ref, packed-refs and index locks, and the
	// commit-graph and multi-pack-index locks of their maintenance.
	stale := []string{
		filepath.Join(mirror, "packed-refs.lock"),
		filepath.Join(mirror, "refs", "heads", "gavel", "run.lock"),
		filepath.Join(mirror, "objects", "info", "commit-graph.lock"),
		filepath.Join(mirror, "objects", "pack", "multi-pack-index.lock"),
		filepath.Join(pushed, "HEAD.lock"),
		filepath.Join(workspace, ".git", "index.lock"),
	}
	// Never git's locks: the loose objects' folders hold none, so they aren't read, and a file
	// outside the repositories isn't git's.
	kept := []string{
		filepath.Join(mirror, "objects", "ab", "cdef.lock"),
		filepath.Join(dataDir, "transcripts", "run.lock"),
	}
	for _, file := range append(append([]string{}, stale...), kept...) {
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, nil, 0o644))
	}

	require.NoError(t, (&Sources{DataDir: dataDir}).RemoveStaleLocks())
	for _, file := range stale {
		assert.NoFileExists(t, file)
	}
	for _, file := range kept {
		assert.FileExists(t, file)
	}
}

func TestRemoveStaleLocksOfAnEmptyDataDir(t *testing.T) {
	require.NoError(t, (&Sources{DataDir: t.TempDir()}).RemoveStaleLocks())
}
