package runner

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gofrs/flock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
)

// gitCheckout is a committed checkout on branch, with origin when set.
func gitCheckout(branch, origin string) string {
	dir := filepath.Join(GinkgoT().TempDir(), "widgets")
	Expect(os.Mkdir(dir, 0o755)).To(Succeed())
	git(dir, "init", "-q", "-b", branch)
	writeFiles(dir, map[string]string{"main.go": "package main\n"})
	git(dir, "add", "-A")
	git(dir, "commit", "-qm", "init")
	if origin != "" {
		git(dir, "remote", "add", "origin", origin)
	}
	return dir
}

var _ = Describe("ResolveWorkspaceKey", func() {
	ctx := context.Background()

	DescribeTable("keys a checkout by its origin and branch",
		func(branch, origin, fallback, override string, want WorkspaceKey) {
			key, err := ResolveWorkspaceKey(ctx, WorkspaceKeyOptions{WorkDir: gitCheckout(branch, origin), FallbackRepo: fallback, Name: override})
			Expect(err).NotTo(HaveOccurred())
			Expect(key).To(Equal(want))
		},
		Entry("https origin, the runner url path ignored", "main", "https://github.com/acme/app.git", "acme/one", "",
			WorkspaceKey{Repo: "acme/app", Name: "main-0d6e40"}),
		Entry("ssh origin", "feat/x", "ssh://git@example.com:2222/acme/app", "", "",
			WorkspaceKey{Repo: "acme/app", Name: "feat-x-79b4cc"}),
		Entry("scp origin", "feat-x", "git@example.com:acme/app.git", "", "",
			WorkspaceKey{Repo: "acme/app", Name: "feat-x-5b66f3"}),
		Entry("no origin: the runner url path", "main", "", "acme/one", "",
			WorkspaceKey{Repo: "acme/one", Name: "main-0d6e40"}),
		Entry("no origin and no url path: the directory name", "main", "", "", "",
			WorkspaceKey{Repo: "widgets", Name: "main-0d6e40"}),
		Entry("--workspace overrides the branch", "feat/x", "git@example.com:acme/app.git", "", "ci.nightly",
			WorkspaceKey{Repo: "acme/app", Name: "ci.nightly"}),
		Entry("a mixed-case origin is lowercased, as GitHub treats it", "main", "https://github.com/Acme/My-App.git", "", "",
			WorkspaceKey{Repo: "acme/my-app", Name: "main-0d6e40"}),
	)

	It("names every detached HEAD of an origin the one detached workspace, so a new commit reuses it", func() {
		dir := gitCheckout("main", "")
		git(dir, "checkout", "-q", "--detach")
		first, err := ResolveWorkspaceKey(ctx, WorkspaceKeyOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		git(dir, "commit", "-q", "--allow-empty", "-m", "next")
		second, err := ResolveWorkspaceKey(ctx, WorkspaceKeyOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect([]WorkspaceKey{first, second}).To(Equal([]WorkspaceKey{{Repo: "widgets", Name: "detached"}, {Repo: "widgets", Name: "detached"}}))
	})

	It("refuses an origin whose owner is the reserved _, which holds owner-less repositories", func() {
		_, err := ResolveWorkspaceKey(ctx, WorkspaceKeyOptions{WorkDir: gitCheckout("main", "git@example.com:_/app.git")})
		Expect(err).To(MatchError(`repository path "_/app": the owner "_" is reserved for repositories without an owner`))
	})

	It("refuses a --workspace name a runner cannot hold", func() {
		_, err := ResolveWorkspaceKey(ctx, WorkspaceKeyOptions{WorkDir: gitCheckout("main", ""), Name: "My Workspace"})
		Expect(err).To(MatchError(`workspace name "My Workspace": must match ^[a-z0-9][a-z0-9._-]{0,99}$`))
	})

	DescribeTable("slugs a branch and appends its hash, so branches that slug alike differ",
		func(branch, want string) { Expect(BranchWorkspaceName(branch)).To(Equal(want)) },
		Entry("slash", "feat/x", "feat-x-79b4cc"),
		Entry("the same slug, another branch", "feat-x", "feat-x-5b66f3"),
		Entry("case, non-ASCII and leading/trailing punctuation", "Feature/ÜBER..Name", "feature-ber..name-563c3a"),
		Entry("too long: trimmed to the 100 characters a name holds", strings.Repeat("a", 120), strings.Repeat("a", 93)+"-2f3d33"),
	)
})

func gitOut(dir string, args ...string) string {
	GinkgoHelper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
	return string(out)
}

// containerGitRemote is a docker runner that is this host, syncing with git
// under root.
func containerGitRemote(root string) *Remote {
	trans := Transport{Runner: "linux", Exec: localExec{}, Root: root, RSH: testRSH("local")}
	return &Remote{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, transport: trans, syncer: gitSyncer{trans},
		gavel: os.Args[0], keys: knownKeys(WorkspaceKey{Repo: "acme/app", Name: "main-1a2b3c"}), up: &sync.Mutex{}}
}

var _ = Describe("a container runner's git workspaces", func() {
	ctx := context.Background()

	It("syncs the stable workspace into a worktree of the shared repository, updating it in place", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		writeFiles(local, map[string]string{".gitignore": "cache/\n", "draft.txt": "v1"})
		r, release, err := containerGitRemote(root).Workspace(ctx, WorkspaceRequest{Key: WorkspaceKey{Repo: "acme/app", Name: "main-1a2b3c"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(release(ctx)).To(Succeed())
		src := filepath.Join(root, "workspaces", "acme", "app", "main-1a2b3c", "src")
		Expect(r.SourceDir()).To(Equal(src))

		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		writeFiles(src, map[string]string{"cache/build.bin": "kept", "stray.txt": "removed"})
		writeFiles(local, map[string]string{"draft.txt": "v2"})
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())

		Expect(readFiles(src, "draft.txt", "cache/build.bin", "stray.txt")).To(Equal(map[string]string{"draft.txt": "v2", "cache/build.bin": "kept"}))
		Expect(gitOut(src, "rev-parse", "--git-common-dir")).To(Equal(filepath.Join(root, "repos", "acme", "app.git") + "\n"))
		Expect(gitOut(filepath.Join(root, "repos", "acme", "app.git"), "for-each-ref", "refs/gavel/")).To(BeEmpty(), "the offload refs are dropped")

		infos, err := r.Workspaces(ctx, "acme/app")
		Expect(err).NotTo(HaveOccurred())
		Expect(infos).To(Equal([]WorkspaceInfo{{Repo: "acme/app", Name: "main-1a2b3c", Path: src, Synced: true}}))
		Expect(r.RemoveWorkspace(ctx, r.key)).To(Succeed())
		Expect(filepath.Dir(src)).NotTo(BeADirectory())
		Expect(gitOut(filepath.Join(root, "repos", "acme", "app.git"), "worktree", "list")).NotTo(ContainSubstring(src))
	})

	It("leases concurrent jobs worktrees of their own, and a released one to the next job with its node_modules alone", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		writeFiles(local, map[string]string{".gitignore": "cache/\nnode_modules/\n"})
		r := containerGitRemote(root)
		lease := func() (string, func(context.Context) error) {
			GinkgoHelper()
			job, release, err := r.Job(ctx, JobSource{Root: local})
			Expect(err).NotTo(HaveOccurred())
			Expect(filepath.Join(job.SourceDir(), "main.go")).To(BeAnExistingFile())
			return job.SourceDir(), release
		}
		first, releaseFirst := lease()
		second, releaseSecond := lease()
		pool := filepath.Join(root, "jobs", "acme", "app")
		Expect([]string{first, second}).To(Equal([]string{filepath.Join(pool, "pool-1", "src"), filepath.Join(pool, "pool-2", "src")}))
		Expect(filepath.Join(pool, "pool-1", prepare.LeaseDirName)).To(BeADirectory(), "the jobs of a container's lease share their preparation too")
		writeFiles(first, map[string]string{"node_modules/a.js": "kept", "cache/build.bin": "removed", "stray.txt": "removed"})
		Expect(releaseFirst(ctx)).To(Succeed())

		again, releaseAgain := lease()
		Expect(again).To(Equal(first))
		Expect(readFiles(again, "node_modules/a.js", "cache/build.bin", "stray.txt")).To(Equal(map[string]string{"node_modules/a.js": "kept"}))
		Expect(releaseAgain(ctx)).To(Succeed())
		Expect(releaseSecond(ctx)).To(Succeed())
	})

	It("keeps a leased worktree from the next job while a command of the last one still runs in it", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		r := containerGitRemote(root)
		r.driver = localDriver{name: "linux"}
		job, release, err := r.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		stdin, stdinW := io.Pipe()
		DeferCleanup(stdinW.Close)
		stdout, stdoutW := io.Pipe()
		exited := make(chan int, 1)
		go func() {
			defer GinkgoRecover()
			code, err := job.(*Remote).Exec(ctx, runnerapi.ExecRequest{Argv: []string{"sh", "-c", `echo "$GREETING"; cat; exit 3`},
				Env: map[string]string{"GREETING": "hello"}, Stdin: stdin, Stdout: stdoutW, Stderr: GinkgoWriter})
			_ = stdoutW.Close()
			Expect(err).NotTo(HaveOccurred())
			exited <- code
		}()
		Expect(bufio.NewReader(stdout).ReadString('\n')).To(Equal("hello\n"))
		Expect(release(ctx)).To(Succeed())

		next, releaseNext, err := r.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		Expect(releaseNext(ctx)).To(Succeed())
		Expect(next.SourceDir()).NotTo(Equal(job.SourceDir()))

		Expect(stdinW.Close()).To(Succeed())
		Eventually(exited).WithTimeout(10 * time.Second).Should(Receive(Equal(3)))
		next, releaseNext, err = r.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		Expect(releaseNext(ctx)).To(Succeed())
		Expect(next.SourceDir()).To(Equal(job.SourceDir()))
	})

	It("skips the push and checkout of an unchanged tree, but still uploads the extra paths", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		writeFiles(local, map[string]string{".gitignore": "secrets/\n", "secrets/token": "v1"})
		r, err := containerGitRemote(root).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		writeFiles(r.SourceDir(), map[string]string{"stray.txt": "a sync would clean this"})

		Expect(r.SyncUp(ctx, local, []string{"secrets/token"})).To(Succeed())
		Expect(readFiles(r.SourceDir(), "stray.txt", "secrets/token")).To(Equal(map[string]string{"stray.txt": "a sync would clean this", "secrets/token": "v1"}))

		writeFiles(local, map[string]string{"main.go": "package main // changed\n"})
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(readFiles(r.SourceDir(), "stray.txt", "main.go")).To(Equal(map[string]string{"main.go": "package main // changed\n"}))
	})

	It("recovers the stable workspace's sync from a stale index.lock", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		r, err := containerGitRemote(root).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		bare := filepath.Join(root, "repos", "acme", "app.git")
		stale := filepath.Join(bare, "index.lock")
		writeFiles(bare, map[string]string{"index.lock": ""})
		Expect(os.Chtimes(stale, time.Now().Add(-time.Minute), time.Now().Add(-time.Minute))).To(Succeed())
		writeFiles(local, map[string]string{"main.go": "package main // changed\n"})
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(stale).NotTo(BeAnExistingFile())
	})

	It("waits to sync the stable workspace while a lease changes the repository's worktrees", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		r, err := containerGitRemote(root).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		leasing := flock.New(filepath.Join(root, "repos", "acme", "app.git", serve.WorktreeLock))
		Expect(leasing.TryLock()).To(BeTrue(), "no sync holds the lock a lease takes")
		writeFiles(local, map[string]string{"main.go": "package main // changed\n"})
		synced := make(chan error, 1)
		go func() { synced <- r.SyncUp(ctx, local, nil) }()
		Consistently(synced).WithTimeout(2 * time.Second).ShouldNot(Receive())
		Expect(readFiles(r.SourceDir(), "main.go")).To(Equal(map[string]string{"main.go": "package main\n"}))
		Expect(leasing.Unlock()).To(Succeed())
		Eventually(synced).WithTimeout(10 * time.Second).Should(Receive(BeNil()))
	})

	It("refuses to sync without flock, which nothing else keeps clear of a lease", func() {
		git, err := exec.LookPath("git")
		Expect(err).NotTo(HaveOccurred())
		bin := GinkgoT().TempDir()
		Expect(os.Symlink(git, filepath.Join(bin, "git"))).To(Succeed())
		cmd := exec.Command("/bin/sh", "-c", gitWorktreeSyncScript(GinkgoT().TempDir(), "/nowhere/src", "abc", "refs/x"))
		cmd.Env = []string{"PATH=" + bin}
		out, err := cmd.CombinedOutput()
		Expect(err).To(HaveOccurred())
		Expect(string(out)).To(ContainSubstring("git sync needs flock on the runner, to stay clear of running jobs: install util-linux"))
	})

	It("drops the offload ref when the job checkout fails", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		r := containerGitRemote(root)
		_, release, err := r.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(release(ctx)).To(Succeed()) })
		Expect(os.Chmod(filepath.Join(root, "jobs", "acme", "app"), 0o555)).To(Succeed())
		DeferCleanup(os.Chmod, filepath.Join(root, "jobs", "acme", "app"), os.FileMode(0o755))

		_, _, err = r.Job(ctx, JobSource{Root: local})
		Expect(err).To(MatchError(ContainSubstring("remote runner linux: lease a job workspace")))
		Expect(gitOut(filepath.Join(root, "repos", "acme", "app.git"), "for-each-ref", "refs/gavel/")).To(BeEmpty())
	})

	It("sweeps worktrees no job used for 14 days before the next job", func() {
		root, local := GinkgoT().TempDir(), gitCheckout("main", "")
		r := containerGitRemote(root)
		var srcs []string
		var releases []func(context.Context) error
		for range 2 {
			job, release, err := r.Job(ctx, JobSource{Root: local})
			Expect(err).NotTo(HaveOccurred())
			srcs, releases = append(srcs, job.SourceDir()), append(releases, release)
		}
		for _, release := range releases {
			Expect(release(ctx)).To(Succeed())
		}
		old := time.Now().Add(-15 * 24 * time.Hour)
		Expect(os.Chtimes(filepath.Join(filepath.Dir(srcs[1]), ".gavel-workspace"), old, old)).To(Succeed())

		_, release, err := r.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		Expect(release(ctx)).To(Succeed())
		Expect(srcs[0]).To(BeADirectory())
		Expect(filepath.Dir(srcs[1])).NotTo(BeADirectory())
	})

	It("says to update a gavel that cannot lease, and gives up with the caller's context", func() {
		old := execFunc(func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
			_, err := io.WriteString(req.Stderr, "usage: gavel __workspace open <repo> <name> (got [\"lease\"])\n")
			return 1, err
		})
		_, _, err := leaseWorkspace(ctx, old, "linux", runnerapi.ExecRequest{Argv: []string{"gavel"}})
		Expect(err).To(MatchError(ContainSubstring("remote runner linux: lease a job workspace: the runner's gavel is too old to lease workspaces: update it")))

		hung := execFunc(func(ctx context.Context, _ runnerapi.ExecRequest) (int, error) {
			<-ctx.Done()
			return 0, ctx.Err()
		})
		cancelled, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		defer cancel()
		_, _, err = leaseWorkspace(cancelled, hung, "linux", runnerapi.ExecRequest{Argv: []string{"gavel"}})
		Expect(err).To(MatchError(context.DeadlineExceeded))
	})
})

