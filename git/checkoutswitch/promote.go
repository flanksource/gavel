package checkoutswitch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
)

// Fallback is how a promote integrates when it should not rebase.
type Fallback string

// FallbackMerge merges the branch and its upstream into the promoted branch
// instead of rebasing it onto them.
const FallbackMerge Fallback = "merge"

// ConflictStep names the integration a promote stopped on.
type ConflictStep string

const (
	// StepOntoBranch replays the checked-out branch onto Branch's own commits.
	StepOntoBranch ConflictStep = "onto-branch"
	// StepOntoUpstream replays the result onto Branch's upstream.
	StepOntoUpstream ConflictStep = "onto-upstream"
)

// ConflictError is a promote that stopped on conflicting files. The rebase or
// merge was aborted and the primary checkout and every ref left as they were.
type ConflictError struct {
	Step     ConflictStep `json:"step"`
	Files    []string     `json:"files"`
	Fallback Fallback     `json:"fallback"`
	Err      error        `json:"-"`
}

func (e *ConflictError) Error() string {
	verb := "rebasing"
	if e.Fallback == FallbackMerge {
		verb = "merging"
	}
	return fmt.Sprintf("%s %s conflicts in %s; resolve them with the agent or try another sync: %v", verb, e.Step, strings.Join(e.Files, ", "), e.Err)
}

func (e *ConflictError) Unwrap() error { return e.Err }

// MarshalJSON keeps Files an array, never null.
func (e *ConflictError) MarshalJSON() ([]byte, error) {
	type conflict ConflictError
	out := conflict(*e)
	if out.Files == nil {
		out.Files = []string{}
	}
	return json.Marshal(out)
}

// LandOptions replaces Branch with the primary checkout's current branch at
// Tip, compare-and-swapped against what the promote was planned on.
type LandOptions struct {
	Repo               string
	Branch             string
	ExpectedHead       string
	ExpectedBranchHead string
	Tip                string
}

// PreparePromote refuses a promote the checkout cannot take, then fetches
// Branch's upstream and plans against it.
func PreparePromote(ctx context.Context, opts Options) (Plan, error) {
	plan, err := Inspect(ctx, opts.Repo, opts.Branch)
	if err != nil {
		return Plan{}, err
	}
	if err := refusePromote(ctx, plan, opts.ExpectedHead); err != nil {
		return Plan{}, err
	}
	return fetchUpstream(ctx, plan)
}

// promote replays the checked-out branch onto Branch (when Branch holds
// commits it lacks) and then Branch's upstream in a scratch worktree, then
// lands the result as Branch.
func promote(ctx context.Context, opts Options) (Result, error) {
	plan, err := PreparePromote(ctx, opts)
	if err != nil {
		return Result{}, err
	}
	tip, err := integrate(ctx, plan, opts.Fallback)
	if err != nil {
		return Result{}, err
	}
	return Land(ctx, LandOptions{Repo: plan.Repo, Branch: plan.Branch, ExpectedHead: plan.Head, ExpectedBranchHead: plan.BranchHead, Tip: tip})
}

func refusePromote(ctx context.Context, plan Plan, expectedHead string) error {
	switch plan.Current {
	case "":
		return fmt.Errorf("%w: HEAD of %s is detached; check out the branch to promote first", ErrRefused, plan.Repo)
	case plan.Branch:
		return fmt.Errorf("%w: %s is already on %s; check out the branch to promote first", ErrRefused, plan.Repo, plan.Branch)
	}
	return refuse(ctx, plan, expectedHead)
}

// integrate rebases (or merges, on the merge fallback) the checkout's HEAD onto
// Branch and then its upstream in a detached scratch worktree, so the primary
// checkout is never left mid-rebase, and returns the resulting commit.
func integrate(ctx context.Context, plan Plan, fallback Fallback) (tip string, err error) {
	scratch, err := addScratchWorktree(ctx, plan)
	if err != nil {
		return "", err
	}
	defer func() {
		if cleanupErr := removeScratchWorktree(ctx, plan.Repo, scratch); cleanupErr != nil {
			tip, err = "", errors.Join(err, cleanupErr)
		}
	}()
	if len(plan.BranchOnly) > 0 {
		if err := integrateStep(ctx, scratch, plan.BranchHead, StepOntoBranch, fallback); err != nil {
			return "", err
		}
	}
	if err := integrateStep(ctx, scratch, plan.UpstreamHead, StepOntoUpstream, fallback); err != nil {
		return "", err
	}
	return revParse(ctx, scratch, "HEAD")
}

// integrateStep rebases or merges onto in dir. On conflicts it aborts and
// returns a ConflictError listing the unmerged files.
func integrateStep(ctx context.Context, dir, onto string, step ConflictStep, fallback Fallback) error {
	command := []string{"rebase", onto}
	if fallback == FallbackMerge {
		command = []string{"merge", "--no-edit", onto}
	}
	_, err := run(ctx, dir, command...)
	if err == nil {
		return nil
	}
	unmerged, diffErr := run(ctx, dir, "diff", "--name-only", "--diff-filter=U")
	if diffErr != nil || unmerged == "" {
		return errors.Join(err, diffErr)
	}
	if _, abortErr := run(ctx, dir, command[0], "--abort"); abortErr != nil {
		return errors.Join(err, abortErr)
	}
	return &ConflictError{Step: step, Files: strings.Split(unmerged, "\n"), Fallback: fallback, Err: err}
}

