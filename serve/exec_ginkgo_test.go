package serve

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// execGavel is a fake server gavel that reports its argv, working directory,
// one request variable and the server's work root, echoes its stdin and
// exits with $EXIT_CODE. As __run-job it starts a grandchild in its own
// process group, records both pids in ./pids and, like the real one, stops
// that group on SIGTERM. It runs under bash: dash, Linux's sh, turns job
// control off without a terminal and rejects `kill -- -pgid`.
const execGavel = `#!/usr/bin/env bash
if [ "$1" = "__run-job" ]; then
  set -m
  sleep 300 &
  grandchild=$!
  trap 'kill -TERM -- -$grandchild; exit 0' TERM
  echo $$ $grandchild > pids.tmp && mv pids.tmp pids
  wait
  exit 0
fi
printf 'args=%s\n' "$*"
printf 'pwd=%s\n' "$(pwd -P)"
printf 'FOO=%s ROOT=%s\n' "$FOO" "$GAVEL_SERVE_WORK_ROOT"
cat
exit "${EXIT_CODE:-0}"
`

// openSession connects to the fixture's server as its client and opens a session.
func (f runFixture) openSession() (*gossh.Client, *gossh.Session) {
	hostKeys, err := knownhosts.New(f.knownHosts)
	Expect(err).NotTo(HaveOccurred())
	client, err := gossh.Dial("tcp", f.addr, &gossh.ClientConfig{User: "git", Auth: []gossh.AuthMethod{gossh.PublicKeys(f.signer)}, HostKeyCallback: hostKeys})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = client.Close() })
	session, err := client.NewSession()
	Expect(err).NotTo(HaveOccurred())
	return client, session
}