var _ = Describe("a runner's stable workspace", func() {
	It("is attached from a non-git directory no repository can be named after, keyed only when needed", func() {
		dir := filepath.Join(GinkgoT().TempDir(), "My Weird Dir!")
		Expect(os.Mkdir(dir, 0o755)).To(Succeed())
		resolver := NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"linux": {Docker: &verify.DockerRunner{Image: "golang"}}}},
			Options{WorkDir: dir, Executable: os.Args[0]})
		remote, err := resolver.Attach(context.Background(), localDriver{name: "linux"})
		Expect(err).NotTo(HaveOccurred())
		Expect(remote.Syncer()).NotTo(BeEmpty())
		_, err = remote.Key(context.Background())
		Expect(err).To(MatchError(ContainSubstring(`remote runner linux: workspace my weird dir!/default: repository path "my weird dir!"`)))
	})

	It("retries a binding whose first attempt was cancelled", func() {
		local := gitCheckout("main", "")
		r := containerGitRemote(GinkgoT().TempDir())
		r.keys = &workspaceKeys{opts: WorkspaceKeyOptions{WorkDir: local}}
		res := &resolution{remote: r}
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := res.stableWorkspace(cancelled)
		Expect(err).To(HaveOccurred())

		stable, err := res.stableWorkspace(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(stable.SourceDir()).To(Equal(filepath.Join(r.transport.Root, "workspaces", "_", "widgets", "main-0d6e40", "src")))
	})
})

