package provider

import (
	"context"
	"fmt"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/pr/model"
	"os/exec"
	"regexp"
	"strings"
)

type RunTarget struct {
	RepositoryURL string `json:"repositoryUrl"`
	Branch        string `json:"branch"`
	HeadSHA       string `json:"headSha"`
	// LocalSHA pins a reviewed checkout across the fetch and push.
	LocalSHA string `json:"-"`
	// Rebase lets PushHead rewrite the source branch: the run rebases it onto
	// its base, so the new head no longer descends from HeadSHA. The push stays
	// leased on HeadSHA either way.
	Rebase bool `json:"rebase,omitempty"`
	// RebaseBase pins conflict resolution to the base observed at dispatch.
	RebaseBase string `json:"rebaseBase,omitempty"`
}

var commitSHA = regexp.MustCompile(`^[a-fA-F0-9]{40}([a-fA-F0-9]{24})?$`)

func TargetOf(pr *model.PRInfo) (*RunTarget, error) {
	if pr == nil || pr.State != "OPEN" {
		return nil, fmt.Errorf("PR execution requires an open pull request")
	}
	if pr.HeadRepositoryURL == "" || pr.HeadRefName == "" || !commitSHA.MatchString(pr.HeadRefOID) {
		return nil, fmt.Errorf("PR response has no complete source repository, branch and head SHA")
	}
	return &RunTarget{RepositoryURL: pr.HeadRepositoryURL, Branch: pr.HeadRefName, HeadSHA: pr.HeadRefOID}, nil
}

func Revision(ctx context.Context, dir, ref string) (string, error) {
	if commitSHA.MatchString(ref) {
		return strings.ToLower(ref), nil
	}
	return targetGit(ctx, dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
}

func targetGit(ctx context.Context, dir string, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// FetchHead checks the PR's source branch is still at t.HeadSHA, which dir holds.
func (t *RunTarget) FetchHead(ctx context.Context, dir string) error {
	head, err := t.liveHead(ctx, dir)
	if err != nil {
		return err
	}
	if head != t.HeadSHA {
		return fmt.Errorf("PR source branch advanced from %s to %s; refresh the PR before continuing", t.HeadSHA, head)
	}
	if _, err := targetGit(ctx, dir, "cat-file", "-e", t.HeadSHA+"^{commit}"); err != nil {
		return fmt.Errorf("the checkout doesn't have the PR's head %s: %w", t.HeadSHA, err)
	}
	return nil
}

// liveHead is the PR's source branch head now: fetched into dir, or read through the run API of
// a run without credentials, whose checkout it is not fetched into.
func (t *RunTarget) liveHead(ctx context.Context, dir string) (string, error) {
	if t == nil || t.RepositoryURL == "" || !commitSHA.MatchString(t.HeadSHA) {
		return "", fmt.Errorf("PR fetch requires a complete source target")
	}
	if api := inJob(); api != nil {
		return headInJob(ctx, api)
	}
	if _, err := targetGit(ctx, dir, "check-ref-format", "refs/heads/"+t.Branch); err != nil {
		return "", fmt.Errorf("invalid PR source branch: %w", err)
	}
	if _, err := targetGit(ctx, dir, "fetch", "--no-tags", "--no-recurse-submodules", "--", t.RepositoryURL, "refs/heads/"+t.Branch); err != nil {
		return "", err
	}
	return Revision(ctx, dir, "FETCH_HEAD")
}

func (t *RunTarget) PushHead(ctx context.Context, dir string) (string, error) {
	if err := t.FetchHead(ctx, dir); err != nil {
		return "", err
	}
	head, err := Revision(ctx, dir, "HEAD")
	if err != nil {
		return "", err
	}
	if t.LocalSHA != "" && t.LocalSHA != head {
		return "", fmt.Errorf("checkout advanced from %s to %s before push", t.LocalSHA, head)
	}
	if err := t.validateUpdate(ctx, dir, head); err != nil {
		return "", err
	}
	if head != t.HeadSHA {
		// The lease closes the gap between FetchHead's check and the push: a
		// push that lands in between is refused instead of overwritten. Serve
		// leases the in-job push the same way.
		lease := fmt.Sprintf("--force-with-lease=refs/heads/%s:%s", t.Branch, t.HeadSHA)
		if api := inJob(); api != nil {
			if err := t.pushHeadInJob(ctx, api, dir, head); err != nil {
				return "", err
			}
		} else if _, err := targetGit(ctx, dir, "push", "--porcelain", lease, "--", t.RepositoryURL, head+":refs/heads/"+t.Branch); err != nil {
			return "", err
		}
		t.HeadSHA = head
		t.RebaseBase = ""
	}
	return head, nil
}

func (t *RunTarget) Checkout() *shell.Checkout {
	return &shell.Checkout{Mode: shell.CheckoutLocal, Worktree: &shell.Worktree{Mode: shell.WorktreeNew, Prefix: "gavel-pr", Base: t.HeadSHA, Uncommitted: shell.CloneSkip, Ignored: shell.CloneClone}}
}
