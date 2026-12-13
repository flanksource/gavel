package serve

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/commons/logger"
	"github.com/gliderlabs/ssh"
)

// HookOptions writes a bare repository's receive hooks: shims that exec Shim.
type HookOptions struct {
	Writer func(bareRepo string, shim HookShim) error
	Shim   HookShim
}

// HandleGitReceive handles a git-receive-pack session with a cached bare repo.
// Returns the exit code for the SSH session.
func HandleGitReceive(sess ssh.Session, repoPath string, opts Options, hook HookOptions) int {
	bareRepo, err := prepareReceiveRepo(repoPath, opts.RepoDir, hook)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	lease, err := leaseOffloadRepo(sess.Context(), bareRepo, true, opts.RepoCacheMaxBytes)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	defer releaseOffloadRepo(lease)

	logger.V(1).Infof("exec: git receive-pack %s", bareRepo)
	// Offload pushes carry the job's environment as a push option (remote.EnvPushOption).
	cmd := exec.Command("git", "-c", "receive.advertisePushOptions=true", "receive-pack", bareRepo)
	// The hooks find the repositories a push links in opts.RepoDir.
	cmd.Env = append(os.Environ(), RepoDirEnv+"="+opts.RepoDir)
	cmd.Stdin = sess
	cmd.Stdout = sess
	cmd.Stderr = sess.Stderr()

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			logger.V(1).Infof("git receive-pack exited with code %d", exitErr.ExitCode())
			return exitErr.ExitCode()
		}
		fmt.Fprintf(sess.Stderr(), "git receive-pack failed: %v\n", err)
		return 1
	}
	return 0
}

// prepareReceiveRepo is the bare repository a push to repoPath lands in,
// initialized and with its hooks written for this server's gavel.
func prepareReceiveRepo(repoPath, repoDir string, hook HookOptions) (string, error) {
	bareRepo := filepath.Join(repoDir, repoPath+".git")
	logger.V(2).Infof("Bare repo path: %s", bareRepo)
	// cleanRepoPath already refuses "..", but the bare repository must stay inside
	// repoDir whatever the caller passed.
	if rel, err := filepath.Rel(repoDir, bareRepo); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("repository path %q is outside the repository directory", repoPath)
	}
	if err := ensureBareRepo(bareRepo); err != nil {
		return "", fmt.Errorf("failed to init repo: %w", err)
	}
	logger.V(3).Infof("Writing hooks with gavel path: %s, push config: %q", hook.Shim.GavelPath, hook.Shim.PushConfig)
	if err := hook.Writer(bareRepo, hook.Shim); err != nil {
		return "", fmt.Errorf("failed to write hooks: %w", err)
	}
	return bareRepo, nil
}

// bareRepoInit serializes ensureBareRepo: concurrent first pushes to one
// repository would otherwise race two `git init --bare` on the same path.
var bareRepoInit sync.Mutex

func ensureBareRepo(path string) error {
	bareRepoInit.Lock()
	defer bareRepoInit.Unlock()
	if _, err := os.Stat(filepath.Join(path, "HEAD")); err == nil {
		return nil // already initialized
	}

	logger.Infof("Initializing bare repo at %s", path)
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}

	if out, err := exec.Command("git", "init", "--bare", path).CombinedOutput(); err != nil {
		return fmt.Errorf("git init --bare %s: %w: %s", path, err, strings.TrimSpace(string(out)))
	}
	return nil
}
