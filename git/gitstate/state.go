// Package gitstate keeps a project repository's git state relative to its base
// branch — worktrees, their uncommitted changes and the unmerged branches — in
// PostgreSQL (see Store), current through a Tracker that rescans
// incrementally, so the dashboard's navigation reads never run git.
package gitstate

import (
	"context"
	"fmt"
	"strings"
	"time"

	gavelgit "github.com/flanksource/gavel/git"
	prcreate "github.com/flanksource/gavel/pr/create"
	"github.com/flanksource/gavel/status"
)

// Changes counts a worktree's uncommitted files by state, plus their line
// counts.
type Changes struct {
	Staged    int `json:"staged"`
	Unstaged  int `json:"unstaged"`
	Both      int `json:"both"`
	Untracked int `json:"untracked"`
	Conflict  int `json:"conflict"`
	Adds      int `json:"adds"`
	Dels      int `json:"dels"`
}

// Files is the number of uncommitted files: every file falls in exactly one
// state.
func (c Changes) Files() int {
	return c.Staged + c.Unstaged + c.Both + c.Untracked + c.Conflict
}

type Worktree struct {
	gavelgit.Worktree
	Changes Changes `json:"changes"`
	// Ahead counts the worktree branch's commits not in base; 0 for the base
	// branch itself and for a detached worktree.
	Ahead int `json:"ahead"`
	// LastCommitAt is the committer date of Head, zero for a prunable worktree.
	LastCommitAt time.Time `json:"lastCommitAt"`
	// TouchedAt is the newest modification time among the worktree's
	// uncommitted files; nil when it has none.
	TouchedAt *time.Time `json:"touchedAt,omitempty"`
	// StatusScannedAt is when the worktree's status was last scanned, changed
	// or not; nil before its first scan.
	StatusScannedAt *time.Time `json:"statusScannedAt,omitempty"`
	// StatusError is why the last status scan failed; Changes are then from
	// the last scan that succeeded.
	StatusError string `json:"statusError,omitempty"`
}

// State is the git state of a project's repository relative to its base
// branch. CurrentBranch and BaseCheckedOut describe the primary checkout, which
// is where branches merge into. ComputedAt is when its refs were last scanned,
// each worktree carrying its own StatusScannedAt; Generation advances on every
// change. Error is why the last
// ref scan failed, the rest then being from the last scan that succeeded.
type State struct {
	Base string `json:"base"`
	// BaseSHA is the tip of Base the branches were compared against.
	BaseSHA        string `json:"baseSha"`
	CurrentBranch  string `json:"currentBranch"`
	BaseCheckedOut bool   `json:"baseCheckedOut"`
	// Upstream is the ref the primary checkout tracks (e.g. origin/main), empty
	// when it tracks none or that ref is gone; UpstreamAhead and UpstreamBehind
	// count the checkout's commits not in it and its commits not in the checkout.
	Upstream       string                `json:"upstream,omitempty"`
	UpstreamAhead  int                   `json:"upstreamAhead"`
	UpstreamBehind int                   `json:"upstreamBehind"`
	Worktrees      []Worktree            `json:"worktrees"`
	Branches       []gavelgit.BranchInfo `json:"branches"`
	ComputedAt     time.Time             `json:"computedAt"`
	Generation     int64                 `json:"generation"`
	Error          string                `json:"error,omitempty"`
}

// Summary is one project's row of /api/projects/git-summary: the line counts
// of the primary checkout's uncommitted changes plus the linked worktree count
// (the primary checkout excluded), unmerged branches and branches with
// uncommitted files.
// Error is set, with the numbers left at 0,
// when the project could not be inspected.
type Summary struct {
	Name                string `json:"name"`
	Base                string `json:"base"`
	Adds                int    `json:"adds"`
	Dels                int    `json:"dels"`
	Worktrees           int    `json:"worktrees"`
	Branches            int    `json:"branches"`
	Error               string `json:"error,omitempty"`
	UncommittedBranches int    `json:"uncommittedBranches"`
	// Branch is the primary checkout's current branch.
	Branch string `json:"branch,omitempty"`
	// LastActivityAt is the newest commit or uncommitted edit across the live
	// worktrees; nil when none is dated.
	LastActivityAt *time.Time `json:"lastActivityAt,omitempty"`
}

func (state State) Summary(name string) Summary {
	summary := Summary{Name: name, Base: state.Base, Error: state.Error}
	if state.Error != "" {
		return summary
	}
	summary.Branch = state.CurrentBranch
	dirtyBranches := make(map[string]struct{})
	summary.Branches = len(state.Branches)
	for _, wt := range state.Worktrees {
		if !wt.Prunable && wt.StatusError != "" {
			return Summary{Name: name, Base: state.Base, Error: fmt.Sprintf("worktree %s: %s", wt.Path, wt.StatusError)}
		}
		if !wt.Prunable {
			for _, at := range []*time.Time{&wt.LastCommitAt, wt.TouchedAt} {
				if at != nil && !at.IsZero() && (summary.LastActivityAt == nil || at.After(*summary.LastActivityAt)) {
					newest := *at
					summary.LastActivityAt = &newest
				}
			}
		}
		if wt.Primary {
			summary.Adds, summary.Dels = wt.Changes.Adds, wt.Changes.Dels
		} else {
			summary.Worktrees++
		}
		if !wt.Prunable && !wt.Detached && wt.Branch != "" && wt.Changes.Files() > 0 {
			dirtyBranches[wt.Branch] = struct{}{}
		}
	}
	summary.UncommittedBranches = len(dirtyBranches)
	return summary
}

// Primary is the repository's primary checkout, listed first by git.
func (state State) Primary() (Worktree, bool) {
	if len(state.Worktrees) == 0 || !state.Worktrees[0].Primary {
		return Worktree{}, false
	}
	return state.Worktrees[0], true
}

// Base is the local branch project work merges into: the PR base (.gavel.yaml
// pr.base, else origin's default branch) without its remote prefix.
func Base(dir string) (string, error) {
	ref, err := prcreate.ResolveBase(dir, "")
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "origin/"), nil
}

// WorktreeChanges reads the uncommitted changes of the worktree at path live
// and returns the newest modification time among them, in UTC; nil when no
// changed file exists on disk (none changed, or all deleted).
func WorktreeChanges(ctx context.Context, path string) (Changes, *time.Time, []status.FileStatus, error) {
	return worktreeChanges(ctx, path, scanGit{})
}

func worktreeChanges(ctx context.Context, path string, git scanGit) (Changes, *time.Time, []status.FileStatus, error) {
	result, err := status.GatherBase(path, status.Options{NoRepomap: true, NoResults: true, Context: ctx, GitConfig: git.args, GitEnv: git.env})
	if err != nil {
		return Changes{}, nil, nil, fmt.Errorf("gather status of worktree %s: %w", path, err)
	}
	var touched *time.Time
	for _, file := range result.Files {
		if at := file.ModifiedAt.UTC(); !file.ModifiedAt.IsZero() && (touched == nil || at.After(*touched)) {
			touched = &at
		}
	}
	counts := result.Counts()
	return Changes{
		Staged: counts.Staged, Unstaged: counts.Unstaged, Both: counts.Both, Untracked: counts.Untracked,
		Conflict: counts.Conflict, Adds: counts.Adds, Dels: counts.Dels,
	}, touched, result.Files, nil
}
