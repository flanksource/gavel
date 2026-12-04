package serve

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/gliderlabs/ssh"
)

// HookOptions writes a bare repository's post-receive hook for the gavel binary at GavelPath.
type HookOptions struct {
	Writer    func(bareRepo, gavelPath string) error
	GavelPath string
}

// HandleGitReceive handles a git-receive-pack session with a cached bare repo.
// Returns the exit code for the SSH session.
func HandleGitReceive(sess ssh.Session, repoPath, repoDir string, hook HookOptions) int {
	bareRepo := filepath.Join(repoDir, repoPath+".git")
	logger.V(2).Infof("Bare repo path: %s", bareRepo)
	// cleanRepoPath already refuses "..", but the bare repository must stay inside
	// repoDir whatever the caller passed.
	if rel, err := filepath.Rel(repoDir, bareRepo); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		fmt.Fprintf(sess.Stderr(), "repository path %q is outside the repository directory\n", repoPath)
		return 1
	}

	if err := ensureBareRepo(bareRepo); err != nil {
		fmt.Fprintf(sess.Stderr(), "failed to init repo: %v\n", err)
		return 1
	}

	logger.V(3).Infof("Writing hook with gavel path: %s", hook.GavelPath)
	if err := hook.Writer(bareRepo, hook.GavelPath); err != nil {
		fmt.Fprintf(sess.Stderr(), "failed to write hook: %v\n", err)
		return 1
	}

	logger.V(1).Infof("exec: git receive-pack %s", bareRepo)
	// Offload pushes carry the job's environment as a push option (remote.EnvPushOption).
	cmd := exec.Command("git", "-c", "receive.advertisePushOptions=true", "receive-pack", bareRepo)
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

func ensureBareRepo(path string) error {
	if _, err := os.Stat(filepath.Join(path, "HEAD")); err == nil {
		return nil // already initialized
	}

	logger.Infof("Initializing bare repo at %s", path)
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}

	cmd := exec.Command("git", "init", "--bare", path)
	return cmd.Run()
}
