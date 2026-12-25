package gitstate_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons-db/dbtest"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/gitstate"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

// trackedRepo is a main checkout with a linked worktree on an unmerged
// branch, tracked against a migrated database.
type trackedRepo struct {
	root, feature string
	base          string
	dsn           string
	db            *gorm.DB
	tracker       *gitstate.Tracker
	// runCtx is the tracker's context, for a second tracker over the same rows.
	runCtx context.Context
	// stop ends the tracker's context, as the process's shutdown does.
	stop context.CancelFunc
}

func git(dir string, args ...string) string {
	GinkgoHelper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %s:\n%s", strings.Join(args, " "), out)
	return strings.TrimSpace(string(out))
}

func write(dir, file, content string) {
	GinkgoHelper()
	Expect(os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644)).To(Succeed())
}

func commit(dir, file, content, message string) string {
	GinkgoHelper()
	write(dir, file, content)
	git(dir, "add", file)
	git(dir, "commit", "-q", "-m", message)
	return git(dir, "rev-parse", "HEAD")
}

func newTrackedRepo(ctx context.Context, opts gitstate.Options) *trackedRepo {
	GinkgoHelper()
	handle := dbtest.ForGinkgo(databasetest.Migrated("gavel_gitstate"))
	GinkgoT().Setenv(database.EnvDSN, handle.DSN())
	GinkgoT().Setenv(database.EnvDisable, "")
	GinkgoT().Setenv(database.LegacyEnvDisable, "")
	opened, err := database.Open(ctx)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { Expect(opened.Close()).To(Succeed()) })

	tmp, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	r := &trackedRepo{root: filepath.Join(tmp, "repo"), feature: filepath.Join(tmp, "wt-feature"), db: opened.Gorm(), dsn: handle.DSN()}
	Expect(os.MkdirAll(r.root, 0o755)).To(Succeed())
	git(r.root, "init", "-q", "-b", "main")
	git(r.root, "config", "user.email", "test@example.com")
	git(r.root, "config", "user.name", "Test User")
	// No origin: the PR base resolves to the default, main.
	r.base = commit(r.root, "README.md", "one\ntwo\n", "chore: initial")
	git(r.root, "worktree", "add", "-q", "-b", "feature", r.feature, r.base)
	commit(r.feature, "a.txt", "a1\na2\n", "feat: a")

	runCtx, cancel := context.WithCancel(context.Background())
	opts.Store, opts.Context, r.runCtx = gitstate.NewStore(r.db), runCtx, runCtx
	r.tracker, r.stop = gitstate.NewTracker(opts), cancel
	DeferCleanup(func() {
		cancel()
		r.tracker.Close()
	})
	return r
}

func (r *trackedRepo) count(query string, args ...any) int64 {
	GinkgoHelper()
	var n int64
	Expect(r.db.Raw(query, args...).Scan(&n).Error).To(Succeed())
	return n
}

func (r *trackedRepo) generation() int64 {
	GinkgoHelper()
	return r.count(`SELECT o.generation FROM git_repo_overview o JOIN git_repos r ON r.id = o.repo_id WHERE r.root_dir = ?`, r.root)
}

