package commit

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/process"
	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/commons/logger"
)

// ErrGitLockHeld means a git command kept failing because another git process
// (or a crashed one) holds a .lock file in the repository.
var ErrGitLockHeld = errors.New("git lock file held")

const (
	gitLockRetries   = 3
	gitLockRetryBase = 500 * time.Millisecond
	// gitStaleLockAge is how old a lock with no potential writer must be before
	// it is offered for removal.
	gitStaleLockAge = 5 * time.Second
)

var gitLockPattern = regexp.MustCompile(`Unable to create '([^']+\.lock)': File exists`)

// gitLockRetryDelay is the wait before the 1-based retry: exponential backoff
// with up to 100% jitter, so concurrent gavel commits don't retry in lockstep.
var gitLockRetryDelay = func(retry int) time.Duration {
	step := gitLockRetryBase << (retry - 1)
	return step + rand.N(step)
}

// gitLockPolicy decides what happens to a stale lock: Mode is the resolved
// --precommit mode (fail reports it, anything else asks), and AssumeYes removes
// it without asking.
type gitLockPolicy struct {
	Mode      string
	AssumeYes bool
}

type gitLockPolicyKey struct{}

// withGitLockPolicy attaches the stale-lock policy Run resolved from its
// options, so the git helpers it calls inherit it alongside any prompt.Scope.
func withGitLockPolicy(ctx context.Context, p gitLockPolicy) context.Context {
	return context.WithValue(ctx, gitLockPolicyKey{}, p)
}

// gitLockPolicyFrom returns the policy on ctx, defaulting to prompt like
// resolvePrecommitMode does.
func gitLockPolicyFrom(ctx context.Context) gitLockPolicy {
	if p, ok := ctx.Value(gitLockPolicyKey{}).(gitLockPolicy); ok {
		return p
	}
	return gitLockPolicy{Mode: CheckModePrompt}
}

// heldGitLock returns the lock file git reported it could not create because
// it already exists (index.lock, HEAD.lock, refs/heads/<branch>.lock, ...).
func heldGitLock(output string) (string, bool) {
	match := gitLockPattern.FindStringSubmatch(output)
	if match == nil {
		return "", false
	}
	return match[1], true
}

type GitLockCommand struct {
	WorkDir string
	Command string
	Run     func() ([]byte, error)
	Prompt  bool
}

func runGitRetryingLocks(ctx context.Context, workDir string, args ...string) ([]byte, error) {
	return RetryGitLocks(ctx, GitLockCommand{
		WorkDir: workDir, Command: args[0], Prompt: true,
		Run: func() ([]byte, error) { return execGit(ctx, workDir, args) },
	})
}

