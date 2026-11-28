package gitstate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/commons/properties"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/google/uuid"
)

// Properties (-P key=value) choosing the git caches a status scan runs with.
// The builtin file monitor starts a daemon per worktree and measured slower
// than a plain status across ~150 worktrees, so it is off unless enabled.
// git.shadowIndex=false scans each worktree's own index, where git can keep
// none of its caches, instead of a copy (see shadowIndexes).
const (
	PropertyFSMonitor      = "git.fsmonitor"
	PropertyUntrackedCache = "git.untrackedCache"
	PropertyShadowIndex    = "git.shadowIndex"
)

// pollConfig is the git cache configuration of one status scan, read from the
// properties when the scan starts so a changed property applies to the next.
type pollConfig struct {
	FSMonitor, UntrackedCache, ShadowIndex bool
}

func currentPollConfig() pollConfig {
	return pollConfig{
		FSMonitor:      properties.On(false, PropertyFSMonitor),
		UntrackedCache: properties.On(true, PropertyUntrackedCache),
		ShadowIndex:    properties.On(true, PropertyShadowIndex),
	}
}

// scanGit is how a status scan runs git: the global options before every
// subcommand, and the environment naming the index it reads.
type scanGit struct {
	args, env []string
}

// git is how a scan runs git against the index copy at index, or against the
// worktree's own index when index is "".
//
// On the worktree's own index --no-optional-locks keeps the scan from taking
// the index lock a person's own git command needs. A copy is the scan's to
// lock and write. status.showUntrackedFiles=all is what lets git reuse its
// untracked cache for a listing of every untracked file, a split index would
// have git write, and expire, shared index files in the real git directory,
// and git runs the post-index-change hooks, those in the hooks directory and
// those set in configuration, on every write of an index: neither kind is to
// run for a write of a copy.
func (c pollConfig) git(index string) scanGit {
	caches := []string{
		"-c", "core.fsmonitor=" + strconv.FormatBool(c.FSMonitor),
		"-c", "core.untrackedCache=" + strconv.FormatBool(c.UntrackedCache),
	}
	if index == "" {
		return scanGit{args: append([]string{"--no-optional-locks"}, caches...)}
	}
	return scanGit{
		args: append(caches,
			"-c", "status.showUntrackedFiles=all", "-c", "core.splitIndex=false",
			"-c", "core.hooksPath="+os.DevNull, "-c", "hook.post-index-change.enabled=false"),
		env: []string{"GIT_INDEX_FILE=" + index},
	}
}

