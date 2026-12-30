package serve

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
)

// Retain committed history while keeping the working-tree snapshot private to its job ref.
func retainOffloadBase(ctx context.Context, repo, source string, base *job.SourceBase, now time.Time) error {
	if base == nil {
		return nil
	}
	kind, err := offloadRepoGit(ctx, repo, "cat-file", "-t", base.SHA)
	if err != nil {
		return err
	}
	if kind != "commit" {
		return fmt.Errorf("offload base %s is a %s, expected a commit", base.SHA, kind)
	}
	if base.SHA != source {
		parents, err := offloadRepoGit(ctx, repo, "show", "-s", "--format=%P", source)
		if err != nil {
			return err
		}
		if parents != base.SHA {
			return fmt.Errorf("offload base %s is not the sole parent of snapshot %s", base.SHA, source)
		}
	}
	day := now.UTC().Format(time.DateOnly)
	var updates bytes.Buffer
	fmt.Fprintf(&updates, "update %scheckout/%s/%s %s\n", remote.BaseRefPrefix, day, base.SHA, base.SHA)
	if base.Main != "" {
		ancestor, err := offloadRepoGit(ctx, repo, "merge-base", base.Main, base.SHA)
		if err != nil {
			return fmt.Errorf("validate main %s against offload base %s: %w", base.Main, base.SHA, err)
		}
		if ancestor != base.Main {
			return fmt.Errorf("offload main %s is not an ancestor commit of base %s", base.Main, base.SHA)
		}
		fmt.Fprintf(&updates, "update %smain/%s/%s %s\n", remote.BaseRefPrefix, day, base.Main, base.Main)
	}
	cmd := offloadRepoCommand(ctx, repo, "update-ref", "--stdin")
	cmd.Stdin = &updates
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("retain offload base: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// offloadBases are the full SHAs repo retains as offload bases, sorted.
func offloadBases(ctx context.Context, repo string) ([]string, error) {
	out, err := offloadRepoGit(ctx, repo, "for-each-ref", "--format=%(objectname)", remote.BaseRefPrefix)
	if err != nil {
		return nil, err
	}
	bases := strings.Fields(out)
	slices.Sort(bases)
	return slices.Compact(bases), nil
}

func offloadRepoCommand(ctx context.Context, repo string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-replace-objects", "--git-dir", repo}, args...)...)
	cmd.Env = withoutGitEnv(os.Environ())
	return cmd
}

func offloadRepoGit(ctx context.Context, repo string, args ...string) (string, error) {
	out, err := offloadRepoCommand(ctx, repo, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), repo, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