// knownKeys is a work dir's stable workspace already keyed as key.
func knownKeys(key WorkspaceKey) *workspaceKeys { return &workspaceKeys{key: &key} }

// localDriver is a running runner that is this host.
type localDriver struct {
	localExec
	name string
}

func (d localDriver) Name() string                            { return d.name }
func (localDriver) Ensure(context.Context) (Status, error)    { return Status{State: StateRunning}, nil }
func (localDriver) Start(context.Context, StartOptions) error { return nil }
func (localDriver) Stop(context.Context) error                { return nil }
func (localDriver) Status(context.Context) (Status, error)    { return Status{State: StateRunning}, nil }

var _ = Describe("parseContainerWorkspaces", func() {
	It("reads owner/repo and owner-less repositories, filtering by repo", func() {
		out := "acme/app/main-0d6e40\t1\n_/widgets/feat-x-79b4cc\t0\n"
		infos, err := parseContainerWorkspaces("/workspace", out, "")
		Expect(err).NotTo(HaveOccurred())
		Expect(infos).To(Equal([]WorkspaceInfo{
			{Repo: "acme/app", Name: "main-0d6e40", Path: "/workspace/workspaces/acme/app/main-0d6e40/src", Synced: true},
			{Repo: "widgets", Name: "feat-x-79b4cc", Path: "/workspace/workspaces/_/widgets/feat-x-79b4cc/src"},
		}))
		infos, err = parseContainerWorkspaces("/workspace", out, "widgets")
		Expect(err).NotTo(HaveOccurred())
		Expect(infos).To(HaveLen(1))
	})
})

