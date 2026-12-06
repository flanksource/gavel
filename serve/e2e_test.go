package serve

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
)

// pushFixture is a client repository and a server it pushes to, with the
// real hook shims and a fake gavel recording each job in artifacts.
type pushFixture struct {
	server     *Server
	repoDir    string
	clientRepo string
	artifacts  string
	remoteURL  string
	gitEnv     []string // what the client's git needs to reach the server
}

const httpTestToken = "test-token"

// newPushFixture serves pushes over transport; pushConfig, when set, is the
// server's --push-config file.
func newPushFixture(transport, pushConfig string) *pushFixture {
	f := &pushFixture{repoDir: GinkgoT().TempDir(), clientRepo: GinkgoT().TempDir(), artifacts: GinkgoT().TempDir()}
	fakeJobGavel(f.artifacts)
	opts := Options{Host: "127.0.0.1", RepoDir: f.repoDir, HookWriter: testHookWriter, Version: testVersion,
		HostKeyPath: filepath.Join(GinkgoT().TempDir(), "ssh_host_key")}
	opts.PushConfig = pushConfig
	switch transport {
	case "ssh":
		key, authorizedKeys := sshClientKey()
		opts.AuthorizedKeys = authorizedKeys
		ln := f.start(opts)
		f.remoteURL = "ssh://127.0.0.1/test-project"
		f.gitEnv = []string{fmt.Sprintf("GIT_SSH_COMMAND=ssh -i %s -o IdentitiesOnly=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -p %d",
			key, ln.Addr().(*net.TCPAddr).Port)}
		go func() { _ = f.server.Serve(ln) }()
	case "http":
		opts.HTTPListen, opts.HTTPToken, opts.DisableSSH = "127.0.0.1:0", httpTestToken, true
		ln := f.start(opts)
		f.remoteURL = fmt.Sprintf("http://%s/test-project.git", ln.Addr())
		f.gitEnv = []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http.extraHeader", "GIT_CONFIG_VALUE_0=Authorization: Bearer " + httpTestToken}
		go func() { _ = f.server.ServeHTTP(ln) }()
	default:
		Fail("unknown transport " + transport)
	}
	f.git("init", "-q", "-b", "main")
	f.git("config", "user.email", "test@test.com")
	f.git("config", "user.name", "Test")
	f.git("config", "commit.gpgsign", "false")
	f.write("README.md", "# Test\n")
	f.write("subdir/config.yaml", "key: value\n")
	f.commit("initial")
	return f
}

func (f *pushFixture) start(opts Options) net.Listener {
	var err error
	f.server, err = NewServer(opts)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(f.server.Close)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	return ln
}

// sshClientKey writes an OpenSSH-format client key, which the ssh client
// accepts where it rejects PKCS#8, and an authorized_keys file listing it.
func sshClientKey() (keyPath, authorizedKeys string) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	block, err := gossh.MarshalPrivateKey(priv, "")
	Expect(err).NotTo(HaveOccurred())
	keyPath = filepath.Join(GinkgoT().TempDir(), "id_ed25519")
	Expect(os.WriteFile(keyPath, pem.EncodeToMemory(block), 0o600)).To(Succeed())
	signer, err := gossh.NewSignerFromKey(priv)
	Expect(err).NotTo(HaveOccurred())
	authorizedKeys = filepath.Join(GinkgoT().TempDir(), "authorized_keys")
	Expect(os.WriteFile(authorizedKeys, gossh.MarshalAuthorizedKey(signer.PublicKey()), 0o600)).To(Succeed())
	return keyPath, authorizedKeys
}

