package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/slots"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel __workspace", func() {
	const repo, name = "acme/app", "main"
	var w workspaces
	var client, sha string
	var refs int

	bare := func() string { return filepath.Join(w.repoDir, repo+".git") }
	// push pushes the client's HEAD to a new offload ref and returns the ref.
	push := func() string {
		refs++
		ref := "refs/gavel/offload/run-" + string(rune('a'+refs))
		gitIn(client, "push", "--quiet", bare(), "HEAD:"+ref)
		return ref
	}
	commit := func(file, content string) {
		Expect(os.WriteFile(filepath.Join(client, file), []byte(content), 0o644)).To(Succeed())
		gitIn(client, "add", ".")
		gitIn(client, "commit", "--quiet", "-m", file)
	}
	worktrees := func() string { return gitIn(bare(), "worktree", "list", "--porcelain") }
	command := func(args ...string) (string, error) {
		GinkgoT().Setenv(RepoDirEnv, w.repoDir)
		GinkgoT().Setenv(WorkRootEnv, w.workRoot)
		var out bytes.Buffer
		err := RunWorkspaceCommand(context.Background(), args, &out)
		return out.String(), err
	}

	BeforeEach(func() {
		w = workspaces{repoDir: resolvedTempDir(), workRoot: resolvedTempDir(), wait: 100 * time.Millisecond}
		Expect(ensureBareRepo(w.repoDir, repo+".git")).To(Succeed())
		client, sha = committedRepo("package main\n")
		commit(".gitignore", "*.log\n")
		sha = strings.TrimSpace(gitIn(client, "rev-parse", "HEAD"))
	})

	It("opens a workspace idempotently without checking anything out", func() {
		first, err := command("open", repo, name)
		Expect(err).NotTo(HaveOccurred())
		second, err := command("open", repo, name)
		Expect(err).NotTo(HaveOccurred())
		src := filepath.Join(w.workRoot, "workspaces", repo, name, "src")
		Expect([]string{first, second}).To(Equal([]string{src + "\n", src + "\n"}))
		Expect(src).NotTo(BeAnExistingFile())
		Expect(os.ReadFile(filepath.Join(filepath.Dir(src), workspaceMarker))).To(Equal([]byte(repo)))
	})

	It("keeps a repository without an owner apart from an owner of the same name", func() {
		single, err := w.open("acme", "app")
		Expect(err).NotTo(HaveOccurred())
		nested, err := w.open("acme/app", "x")
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{single, nested}).To(Equal([]string{
			filepath.Join(w.workRoot, "workspaces", "_", "acme", "app", "src"),
			filepath.Join(w.workRoot, "workspaces", "acme", "app", "x", "src"),
		}))
		var owners []string
		for _, src := range []string{single, nested} {
			Expect(os.Mkdir(src, 0o755)).To(Succeed())
			dir, _, err := resolveInWorkspace(w.workRoot, filepath.Join(src, "."))
			Expect(err).NotTo(HaveOccurred())
			owners = append(owners, dir)
		}
		Expect(owners).To(Equal([]string{filepath.Dir(single), filepath.Dir(nested)}))
		_, _, err = resolveInWorkspace(w.workRoot, filepath.Dir(filepath.Dir(nested)))
		Expect(err).To(MatchError(ContainSubstring("is not inside a workspace or job")), "acme/app's owner directory is no workspace")
	})

	It("syncs into a worktree, then updates it in place keeping ignored files and dropping untracked ones", func() {
		out, err := command("sync", repo, name, push())
		Expect(err).NotTo(HaveOccurred())
		src := strings.TrimSpace(out)
		dotGit, err := os.Lstat(filepath.Join(src, ".git"))
		Expect(err).NotTo(HaveOccurred())
		Expect(dotGit.Mode().IsRegular()).To(BeTrue(), "src is a worktree of the bare repo")
		Expect(os.WriteFile(filepath.Join(src, "build.log"), []byte("cached"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(src, "stray.txt"), nil, 0o644)).To(Succeed())
		commit("main.go", "package main // v2\n")
		ref := push()

		Expect(command("sync", repo, name, ref)).To(Equal(src + "\n"))

		Expect(os.ReadFile(filepath.Join(src, "main.go"))).To(Equal([]byte("package main // v2\n")))
		Expect(os.ReadFile(filepath.Join(src, "build.log"))).To(Equal([]byte("cached")))
		Expect(filepath.Join(src, "stray.txt")).NotTo(BeAnExistingFile())
		Expect(gitIn(bare(), "for-each-ref", "refs/gavel/offload")).To(BeEmpty(), "synced refs are deleted")
	})

	// heldFor takes dir's lock in mode and lets it go after d.
	heldFor := func(dir string, mode lockMode, d time.Duration) {
		lock, held, err := lockWorkspace(dir, mode, 0)
		Expect([]any{held, err}).To(Equal([]any{true, nil}))
		time.AfterFunc(d, func() { unlockWorkspace(lock) })
	}

	It("syncs while a gavel-exec child runs in the workspace, and serializes concurrent syncs", func() {
		src, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Dir(src)
		release, err := holdWorkspace(dir, time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(release)
		commit("main.go", "package main // v2\n")

		Expect(w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})).To(Equal(src))
		Expect(os.ReadFile(filepath.Join(src, "main.go"))).To(Equal([]byte("package main // v2\n")))

		heldFor(dir, syncExclusive, w.wait/4)
		Expect(w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})).To(Equal(src), "waits for the other sync")
		heldFor(dir, syncExclusive, time.Minute)
		_, err = w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).To(MatchError(ContainSubstring("workspace main is being synced by another client")))
	})

	It("lets a gavel-exec child wait for rm or GC to let go, and fails when they hold past the bound", func() {
		src, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Dir(src)

		heldFor(dir, useExclusive, 50*time.Millisecond)
		release, err := holdWorkspace(dir, time.Now(), 5*time.Second)
		Expect(err).NotTo(HaveOccurred())
		release()

		heldFor(dir, useExclusive, time.Minute)
		_, err = holdWorkspace(dir, time.Now(), 50*time.Millisecond)
		Expect(err).To(MatchError(ContainSubstring("workspace main is being removed")))
	})

	It("lists without making a gavel-exec child fail", func() {
		src, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Dir(src)
		heldFor(dir, lockMode{kind: execLock}, 50*time.Millisecond)

		release, err := holdWorkspace(dir, time.Now(), 0)
		Expect(err).NotTo(HaveOccurred(), "a list probe in progress only delays the child")
		release()
	})

	It("skips the checkout of a ref whose tree the clean worktree already has, still deleting the ref", func() {
		src, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(src, "build.log"), []byte("cached"), 0o644)).To(Succeed())
		gitIn(client, "commit", "--quiet", "--allow-empty", "-m", "same tree")

		Expect(w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})).To(Equal(src))

		Expect(strings.TrimSpace(gitIn(src, "rev-parse", "HEAD"))).To(Equal(sha), "HEAD stays: nothing was checked out")
		Expect(os.ReadFile(filepath.Join(src, "build.log"))).To(Equal([]byte("cached")))
		Expect(gitIn(bare(), "for-each-ref", "refs/gavel/offload")).To(BeEmpty())
	})

	It("removes a stale git index lock before checking out, but refuses a fresh one", func() {
		src, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		indexLock := strings.TrimSpace(gitIn(src, "rev-parse", "--path-format=absolute", "--git-path", "index.lock"))
		Expect(os.WriteFile(indexLock, nil, 0o644)).To(Succeed())
		commit("main.go", "package main // v2\n")

		_, err = w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).To(MatchError(ContainSubstring("another git process is running in workspace main")))
		Expect(indexLock).To(BeAnExistingFile())

		stale := time.Now().Add(-2 * job.ChildStopGrace)
		Expect(os.Chtimes(indexLock, stale, stale)).To(Succeed())
		Expect(w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})).To(Equal(src))
		Expect(os.ReadFile(filepath.Join(src, "main.go"))).To(Equal([]byte("package main // v2\n")))
		Expect(indexLock).NotTo(BeAnExistingFile())
	})

	It("adds each job its own worktree on the shared objects, and release removes and prunes it", func() {
		pushed := []string{push(), push()}
		objects := gitIn(bare(), "count-objects", "-v")
		var srcs []string
		for _, ref := range pushed {
			out, err := command("job", repo, ref)
			Expect(err).NotTo(HaveOccurred())
			id, src, ok := strings.Cut(strings.TrimSpace(out), "\t")
			Expect(ok).To(BeTrue(), out)
			Expect(src).To(Equal(filepath.Join(w.workRoot, "jobs", repo, id, "src")))
			Expect(strings.TrimSpace(gitIn(src, "rev-parse", "HEAD"))).To(Equal(sha))
			srcs = append(srcs, src)
		}
		Expect(srcs[0]).NotTo(Equal(srcs[1]))
		Expect(gitIn(bare(), "count-objects", "-v")).To(Equal(objects), "jobs add no objects to the bare repo")

		id := filepath.Base(filepath.Dir(srcs[0]))
		Expect(command("release", repo, id)).To(BeEmpty())

		Expect(filepath.Dir(srcs[0])).NotTo(BeADirectory())
		Expect(worktrees()).NotTo(ContainSubstring(srcs[0]))
		Expect(worktrees()).To(ContainSubstring(srcs[1]))
	})

	It("releases only jobs, never a stable workspace", func() {
		Expect(command("sync", repo, name, push())).Error().NotTo(HaveOccurred())
		_, err := command("release", repo, name)
		Expect(err).To(MatchError(ContainSubstring("main is not a job of acme/app")))
		Expect(filepath.Join(w.workRoot, "workspaces", repo, name, "src", "main.go")).To(BeAnExistingFile())
	})

	It("lists stable workspaces as JSON lines with their use and state", func() {
		synced, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		open, err := w.open(repo, "feat-x-1a2b3c")
		Expect(err).NotTo(HaveOccurred())
		at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		Expect(os.Chtimes(filepath.Join(filepath.Dir(open), workspaceMarker), at, at)).To(Succeed())
		release, err := holdWorkspace(filepath.Dir(synced), time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(release)

		out, err := command("list", repo)
		Expect(err).NotTo(HaveOccurred())
		var listed []WorkspaceInfo
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			var info WorkspaceInfo
			Expect(json.Unmarshal([]byte(line), &info)).To(Succeed(), line)
			info.LastUsed = info.LastUsed.UTC()
			if info.Synced {
				Expect(info.LastUsed).To(BeTemporally("~", time.Now(), time.Minute))
				info.LastUsed = time.Time{}
			}
			listed = append(listed, info)
		}
		Expect(listed).To(ConsistOf(
			WorkspaceInfo{Repo: repo, Name: "feat-x-1a2b3c", Path: open, LastUsed: at},
			WorkspaceInfo{Repo: repo, Name: name, Path: synced, Busy: true, Synced: true},
		))
	})

	It("reports the machine, its disk, workspaces and which jobs are running", func() {
		synced, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		running, src, err := w.job(context.Background(), workspaceJob{Repo: repo, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		release, err := holdWorkspace(filepath.Dir(src), time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(release)
		finished, idle, err := w.job(context.Background(), workspaceJob{Repo: repo, Ref: push()})
		Expect(err).NotTo(HaveOccurred())

		out, err := command("status")
		Expect(err).NotTo(HaveOccurred())
		var status RunnerStatus
		Expect(json.Unmarshal([]byte(out), &status)).To(Succeed())
		Expect(status.Disk.Used).To(And(BeNumerically(">", 0), BeNumerically("<=", status.Disk.Capacity)))
		Expect(status.Disk.Available).To(And(BeNumerically(">", 0), BeNumerically("<", status.Disk.Capacity)))
		Expect(status.Workspaces).To(ConsistOf(HaveField("Path", synced)))
		for i, job := range status.Jobs {
			Expect(job.Started).To(BeTemporally("~", time.Now(), time.Minute))
			status.Jobs[i].Started = time.Time{}
		}
		Expect(status.Jobs).To(ConsistOf(RunnerJob{ID: running, Repo: repo, Running: true}, RunnerJob{ID: finished, Repo: repo}))
		Expect(workspaceLockPath(filepath.Dir(idle), execLock)).NotTo(BeAnExistingFile(), "looking at a job must not leave a lock behind")
	})

	It("never takes a concurrent probe for a running command", func() {
		_, src, err := w.job(context.Background(), workspaceJob{Repo: repo, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Dir(src)
		release, err := holdWorkspace(dir, time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		release()

		type probe struct {
			busy bool
			err  error
		}
		probes := make(chan probe)
		for range 8 {
			go func() {
				var seen probe
				for range 200 {
					busy, err := workspaceBusy(dir)
					seen = probe{busy: seen.busy || busy, err: errors.Join(seen.err, err)}
				}
				probes <- seen
			}()
		}
		for range 8 {
			Expect(<-probes).To(Equal(probe{}))
		}
	})

	It("does not bring back the lock of a job released before it is probed", func() {
		id, src, err := w.job(context.Background(), workspaceJob{Repo: repo, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		dir := filepath.Dir(src)
		release, err := holdWorkspace(dir, time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		release()
		Expect(w.release(context.Background(), repo, id)).To(Succeed())

		Expect(workspaceBusy(dir)).To(BeFalse())
		Expect(workspaceLockPath(dir, execLock)).NotTo(BeAnExistingFile())
	})

	It("lists the other workspaces and jobs while some are removed", func() {
		src, err := w.open(repo, name)
		Expect(err).NotTo(HaveOccurred())
		churned, work := make(chan error), safefs.RemoveContext{AllowedRoot: w.workRoot}
		go func() {
			var errs []error
			for range 300 {
				_, err := w.open(repo, "short-lived")
				job := w.jobDir(repo, "short-lived")
				errs = append(errs, err, markWorkspace(job, repo, time.Now()),
					safefs.SafeRemove(w.workspaceDir(repo, "short-lived"), work), safefs.SafeRemove(job, work))
			}
			churned <- errors.Join(errs...)
		}()
		for {
			select {
			case err := <-churned:
				Expect(err).NotTo(HaveOccurred())
				return
			default:
			}
			Expect(w.list("")).To(ContainElement(HaveField("Path", src)))
			Expect(w.jobs()).Error().NotTo(HaveOccurred())
		}
	})

	It("reports CPU and memory, or why it cannot measure them", func() {
		percent := 37.5
		Expect(usageStatus(slots.Usage{CPUs: 4, CPUPercent: percent, Memory: 8, MemoryUsed: 3}, nil)).
			To(Equal(RunnerStatus{CPUs: 4, CPUPercent: &percent, Memory: &Capacity{Capacity: 8, Used: 3, Available: 5}}))
		Expect(usageStatus(slots.Usage{}, errors.New("no cgroup v2 mount"))).To(Equal(RunnerStatus{UsageError: "no cgroup v2 mount"}))
	})

	It("reports an unused runner with empty lists", func() {
		w.workRoot = filepath.Join(w.workRoot, "new")
		Expect(os.Mkdir(w.workRoot, 0o755)).To(Succeed())
		Expect(command("status")).To(ContainSubstring(`"workspaces":[],"jobs":[]`))
	})

	It("removes a workspace and its worktree, but not while it is busy, keeping its locks outside it for a later sync", func() {
		src, err := w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		release, err := holdWorkspace(filepath.Dir(src), time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		_, err = command("rm", repo, name)
		Expect(err).To(MatchError(ContainSubstring("workspace main is busy")))
		release()

		Expect(command("rm", repo, name)).To(BeEmpty())
		Expect(filepath.Dir(src)).NotTo(BeADirectory())
		Expect(worktrees()).NotTo(ContainSubstring(src))
		Expect(filepath.Join(w.workRoot, "locks", "workspaces", repo, name+".use.lock")).To(BeAnExistingFile())

		Expect(w.sync(context.Background(), workspaceSync{Repo: repo, Name: name, Ref: push()})).To(Equal(src))
		release, err = holdWorkspace(filepath.Dir(src), time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(release)
		_, err = command("rm", repo, name)
		Expect(err).To(MatchError(ContainSubstring("workspace main is busy")), "the recreated workspace shares the lock its child holds")
	})

	DescribeTable("refuses", func(args []string, wantErr string) {
		_, err := command(args...)
		Expect(err).To(MatchError(ContainSubstring(wantErr)))
	},
		Entry("a workspace name that is not a slug", []string{"open", repo, "../escape"}, `workspace name "../escape": must match`),
		Entry("a repository path escaping the repository directory", []string{"open", "../x", name}, `may not contain ".."`),
		Entry("the owner reserved for repositories without one", []string{"open", "_/acme", name}, `the owner "_" is reserved`),
		Entry("a repository path with uppercase letters", []string{"sync", "Acme/App", name, "refs/gavel/offload/x"}, `repository path "Acme/App" has uppercase letters: lowercase it`),
		Entry("a ref outside refs/gavel/offload/", []string{"sync", repo, name, "refs/heads/main"}, `ref "refs/heads/main": want refs/gavel/offload/<id>`),
		Entry("a ref that was never pushed", []string{"job", repo, "refs/gavel/offload/missing"}, "ref refs/gavel/offload/missing not found"),
		Entry("--main without --base", []string{"sync", repo, name, "refs/gavel/offload/x", "--main", "abc"}, "gavel __workspace: --main needs --base"),
		Entry("an unknown verb", []string{"checkout", repo}, "usage: gavel __workspace"),
	)
})

// resolvedTempDir is a test directory without symlinks in its path, as git
// records worktree paths.
func resolvedTempDir() string {
	dir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	return dir
}

var _ = Describe("workspace GC", func() {
	It("removes expired jobs and stale workspaces, keeps held and recent ones, and prunes their worktrees", func() {
		const repo = "acme"
		w := workspaces{repoDir: GinkgoT().TempDir(), workRoot: GinkgoT().TempDir()}
		bare := filepath.Join(w.repoDir, repo+".git")
		Expect(ensureBareRepo(w.repoDir, repo+".git")).To(Succeed())
		client, _ := committedRepo("package main\n")
		now := time.Now()
		ctx := context.Background()
		age := func(src string, by time.Duration) {
			at := now.Add(-by)
			Expect(os.Chtimes(filepath.Join(filepath.Dir(src), workspaceMarker), at, at)).To(Succeed())
		}
		newJob := func(id string) string {
			ref := "refs/gavel/offload/" + id
			gitIn(client, "push", "--quiet", bare, "HEAD:"+ref)
			_, src, err := w.job(ctx, workspaceJob{Repo: repo, Ref: ref})
			Expect(err).NotTo(HaveOccurred())
			return src
		}
		expired, held, recent := newJob("expired"), newJob("held"), newJob("recent")
		age(expired, workspaceJobLifetime+time.Hour)
		age(held, workspaceJobLifetime+time.Hour)
		age(recent, time.Hour)
		release, err := holdWorkspace(filepath.Dir(held), now.Add(-workspaceJobLifetime-time.Hour), 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(release)
		gitIn(client, "push", "--quiet", bare, "HEAD:refs/gavel/offload/stale")
		stale, err := w.sync(ctx, workspaceSync{Repo: repo, Name: "stale", Ref: "refs/gavel/offload/stale"})
		Expect(err).NotTo(HaveOccurred())
		age(stale, workspaceLifetime+time.Hour)
		notAJob := filepath.Join(w.workRoot, "jobs", "_", repo, "not-a-job")
		Expect(os.MkdirAll(notAJob, 0o755)).To(Succeed())

		Expect(w.collect(ctx, now)).To(Succeed())

		for _, gone := range []string{expired, stale} {
			Expect(filepath.Dir(gone)).NotTo(BeADirectory())
		}
		for _, kept := range []string{held, recent, notAJob} {
			Expect(kept).To(BeADirectory())
		}
		Expect(workspaceLockPath(filepath.Dir(expired), useLock)).NotTo(BeAnExistingFile(), "a removed job's locks go too: its id never recurs")
		Expect(workspaceLockPath(filepath.Dir(held), useLock)).To(BeAnExistingFile())
		listed := gitIn(bare, "worktree", "list", "--porcelain")
		Expect(strings.Count(listed, "worktree ")).To(Equal(3), "the bare repo plus the held and recent jobs:\n%s", listed)
	})
})