// run runs git with args after the scan's global options, in dir.
func (g scanGit) run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	args = slices.Concat(g.args, args)
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	if len(g.env) > 0 {
		cmd.Env = append(os.Environ(), g.env...)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	defer observeGitCommand(args, time.Now())
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// repoLocation is where a repository lives: its primary checkout and the
// directory holding the refs and worktree metadata all its worktrees share.
type repoLocation struct {
	RootDir   string
	CommonDir string
}

// locateRepo resolves the repository containing dir.
func locateRepo(ctx context.Context, dir string) (repoLocation, error) {
	worktrees, err := gavelgit.ListWorktrees(dir)
	if err != nil {
		return repoLocation{}, err
	}
	root, err := filepath.EvalSymlinks(worktrees[0].Path)
	if err != nil {
		return repoLocation{}, fmt.Errorf("resolve primary checkout of %s: %w", dir, err)
	}
	common, err := runGit(ctx, root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return repoLocation{}, err
	}
	commonDir, err := filepath.EvalSymlinks(strings.TrimSpace(string(common)))
	if err != nil {
		return repoLocation{}, fmt.Errorf("resolve git common dir of %s: %w", root, err)
	}
	return repoLocation{RootDir: root, CommonDir: commonDir}, nil
}

// refsResult is what a ref scan found: the live worktrees, and whether the
// stored rows changed.
type refsResult struct {
	Changed   bool
	Worktrees []gavelgit.Worktree
}

// scanRefs brings the repo's ref-level rows up to date. A fingerprint equal
// to the stored one ends the scan without comparing anything; otherwise only
// the (base, head) pairs that have no cached comparison yet run git. Git runs
// with no transaction open: the rows are written once it has finished.
func scanRefs(ctx context.Context, store *Store, repoID uuid.UUID, root string) (refsResult, error) {
	base, err := Base(root)
	if err != nil {
		return refsResult{}, err
	}
	worktrees, err := gavelgit.ListWorktrees(root)
	if err != nil {
		return refsResult{}, err
	}
	branches, err := gavelgit.ListBranches(root)
	if err != nil {
		return refsResult{}, err
	}
	byName := make(map[string]gavelgit.BranchRef, len(branches))
	for _, branch := range branches {
		byName[branch.Name] = branch
	}
	primary := worktrees[0]
	var upstream upstreamRef
	// An unborn or detached primary has no commit to measure against an upstream.
	if primary.Head != "" && !primary.Detached {
		if upstream, err = resolveUpstream(ctx, root, byName[primary.Branch].Upstream); err != nil {
			return refsResult{}, err
		}
	}
	fingerprint := refsFingerprint(base, upstream, worktrees, branches)
	unchanged, err := store.MarkRefsUnchanged(ctx, repoID, fingerprint)
	if err != nil {
		return refsResult{}, err
	}
	if unchanged {
		return refsResult{Worktrees: worktrees}, nil
	}

	update := RefsUpdate{
		Fingerprint: fingerprint, BaseBranch: base, CurrentBranch: primary.Branch,
		BaseCheckedOut: primary.Branch == base, Branches: branches,
		Upstream: upstream.Name, UpstreamSHA: upstream.SHA,
	}
	baseRef, ok := byName[base]
	if !ok {
		return refsResult{}, fmt.Errorf("base branch %q not found in %s", base, root)
	}
	update.BaseSHA = baseRef.Head
	keys := make([]RangeKey, 0, len(branches)+1)
	for _, branch := range branches {
		if branch.Name != base {
			keys = append(keys, RangeKey{Base: baseRef.Head, Head: branch.Head})
		}
	}
	if upstream.SHA != "" {
		keys = append(keys, RangeKey{Base: upstream.SHA, Head: primary.Head})
	}
	if update.Ranges, err = missingRanges(ctx, store, repoID, root, keys); err != nil {
		return refsResult{}, err
	}
	for _, wt := range worktrees {
		ref := WorktreeRef{Worktree: wt}
		switch {
		case wt.Prunable || wt.Head == "":
		case byName[wt.Branch].Head == wt.Head:
			ref.LastCommitAt = byName[wt.Branch].LastCommitAt
		default:
			if ref.LastCommitAt, err = gavelgit.CommitTime(root, wt.Head); err != nil {
				return refsResult{}, err
			}
		}
		update.Worktrees = append(update.Worktrees, ref)
	}
	changed, err := store.ApplyRefs(ctx, repoID, update)
	if err != nil {
		return refsResult{}, err
	}
	return refsResult{Changed: changed, Worktrees: worktrees}, nil
}

// missingRanges computes the comparisons among keys that are not cached yet.
func missingRanges(ctx context.Context, store *Store, repoID uuid.UUID, root string, keys []RangeKey) ([]Range, error) {
	missing, err := store.MissingRanges(ctx, repoID, keys)
	if err != nil {
		return nil, err
	}
	ranges := make([]Range, 0, len(missing))
	for _, key := range missing {
		compare, err := gavelgit.CompareRange(root, key.Base, key.Head)
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, Range{RangeKey: key, RangeCompare: compare})
		rangesComputed.WithLabelValues().Inc()
	}
	return ranges, nil
}

// upstreamRef is the primary checkout's upstream: its short name (e.g.
// origin/main) and the commit it points at. Both are empty when the branch
// tracks nothing or its upstream ref is gone.
type upstreamRef struct {
	Name, SHA string
}

