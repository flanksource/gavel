package verify

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/flanksource/commons/logger"
)

// RunHookStep runs one step in workDir with its connections, writing what it
// prints to out.
func RunHookStep(workDir, name string, step HookStep, out io.Writer) error {
	uses := HookUses{Hook: name, WorkDir: workDir, Uses: step.Connections}
	return WithHookConnections(context.Background(), uses, func(env []string) error {
		cmd := exec.Command("sh", "-c", step.Run)
		cmd.Dir, cmd.Stdout, cmd.Stderr = workDir, out, out
		cmd.Env = append(os.Environ(), env...)
		return cmd.Run()
	})
}

// RunPushHooks executes each HookStep sequentially as a shell command
// rooted at workDir. Used by `gavel test` to run the `pre:` and `post:`
// lists from .gavel.yaml around the test run.
//
// Semantics:
//   - Each step runs via `sh -c` so users can use pipes, &&, redirects, etc.
//   - cmd.Dir = workDir (the repo root or the pushed worktree).
//   - stdout/stderr stream to os.Stderr so output reaches the pusher's push
//     output via SSH (or the local terminal in `gavel test`).
//   - The first failing step aborts with a wrapped error; remaining steps
//     do not run.
//
// Callers handle post-hook "failure doesn't mask main exit" by running
// post hooks separately and ignoring/logging the returned error.
func RunPushHooks(workDir string, hooks []HookStep, phase string) error {
	for _, step := range hooks {
		if step.Run == "" {
			continue
		}
		name := step.Name
		if name == "" {
			name = phase
		}
		logger.Infof("===== %s: %s =====", phase, name)
		if err := RunHookStep(workDir, name, step, os.Stderr); err != nil {
			return fmt.Errorf("%s hook %q failed: %w", phase, name, err)
		}
	}
	return nil
}
