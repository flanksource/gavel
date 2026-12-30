package serve

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/slots"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
)

var _ = Describe("gavel __workspace lease", func() {
	const repo = "acme/app"
	ctx := context.Background()
	var w workspaces
	var client string
	var refs int

	push := func() string {
		GinkgoHelper()
		refs++
		ref := fmt.Sprintf("%slease-%d", remote.OffloadRefPrefix, refs)
		gitIn(client, "push", "--quiet", w.bareRepo(repo), "HEAD:"+ref)
		return ref
	}
	commit := func(file, content string) string {
		GinkgoHelper()
		Expect(os.WriteFile(filepath.Join(client, file), []byte(content), 0o644)).To(Succeed())
		gitIn(client, "add", ".")
		gitIn(client, "commit", "--quiet", "-m", file)
		return strings.TrimSpace(gitIn(client, "rev-parse", "HEAD"))
	}
	poolSrc := func(id string) string { return filepath.Join(w.workRoot, "jobs", repo, id, "src") }
	lease := func() (string, func()) {
		GinkgoHelper()
		src, release, err := w.lease(ctx, workspaceLease{Repo: repo, Ref: push()})
		Expect(err).NotTo(HaveOccurred())
		return src, release
	}
	// process starts this test binary as a gavel on the workspaces, its stdin
	// and stdout piped.
	process := func(args ...string) (*exec.Cmd, io.WriteCloser, *bufio.Reader) {
		GinkgoHelper()
		cmd := exec.Command(os.Args[0], append([]string{WorkspaceCommand}, args...)...)
		cmd.Env = append(os.Environ(), RepoDirEnv+"="+w.repoDir, WorkRootEnv+"="+w.workRoot)
		cmd.Stderr = GinkgoWriter
		stdin, err := cmd.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		stdout, err := cmd.StdoutPipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(cmd.Start()).To(Succeed())
		DeferCleanup(func() { _ = cmd.Process.Kill() })
		return cmd, stdin, bufio.NewReader(stdout)
	}

	BeforeEach(func() {
		w = workspaces{repoDir: resolvedTempDir(), workRoot: resolvedTempDir(), wait: 100 * time.Millisecond}
		Expect(ensureBareRepo(w.repoDir, repo+".git")).To(Succeed())
		client, _ = committedRepo("package main\n")
		commit(".gitignore", "*.log\n")
	})

	It("gives concurrent leases different worktrees, then reuses the lowest free one", func() {
		first, releaseFirst := lease()
		second, releaseSecond := lease()
		DeferCleanup(releaseSecond)
		Expect([]string{first, second}).To(Equal([]string{poolSrc("pool-1"), poolSrc("pool-2")}))
		for file, content := range map[string]string{"stray.txt": "untracked", "main.go": "edited"} {
			Expect(os.WriteFile(filepath.Join(first, file), []byte(content), 0o644)).To(Succeed())
		}
		releaseFirst()
		Expect(first).To(BeADirectory(), "release keeps the worktree")
		sha := commit("next.go", "package main\n")

		again, release := lease()
		DeferCleanup(release)
		Expect(again).To(Equal(first))
		Expect(strings.TrimSpace(gitIn(again, "rev-parse", "HEAD"))).To(Equal(sha))
		Expect(os.ReadFile(filepath.Join(again, "main.go"))).To(Equal([]byte("package main\n")))
		Expect(filepath.Join(again, "stray.txt")).NotTo(BeAnExistingFile())
		Expect(gitIn(w.bareRepo(repo), "for-each-ref", "refs/gavel/offload")).To(BeEmpty())
	})

	It("starts every lease without the ignored files of an earlier one but node_modules, which it keeps, and nothing prepared", func() {
		commit(".gitignore", "*.log\nout/\ncache/\nnode_modules\nlinked\n")
		commit("package.json", "{}")
		src, release := lease()
		prepared := filepath.Join(filepath.Dir(src), prepare.LeaseDirName)
		Expect(os.ReadDir(prepared)).To(BeEmpty())
		outside := GinkgoT().TempDir()
		write := func(path string) {
			GinkgoHelper()
			Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
			Expect(os.WriteFile(path, []byte("package gen\n"), 0o644)).To(Succeed())
		}
		write(filepath.Join(outside, "file"))
		write(filepath.Join(prepared, "step.done"))
		for _, file := range []string{"build.log", "out/zz_generated.go", "out/node_modules/a/index.js", "node_modules/b/index.js", "cache/ro/mod.go"} {
			write(filepath.Join(src, file))
		}
		gitIn(src, "init", "--quiet", "cache/clone")
		Expect(os.Symlink(outside, filepath.Join(src, "linked"))).To(Succeed())
		Expect(os.Symlink(outside, filepath.Join(src, "out", "linked"))).To(Succeed())
		Expect(os.Chmod(filepath.Join(src, "cache", "ro"), 0o555)).To(Succeed(), "as go leaves its module cache")
		release()

		again, release := lease()
		DeferCleanup(release)
		Expect(again).To(Equal(src))
		left := strings.Fields(gitIn(src, "ls-files", "--others"))
		Expect(left).To(ConsistOf("node_modules/b/index.js", "out/node_modules/a/index.js"))
		for _, gone := range []string{"linked", "out/linked", "cache"} {
			_, err := os.Lstat(filepath.Join(src, gone))
			Expect(err).To(MatchError(os.ErrNotExist), gone)
		}
		Expect(filepath.Join(outside, "file")).To(BeAnExistingFile())
		Expect(os.ReadDir(prepared)).To(BeEmpty())
		Expect(w.jobs()).To(HaveLen(1), "the directory beside src is no job")
	})

	It("leases a client only worktrees of its own, and new ones", func() {
		leaseAs := func(client string) (string, func()) {
			GinkgoHelper()
			src, release, err := w.lease(ctx, workspaceLease{Repo: repo, Ref: push(), Client: client})
			Expect(err).NotTo(HaveOccurred())
			return src, release
		}
		var got []string
		for _, client := range []string{"SHA256:a", "SHA256:b", "SHA256:a", "", "SHA256:b", ""} {
			src, release := leaseAs(client)
			release()
			got = append(got, filepath.Base(filepath.Dir(src)))
		}
		Expect(got).To(Equal([]string{"pool-1", "pool-2", "pool-1", "pool-3", "pool-2", "pool-3"}))

		_, releaseFirst := leaseAs("SHA256:a")
		DeferCleanup(releaseFirst)
		src, release := leaseAs("SHA256:a")
		release()
		Expect(src).To(Equal(poolSrc("pool-4")), "its own is taken, the others' are not its to take")
	})

	It("passes over a worktree a gavel-exec child of an earlier client still runs in", func() {
		first, release := lease()
		leaked, err := holdWorkspace(filepath.Dir(first), time.Now(), 0)
		Expect(err).NotTo(HaveOccurred())
		release()

		next, release := lease()
		release()
		Expect(next).To(Equal(poolSrc("pool-2")))
		leaked()
		next, release = lease()
		release()
		Expect(next).To(Equal(first))
	})

	It("passes over a worktree git still runs in, and adds a broken one afresh", func() {
		first, release := lease()
		release()
		indexLock := strings.TrimSpace(gitIn(first, "rev-parse", "--path-format=absolute", "--git-path", "index.lock"))
		Expect(os.WriteFile(indexLock, nil, 0o644)).To(Succeed())
		next, release := lease()
		release()
		Expect(next).To(Equal(poolSrc("pool-2")))

		Expect(os.Remove(indexLock)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(first, ".git"), []byte("gitdir: /missing\n"), 0o644)).To(Succeed())
		next, release = lease()
		release()
		Expect(next).To(Equal(first))
		Expect(gitIn(next, "status", "--porcelain")).To(BeEmpty())
	})

	DescribeTable("prints the src and frees it when the process", func(end func(cmd *exec.Cmd, stdin io.Closer)) {
		cmd, stdin, stdout := process("lease", repo, push())
		Expect(stdout.ReadString('\n')).To(Equal(poolSrc("pool-1") + "\n"))
		other, release := lease()
		release()
		Expect(other).To(Equal(poolSrc("pool-2")), "the running process holds pool-1")

		end(cmd, stdin)

		freed, release := lease()
		release()
		Expect(freed).To(Equal(poolSrc("pool-1")))
	},
		Entry("has its stdin closed", func(cmd *exec.Cmd, stdin io.Closer) {
			Expect(stdin.Close()).To(Succeed())
			Expect(cmd.Wait()).To(Succeed())
		}),
		Entry("is killed", func(cmd *exec.Cmd, _ io.Closer) {
			Expect(cmd.Process.Kill()).To(Succeed())
			Expect(cmd.Wait()).NotTo(Succeed())
		}),
	)

	It("frees the lease of a gavel-exec client that goes away, and runs its commands in the worktree", func() {
		f := newRunFixture()
		f.serve(Options{RepoDir: w.repoDir, WorkRoot: w.workRoot, GavelPath: os.Args[0]})
		var header bytes.Buffer
		Expect(remote.WriteExecRequest(&header, remote.ExecRequest{Argv: []string{"gavel", WorkspaceCommand, "lease", repo, push()}})).To(Succeed())
		conn, session := f.openSession()
		stdin, err := session.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		stdout, err := session.StdoutPipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(session.Start(remote.ExecCommand)).To(Succeed())
		Expect(stdin.Write(header.Bytes())).Error().NotTo(HaveOccurred())
		Expect(bufio.NewReader(stdout).ReadString('\n')).To(Equal(poolSrc("pool-1") + "\n"))
		dir, _, err := resolveInWorkspace(w.workRoot, poolSrc("pool-1"))
		Expect(err).NotTo(HaveOccurred())
		Expect(dir).To(Equal(filepath.Dir(poolSrc("pool-1"))))
		Expect(workspaceBusy(dir)).To(BeTrue())

		Expect(conn.Close()).To(Succeed())
		Eventually(func() (bool, error) { return workspaceBusy(dir) }).WithTimeout(10 * time.Second).Should(BeFalse())
	})

	It("knows a gavel-exec client by the key the server verified, and refuses one that names itself", func() {
		f := newRunFixture()
		other := newRunFixture()
		s := f.newServer(Options{RepoDir: w.repoDir, WorkRoot: w.workRoot, GavelPath: os.Args[0]})
		_, _, err := s.execCommand(ctx, remote.ExecRequest{Argv: []string{"gavel", WorkspaceCommand, "lease", repo, push()},
			Env: map[string]string{ClientEnv: gossh.FingerprintSHA256(f.signer.PublicKey())}}, other.signer.PublicKey())
		Expect(err).To(MatchError(ContainSubstring("reserved by the runner")))
		GinkgoT().Setenv(ClientEnv, "inherited")
		leaseWith := func(key gossh.PublicKey) string {
			GinkgoHelper()
			cmd, release, err := s.execCommand(ctx, remote.ExecRequest{Argv: []string{"gavel", WorkspaceCommand, "lease", repo, push()}}, key)
			Expect(err).NotTo(HaveOccurred())
			defer release()
			cmd.Stderr = GinkgoWriter
			out, err := cmd.Output()
			Expect(err).NotTo(HaveOccurred())
			return strings.TrimSpace(string(out))
		}
		Expect([]string{leaseWith(f.signer.PublicKey()), leaseWith(other.signer.PublicKey()), leaseWith(nil), leaseWith(f.signer.PublicKey())}).
			To(Equal([]string{poolSrc("pool-1"), poolSrc("pool-2"), poolSrc("pool-3"), poolSrc("pool-1")}))
	})

	It("holds the worktree for a command run through hold, on a runner without a gavel server", func() {
		src, release := lease()
		release()
		cmd, stdin, stdout := process("hold", src, "sh", "-c", "echo started; cat; exit 3")
		Expect(stdout.ReadString('\n')).To(Equal("started\n"))
		next, release := lease()
		release()
		Expect(next).To(Equal(poolSrc("pool-2")))

		Expect(stdin.Close()).To(Succeed())
		Expect(cmd.Wait()).To(MatchError("exit status 3"))
		next, release = lease()
		release()
		Expect(next).To(Equal(src))
	})

	It("is collected after the stable workspace lifetime, never while leased, and is never released by id", func() {
		_, release := lease()
		idle, releaseIdle := lease()
		releaseIdle()
		DeferCleanup(release)
		age := func(by time.Duration) {
			for _, id := range []string{"pool-1", "pool-2"} {
				at := time.Now().Add(-by)
				Expect(os.Chtimes(filepath.Join(filepath.Dir(poolSrc(id)), workspaceMarker), at, at)).To(Succeed())
			}
		}
		age(workspaceLifetime - time.Hour)
		Expect(w.collect(ctx, time.Now())).To(Succeed())
		Expect(idle).To(BeADirectory(), "older than a one-shot job's lifetime")
		Expect(w.release(ctx, repo, "pool-2")).To(MatchError(ContainSubstring("pool-2 is not a job of acme/app")))

		age(workspaceLifetime + time.Hour)
		Expect(w.collect(ctx, time.Now())).To(Succeed())
		Expect(poolSrc("pool-1")).To(BeADirectory())
		Expect(filepath.Dir(idle)).NotTo(BeADirectory())
		Expect(workspaceLockPath(filepath.Dir(idle), leaseLock)).To(BeAnExistingFile(), "its id recurs, so a waiter must see the same lock")

		again, release := lease()
		release()
		Expect(again).To(Equal(idle))
	})

	It("is reported by status with the platform, the free slots and the repository's retained bases", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", home)
		GinkgoT().Setenv("GAVEL_SLOT_HELD", "")
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots:\n  global: 4\n  projectDefault: 3\n"), 0o600)).To(Succeed())
		sha := commit("base.go", "package main\n")
		_, release, err := w.lease(ctx, workspaceLease{Repo: repo, Ref: push(), Base: &job.SourceBase{SHA: sha, Main: sha}})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(release)
		_, releaseIdle := lease()
		releaseIdle()
		held, err := slots.Acquire(ctx, slots.Request{Limits: slots.Limits{Global: 4, Project: 3}, WorkDir: client, Command: "blocker", Count: 2})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(held.Close)

		status := func(args ...string) RunnerStatus {
			GinkgoHelper()
			_, _, stdout := process(append([]string{"status"}, args...)...)
			var status RunnerStatus
			Expect(json.NewDecoder(stdout).Decode(&status)).To(Succeed())
			for i := range status.Jobs {
				status.Jobs[i].Started = time.Time{}
			}
			return status
		}
		got := status(repo)
		Expect([]string{got.OS, got.Arch}).To(Equal([]string{runtime.GOOS, runtime.GOARCH}))
		Expect(got.Jobs).To(ConsistOf(RunnerJob{ID: "pool-1", Repo: repo, Running: true}, RunnerJob{ID: "pool-2", Repo: repo}))
		Expect(got.Bases).To(Equal([]string{sha}))
		Expect(got.SlotsError).To(BeEmpty())
		Expect(got.Slots).To(Equal(&slots.Availability{Limit: 3, Free: 2}), "another repository holds 2 of the 4 global slots")

		got = status()
		Expect(got.Bases).To(BeEmpty())
		Expect(got.Slots).To(Equal(&slots.Availability{Limit: 4, Free: 2}))
		Expect(status("acme/never-pushed").Bases).To(BeEmpty())

		cpus, err := slots.EffectiveCPUs()
		Expect(err).NotTo(HaveOccurred())
		Expect(status("--slots", repo)).To(Equal(RunnerStatus{OS: runtime.GOOS, Arch: runtime.GOARCH, CPUs: cpus,
			Slots: &slots.Availability{Limit: 3, Free: 2}, Bases: []string{sha}}), "neither samples the CPU nor walks the workspaces")
	})
})
