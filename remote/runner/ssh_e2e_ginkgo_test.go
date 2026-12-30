package runner

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/slots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

const sshTestVersion = "v0.0.0-test"

// sshServe is an in-process `gavel ssh serve` whose gavel is this test
// binary (TestMain), and an ssh runner config that reaches it.
type sshServe struct {
	runner            verify.RemoteRunner
	workRoot, repoDir string
	server            *serve.Server
	accepted          *atomic.Int32 // connections so far
}

// countingListener counts the connections it accepts.
type countingListener struct {
	net.Listener
	accepted *atomic.Int32
}

func (l countingListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err == nil {
		l.accepted.Add(1)
	}
	return conn, err
}

func newSSHServe() sshServe {
	dir := GinkgoT().TempDir()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	block, err := gossh.MarshalPrivateKey(priv, "")
	Expect(err).NotTo(HaveOccurred())
	identity, authorized, known := filepath.Join(dir, "id_ed25519"), filepath.Join(dir, "authorized_keys"), filepath.Join(dir, "known_hosts")
	Expect(os.WriteFile(identity, pem.EncodeToMemory(block), 0o600)).To(Succeed())
	signer, err := gossh.NewSignerFromKey(priv)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(authorized, gossh.MarshalAuthorizedKey(signer.PublicKey()), 0o600)).To(Succeed())
	hostKey, err := serve.LoadOrGenerateHostKey(filepath.Join(dir, "ssh_host_key"))
	Expect(err).NotTo(HaveOccurred())
	workRoot, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	repoDir := GinkgoT().TempDir()
	server, err := serve.NewServer(serve.Options{Host: "127.0.0.1", RepoDir: repoDir, WorkRoot: workRoot, HostKeyPath: filepath.Join(dir, "ssh_host_key"),
		AuthorizedKeys: authorized, Version: sshTestVersion, GavelPath: os.Args[0], HookWriter: func(string, serve.HookShim) error { return nil }})
	Expect(err).NotTo(HaveOccurred())
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	accepted := &atomic.Int32{}
	go func() { _ = server.Serve(countingListener{Listener: ln, accepted: accepted}) }()
	DeferCleanup(func() { _ = server.Close() }) // some specs close it themselves
	line := knownhosts.Line([]string{knownhosts.Normalize(ln.Addr().String())}, hostKey.PublicKey())
	Expect(os.WriteFile(known, []byte(line+"\n"), 0o600)).To(Succeed())
	return sshServe{workRoot: workRoot, repoDir: repoDir, server: server, accepted: accepted, runner: verify.RemoteRunner{SSH: &verify.SSHRunner{
		URL: "ssh://" + ln.Addr().String() + "/acme", Identity: identity, KnownHosts: known}}}
}

func (s sshServe) resolver(local, version string) *Resolver {
	return NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"builder": s.runner}},
		Options{WorkDir: local, Executable: os.Args[0], Binary: provision.BinaryOptions{LocalVersion: version}})
}

// localRepo is a committed workspace with an uncommitted, untracked file.
func localRepo() string {
	dir := GinkgoT().TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@example.com"}, {"config", "user.name", "T"}, {"config", "commit.gpgsign", "false"}} {
		Expect(exec.Command("git", append([]string{"-C", dir}, args...)...).Run()).To(Succeed())
	}
	Expect(os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)).To(Succeed())
	out, err := exec.Command("git", "-C", dir, "add", ".").CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
	out, err = exec.Command("git", "-C", dir, "commit", "-q", "-m", "initial").CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
	Expect(os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("draft\n"), 0o644)).To(Succeed())
	return dir
}

// jobSrcs are the job workspaces' src directories under workRoot.
func jobSrcs(workRoot string) []string {
	found, err := filepath.Glob(filepath.Join(workRoot, "jobs", "*", "*", "*", "src"))
	Expect(err).NotTo(HaveOccurred())
	return found
}

// globbed runs `gavel __remote-glob` in r's workspace.
func globbed(ctx context.Context, r runnerapi.Runner, patterns ...string) string {
	GinkgoHelper()
	var out bytes.Buffer
	Expect(r.Exec(ctx, runnerapi.ExecRequest{Argv: append([]string{"gavel", GlobCommand, r.SourceDir()}, patterns...), Stdout: &out, Stderr: GinkgoWriter})).To(Equal(0))
	return out.String()
}

