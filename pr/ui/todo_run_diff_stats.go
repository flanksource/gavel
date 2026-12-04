package ui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"sync"

	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	"github.com/google/uuid"
)

// runDiffStatProvider is a todo provider backed by native storage, where each
// issue's prompt runs are linked and captain holds the workspace each recorded.
type runDiffStatProvider interface {
	sessionDetailProvider
	Workspace() *native.Workspace
}

// runDiffStats returns each todo's diff footprint, keyed by issue id: the
// Setup..Head range of its latest `run` step that recorded a worktree. A
// provider without native run storage has recorded no runs, so it has no
// stats. A hosted workspace's runs are measured in serve's copy of its
// repository.
func (s *Server) runDiffStats(ctx context.Context, provider todos.Provider, hosted *HostedWorkspace) (map[string]gavelgit.DiffStat, error) {
	if s.workspaceData != nil && hosted == nil {
		if source, ok := provider.(runDiffStatProvider); ok && source.Workspace() != nil {
			d := s.workspaceData
			d.mu.RLock()
			defer d.mu.RUnlock()
			id := source.Workspace().ID
			if err := d.diffErrors[id]; err != nil {
				return nil, err
			}
			stats, ok := d.diffs[id]
			if !ok {
				return nil, fmt.Errorf("diff metadata for workspace %s is not prepared", id)
			}
			return stats, nil
		}
	}
	var repo *sandbox.Repo
	if hosted != nil {
		repo = &hosted.Repo
	}
	return s.prepareRunDiffStats(ctx, provider, repo)
}

// prepareRunDiffStats measures provider's runs: in serve's copy of hosted, the organization's
// repository the runs are of, or with the local git tracker when hosted is nil.
func (s *Server) prepareRunDiffStats(ctx context.Context, provider todos.Provider, hosted *sandbox.Repo) (map[string]gavelgit.DiffStat, error) {
	source, ok := provider.(runDiffStatProvider)
	if !ok || source.Captain() == nil || source.Repository() == nil || source.Workspace() == nil {
		return map[string]gavelgit.DiffStat{}, nil
	}
	links, err := source.Repository().ListPromptRunLinks(ctx, source.Workspace().ID)
	if err != nil {
		return nil, fmt.Errorf("list prompt run links for run diff stats: %w", err)
	}
	var ids []uuid.UUID
	for _, issueLinks := range links {
		for _, link := range issueLinks {
			if link.StepKind == native.StepRun {
				ids = append(ids, link.PromptRunID)
			}
		}
	}
	if len(ids) == 0 {
		return map[string]gavelgit.DiffStat{}, nil
	}
	overviews, err := source.Captain().ListPromptRunOverviews(ctx, captaindb.PromptRunOverviewFilter{IDs: ids})
	if err != nil {
		return nil, fmt.Errorf("load run workspaces for diff stats: %w", err)
	}
	landings, err := source.Repository().ListLandingsForRuns(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load run landings for diff stats: %w", err)
	}
	if hosted != nil {
		return hostedRunDiffStats(ctx, s.workspaces.Sources.LocalGitDir(*hosted), links, overviews, landings)
	}
	tracker, err := s.context().GitTracker()
	if err != nil {
		return nil, fmt.Errorf("run diff stats: %w", err)
	}
	return computeRunDiffStats(ctx, tracker, links, overviews, landings)
}

// todoDiffStats is runDiffStats for a list or detail of source's todos, which
// shows them without their diff stats, logging why, when those can't be
// measured.
func (s *Server) todoDiffStats(ctx context.Context, provider todos.Provider, source todoSource) map[string]gavelgit.DiffStat {
	stats, err := s.runDiffStats(ctx, provider, source.Hosted)
	if err != nil {
		logger.Warnf("todos in %s are shown without their diff stats: %v", source.Dir, err)
		return nil
	}
	return stats
}

// hostedRunDiffStats measures each issue's latest recorded run in dir, serve's
// git directory of the organization's repository: a sandbox run's commits come
// back there, while its worktree recorded the sandbox's own path. A range's
// footprint never changes, so each is measured once per process.
func hostedRunDiffStats(
	ctx context.Context,
	dir string,
	links map[uuid.UUID][]native.PromptRunLink,
	overviews []captaindb.PromptRunOverview,
	landings map[uuid.UUID]native.RunLanding,
) (map[string]gavelgit.DiffStat, error) {
	byRepo, err := runRanges(links, overviews, landings, dir, hostedLandedBase(ctx))
	if err != nil {
		return nil, err
	}
	stats := map[string]gavelgit.DiffStat{}
	for _, ranges := range byRepo {
		for _, r := range ranges {
			stat, err := hostedRangeStat(ctx, dir, r.key)
			if err != nil {
				return nil, fmt.Errorf("diff stats for todo %s (%s): %w", r.issue, r.branch, err)
			}
			stats[r.issue.String()] = stat
		}
	}
	return stats, nil
}