var _ = Describe("gavel-exec", func() {
	var f runFixture
	var workRoot string

	execRequest := func(req remote.ExecRequest, stdin string) (string, string, int) {
		var header bytes.Buffer
		Expect(remote.WriteExecRequest(&header, req)).To(Succeed())
		return f.runRaw(remote.ExecCommand, header.String()+stdin)
	}

	BeforeEach(func() {
		f = newRunFixture()
		workRoot = GinkgoT().TempDir()
		workRoot, _ = filepath.EvalSymlinks(workRoot)
		gavel := filepath.Join(GinkgoT().TempDir(), "gavel")
		Expect(os.WriteFile(gavel, []byte(execGavel), 0o755)).To(Succeed())
		f.serve(Options{RepoDir: GinkgoT().TempDir(), WorkRoot: workRoot, GavelPath: gavel})
	})

	// newWorkspace makes a stable workspace of acme/app, synced when src is
	// created, as `__workspace sync` leaves it.
	newWorkspace := func(name string, synced bool) (dir, src string) {
		w := workspaces{workRoot: workRoot}
		dir = w.workspaceDir("acme/app", name)
		Expect(markWorkspace(dir, "acme/app", time.Now().Add(-time.Hour))).To(Succeed())
		if synced {
			Expect(os.Mkdir(filepath.Join(dir, "src"), 0o755)).To(Succeed())
		}
		return dir, filepath.Join(dir, "src")
	}

	It("runs an allowlisted subcommand in a workspace with the request's env, dir and stdin, marking the workspace used", func() {
		dir, src := newWorkspace("main", true)
		before := time.Now()

		stdout, stderr, exit := execRequest(remote.ExecRequest{
			Argv: []string{"gavel", "__remote-glob", src, ".gavel/"}, Env: map[string]string{"FOO": "bar", "EXIT_CODE": "3"}, Dir: src,
		}, "on stdin\n")

		Expect(stderr).To(BeEmpty())
		Expect(exit).To(Equal(3))
		Expect(stdout).To(Equal("args=__remote-glob " + src + " .gavel/\npwd=" + src + "\nFOO=bar ROOT=" + workRoot + "\non stdin\n"))
		info, err := os.Stat(filepath.Join(dir, workspaceMarker))
		Expect(err).NotTo(HaveOccurred())
		Expect(info.ModTime()).To(BeTemporally(">=", before.Truncate(time.Second)))
	})

	It("runs a tar without a dir in its operand's workspace, and __workspace in the work root", func() {
		_, src := newWorkspace("main", true)
		stdout, stderr, exit := execRequest(remote.ExecRequest{Argv: []string{"gavel", "__tar", "remove", src, "x"}}, "")
		Expect([]any{stderr, exit}).To(Equal([]any{"", 0}))
		Expect(stdout).To(HavePrefix("args=__tar remove " + src + " x\npwd=" + src + "\n"))

		stdout, stderr, exit = execRequest(remote.ExecRequest{Argv: []string{"gavel", "__workspace", "open", "acme/app", "main"}}, "")
		Expect([]any{stderr, exit}).To(Equal([]any{"", 0}))
		Expect(stdout).To(ContainSubstring("pwd=" + workRoot + "\n"))
	})

	DescribeTable("refuses a request that is not an allowlisted gavel subcommand inside a workspace or job",
		func(req func() remote.ExecRequest, wantErr string) {
			_, src := newWorkspace("main", true)
			newWorkspace("fresh", false)
			Expect(os.Symlink("/etc", filepath.Join(src, "escape"))).To(Succeed())
			Expect(os.MkdirAll(filepath.Join(workRoot, "acme", "run-1", "src"), 0o755)).To(Succeed())
			stdout, stderr, exit := execRequest(req(), "")
			Expect(exit).To(Equal(remote.ExecRefusedExitCode))
			Expect(stdout).To(BeEmpty())
			Expect(stderr).To(ContainSubstring(wantErr))
		},
		Entry("a shell", func() remote.ExecRequest { return remote.ExecRequest{Argv: []string{"sh", "-c", "id"}} },
			"gavel-exec runs gavel subcommands only: __fixture-worker, __run-job, __dial, __remote-glob, __tar, __workspace"),
		Entry("a gavel command off the allowlist", func() remote.ExecRequest { return remote.ExecRequest{Argv: []string{"gavel", "ssh", "serve"}} },
			"gavel-exec runs gavel subcommands only"),
		Entry("a reserved env name", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__dial"}, Env: map[string]string{"PATH": "/tmp"}}
		}, `env name "PATH" is reserved`),
		Entry("a job without a dir", func() remote.ExecRequest { return remote.ExecRequest{Argv: []string{"gavel", "__run-job", "--stdio"}} },
			"gavel __run-job needs a dir inside a workspace or job"),
		Entry("a dir outside the work root", func() remote.ExecRequest { return remote.ExecRequest{Argv: []string{"gavel", "__dial"}, Dir: "/"} },
			"/ is not inside a workspace or job"),
		Entry("a dir in the work root that is not a workspace", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__run-job"}, Dir: filepath.Join(workRoot, "acme", "run-1", "src")}
		}, "is not inside a workspace or job"),
		Entry("a workspace's own directory, outside its src", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__run-job"}, Dir: filepath.Join(workRoot, "workspaces", "acme", "app", "main")}
		}, "is not inside a workspace or job"),
		Entry("a dir symlinked out of the workspace", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__run-job"}, Dir: filepath.Join(workRoot, "workspaces", "acme", "app", "main", "src", "escape")}
		}, "is not inside a workspace or job"),
		Entry("a workspace that was never synced", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__run-job"}, Dir: filepath.Join(workRoot, "workspaces", "acme", "app", "fresh", "src")}
		}, "workspace fresh is not synced: run gavel remote sync"),
		Entry("a tar dir outside the work root", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__tar", "create", "/etc", "passwd"}}
		}, "gavel __tar: /etc is not inside a workspace or job"),
		Entry("a glob root escaping its workspace", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__remote-glob", "../.."}, Dir: filepath.Join(workRoot, "workspaces", "acme", "app", "main", "src")}
		}, "gavel __remote-glob: ../.. is not inside a workspace or job"),
		Entry("a workspace command with a dir", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__workspace", "list"}, Dir: filepath.Join(workRoot, "workspaces", "acme", "app", "main", "src")}
		}, "gavel __workspace runs in the work root"),
		Entry("a workspace held for an arbitrary command", func() remote.ExecRequest {
			return remote.ExecRequest{Argv: []string{"gavel", "__workspace", "hold", filepath.Join(workRoot, "workspaces", "acme", "app", "main", "src"), "sh"}}
		}, "gavel __workspace hold is not available through gavel-exec"),
	)

	It("stops the child's process group when the client goes away mid-run", func() {
		_, src := newWorkspace("main", true)
		pids := filepath.Join(src, "pids")
		hasPids := func() bool { _, err := os.Stat(pids); return err == nil }
		var header bytes.Buffer
		Expect(remote.WriteExecRequest(&header, remote.ExecRequest{Argv: []string{"gavel", "__run-job", "--stdio"}, Dir: src})).To(Succeed())
		client, session := f.openSession()
		stdin, err := session.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(session.Start(remote.ExecCommand)).To(Succeed())
		_, err = stdin.Write(header.Bytes())
		Expect(err).NotTo(HaveOccurred())
		Eventually(hasPids).WithTimeout(10 * time.Second).Should(BeTrue())

		Expect(client.Close()).To(Succeed())

		data, err := os.ReadFile(pids)
		Expect(err).NotTo(HaveOccurred())
		var child, grandchild int
		_, err = fmt.Sscan(string(data), &child, &grandchild)
		Expect(err).NotTo(HaveOccurred())
		alive := func(pid int) bool { return syscall.Kill(pid, 0) == nil }
		Eventually(func() []bool { return []bool{alive(child), alive(grandchild)} }).WithTimeout(10*time.Second).
			Should(Equal([]bool{false, false}), "child %d and grandchild %d must be gone", child, grandchild)
	})
})