var _ = Describe("Tracker", func() {
	It("loads worktrees and branches against the remote default branch master", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		git(r.root, "branch", "-m", "main", "master")
		git(r.root, "remote", "add", "origin", filepath.Join(filepath.Dir(r.root), "origin.git"))
		git(r.root, "update-ref", "refs/remotes/origin/master", r.base)
		git(r.root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/master")

		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Error).To(BeEmpty())
		Expect(state.Base).To(Equal("master"))
		Expect(state.BaseSHA).To(Equal(r.base))
		Expect(state.BaseCheckedOut).To(BeTrue())
		Expect(state.Worktrees).To(HaveLen(2))
		Expect(state.Branches).To(HaveLen(1))
		Expect(state.Branches[0].Name).To(Equal("feature"))
	})

	It("scans a repository on first read: base, worktrees with uncommitted changes, and unmerged branches", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		write(r.feature, "a.txt", "a1\na2\na3\n")

		state, err := r.tracker.State(ctx, r.root)

		Expect(err).NotTo(HaveOccurred())
		Expect(state.Base).To(Equal("main"))
		Expect(state.CurrentBranch).To(Equal("main"))
		Expect(state.BaseCheckedOut).To(BeTrue())
		Expect(state.ComputedAt).To(BeTemporally("~", time.Now(), time.Minute))
		Expect(state.Worktrees).To(HaveLen(2))
		Expect(state.Worktrees[0].Path).To(Equal(r.root))
		Expect(state.Worktrees[0].Primary).To(BeTrue())
		Expect(state.Worktrees[1].Path).To(Equal(r.feature))
		Expect(state.Worktrees[1].Ahead).To(Equal(1))
		Expect(state.Worktrees[1].Changes).To(Equal(gitstate.Changes{Unstaged: 1, Adds: 1}))
		Expect(state.Branches).To(HaveLen(1))
		Expect(state.Branches[0].Name).To(Equal("feature"))
		Expect(state.Branches[0].Worktree).To(Equal(r.feature))
		Expect(state.Branches[0].Diff).To(Equal(gavelgit.DiffStat{Commits: 1, Files: 1, Adds: 2}))
		Expect(state.Upstream).To(BeEmpty(), "main tracks no upstream")
	})

	It("counts the primary checkout's commits ahead of and behind its upstream, rescanning when only the remote ref moves", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		bare := filepath.Join(filepath.Dir(r.root), "origin.git")
		git(filepath.Dir(r.root), "init", "-q", "--bare", "-b", "main", bare)
		git(r.root, "remote", "add", "origin", bare)
		git(r.root, "push", "-q", "-u", "origin", "main")
		commit(r.root, "local.txt", "l\n", "feat: local")
		git(r.feature, "push", "-q", "origin", "HEAD:main")
		git(r.root, "fetch", "-q", "origin")

		state, err := r.tracker.State(ctx, r.root)

		Expect(err).NotTo(HaveOccurred())
		Expect([]any{state.Upstream, state.UpstreamAhead, state.UpstreamBehind}).To(Equal([]any{"origin/main", 1, 1}))

		commit(r.feature, "remote.txt", "r\n", "feat: remote")
		git(r.feature, "push", "-q", "origin", "HEAD:main")
		git(r.root, "fetch", "-q", "origin")
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		state, err = r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{state.Upstream, state.UpstreamAhead, state.UpstreamBehind}).To(Equal([]any{"origin/main", 1, 2}))
	})

	It("computes no comparison and changes nothing when refs and worktrees are unchanged", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		generation := r.generation()
		ranges := r.count(`SELECT count(*) FROM git_range_stats`)

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		Expect(r.generation()).To(Equal(generation))
		Expect(r.count(`SELECT count(*) FROM git_range_stats`)).To(Equal(ranges))
	})

	It("computes exactly one new comparison when a branch head moves", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		ranges := r.count(`SELECT count(*) FROM git_range_stats`)

		head := commit(r.feature, "b.txt", "b1\n", "feat: b")
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())

		Expect(r.count(`SELECT count(*) FROM git_range_stats`)).To(Equal(ranges + 1))
		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Branches[0].Head).To(Equal(head))
		Expect(state.Branches[0].Diff).To(Equal(gavelgit.DiffStat{Commits: 2, Files: 2, Adds: 3}))
	})

	It("replaces a worktree's recorded files when its status changes, and only then", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		files, err := r.tracker.Files(ctx, r.root, r.feature)
		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(BeEmpty())

		write(r.feature, "new.txt", "n1\nn2\n")
		write(r.feature, "a.txt", "a1\n")
		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		generation := r.generation()

		files, err = r.tracker.Files(ctx, r.root, r.feature)
		Expect(err).NotTo(HaveOccurred())
		paths := map[string]string{}
		for _, file := range files {
			paths[file.Path] = string(file.State)
		}
		Expect(paths).To(Equal(map[string]string{"a.txt": "unstaged", "new.txt": "untracked"}))

		Expect(r.tracker.Rescan(ctx, r.root)).To(Succeed())
		Expect(r.generation()).To(Equal(generation), "an unchanged status writes nothing a reader sees")
	})

	It("rescans the refs of a repository on its own when a commit lands under .git", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Debounce: 20 * time.Millisecond})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())

		head := commit(r.feature, "c.txt", "c1\n", "feat: c")

		Eventually(func(g Gomega) {
			state, err := r.tracker.State(ctx, r.root)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(state.Branches).To(HaveLen(1))
			g.Expect(state.Branches[0].Head).To(Equal(head))
		}).WithTimeout(10 * time.Second).WithPolling(100 * time.Millisecond).Should(Succeed())
	})

	It("rescans a worktree on its own while it is focused", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{Hot: 200 * time.Millisecond})
		Expect(r.tracker.Start()).To(Succeed())
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())

		r.tracker.Focus(r.feature, time.Minute)
		write(r.feature, "focus.txt", "f\n")

		Eventually(func(g Gomega) {
			state, err := r.tracker.State(ctx, r.root)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(state.Worktrees[1].Changes.Untracked).To(Equal(1))
		}).WithTimeout(10 * time.Second).WithPolling(100 * time.Millisecond).Should(Succeed())
	})

	It("dates the state by its ref scan and each worktree by its own status scan", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		staleStatus := time.Now().Add(-time.Hour)
		Expect(r.db.Exec(`UPDATE git_worktree_overview SET status_scanned_at = ? WHERE path = ?`, staleStatus, r.feature).Error).To(Succeed())
		Expect(r.db.Exec(`UPDATE git_worktrees SET status_scanned_at = ? WHERE path = ?`, staleStatus, r.feature).Error).To(Succeed())

		state, err := r.tracker.State(ctx, r.root)

		Expect(err).NotTo(HaveOccurred())
		Expect(state.ComputedAt).To(BeTemporally("~", time.Now(), time.Minute), "a stale worktree does not age the refs")
		Expect(state.Worktrees[0].StatusScannedAt).NotTo(BeNil())
		Expect(*state.Worktrees[0].StatusScannedAt).To(BeTemporally("~", time.Now(), time.Minute))
		Expect(state.Worktrees[1].StatusScannedAt).NotTo(BeNil())
		Expect(*state.Worktrees[1].StatusScannedAt).To(BeTemporally("~", staleStatus, time.Second))
	})

	It("tracks a repository whose first scan fails and reports the failure as its state's error", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		write(r.root, ".gavel.yaml", "pr:\n  base: main\n")
		git(r.root, "branch", "-m", "main", "trunk")

		_, err := r.tracker.Track(ctx, r.root)
		Expect(err).NotTo(HaveOccurred(), "the repo is registered even though its refs scan failed")

		_, err = r.tracker.State(ctx, r.root)
		Expect(err).To(MatchError(ContainSubstring(`base branch "main" not found`)))
	})

	It("remembers a directory that is not a git work tree instead of running git on every read", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		plain := GinkgoT().TempDir()
		_, first := r.tracker.Track(ctx, plain)
		Expect(first).To(HaveOccurred())

		GinkgoT().Setenv("PATH", GinkgoT().TempDir())
		_, second := r.tracker.Track(ctx, plain)

		Expect(second).To(MatchError(first.Error()), "the second Track answers from memory, without git on PATH")
	})

	It("finds a worktree created after the last scan", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		late := filepath.Join(filepath.Dir(r.root), "wt-late")
		git(r.root, "worktree", "add", "-q", "-b", "late", late, r.base)

		wt, found, err := r.tracker.WorktreeOf(ctx, r.root, late)

		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(wt.Branch).To(Equal("late"))
	})
})

