package commit

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/flanksource/gavel/git"
)

func runGitPush(ctx context.Context, opts remoteRef) error {
	branch := strings.TrimPrefix(strings.TrimPrefix(opts.Ref, "HEAD:"), "refs/heads/")
	destination := "refs/heads/" + branch
	target := opts.Remote + "/" + branch
	// Pin the lease before pushing so a background fetch cannot change what the user approves.
	expected, leaseErr := git.RevParse(opts.WorkDir, "refs/remotes/"+target)

	var status bytes.Buffer
	cmd := gitPushCommand(ctx, opts, "--porcelain")
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	cmd.Stdout = io.MultiWriter(os.Stderr, &status)
	pushErr := cmd.Run()
	if pushErr == nil || !isHistoryPushRejection(status.String(), destination) {
		return pushErr
	}
	if leaseErr != nil {
		return fmt.Errorf("%w. Run git fetch %s %s and review the branch before retrying (%w)", pushErr, opts.Remote, branch, leaseErr)
	}

	if !opts.ForceWithLease {
		choice, ok := promptSelectIndex(ctx,
			fmt.Sprintf("Push to %s was rejected. Replace remote history at %s?", target, expected),
			[]string{"Cancel push", "Retry with --force-with-lease"},
		)
		if !ok || choice != 1 {
			return pushErr
		}
	}

	opts.Ref = "HEAD:" + destination
	lease := "--force-with-lease=" + destination + ":" + expected
	if err := gitPushCommand(ctx, opts, lease, "--no-follow-tags").Run(); err != nil {
		return fmt.Errorf("retry with --force-with-lease: %w", err)
	}
	return nil
}

func gitPushCommand(ctx context.Context, opts remoteRef, flags ...string) *exec.Cmd {
	args := append([]string{"push"}, flags...)
	cmd := exec.CommandContext(ctx, "git", append(args, "--", opts.Remote, opts.Ref)...)
	cmd.Dir = opts.WorkDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}

func isHistoryPushRejection(status, destination string) bool {
	for line := range strings.SplitSeq(status, "\n") {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) == 3 && fields[0] == "!" && strings.HasSuffix(fields[1], ":"+destination) {
			if fields[2] == "[rejected] (non-fast-forward)" || fields[2] == "[rejected] (fetch first)" {
				return true
			}
		}
	}
	return false
}