var _ = Describe("gavel-exec prepare cache scope", func() {
	const repoDir, workRoot = "/srv/repos", "/srv/work"
	key := func() gossh.PublicKey {
		pub, _, err := ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		key, err := gossh.NewPublicKey(pub)
		Expect(err).NotTo(HaveOccurred())
		return key
	}

	It("scopes a stable workspace and a job of one repository to its bare repository and the client's key", func() {
		s := &Server{opts: Options{RepoDir: repoDir, WorkRoot: workRoot}}
		client := key()
		want := "/srv/repos/acme/app.git:" + gossh.FingerprintSHA256(client)
		workspaceScope, _ := s.cacheScope(workRoot+"/workspaces/acme/app/main-1a2b3c", client)
		jobScope, _ := s.cacheScope(workRoot+"/jobs/acme/app/0123abcd", client)
		Expect([]string{workspaceScope, jobScope}).To(Equal([]string{want, want}))
	})

	It("keeps two clients of one workspace apart", func() {
		s := &Server{opts: Options{RepoDir: repoDir, WorkRoot: workRoot}}
		first, _ := s.cacheScope(workRoot+"/workspaces/acme/app/main-1a2b3c", key())
		second, _ := s.cacheScope(workRoot+"/workspaces/acme/app/main-1a2b3c", key())
		Expect(first).NotTo(Equal(second))
	})

	DescribeTable("sets no scope", func(workspace string, withKey bool) {
		var client gossh.PublicKey
		if withKey {
			client = key()
		}
		_, ok := (&Server{opts: Options{RepoDir: repoDir, WorkRoot: workRoot}}).cacheScope(workspace, client)
		Expect(ok).To(BeFalse())
	},
		Entry("outside a workspace (__workspace runs in the work root)", "", true),
		Entry("for a keyless session", workRoot+"/workspaces/acme/app/main-1a2b3c", false),
	)
})

var _ = Describe("gavel-exec on a hosted push server", func() {
	It("is refused: a hosted server never runs pushed code", func() {
		f := newRunFixture()
		authorizer := &recordingAuthorizer{user: uuid.New(), key: f.signer.PublicKey(), allowed: "acme"}
		f.serve(Options{RepoDir: GinkgoT().TempDir(), WorkRoot: GinkgoT().TempDir(), Authorizer: authorizer})

		_, stderr, exit := f.runRaw(remote.ExecCommand, `{"argv":["gavel","__dial"]}`+"\n")

		Expect(exit).To(Equal(1))
		Expect(stderr).To(ContainSubstring("gavel-exec is not available on a hosted push server"))
	})
})
