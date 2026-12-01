// Tests that serve's git leaves no lock files behind: a cancelled git removes its own, and its
// maintenance never outlives the command that started it.
package sandbox

import (
	"bufio"
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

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