// RetryGitLocks retries Git lock contention. Run must include Git's diagnostic
// output when it returns an error. Stale lock removal requires confirmation.
func RetryGitLocks(ctx context.Context, command GitLockCommand) ([]byte, error) {
	for retry := 1; ; retry++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out, err := command.Run()
		if err == nil {
			return out, nil
		}
		lock, held := heldGitLock(string(out))
		if !held {
			return out, err
		}
		if retry > gitLockRetries {
			return retryAfterStaleLock(ctx, command, lock, err)
		}
		delay := gitLockRetryDelay(retry)
		logger.Warnf("git %s: %s is held by another git process, retrying in %s (%d/%d)",
			command.Command, lock, delay.Round(time.Millisecond), retry, gitLockRetries)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func execGit(ctx context.Context, workDir string, args []string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = workDir
	if real, _ := ctx.Value(realIndexKey{}).(bool); !real {
		cmd.Env = gitIndexEnv(workDir)
	}
	return cmd.CombinedOutput()
}

func retryAfterStaleLock(ctx context.Context, command GitLockCommand, lock string, gitErr error) ([]byte, error) {
	if !filepath.IsAbs(lock) {
		lock = filepath.Join(command.WorkDir, lock)
	}
	if reason := removeStaleGitLock(ctx, lock, command.Prompt); reason != nil && !errors.Is(reason, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s still held after %d retries (%w): %w",
			ErrGitLockHeld, lock, gitLockRetries, reason, gitErr)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out, err := command.Run()
	if err == nil {
		return out, nil
	}
	if next, held := heldGitLock(string(out)); held {
		return out, fmt.Errorf("%w: %s held on final retry: %w", ErrGitLockHeld, next, err)
	}
	return out, err
}

// gitLockDiagnosis is what is known about a held lock file.
type gitLockDiagnosis struct {
	info os.FileInfo
	age  time.Duration
	lockHolders
}

// lockHolders are the pids that hold a lock file open for writing, or with
// unknown access, and the git processes that may, because this user cannot
// inspect them. uninspected counts the other processes that could not be.
type lockHolders struct {
	writers     []string
	hiddenGits  []string
	uninspected int
}

func (d gitLockDiagnosis) stale() bool {
	return d.age > gitStaleLockAge && len(d.writers) == 0 && len(d.hiddenGits) == 0
}

func (d gitLockDiagnosis) String() string {
	holder := "no process has it open for writing"
	if len(d.writers) > 0 {
		holder = "open by pid " + strings.Join(d.writers, ", ") + " (write or unknown access)"
	}
	if len(d.hiddenGits) > 0 {
		holder += "; git pid " + strings.Join(d.hiddenGits, ", ") + " may hold it, but cannot be inspected without more permission"
	}
	if d.uninspected > 0 {
		holder += fmt.Sprintf("; %d processes of other users could not be checked", d.uninspected)
	}
	return fmt.Sprintf("age %s, %d bytes, %s", d.age.Round(time.Second), d.info.Size(), holder)
}

func diagnoseGitLock(ctx context.Context, lock string) (gitLockDiagnosis, error) {
	info, err := os.Lstat(lock)
	if err != nil {
		return gitLockDiagnosis{}, fmt.Errorf("stat %s: %w", lock, err)
	}
	found, err := process.Holders(ctx, lock)
	if err != nil {
		return gitLockDiagnosis{}, fmt.Errorf("cannot verify who holds %s: %w", lock, err)
	}
	return gitLockDiagnosis{info: info, age: time.Since(info.ModTime()), lockHolders: classifyLockHolders(found)}, nil
}

// classifyLockHolders picks the processes that may own a lock out of those
// found. Read-only handles include macOS kqueue directory watchers and do not
// own Git's lock. Unknown access blocks removal, and so does a git process that
// cannot be inspected: it is the one kind of process expected to hold a lock.
func classifyLockHolders(found process.Search) lockHolders {
	var holders lockHolders
	for _, holder := range found.Holders {
		pid := strconv.Itoa(holder.Process.PID)
		if holder.Descriptor.Access != process.AccessRead && !slices.Contains(holders.writers, pid) {
			holders.writers = append(holders.writers, pid)
		}
	}
	for _, hidden := range found.Unreadable {
		if hidden.Name == "git" || strings.HasPrefix(hidden.Name, "git-") {
			holders.hiddenGits = append(holders.hiddenGits, strconv.Itoa(hidden.PID))
		} else {
			holders.uninspected++
		}
	}
	return holders
}

// removeStaleGitLock removes lock when it is stale and the policy allows it,
// returning nil once removed or the reason it was kept.
func removeStaleGitLock(ctx context.Context, lock string, allowPrompt bool) error {
	diag, err := diagnoseGitLock(ctx, lock)
	if err != nil {
		return err
	}
	if !diag.stale() {
		return fmt.Errorf("not stale: %s", diag)
	}
	if !allowPrompt {
		return fmt.Errorf("stale: %s; remove the lock after confirming Git is idle, then retry", diag)
	}
	if err := confirmStaleLockRemoval(ctx, lock, diag); err != nil {
		return err
	}
	current, err := diagnoseGitLock(ctx, lock)
	if err != nil {
		return err
	}
	if !os.SameFile(diag.info, current.info) || !current.info.ModTime().Equal(diag.info.ModTime()) || current.info.Size() != diag.info.Size() {
		return fmt.Errorf("changed while deciding, so it is in use")
	}
	if !current.stale() {
		return fmt.Errorf("not stale after confirmation: %s", current)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Remove(lock); err != nil {
		return fmt.Errorf("remove stale lock: %w", err)
	}
	logger.Warnf("removed stale git lock %s (%s)", lock, diag)
	return nil
}

func confirmStaleLockRemoval(ctx context.Context, lock string, diag gitLockDiagnosis) error {
	policy := gitLockPolicyFrom(ctx)
	switch {
	case policy.Mode == CheckModeFail:
		return fmt.Errorf("stale: %s; remove it if no git process is running, or rerun with --precommit=prompt", diag)
	case policy.AssumeYes:
		return nil
	case !stdinIsTerminal() && !prompt.HasInteractiveSink():
		return fmt.Errorf("stale: %s; cannot ask to remove it without a terminal", diag)
	}
	title := fmt.Sprintf("Stale git lock detected: %s (%s). Remove and retry?", lock, diag)
	if choice, ok := promptSelectIndex(ctx, title, []string{"Remove and retry", "Cancel"}); !ok || choice != 0 {
		return fmt.Errorf("stale: %s; removal declined", diag)
	}
	return nil
}