// slowSyncer is an rsync syncer whose Up records its workspace and takes a while.
type slowSyncer struct {
	Syncer
	record func(string)
}

func (slowSyncer) Name() string { return "rsync" }
func (s slowSyncer) Up(_ context.Context, up SyncUp) error {
	s.record("sync " + up.RemoteRoot)
	time.Sleep(50 * time.Millisecond)
	return nil
}

var _ = Describe("an rsync runner's jobs", func() {
	It("run one at a time in the stable workspace: the second syncs only once the first is released", func() {
		var mu sync.Mutex
		var log []string
		record := func(entry string) { mu.Lock(); defer mu.Unlock(); log = append(log, entry) }
		r := containerRemote(nil, nil)
		r.sourceDir, r.syncer, r.jobs = "", slowSyncer{record: record}, make(chan struct{}, 1)
		var jobs sync.WaitGroup
		for range 2 {
			jobs.Go(func() {
				defer GinkgoRecover()
				job, release, err := r.Job(context.Background(), JobSource{Root: "/work/app"})
				Expect(err).NotTo(HaveOccurred())
				record("done " + job.SourceDir())
				Expect(release(context.Background())).To(Succeed())
			})
		}
		jobs.Wait()
		src := "/workspace/workspaces/acme/app/main-1a2b3c/src"
		Expect(log).To(Equal([]string{"sync " + src, "done " + src, "sync " + src, "done " + src}))
	})

	It("gives up waiting for the runner when the job's context ends", func() {
		r := containerRemote(nil, nil)
		r.jobs = make(chan struct{}, 1)
		r.jobs <- struct{}{}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, _, err := r.Job(ctx, JobSource{Root: "/work/app"})
		Expect(err).To(MatchError(ContainSubstring("remote runner linux: wait for the job running on it: context deadline exceeded")))
	})
})