var _ = Describe("Store", func() {
	It("writes a scan another process already applied only once", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		store := gitstate.NewStore(r.db)
		id, err := store.EnsureRepo(ctx, "/repo", "/repo/.git")
		Expect(err).NotTo(HaveOccurred())
		refs := gitstate.RefsUpdate{
			Fingerprint: "refs-1", BaseBranch: "main", BaseSHA: "base", CurrentBranch: "main", BaseCheckedOut: true,
			Worktrees: []gitstate.WorktreeRef{{Worktree: gavelgit.Worktree{Path: "/repo", Branch: "main", Head: "base", Primary: true}}},
			Branches:  []gavelgit.BranchRef{{Name: "main", Head: "base"}},
		}
		status := gitstate.StatusUpdate{Fingerprint: "status-1", Changes: gitstate.Changes{Untracked: 1}}

		Expect(store.ApplyRefs(ctx, id, refs)).To(BeTrue())
		Expect(store.ApplyStatus(ctx, id, "/repo", status)).To(BeTrue())
		generation := r.count(`SELECT generation FROM git_repo_overview WHERE repo_id = ?`, id)

		Expect(gitstate.NewStore(r.db).ApplyRefs(ctx, id, refs)).To(BeFalse())
		Expect(gitstate.NewStore(r.db).ApplyStatus(ctx, id, "/repo", status)).To(BeFalse())

		Expect(r.count(`SELECT generation FROM git_repo_overview WHERE repo_id = ?`, id)).To(Equal(generation),
			"the second process's identical scan announces nothing")
	})

	It("stores a range's file list once", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		state, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		id, err := r.tracker.Track(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		key := gitstate.RangeKey{Base: r.base, Head: state.Branches[0].Head}
		store := r.tracker.Store()

		Expect(store.SaveRangeFiles(ctx, id, key, []gavelgit.CommitFile{{Path: "a.txt", Status: "added", Adds: 2}})).To(Succeed())
		Expect(store.SaveRangeFiles(ctx, id, key, []gavelgit.CommitFile{{Path: "other.txt"}})).To(Succeed())

		files, stored, err := store.RangeFiles(ctx, id, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(stored).To(BeTrue())
		Expect(files).To(Equal([]gavelgit.CommitFile{{Path: "a.txt", Status: "added", Adds: 2}}))
	})
})