// hostedRangeStats memoizes each hosted range's footprint by its git directory
// and commits.
var hostedRangeStats sync.Map

type hostedRangeKey struct {
	dir string
	key gitstate.RangeKey
}

// hostedRangeStat is the footprint of key in serve's repository at dir: the commits, files and lines
// head added since it left base, none when it has nothing base lacks.
func hostedRangeStat(ctx context.Context, dir string, key gitstate.RangeKey) (gavelgit.DiffStat, error) {
	memo := hostedRangeKey{dir: dir, key: key}
	if stat, ok := hostedRangeStats.Load(memo); ok {
		return stat.(gavelgit.DiffStat), nil
	}
	for _, sha := range []string{key.Base, key.Head} {
		if !gavelgit.IsValidCommitHash(sha) {
			return gavelgit.DiffStat{}, fmt.Errorf("invalid commit hash %q", sha)
		}
	}
	bare := &commonsgit.Bare{Dir: dir}
	compared, err := bare.Compare(ctx, key.Base, key.Head)
	if err != nil {
		return gavelgit.DiffStat{}, err
	}
	stat := gavelgit.DiffStat{}
	if compared.Ahead > 0 {
		footprint, err := bare.RangeStat(ctx, compared.MergeBase, key.Head)
		if err != nil {
			return gavelgit.DiffStat{}, err
		}
		stat = gavelgit.DiffStat{Commits: footprint.Commits, Files: footprint.Files, Adds: footprint.Adds, Dels: footprint.Dels}
	}
	hostedRangeStats.Store(memo, stat)
	return stat, nil
}

// issueRange is the range an issue's diff footprint is measured over.
type issueRange struct {
	issue  uuid.UUID
	branch string
	key    gitstate.RangeKey
}

// computeRunDiffStats measures each issue's latest recorded run range. Only
// `run` steps count, newest first, and the first one whose worktree recorded
// both Setup and Head wins: Setup..Head is the agent's own work, never the
// setup snapshot of copied work-in-progress.
//
// A landed run is measured from its landing instead, landedSha~N..landedSha
// with N the commits the landing carried, since landing deletes the run branch
// and its Head may be garbage-collected. A landed sha missing from the local
// repository (a PR topic head that only lives on the remote) gives that issue
// no stats. A linked run captain does not know, or any other range git cannot
// compare, is an error.
//
// The footprints are read from git_range_stats; a range never compared before
// is compared once and stored.
func computeRunDiffStats(
	ctx context.Context,
	tracker *gitstate.Tracker,
	links map[uuid.UUID][]native.PromptRunLink,
	overviews []captaindb.PromptRunOverview,
	landings map[uuid.UUID]native.RunLanding,
) (map[string]gavelgit.DiffStat, error) {
	byRepo, err := runRanges(links, overviews, landings, "", landedBase)
	if err != nil {
		return nil, err
	}
	stats := map[string]gavelgit.DiffStat{}
	for repo, ranges := range byRepo {
		if err := storedRunDiffStats(ctx, tracker, repo, ranges, stats); err != nil {
			return nil, err
		}
	}
	return stats, nil
}

// runRanges resolves every issue's run range, grouped by repository: the one
// each run recorded, or repoDir when it is set. A landed run's range starts
// where base says its landing does.
func runRanges(
	links map[uuid.UUID][]native.PromptRunLink,
	overviews []captaindb.PromptRunOverview,
	landings map[uuid.UUID]native.RunLanding,
	repoDir string,
	base landedBaseFunc,
) (map[string][]issueRange, error) {
	workspaces := make(map[uuid.UUID]*api.WorkspaceRecord, len(overviews))
	for index := range overviews {
		workspaces[overviews[index].ID] = overviews[index].Workspace
	}
	byRepo := map[string][]issueRange{}
	for issueID, issueLinks := range links {
		runID, worktree, err := latestRunWorktree(issueLinks, workspaces)
		if err != nil {
			return nil, err
		}
		if worktree == nil {
			continue
		}
		landing, landed := landings[runID]
		if !landed && worktree.Setup == worktree.Head {
			continue
		}
		repo := worktree.Repo
		if repoDir != "" {
			repo = repoDir
		}
		key := gitstate.RangeKey{Base: worktree.Setup, Head: worktree.Head}
		if landed {
			from, err := base(repo, landing.LandedSHA, landing.CommitCount)
			if errors.Is(err, gavelgit.ErrCommitNotFound) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("diff stats for todo %s (%s): %w", issueID, worktree.Branch, err)
			}
			key = gitstate.RangeKey{Base: from, Head: landing.LandedSHA}
		}
		byRepo[repo] = append(byRepo[repo], issueRange{issue: issueID, branch: worktree.Branch, key: key})
	}
	return byRepo, nil
}

