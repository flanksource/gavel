// Tests that serve's git leaves no lock files behind: a cancelled git removes its own, its
// maintenance never outlives the command that started it, and serve clears what a killed git left.
package sandbox

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACancelledGitRemovesItsLocks(t *testing.T) {
	work := newWork(t)
	sha := commitFile(t, work, "a.txt", "a\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := gitCommand(ctx, nil, "-C", work, "update-ref", "--stdin")
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())

	// A prepared transaction holds its refs' locks until it commits or git exits.
	_, err = io.WriteString(stdin, "start\ncreate refs/heads/held "+sha+"\nprepare\n")
	require.NoError(t, err)
	replies := bufio.NewScanner(stdout)
	for _, want := range []string{"start: ok", "prepare: ok"} {
		require.True(t, replies.Scan(), "git update-ref answers %q", want)
		require.Equal(t, want, replies.Text())
	}
	lock := filepath.Join(work, ".git", "refs", "heads", "held.lock")
	require.FileExists(t, lock)

	cancel()
	require.Error(t, cmd.Wait(), "the cancelled git is stopped")
	assert.NoFileExists(t, lock, "a git stopped by a cancelled request removes its locks")
}

func TestGitCommandFinishesMaintenanceBeforeItReturns(t *testing.T) {
	// Maintenance a git starts after writing runs in the background by default, holding locks
	// after the command has returned.
	for _, key := range []string{"gc.autoDetach", "maintenance.autoDetach"} {
		value, err := runGit(context.Background(), nil, "config", "--get", key)
		require.NoError(t, err, key)
		assert.Equal(t, "false", strings.TrimSpace(value), key)
	}
}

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