// heldStatusCalls counts the `git status` commands heldGitStatus's git has
// been asked to run.
func heldStatusCalls() int {
	GinkgoHelper()
	calls, err := os.ReadFile(filepath.Join(os.Getenv("GIT_HOLD_DIR"), "calls"))
	if os.IsNotExist(err) {
		return 0
	}
	Expect(err).NotTo(HaveOccurred())
	return strings.Count(string(calls), "\n")
}

// heldGitStatus puts a git on PATH that waits, on every `git status`, until
// release is called, and reports once one is waiting.
func heldGitStatus() (waiting func() bool, release func()) {
	GinkgoHelper()
	real, err := exec.LookPath("git")
	Expect(err).NotTo(HaveOccurred())
	bin, hold := GinkgoT().TempDir(), GinkgoT().TempDir()
	script := `#!/bin/sh
case " $* " in
*" status "*)
	echo >> "$GIT_HOLD_DIR/calls"
	: > "$GIT_HOLD_DIR/waiting"
	while [ ! -e "$GIT_HOLD_DIR/release" ]; do sleep 0.05; done
	;;
esac
exec "$GIT_HOLD_REAL" "$@"
`
	Expect(os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755)).To(Succeed())
	GinkgoT().Setenv("GIT_HOLD_DIR", hold)
	GinkgoT().Setenv("GIT_HOLD_REAL", real)
	GinkgoT().Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	waiting = func() bool {
		_, err := os.Stat(filepath.Join(hold, "waiting"))
		return err == nil
	}
	release = func() {
		Expect(os.WriteFile(filepath.Join(hold, "release"), nil, 0o644)).To(Succeed())
	}
	return waiting, release
}