func addScratchWorktree(ctx context.Context, plan Plan) (string, error) {
	dir, err := os.MkdirTemp("", "gavel-promote-")
	if err != nil {
		return "", fmt.Errorf("create a scratch worktree directory for %s: %w", plan.Repo, err)
	}
	if _, err := run(ctx, plan.Repo, "worktree", "add", "--detach", dir, plan.Head); err != nil {
		return "", errors.Join(err, removeScratchDir(dir))
	}
	return dir, nil
}

// removeScratchWorktree runs even when ctx is done, so a cancelled promote
// still leaves no worktree behind.
func removeScratchWorktree(ctx context.Context, repo, dir string) error {
	ctx = context.WithoutCancel(ctx)
	_, removeErr := run(ctx, repo, "worktree", "remove", "--force", dir)
	_, pruneErr := run(ctx, repo, "worktree", "prune")
	return errors.Join(removeErr, pruneErr, removeScratchDir(dir))
}

// removeScratchDir deletes a scratch worktree directory addScratchWorktree
// made under the system temp dir, refusing anything outside it.
func removeScratchDir(dir string) error {
	return safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()})
}

// Land moves the primary checkout's current branch to Tip, renames it to
// Branch and restores Branch's upstream config. It refuses unless the checkout
// is still at ExpectedHead and clean, Branch still at ExpectedBranchHead, and
// Tip contains Branch's upstream.
func Land(ctx context.Context, opts LandOptions) (Result, error) {
	plan, err := Inspect(ctx, opts.Repo, opts.Branch)
	if err != nil {
		return Result{}, err
	}
	if err := validateLanding(ctx, plan, opts); err != nil {
		return Result{}, err
	}
	remote, merge, err := upstreamConfig(ctx, plan)
	if err != nil {
		return Result{}, err
	}
	if err := renameOnto(ctx, plan, opts.Tip); err != nil {
		return Result{}, err
	}
	for key, value := range map[string]string{"remote": remote, "merge": merge} {
		if _, err := run(ctx, plan.Repo, "config", "--replace-all", "branch."+plan.Branch+"."+key, value); err != nil {
			return Result{}, fmt.Errorf("restore the upstream of %s after promoting %s: %w", plan.Branch, plan.Current, err)
		}
	}
	head, err := revParse(ctx, plan.Repo, "HEAD")
	if err != nil {
		return Result{}, err
	}
	return Result{
		Branch: plan.Branch, Head: head, Sync: SyncPromote,
		PreviousBranch: plan.Current, PreviousHead: plan.Head, PreviousBranchHead: plan.BranchHead,
	}, nil
}

func validateLanding(ctx context.Context, plan Plan, opts LandOptions) error {
	if err := refusePromote(ctx, plan, opts.ExpectedHead); err != nil {
		return err
	}
	if plan.BranchHead != opts.ExpectedBranchHead {
		return fmt.Errorf("%w: %s moved from %s to %s since the promote was planned; refresh and try again", ErrRefused, plan.Branch, opts.ExpectedBranchHead, plan.BranchHead)
	}
	if plan.UpstreamHead == "" {
		return fmt.Errorf("%w: %s has no upstream to promote onto", ErrRefused, plan.Branch)
	}
	if _, err := revParse(ctx, plan.Repo, opts.Tip); err != nil {
		return fmt.Errorf("%w: tip %q is not a commit in %s: %w", ErrInvalidOptions, opts.Tip, plan.Repo, err)
	}
	contains, err := isAncestor(ctx, plan.Repo, plan.UpstreamHead, opts.Tip)
	if err != nil || contains {
		return err
	}
	return fmt.Errorf("%w: %s does not contain %s (%s); rebase it onto the upstream first", ErrRefused, opts.Tip, plan.Upstream, plan.UpstreamHead)
}

// renameOnto moves the checked-out branch to tip and renames it to Branch,
// moving it back to where it was if the rename fails.
func renameOnto(ctx context.Context, plan Plan, tip string) error {
	if _, err := run(ctx, plan.Repo, "reset", "--keep", tip); err != nil {
		return err
	}
	if _, err := run(ctx, plan.Repo, "branch", "-M", plan.Current, plan.Branch); err != nil {
		_, restoreErr := run(ctx, plan.Repo, "reset", "--keep", plan.Head)
		return errors.Join(err, restoreErr)
	}
	return nil
}

func isAncestor(ctx context.Context, repo, ancestor, descendant string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repo, "merge-base", "--is-ancestor", ancestor, descendant)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("git merge-base --is-ancestor %s %s in %s: %w: %s", ancestor, descendant, repo, err, strings.TrimSpace(string(out)))
	}
	return true, nil
}
