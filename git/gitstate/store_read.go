package gitstate

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/internal/statecache"
	"github.com/flanksource/gavel/status"
	"github.com/google/uuid"
)

// scannedAtColumn is a worktree's last status scan. An unchanged scan stamps
// only the UNLOGGED overview row (o); the logged row (w) keeps the last scan
// that changed something, the true answer while crash recovery has emptied the
// overview. GREATEST ignores the NULL of a missing overview row.
const scannedAtColumn = `GREATEST(o.status_scanned_at, w.status_scanned_at)`

type repoRow struct {
	ID             uuid.UUID
	RootDir        string
	BaseBranch     *string
	BaseSHA        *string
	CurrentBranch  *string
	BaseCheckedOut bool
	UpstreamBranch *string
	UpstreamAhead  *int
	UpstreamBehind *int
	RefsScannedAt  *time.Time
	Generation     int64
	Error          *string
}

type worktreeRow struct {
	RepoID          uuid.UUID
	Path            string
	Branch          *string
	HeadSHA         *string
	IsPrimary       bool
	Detached        bool
	Prunable        bool
	LastCommitAt    *time.Time
	Staged          int
	Unstaged        int
	Both            int
	Untracked       int
	Conflict        int
	Adds            int
	Dels            int
	TouchedAt       *time.Time
	StatusScannedAt *time.Time
	StatusError     *string
}

type branchRow struct {
	RepoID        uuid.UUID
	Name          string
	HeadSHA       string
	WorktreePath  *string
	LastCommitAt  *time.Time
	Ahead, Behind int
	Commits       int
	Files         int
	Adds, Dels    int
}

// Load assembles the State of each repo in repoIDs. A repo that was never
// scanned successfully has no entry.
func (s *Store) Load(ctx context.Context, repoIDs []uuid.UUID) (map[uuid.UUID]State, error) {
	if statecache.IsReader(ctx) && len(repoIDs) > 0 {
		return s.loadCached(ctx, repoIDs)
	}
	return s.load(ctx, repoIDs)
}