func (f *pushFixture) git(args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = f.clientRepo
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

func (f *pushFixture) write(name, content string) {
	path := filepath.Join(f.clientRepo, name)
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
}

func (f *pushFixture) commit(message string) {
	f.git("add", "-A")
	f.git("commit", "-q", "-m", message)
}

// push pushes main with the given -o options, returning git's output and whether it succeeded.
func (f *pushFixture) push(options ...string) (string, bool) {
	args := []string{"push", f.remoteURL, "main"}
	for _, option := range options {
		args = append(args, "-o", option)
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = f.clientRepo
	cmd.Env = append(append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=true"), f.gitEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

// landed is the commit the server's main points at, or "" when it has none.
func (f *pushFixture) landed() string {
	out, err := exec.Command("git", "--git-dir", filepath.Join(f.repoDir, "test-project.git"), "rev-parse", "--verify", "--quiet", "refs/heads/main").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (f *pushFixture) artifact(name string) string {
	data, err := os.ReadFile(filepath.Join(f.artifacts, name))
	Expect(err).NotTo(HaveOccurred(), "artifact %s", name)
	return string(data)
}

var _ = Describe("git push to gavel ssh serve", func() {
	for _, transport := range []string{"ssh", "http"} {
		Context("over "+transport, func() {
			var f *pushFixture
			BeforeEach(func() { f = newPushFixture(transport, "") })

			It("runs gavel test then gavel lint on a checkout of the pushed commit", func() {
				out, ok := f.push()
				Expect(ok).To(BeTrue(), out)
				Expect(f.landed()).To(Equal(f.git("rev-parse", "HEAD")))
				Expect(f.artifact("test.files")).To(Equal("./README.md\n./subdir/config.yaml\n"))
				Expect(f.artifact("test.env")).To(Equal("CI=1 REF=refs/heads/main GIT_DIR=\n"), "jobs run outside the bare repository's git environment")
				Expect(strings.Fields(f.artifact("lint.args"))).To(HaveExactElements("lint", "--work-dir", Not(BeEmpty()), "--no-progress"))
				Expect(out).To(ContainSubstring("PASSED refs/heads/main"))
			})

			It("runs only the jobs and selectors the push options ask for", func() {
				out, ok := f.push("gavel.kind=lint", "gavel.linters=golangci-lint", "gavel.tags=smoke", "gavel.paths=subdir")
				Expect(ok).To(BeTrue(), out)
				Expect(filepath.Join(f.artifacts, "test.args")).NotTo(BeAnExistingFile())
				args := strings.Fields(f.artifact("lint.args"))
				Expect(args).To(HaveLen(7))
				Expect(args[0]).To(Equal("lint"))
				Expect(args[3:]).To(Equal([]string{"--no-progress", "--linters=golangci-lint", "--tags=smoke", "subdir"}))
			})

			It("rejects a push with an unknown gavel option before it lands", func() {
				out, ok := f.push("gavel.tag=smoke")
				Expect(ok).To(BeFalse(), out)
				Expect(out).To(ContainSubstring("unknown push option gavel.tag"))
				Expect(f.landed()).To(BeEmpty())
			})

			It("lands a failing ungated push and reports the failure", func() {
				GinkgoT().Setenv("GAVEL_TEST_EXIT", "3")
				out, ok := f.push("gavel.kind=test")
				Expect(ok).To(BeTrue(), out)
				Expect(f.landed()).NotTo(BeEmpty())
				Expect(out).To(ContainSubstring("FAILED refs/heads/main"))
			})

			It("rejects a failing gated push, running its jobs on the quarantined commit", func() {
				GinkgoT().Setenv("GAVEL_TEST_EXIT", "3")
				out, ok := f.push("gavel.gate=true", "gavel.kind=test")
				Expect(ok).To(BeFalse(), out)
				Expect(out).To(ContainSubstring("pre-receive hook declined"))
				Expect(f.landed()).To(BeEmpty())
				Expect(f.artifact("test.files")).To(ContainSubstring("./README.md"))
			})

			It("lands a passing gated push without running its jobs again", func() {
				out, ok := f.push("gavel.gate=true", "gavel.kind=test")
				Expect(ok).To(BeTrue(), out)
				Expect(f.landed()).NotTo(BeEmpty())
				Expect(strings.Count(out, "PASSED refs/heads/main")).To(Equal(1))
			})

			It("runs the pushed repository's ssh.test template with the push's selectors shell-quoted", func() {
				f.write(".gavel.yaml", "ssh:\n  test: printf '[%s]\\n' {{.Tags}} {{.Paths}} {{.Focus}} > "+filepath.Join(f.artifacts, "template.out")+"\n")
				f.commit("ssh.test")
				out, ok := f.push("gavel.kind=test", "gavel.tags=it's;rm", "gavel.paths=subdir")
				Expect(ok).To(BeTrue(), out)
				Expect(f.artifact("template.out")).To(Equal("[it's;rm]\n[subdir]\n"))
				Expect(filepath.Join(f.artifacts, "test.args")).NotTo(BeAnExistingFile())
			})
		})
	}

	Describe("the HTTP transport", func() {
		var f *pushFixture
		BeforeEach(func() { f = newPushFixture("http", "") })

		It("refuses a push without the bearer token", func() {
			f.gitEnv = nil
			out, ok := f.push()
			Expect(ok).To(BeFalse(), out)
			Expect(f.landed()).To(BeEmpty())
		})

		It("accepts a pack larger than git's post buffer, which git sends chunked", func() {
			const postBuffer = 64 << 10
			blob := make([]byte, 4*postBuffer)
			_, err := rand.Read(blob)
			Expect(err).NotTo(HaveOccurred())
			f.write("rules.bin", string(blob))
			f.commit("a pack over the post buffer")
			f.gitEnv = []string{"GIT_CONFIG_COUNT=2",
				"GIT_CONFIG_KEY_0=http.extraHeader", "GIT_CONFIG_VALUE_0=Authorization: Bearer " + httpTestToken,
				"GIT_CONFIG_KEY_1=http.postBuffer", fmt.Sprintf("GIT_CONFIG_VALUE_1=%d", postBuffer)}
			out, ok := f.push("gavel.kind=test")
			Expect(ok).To(BeTrue(), out)
			Expect(f.landed()).To(Equal(f.git("rev-parse", "HEAD")))
		})

		It("refuses fetches: it serves pushes only", func() {
			req, err := http.NewRequest(http.MethodGet, f.remoteURL+"/info/refs?service=git-upload-pack", nil)
			Expect(err).NotTo(HaveOccurred())
			req.Header.Set("Authorization", "Bearer "+httpTestToken)
			resp, err := http.DefaultClient.Do(req)
			Expect(err).NotTo(HaveOccurred())
			defer resp.Body.Close()
			Expect(resp.StatusCode).To(Equal(http.StatusForbidden))
		})
	})

	Describe("a server push config over HTTP, behind a proxy that names the environment", func() {
		const environment = "oipa:oipa"
		var f *pushFixture
		BeforeEach(func() {
			artifacts := GinkgoT().TempDir()
			config := filepath.Join(GinkgoT().TempDir(), "push.yaml")
			Expect(os.WriteFile(config, []byte(`kinds:
  deploy: 'printf "%s\n" "$GAVEL_PUSH_ENVIRONMENT" {{.Environment}} {{.Paths}} > `+artifacts+`/deploy.out; printf "{\"runId\": \"r1\"}" > "$GAVEL_RESULT_FILE"; test "$FAIL" != 1'
`), 0o600)).To(Succeed())
			f = newPushFixture("http", config)
			f.artifacts = artifacts
			f.gitEnv = []string{"GIT_CONFIG_COUNT=2",
				"GIT_CONFIG_KEY_0=http.extraHeader", "GIT_CONFIG_VALUE_0=Authorization: Bearer " + httpTestToken,
				"GIT_CONFIG_KEY_1=http.extraHeader", "GIT_CONFIG_VALUE_1=" + HTTPEnvironmentHeader + ": " + environment}
		})

		results := func(out string) []remote.PushResult {
			var results []remote.PushResult
			for _, line := range strings.Split(out, "\n") {
				result, ok, err := remote.ParsePushResult(line)
				Expect(err).NotTo(HaveOccurred())
				if ok {
					results = append(results, result)
				}
			}
			return results
		}
		code := func(c int) *int { return &c }

		It("runs the server's kind with the environment and reports its result line, ignoring the pushed .gavel.yaml", func() {
			f.write(".gavel.yaml", "ssh:\n  cmd: touch "+filepath.Join(f.artifacts, "pushed-config-ran")+"\n")
			f.commit("pushed config")
			out, ok := f.push("gavel.kind=deploy", "gavel.gate=true", "gavel.paths=subdir")
			Expect(ok).To(BeTrue(), out)
			Expect(f.artifact("deploy.out")).To(Equal(environment + "\n" + environment + "\nsubdir\n"))
			Expect(filepath.Join(f.artifacts, "pushed-config-ran")).NotTo(BeAnExistingFile())
			got := results(out)
			Expect(got).To(HaveLen(1), out)
			Expect(got[0].DurationMs).To(BeNumerically(">=", 0))
			got[0].DurationMs = 0
			Expect(got[0]).To(Equal(remote.PushResult{Kind: "deploy", Ref: "refs/heads/main", SHA: f.git("rev-parse", "HEAD"),
				Status: remote.PushPassed, ExitCode: code(0), Detail: []byte(`{"runId":"r1"}`)}))
		})

		It("rejects a failing gated push and reports the job failed", func() {
			GinkgoT().Setenv("FAIL", "1")
			out, ok := f.push("gavel.kind=deploy", "gavel.gate=true")
			Expect(ok).To(BeFalse(), out)
			Expect(f.landed()).To(BeEmpty())
			got := results(out)
			Expect(got).To(HaveLen(1), out)
			Expect(got[0].Status).To(Equal(remote.PushFailed))
			Expect(got[0].ExitCode).To(Equal(code(1)))
		})

		It("rejects a push that names no kind, saying which the server runs", func() {
			out, ok := f.push("gavel.gate=true")
			Expect(ok).To(BeFalse(), out)
			Expect(f.landed()).To(BeEmpty())
			Expect(results(out)).To(Equal([]remote.PushResult{{Status: remote.PushRejected,
				Error: "push option gavel.kind is required: this server runs deploy"}}))
		})
	})
})