var _ = Describe("a repository an earlier process scanned", func() {
	It("is read from its stored rows without a scan, then rescanned in the background", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		write(r.feature, "late.txt", "l\n")
		restarted := gitstate.NewTracker(gitstate.Options{Store: gitstate.NewStore(r.db), Context: r.runCtx})
		DeferCleanup(restarted.Close)
		scans := statusScans()

		state, err := restarted.State(ctx, r.root)

		Expect(err).NotTo(HaveOccurred())
		Expect(statusScans()).To(Equal(scans), "the read ran no status scan")
		Expect(state.Worktrees).To(HaveLen(2))
		Expect(state.Worktrees[1].Changes.Untracked).To(BeZero(), "the stored rows predate the new file")

		Expect(restarted.Start()).To(Succeed())
		Eventually(func(g Gomega) {
			state, err := restarted.State(ctx, r.root)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(state.Worktrees[1].Changes.Untracked).To(Equal(1))
		}).WithTimeout(10 * time.Second).WithPolling(100 * time.Millisecond).Should(Succeed())
	})
})

var _ = Describe("a scan", func() {
	It("holds no database connection while git runs", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		pool, err := r.db.DB()
		Expect(err).NotTo(HaveOccurred())
		waiting, release := heldGitStatus()
		done := make(chan error, 1)

		go func() { done <- r.tracker.Rescan(ctx, r.root) }()

		Eventually(waiting).WithTimeout(10 * time.Second).WithPolling(20 * time.Millisecond).Should(BeTrue())
		Expect(pool.Stats().InUse).To(BeZero())
		release()
		Eventually(done).WithTimeout(30 * time.Second).Should(Receive(BeNil()))
	})
})

var _ = Describe("porcelain paths", func() {
	It("lists each record's path and skips a rename's source", func() {
		raw := []byte(" M a.txt\x00R  new.txt\x00old.txt\x00?? dir/u.txt\x00")
		Expect(gitstate.PorcelainPaths(raw)).To(Equal([]string{"a.txt", "new.txt", "dir/u.txt"}))
	})
})

var _ = Describe("Tracker shutdown", func() {
	It("lets the background scan running when its context ends finish, and Close waits for it", func(ctx SpecContext) {
		r := newTrackedRepo(ctx, gitstate.Options{})
		_, err := r.tracker.State(ctx, r.root)
		Expect(err).NotTo(HaveOccurred())
		scanned := func() time.Time {
			GinkgoHelper()
			var at time.Time
			Expect(r.db.Raw(`SELECT status_scanned_at FROM git_worktree_overview WHERE path = ?`, r.feature).Scan(&at).Error).To(Succeed())
			return at
		}
		before := scanned()
		// The worktree's next status scan waits on this lock.
		lock := r.db.Begin()
		Expect(lock.Exec(`LOCK TABLE git_worktree_overview IN SHARE MODE`).Error).To(Succeed())
		DeferCleanup(func() { lock.Rollback() })

		r.tracker.Touch(r.feature)
		Eventually(func() int64 {
			return r.count(`SELECT count(*) FROM pg_stat_activity WHERE pid <> pg_backend_pid()
				AND wait_event_type = 'Lock' AND query LIKE '%UPDATE git_worktree_overview%'`)
		}, 10*time.Second, 20*time.Millisecond).Should(BeNumerically(">", 0), "the status scan marks the worktree scanned")

		r.stop()
		closed := make(chan struct{})
		go func() {
			r.tracker.Close()
			close(closed)
		}()
		Consistently(closed, 300*time.Millisecond).ShouldNot(BeClosed(), "Close waits for the scan in flight")
		Expect(lock.Commit().Error).To(Succeed())
		Eventually(closed, 10*time.Second).Should(BeClosed())
		Expect(scanned()).To(BeTemporally(">", before), "the scan ran to completion")
	})
})