func (s *Store) load(ctx context.Context, repoIDs []uuid.UUID) (map[uuid.UUID]State, error) {
	states := map[uuid.UUID]State{}
	if len(repoIDs) == 0 {
		return states, nil
	}
	db := s.db.WithContext(ctx)
	var repos []repoRow
	// Every repo has an overview row (schema/171 inserts it with the repo, and
	// the tracker's start rebuilds the table after crash recovery), so a
	// generation of 0 can only be read between a crash and that rebuild, whose
	// announcement then makes every client reload. A ref scan saves the
	// upstream range in the same transaction as the upstream itself.
	if err := db.Raw(`
		SELECT r.id, r.root_dir, r.base_branch, r.base_sha, r.current_branch, r.base_checked_out,
			r.upstream_branch, us.ahead AS upstream_ahead, us.behind AS upstream_behind,
			GREATEST(o.refs_scanned_at, r.refs_scanned_at) AS refs_scanned_at, COALESCE(o.generation, 0) AS generation, r.error
		FROM git_repos r
		LEFT JOIN git_repo_overview o ON o.repo_id = r.id
		LEFT JOIN git_worktrees pw ON pw.repo_id = r.id AND pw.is_primary AND pw.removed_at IS NULL
		LEFT JOIN git_range_stats us ON us.repo_id = r.id AND us.base_sha = r.upstream_sha AND us.head_sha = pw.head_sha
		WHERE r.id IN ? AND r.org_id = ? AND (r.refs_scanned_at IS NOT NULL OR r.error IS NOT NULL)`, repoIDs, s.org).Scan(&repos).Error; err != nil {
		return nil, fmt.Errorf("load git repos: %w", err)
	}
	var worktrees []worktreeRow
	if err := db.Raw(`
		SELECT w.repo_id, w.path, w.branch, w.head_sha, w.is_primary, w.detached, w.prunable, w.last_commit_at,
			w.staged, w.unstaged, w."both", w.untracked, w.conflict, w.adds, w.dels, w.touched_at,
			`+scannedAtColumn+` AS status_scanned_at, w.status_error
		FROM git_worktrees w
		LEFT JOIN git_worktree_overview o ON o.repo_id = w.repo_id AND o.path = w.path
		WHERE w.repo_id IN ? AND w.removed_at IS NULL AND `+inOrgRepo("w.repo_id")+` ORDER BY w.repo_id, w.ordinal`, repoIDs, s.org).Scan(&worktrees).Error; err != nil {
		return nil, fmt.Errorf("load git worktrees: %w", err)
	}
	var branches []branchRow
	if err := db.Raw(`
		SELECT b.repo_id, b.name, b.head_sha, b.worktree_path, b.last_commit_at,
			r.ahead, r.behind, r.commits, r.files, r.adds, r.dels
		FROM git_branches b
		JOIN git_repos g ON g.id = b.repo_id
		JOIN git_range_stats r ON r.repo_id = b.repo_id AND r.base_sha = g.base_sha AND r.head_sha = b.head_sha
		WHERE b.repo_id IN ? AND g.org_id = ? AND b.name <> g.base_branch AND r.ahead > 0
		ORDER BY b.repo_id, b.name`, repoIDs, s.org).Scan(&branches).Error; err != nil {
		return nil, fmt.Errorf("load git branches: %w", err)
	}

	for _, repo := range repos {
		state := State{
			Base: deref(repo.BaseBranch), BaseSHA: deref(repo.BaseSHA),
			CurrentBranch: deref(repo.CurrentBranch), BaseCheckedOut: repo.BaseCheckedOut,
			Worktrees: []Worktree{}, Branches: []gavelgit.BranchInfo{},
			ComputedAt: utc(repo.RefsScannedAt), Generation: repo.Generation, Error: deref(repo.Error),
		}
		if repo.UpstreamBranch != nil {
			if repo.UpstreamAhead == nil || repo.UpstreamBehind == nil {
				return nil, fmt.Errorf("load git repo %s: no range stats for its upstream %s", repo.RootDir, *repo.UpstreamBranch)
			}
			state.Upstream, state.UpstreamAhead, state.UpstreamBehind = *repo.UpstreamBranch, *repo.UpstreamAhead, *repo.UpstreamBehind
		}
		states[repo.ID] = state
	}
	ahead := map[uuid.UUID]map[string]int{}
	for _, b := range branches {
		state, ok := states[b.RepoID]
		if !ok {
			continue
		}
		state.Branches = append(state.Branches, gavelgit.BranchInfo{
			Name: b.Name, Head: b.HeadSHA, Ahead: b.Ahead, Behind: b.Behind, Worktree: deref(b.WorktreePath),
			Diff:         gavelgit.DiffStat{Commits: b.Commits, Files: b.Files, Adds: b.Adds, Dels: b.Dels},
			LastCommitAt: utc(b.LastCommitAt),
		})
		states[b.RepoID] = state
		if ahead[b.RepoID] == nil {
			ahead[b.RepoID] = map[string]int{}
		}
		ahead[b.RepoID][b.Name] = b.Ahead
	}
	for _, w := range worktrees {
		state, ok := states[w.RepoID]
		if !ok {
			continue
		}
		wt := Worktree{
			Worktree: gavelgit.Worktree{
				Path: w.Path, Branch: deref(w.Branch), Head: deref(w.HeadSHA),
				Primary: w.IsPrimary, Detached: w.Detached, Prunable: w.Prunable,
			},
			Changes: Changes{
				Staged: w.Staged, Unstaged: w.Unstaged, Both: w.Both, Untracked: w.Untracked,
				Conflict: w.Conflict, Adds: w.Adds, Dels: w.Dels,
			},
			Ahead: ahead[w.RepoID][deref(w.Branch)], LastCommitAt: utc(w.LastCommitAt),
			StatusError: deref(w.StatusError),
		}
		if w.TouchedAt != nil {
			touched := w.TouchedAt.UTC()
			wt.TouchedAt = &touched
		}
		if w.StatusScannedAt != nil {
			scanned := w.StatusScannedAt.UTC()
			wt.StatusScannedAt = &scanned
		}
		state.Worktrees = append(state.Worktrees, wt)
		states[w.RepoID] = state
	}
	return states, nil
}