// recordingDriver is a container runner's driver that records the env each
// command reached it with.
type recordingDriver struct {
	Driver
	envs map[string]map[string]string
}

func (d *recordingDriver) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	d.envs[req.Argv[1]] = req.Env
	return 0, nil
}

func containerRemote(driver Driver, env map[string]string) *Remote {
	return &Remote{cfg: verify.RemoteRunner{Docker: &verify.DockerRunner{Image: "golang"}}, driver: driver, env: env,
		sourceDir: "/workspace/src", keys: knownKeys(WorkspaceKey{Repo: "acme/app", Name: "main-1a2b3c"}), up: &sync.Mutex{},
		transport: Transport{Runner: "linux", Root: "/workspace"}}
}

var _ = Describe("Remote.Exec env", func() {
	It("adds the runner's env to every command but __run-job, whose job carries it", func() {
		driver := &recordingDriver{envs: map[string]map[string]string{}}
		remote := containerRemote(driver, map[string]string{"CI": "true", "NPM_TOKEN": "runner"})
		for _, sub := range []string{RunJobCommand, GlobCommand} {
			_, err := remote.Exec(context.Background(), runnerapi.ExecRequest{Argv: []string{"gavel", sub}, Env: map[string]string{"NPM_TOKEN": "request"}})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(driver.envs).To(Equal(map[string]map[string]string{
			RunJobCommand: {"NPM_TOKEN": "request"},
			GlobCommand:   {"CI": "true", "NPM_TOKEN": "request"},
		}))
	})
})