// resolveUpstream resolves the full upstream ref a branch tracks. Remote refs
// are outside refs/heads, so the fingerprint carries the resolved commit to
// notice a fetch that moved only the upstream.
func resolveUpstream(ctx context.Context, root, ref string) (upstreamRef, error) {
	if ref == "" {
		return upstreamRef{}, nil
	}
	out, err := runGit(ctx, root, "rev-parse", "--verify", "--quiet", "--end-of-options", ref+"^{commit}")
	// --quiet exits 1, and only 1, when the ref names no commit: an upstream
	// deleted on the remote and pruned locally.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return upstreamRef{}, nil
	}
	if err != nil {
		return upstreamRef{}, err
	}
	name := strings.TrimPrefix(strings.TrimPrefix(ref, "refs/remotes/"), "refs/heads/")
	return upstreamRef{Name: name, SHA: strings.TrimSpace(string(out))}, nil
}

func refsFingerprint(base string, upstream upstreamRef, worktrees []gavelgit.Worktree, branches []gavelgit.BranchRef) string {
	hash := sha256.New()
	fmt.Fprintf(hash, "base %s\n", base)
	fmt.Fprintf(hash, "upstream %s %s\n", upstream.Name, upstream.SHA)
	for _, wt := range worktrees {
		fmt.Fprintf(hash, "worktree %s %s %s %t %t %t\n", wt.Path, wt.Branch, wt.Head, wt.Primary, wt.Detached, wt.Prunable)
	}
	for _, branch := range branches {
		fmt.Fprintf(hash, "branch %s %s %s %s\n", branch.Name, branch.Head, branch.Worktree, branch.LastCommitAt.Format("2006-01-02T15:04:05Z"))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// scanStatus brings one worktree's uncommitted state up to date. A
// fingerprint of HEAD, the porcelain status and the stat of every listed file
// equal to the stored one ends the scan before the line counts are read. It
// writes nothing when it fails, and like scanRefs runs git with no transaction
// open.
func scanStatus(ctx context.Context, store *Store, repoID uuid.UUID, path string, git scanGit) (bool, error) {
	fingerprint, err := statusFingerprint(ctx, path, git)
	if err != nil {
		return false, err
	}
	unchanged, err := store.MarkStatusUnchanged(ctx, repoID, path, fingerprint)
	if err != nil || unchanged {
		return false, err
	}
	changes, touched, files, err := worktreeChanges(ctx, path, git)
	if err != nil {
		return false, err
	}
	return store.ApplyStatus(ctx, repoID, path, StatusUpdate{Fingerprint: fingerprint, Changes: changes, TouchedAt: touched, Files: files})
}

// statusScanFormat is part of every status fingerprint; bump it whenever the
// stored scan's shape changes so existing scans are recomputed once. Format 2
// lists each file of an untracked directory instead of one "dir/" entry.
const statusScanFormat = 2

func statusFingerprint(ctx context.Context, path string, git scanGit) (string, error) {
	head, err := git.run(ctx, path, "rev-parse", "--verify", "--quiet", "HEAD")
	// --quiet exits 1, and only 1, when HEAD names no commit: an unborn branch,
	// whose status still counts.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		head, err = nil, nil
	}
	if err != nil {
		return "", err
	}
	porcelain, err := git.run(ctx, path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "status-format %d\n", statusScanFormat)
	hash.Write(head)
	hash.Write(porcelain)
	for _, file := range porcelainPaths(porcelain) {
		info, err := os.Lstat(filepath.Join(path, file))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("stat changed file %s in worktree %s: %w", file, path, err)
		}
		fmt.Fprintf(hash, "%s %d %d\n", file, info.ModTime().UnixNano(), info.Size())
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// porcelainPaths lists the paths of `git status --porcelain=v1 -z` output.
// A rename or copy record is followed by its source path, which is skipped.
func porcelainPaths(raw []byte) []string {
	var paths []string
	records := bytes.Split(raw, []byte{0})
	for i := 0; i < len(records); i++ {
		record := records[i]
		if len(record) < 4 {
			continue
		}
		paths = append(paths, string(record[3:]))
		if record[0] == 'R' || record[0] == 'C' {
			i++
		}
	}
	return paths
}

func runGit(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return scanGit{}.run(ctx, dir, args...)
}