// Generations returns the generation of each of the org's repos.
func (s *Store) Generations(ctx context.Context) (map[uuid.UUID]int64, error) {
	var rows []struct {
		ID         uuid.UUID
		Generation int64
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT repo_id AS id, generation FROM git_repo_overview WHERE `+inOrgRepo("repo_id"), s.org).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("load git repo generations: %w", err)
	}
	generations := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		generations[row.ID] = row.Generation
	}
	return generations, nil
}

// WorktreeFiles returns the uncommitted files the last status scan of the
// worktree recorded, and whether it was ever scanned.
func (s *Store) WorktreeFiles(ctx context.Context, repoID uuid.UUID, path string) ([]status.FileStatus, bool, error) {
	var row struct {
		Files           string
		StatusScannedAt *time.Time
	}
	result := s.db.WithContext(ctx).Raw(`
		SELECT w.files::text AS files, `+scannedAtColumn+` AS status_scanned_at
		FROM git_worktrees w
		LEFT JOIN git_worktree_overview o ON o.repo_id = w.repo_id AND o.path = w.path
		WHERE w.repo_id = ? AND w.path = ? AND w.removed_at IS NULL AND `+inOrgRepo("w.repo_id"),
		repoID, path, s.org).Scan(&row)
	if result.Error != nil {
		return nil, false, fmt.Errorf("load files of worktree %s: %w", path, result.Error)
	}
	if result.RowsAffected == 0 || row.StatusScannedAt == nil {
		return nil, false, nil
	}
	var files []status.FileStatus
	if err := json.Unmarshal([]byte(row.Files), &files); err != nil {
		return nil, false, fmt.Errorf("decode files of worktree %s: %w", path, err)
	}
	return files, true, nil
}

// BranchHead returns the tip of the local branch name as the last ref scan
// recorded it, and whether the repo has such a branch.
func (s *Store) BranchHead(ctx context.Context, repoID uuid.UUID, name string) (string, bool, error) {
	var heads []string
	if err := s.db.WithContext(ctx).Raw(`SELECT head_sha FROM git_branches WHERE repo_id = ? AND name = ? AND `+inOrgRepo("repo_id"),
		repoID, name, s.org).Scan(&heads).Error; err != nil {
		return "", false, fmt.Errorf("load head of branch %s: %w", name, err)
	}
	if len(heads) == 0 {
		return "", false, nil
	}
	return heads[0], true, nil
}

// Ranges returns the cached comparisons among keys; a key never computed has
// no entry.
func (s *Store) Ranges(ctx context.Context, repoID uuid.UUID, keys []RangeKey) (map[RangeKey]Range, error) {
	ranges := make(map[RangeKey]Range, len(keys))
	if len(keys) == 0 {
		return ranges, nil
	}
	heads := make([]string, 0, len(keys))
	wanted := make(map[RangeKey]bool, len(keys))
	for _, key := range keys {
		heads = append(heads, key.Head)
		wanted[key] = true
	}
	var rows []struct {
		BaseSHA, HeadSHA, MergeBase               string
		Ahead, Behind, Commits, Files, Adds, Dels int
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT base_sha, head_sha, merge_base, ahead, behind, commits, files, adds, dels FROM git_range_stats
		WHERE repo_id = ? AND head_sha IN ? AND `+inOrgRepo("repo_id"), repoID, heads, s.org).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("load cached ranges of git repo %s: %w", repoID, err)
	}
	for _, row := range rows {
		key := RangeKey{Base: row.BaseSHA, Head: row.HeadSHA}
		if !wanted[key] {
			continue
		}
		ranges[key] = Range{RangeKey: key, RangeCompare: gavelgit.RangeCompare{
			MergeBase: row.MergeBase, Ahead: row.Ahead, Behind: row.Behind,
			Diff: gavelgit.DiffStat{Commits: row.Commits, Files: row.Files, Adds: row.Adds, Dels: row.Dels},
		}}
	}
	return ranges, nil
}

// Range returns the cached comparison of head against base, nil when it was
// never computed.
func (s *Store) Range(ctx context.Context, repoID uuid.UUID, key RangeKey) (*Range, error) {
	var row struct {
		MergeBase                                 string
		Ahead, Behind, Commits, Files, Adds, Dels int
	}
	result := s.db.WithContext(ctx).Raw(`
		SELECT merge_base, ahead, behind, commits, files, adds, dels FROM git_range_stats
		WHERE repo_id = ? AND base_sha = ? AND head_sha = ? AND `+inOrgRepo("repo_id"), repoID, key.Base, key.Head, s.org).Scan(&row)
	if result.Error != nil {
		return nil, fmt.Errorf("load range %s..%s: %w", key.Base, key.Head, result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &Range{RangeKey: key, RangeCompare: gavelgit.RangeCompare{
		MergeBase: row.MergeBase, Ahead: row.Ahead, Behind: row.Behind,
		Diff: gavelgit.DiffStat{Commits: row.Commits, Files: row.Files, Adds: row.Adds, Dels: row.Dels},
	}}, nil
}

// RangeFiles returns the cached file list of a range, and whether one was
// stored.
func (s *Store) RangeFiles(ctx context.Context, repoID uuid.UUID, key RangeKey) ([]gavelgit.CommitFile, bool, error) {
	var blob *string
	if err := s.db.WithContext(ctx).Raw(`
		SELECT file_list::text FROM git_range_stats WHERE repo_id = ? AND base_sha = ? AND head_sha = ? AND `+inOrgRepo("repo_id"),
		repoID, key.Base, key.Head, s.org).Scan(&blob).Error; err != nil {
		return nil, false, fmt.Errorf("load files of range %s..%s: %w", key.Base, key.Head, err)
	}
	if blob == nil {
		return nil, false, nil
	}
	var files []gavelgit.CommitFile
	if err := json.Unmarshal([]byte(*blob), &files); err != nil {
		return nil, false, fmt.Errorf("decode files of range %s..%s: %w", key.Base, key.Head, err)
	}
	return files, true, nil
}

// SaveRangeFiles stores the file list of a range whose stats are cached.
func (s *Store) SaveRangeFiles(ctx context.Context, repoID uuid.UUID, key RangeKey, files []gavelgit.CommitFile) error {
	blob, err := json.Marshal(files)
	if err != nil {
		return fmt.Errorf("encode files of range %s..%s: %w", key.Base, key.Head, err)
	}
	result := s.db.WithContext(ctx).Exec(`
		UPDATE git_range_stats SET file_list = ?::jsonb WHERE repo_id = ? AND base_sha = ? AND head_sha = ? AND file_list IS NULL AND `+inOrgRepo("repo_id"),
		string(blob), repoID, key.Base, key.Head, s.org)
	if result.Error != nil {
		return fmt.Errorf("save files of range %s..%s: %w", key.Base, key.Head, result.Error)
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func utc(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.UTC()
}