// storedRunDiffStats adds the footprint of each of ranges, ranges of the
// repository at repo, to stats.
func storedRunDiffStats(ctx context.Context, tracker *gitstate.Tracker, repo string, ranges []issueRange, stats map[string]gavelgit.DiffStat) error {
	repoID, err := tracker.Track(ctx, repo)
	if err != nil {
		return fmt.Errorf("diff stats for todos in %s: %w", repo, err)
	}
	keys := make([]gitstate.RangeKey, 0, len(ranges))
	for _, r := range ranges {
		keys = append(keys, r.key)
	}
	cached, err := tracker.Store().Ranges(ctx, repoID, keys)
	if err != nil {
		return err
	}
	for _, r := range ranges {
		compared, ok := cached[r.key]
		if !ok {
			if compared, err = compareAndStoreRange(ctx, tracker.Store(), repoID, repo, r.key); err != nil {
				return fmt.Errorf("diff stats for todo %s (%s): %w", r.issue, r.branch, err)
			}
			cached[r.key] = compared
		}
		stats[r.issue.String()] = compared.Diff
	}
	return nil
}

// landedBases memoizes tip~n per repository: both commits are immutable, so
// once resolved the answer never changes, and the todo list resolves every
// landed run's base on each load.
var landedBases sync.Map

type landedBaseKey struct {
	repo, tip string
	n         int
}

// landedBaseFunc is where a landing of n commits ending at tip starts in the repository at repo:
// tip~n, or gavelgit.ErrCommitNotFound when the repository doesn't have tip.
type landedBaseFunc func(repo, tip string, n int) (string, error)

// landedBase is a local checkout's landedBaseFunc.
func landedBase(repo, tip string, n int) (string, error) {
	return memoLandedBase(repo, tip, n, gavelgit.LandedBase)
}

// hostedLandedBase is the landedBaseFunc of serve's own repositories, read through commons-db.
func hostedLandedBase(ctx context.Context) landedBaseFunc {
	return func(repo, tip string, n int) (string, error) {
		return memoLandedBase(repo, tip, n, func(repo, tip string, n int) (string, error) {
			if !gavelgit.IsValidCommitHash(tip) {
				return "", fmt.Errorf("invalid commit hash %q", tip)
			}
			if n < 1 {
				return "", fmt.Errorf("landed diff of %s needs at least one commit, got %d", tip, n)
			}
			bare := &commonsgit.Bare{Dir: repo}
			if _, err := bare.Resolve(ctx, tip); errors.Is(err, commonsgit.ErrRevisionNotFound) {
				return "", fmt.Errorf("%w: %s in %s", gavelgit.ErrCommitNotFound, tip, repo)
			} else if err != nil {
				return "", err
			}
			return bare.Resolve(ctx, tip+"~"+strconv.Itoa(n))
		})
	}
}

func memoLandedBase(repo, tip string, n int, resolve landedBaseFunc) (string, error) {
	key := landedBaseKey{repo: repo, tip: tip, n: n}
	if base, ok := landedBases.Load(key); ok {
		return base.(string), nil
	}
	base, err := resolve(repo, tip, n)
	if err != nil {
		return "", err
	}
	landedBases.Store(key, base)
	return base, nil
}

// latestRunWorktree is the newest `run` step whose worktree recorded both
// Setup and Head, with its prompt run id; nil when none did.
func latestRunWorktree(links []native.PromptRunLink, workspaces map[uuid.UUID]*api.WorkspaceRecord) (uuid.UUID, *api.WorktreeState, error) {
	runs := make([]native.PromptRunLink, 0, len(links))
	for _, link := range links {
		if link.StepKind == native.StepRun {
			runs = append(runs, link)
		}
	}
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].CreatedAt.After(runs[j].CreatedAt) })
	for _, link := range runs {
		workspace, ok := workspaces[link.PromptRunID]
		if !ok {
			return uuid.Nil, nil, fmt.Errorf("%w: linked prompt run %s", captaindb.ErrPromptRunNotFound, link.PromptRunID)
		}
		if workspace != nil && workspace.Worktree != nil && workspace.Worktree.Setup != "" && workspace.Worktree.Head != "" {
			return link.PromptRunID, workspace.Worktree, nil
		}
	}
	return uuid.Nil, nil, nil
}