var _ = Describe("an ssh runner through gavel ssh serve", func() {
	ctx := context.Background()

	It("syncs the branch's stable workspace by git, runs gavel subcommands, copies, syncs .gavel/ back and removes", func() {
		s, local := newSSHServe(), localRepo()
		r, err := s.resolver(local, sshTestVersion).Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		src := r.SourceDir()
		Expect([]string{src, r.GavelPath(), r.Syncer()}).To(Equal([]string{s.workRoot + "/workspaces/_/acme/main-0d6e40/src", "gavel", "git"}),
			"no origin: the runner url's path names the repository; branch main the workspace")

		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(os.ReadFile(filepath.Join(src, "notes.txt"))).To(Equal([]byte("draft\n")), "the snapshot carries uncommitted files")
		Expect(globbed(ctx, r, "*.go", "*.txt")).To(Equal("main.go\x00notes.txt\x00"))

		report := filepath.Join(GinkgoT().TempDir(), "report.json")
		Expect(os.WriteFile(report, []byte(`{"ok":true}`), 0o644)).To(Succeed())
		Expect(r.CopyFile(ctx, report, src+"/.gavel/report.json", 0o600)).To(Succeed())
		back := GinkgoT().TempDir()
		Expect(r.SyncDown(ctx, back, nil)).To(Succeed())
		Expect(os.ReadFile(filepath.Join(back, ".gavel", "report.json"))).To(Equal([]byte(`{"ok":true}`)))

		Expect(r.RemoveAll(ctx, src+"/.gavel")).To(Succeed())
		Expect(filepath.Join(src, ".gavel")).NotTo(BeAnExistingFile())
		Expect(r.CopyFile(ctx, report, "/etc/report.json", 0o600)).To(MatchError(ContainSubstring(`"/etc/report.json" is outside the workspace`)))
	})

	It("keeps a synced workspace for the next process's exec; another branch gets its own", func() {
		s, local := newSSHServe(), localRepo()
		unsynced, err := s.resolver(local, sshTestVersion).Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		var stderr bytes.Buffer
		code, err := unsynced.Exec(ctx, runnerapi.ExecRequest{Argv: []string{"gavel", GlobCommand, unsynced.SourceDir(), "*"}, Stdout: io.Discard, Stderr: &stderr})
		Expect(err).NotTo(HaveOccurred())
		Expect(code).NotTo(BeZero())
		Expect(stderr.String()).To(ContainSubstring("not synced: run gavel remote sync"))
		Expect(unsynced.SyncUp(ctx, local, nil)).To(Succeed())

		synced, err := s.resolver(local, sshTestVersion).Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		Expect(synced.SourceDir()).To(Equal(unsynced.SourceDir()))
		Expect(globbed(ctx, synced, "*.txt")).To(Equal("notes.txt\x00"), "a later process execs in what the sync left")

		git(local, "checkout", "-q", "-b", "feat/x")
		other, err := s.resolver(local, sshTestVersion).Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		Expect(other.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(other.SourceDir()).To(Equal(s.workRoot + "/workspaces/_/acme/feat-x-79b4cc/src"))
		Expect(filepath.Join(synced.SourceDir(), "notes.txt")).To(BeAnExistingFile(), "the main workspace is untouched")
	})

	It("pushes into the origin's repository, whatever path the runner url has", func() {
		s, local := newSSHServe(), localRepo()
		git(local, "remote", "add", "origin", "git@example.com:acme/other.git")
		s.runner.SSH.URL += "/one"
		r, err := s.resolver(local, sshTestVersion).Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(r.SourceDir()).To(Equal(s.workRoot + "/workspaces/acme/other/main-0d6e40/src"))
		Expect(filepath.Join(s.repoDir, "acme", "other.git")).To(BeADirectory())
		Expect(filepath.Join(s.repoDir, "acme", "one.git")).NotTo(BeADirectory())
	})

	It("reuses the retained base pack only on the same push target", func() {
		s, local := newSSHServe(), localRepo()
		r, err := s.resolver(local, sshTestVersion).Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		Expect(r.SyncUp(ctx, local, nil)).To(Succeed())

		head, err := exec.Command("git", "-C", local, "rev-parse", "HEAD").Output()
		Expect(err).NotTo(HaveOccurred())
		sha := strings.TrimSpace(string(head))
		refs, err := exec.Command("git", "--git-dir", filepath.Join(s.repoDir, "acme.git"), "for-each-ref", "--format=%(refname)", "refs/gavel/").Output()
		Expect(err).NotTo(HaveOccurred())
		day := `\d{4}-\d{2}-\d{2}`
		Expect(strings.Fields(string(refs))).To(ConsistOf(
			MatchRegexp(`^%scheckout/%s/%s$`, remote.BaseRefPrefix, day, sha),
			MatchRegexp(`^%smain/%s/%s$`, remote.BaseRefPrefix, day, sha),
		), "the snapshot's offload ref is gone; only its committed base and main are retained")

		push := func(url string) string {
			var output bytes.Buffer
			target := *s.runner.SSH
			target.URL = url
			Expect(remote.PushSSH(ctx, remote.SSHPush{Runner: target, GitRoot: local, SHA: sha, Ref: remote.OffloadRefPrefix + "run-2-" + sha[:12], Output: &output})).
				To(Succeed(), output.String())
			return output.String()
		}
		Expect(push(s.runner.SSH.URL)).NotTo(ContainSubstring("Writing objects:"), "the runner advertises the retained base, so its pack is not re-sent")
		Expect(push(strings.TrimSuffix(s.runner.SSH.URL, "/acme")+"/another")).To(ContainSubstring("Writing objects:"), "another repository has no retained base")
	})

	It("leases concurrent jobs worktrees of their own, and a released one to the next job", func() {
		s, local := newSSHServe(), localRepo()
		jobRunner, err := s.resolver(local, sshTestVersion).JobRunner(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		var srcs [2]string
		var releases [2]func(context.Context) error
		var jobs sync.WaitGroup
		for i := range srcs {
			jobs.Go(func() {
				defer GinkgoRecover()
				r, release, err := jobRunner.Job(ctx, JobSource{Root: local})
				Expect(err).NotTo(HaveOccurred())
				srcs[i], releases[i] = r.SourceDir(), release
			})
		}
		jobs.Wait()
		Expect(srcs[0]).NotTo(Equal(srcs[1]), "concurrent jobs never share a checkout")
		Expect(jobSrcs(s.workRoot)).To(ConsistOf(srcs[0], srcs[1]))
		for i, src := range srcs {
			Expect(filepath.Join(src, "notes.txt")).To(BeAnExistingFile())
			Expect(releases[i](ctx)).To(Succeed())
		}
		next, release, err := jobRunner.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		Expect(release(ctx)).To(Succeed())
		Expect(next.SourceDir()).To(Equal(s.workRoot + "/jobs/_/acme/pool-1/src"))
		Expect(jobSrcs(s.workRoot)).To(ConsistOf(srcs[0], srcs[1]), "release keeps the worktrees")
	})

	It("runs a job through gavel-exec and __run-job in its own worktree, relays its UI and frees the worktree for the next job", func() {
		s, local := newSSHServe(), localRepo()
		var uiBody string
		var running []string
		snapshot, code, err := RunJob(ctx, s.resolver(local, sshTestVersion), "builder", job.Job{Kind: job.KindTest, Frameworks: []string{"go"}},
			RunJobOptions{GitRoot: local, Stderr: GinkgoWriter,
				OnPhase: func(p remote.Phase) {
					if p.Name == remote.PhaseRunning {
						running = jobSrcs(s.workRoot)
					}
				},
				OnUI: func(ui UI) {
					res, err := ui.Client.Get(ui.URL)
					Expect(err).NotTo(HaveOccurred())
					body, err := io.ReadAll(res.Body)
					Expect([]any{err, res.Body.Close()}).To(Equal([]any{nil, nil}))
					uiBody = string(body)
				}})
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{snapshot.Tests, code, uiBody}).To(Equal([]any{runnerResult.Tests, 2, "live UI"}))
		Expect(running).To(HaveLen(1), "the job ran in a job worktree")
		jobRunner, err := s.resolver(local, sshTestVersion).JobRunner(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())
		next, release, err := jobRunner.Job(ctx, JobSource{Root: local})
		Expect(err).NotTo(HaveOccurred())
		Expect(release(ctx)).To(Succeed())
		Expect(running).To(Equal([]string{next.SourceDir()}))
	})

	Describe("in a session", func() {
		test := job.Job{Kind: job.KindTest, Frameworks: []string{"go"}}
		openSession := func(s sshServe, local string) *Session {
			GinkgoHelper()
			snapshot, err := remote.SnapshotCommit(ctx, local)
			Expect(err).NotTo(HaveOccurred())
			session, err := OpenSession(ctx, s.resolver(local, sshTestVersion), "builder", SessionOptions{Source: JobSource{Root: local, Snapshot: &snapshot}})
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(func() { _ = session.Close(ctx) })
			return session
		}

		BeforeEach(func() {
			home := GinkgoT().TempDir()
			GinkgoT().Setenv("HOME", home)
			GinkgoT().Setenv("XDG_CACHE_HOME", home)
			GinkgoT().Setenv(slots.HeldEnv, "")
		})

		It("runs concurrent jobs over one push, one lease and one connection, and leaves the worktree to the next session", func() {
			s, local := newSSHServe(), localRepo()
			session := openSession(s, local)
			load, err := session.Load(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(load.Slots.Free).To(BeNumerically(">", 0))
			const jobs = 3
			var together, ended sync.WaitGroup
			together.Add(jobs)
			for range jobs {
				ended.Go(func() {
					defer GinkgoRecover()
					snapshot, code, err := session.Run(ctx, test, RunJobOptions{Stderr: GinkgoWriter,
						OnUI: func(ui UI) {
							res, err := ui.Client.Get(ui.URL)
							Expect(err).NotTo(HaveOccurred())
							Expect(res.Body.Close()).To(Succeed())
						},
						OnResult: func(*testui.Snapshot) error { together.Done(); together.Wait(); return nil }})
					Expect(err).NotTo(HaveOccurred())
					Expect([]any{snapshot.Tests, code}).To(Equal([]any{runnerResult.Tests, 2}))
				})
			}
			ended.Wait()
			Expect(s.accepted.Load()).To(BeEquivalentTo(2), "the session's own, and git's for its one push")
			Expect(jobSrcs(s.workRoot)).To(Equal([]string{session.workspace.SourceDir()}))
			Expect(session.Close(ctx)).To(Succeed())

			next := openSession(s, local)
			Expect(next.workspace.SourceDir()).To(Equal(session.workspace.SourceDir()))
		})

		It("loses the runner when it goes away with a job on it, and dials no other", func() {
			s, local := newSSHServe(), localRepo()
			session := openSession(s, local)
			_, _, err := session.Run(ctx, test, RunJobOptions{Stderr: GinkgoWriter, OnUI: func(UI) { Expect(s.server.Close()).To(Succeed()) }})
			var loss *router.LostError
			Expect(errors.As(err, &loss)).To(BeTrue(), "%v", err)
			Expect([]string{loss.Target, loss.Stage}).To(Equal([]string{"builder", StageRun}))
			dialed := s.accepted.Load()
			_, _, err = session.Run(ctx, test, RunJobOptions{Stderr: GinkgoWriter})
			Expect(errors.As(err, &loss)).To(BeTrue(), "%v", err)
			_, err = session.Load(ctx)
			Expect(errors.As(err, &loss)).To(BeTrue(), "%v", err)
			Expect(s.accepted.Load()).To(Equal(dialed))
		})

		It("stops only the cancelled job, which leaves the connection to the others", func() {
			s, local := newSSHServe(), localRepo()
			session := openSession(s, local)
			cancelled, cancel := context.WithCancel(ctx)
			_, _, err := session.Run(cancelled, test, RunJobOptions{Stderr: GinkgoWriter, OnUI: func(UI) { cancel() }})
			Expect(err).To(MatchError(context.Canceled))
			_, code, err := session.Run(ctx, test, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).NotTo(HaveOccurred())
			Expect(code).To(Equal(2))
			Expect(s.accepted.Load()).To(BeEquivalentTo(2))
		})

		It("is turned away while the runner's slots are taken", func() {
			s, local := newSSHServe(), localRepo()
			session := openSession(s, local)
			routed := test
			routed.Slots = 1
			held, err := slots.Acquire(ctx, slots.Request{Limits: runnerSlots, WorkDir: local, Command: "blocker"})
			Expect(err).NotTo(HaveOccurred())
			_, _, err = session.Run(ctx, routed, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).To(MatchError(job.ErrBusy))
			Expect(held.Close()).To(Succeed())
			_, code, err := session.Run(ctx, routed, RunJobOptions{Stderr: GinkgoWriter})
			Expect(err).NotTo(HaveOccurred())
			Expect(code).To(Equal(2))
		})
	})

	It("refuses anything but an allowlisted gavel subcommand, on the client and on the server", func() {
		s := newSSHServe()
		driver, err := newSSH("builder", *s.runner.SSH, sshTestVersion)
		Expect(err).NotTo(HaveOccurred())
		shell := runnerapi.ExecRequest{Argv: []string{"sh", "-c", "id"}}

		_, err = driver.Exec(ctx, shell)
		Expect(err).To(MatchError(ContainSubstring("gavel-exec runs gavel subcommands only")))

		client, err := driver.dial(ctx)
		Expect(err).NotTo(HaveOccurred())
		defer client.Close()
		var stderr bytes.Buffer
		shell.Stderr = &stderr
		code, err := driver.runSession(ctx, client, remote.ExecRequest{Argv: shell.Argv}, shell)
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(remote.ExecRefusedExitCode))
		Expect(stderr.String()).To(ContainSubstring("gavel-exec runs gavel subcommands only"))
	})

	It("resolves a runner whose gavel is another version of the same protocol, and refuses lifecycle verbs", func() {
		s := newSSHServe()
		_, err := s.resolver(localRepo(), "v9.9.9").Resolve(ctx, "builder")
		Expect(err).NotTo(HaveOccurred())

		driver, err := newSSH("builder", *s.runner.SSH, sshTestVersion)
		Expect(err).NotTo(HaveOccurred())
		Expect(driver.Stop(ctx)).To(MatchError("ssh runner builder is a service: use gavel remote update builder or gavel ssh install"))
		_, err = driver.Exec(ctx, runnerapi.ExecRequest{Argv: []string{"gavel", GlobCommand}, TTY: true})
		Expect(err).To(MatchError(ContainSubstring("a terminal is not supported")))
	})
})
