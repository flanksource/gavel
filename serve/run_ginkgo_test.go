// Tests `gavel-run`: a remote.Run client pushes a commit to an offload ref on a
// real in-process server, which checks it out and runs a fake gavel child.
package serve

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	"github.com/gliderlabs/ssh"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// testVersion is the gavel version the fixture's server and clients report.
const testVersion = "v0.0.0-test"

// runFixture is a client key, an authorized_keys file listing it, a known_hosts file
// trusting the server's host key and a served address; the caller starts the server.
type runFixture struct {
	keyPath, knownHosts, hostKeyPath, authorizedKeys, addr string
	signer                                                 gossh.Signer
	listener                                               net.Listener
}

func newRunFixture() runFixture {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	block, err := gossh.MarshalPrivateKey(priv, "")
	Expect(err).NotTo(HaveOccurred())
	dir := GinkgoT().TempDir()
	f := runFixture{keyPath: filepath.Join(dir, "id_ed25519"), knownHosts: filepath.Join(dir, "known_hosts"),
		hostKeyPath: filepath.Join(dir, "ssh_host_key"), authorizedKeys: filepath.Join(dir, "authorized_keys")}
	Expect(os.WriteFile(f.keyPath, pem.EncodeToMemory(block), 0o600)).To(Succeed())
	f.signer, err = gossh.NewSignerFromKey(priv)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(f.authorizedKeys, gossh.MarshalAuthorizedKey(f.signer.PublicKey()), 0o600)).To(Succeed())
	hostKey, err := LoadOrGenerateHostKey(f.hostKeyPath)
	Expect(err).NotTo(HaveOccurred())
	f.listener, err = net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	f.addr = f.listener.Addr().String()
	line := knownhosts.Line([]string{knownhosts.Normalize(f.addr)}, hostKey.PublicKey())
	Expect(os.WriteFile(f.knownHosts, []byte(line+"\n"), 0o600)).To(Succeed())
	return f
}

// newServer builds a server on the fixture's host key that, in local mode,
// allows the fixture's client key and reports testVersion unless opts say otherwise.
func (f runFixture) newServer(opts Options) *Server {
	opts.Host = "127.0.0.1"
	if opts.HostKeyPath == "" {
		opts.HostKeyPath = f.hostKeyPath
	}
	if opts.Authorizer == nil && opts.AuthorizedKeys == "" {
		opts.AuthorizedKeys = f.authorizedKeys
	}
	if opts.Version == "" {
		opts.Version = testVersion
	}
	if opts.HookWriter == nil {
		// The real hooks, run by this test binary: GavelPath is a fake binary.
		opts.HookWriter = testHookWriter
	}
	server, err := NewServer(opts)
	Expect(err).NotTo(HaveOccurred())
	return server
}

func (f runFixture) start(server *Server) {
	go func() { _ = server.Serve(f.listener) }()
	DeferCleanup(server.Close)
}

func (f runFixture) serve(opts Options) {
	f.start(f.newServer(opts))
}

func (f runFixture) runner() verify.RemoteRunner {
	return verify.RemoteRunner{URL: "ssh://" + f.addr + "/acme", Identity: f.keyPath, KnownHosts: f.knownHosts}
}

func committedRepo(content string) (dir, sha string) {
	dir = GinkgoT().TempDir()
	gitIn(dir, "init", "--quiet", "-b", "main")
	gitIn(dir, "config", "user.email", "test@example.com")
	gitIn(dir, "config", "user.name", "Test")
	gitIn(dir, "config", "commit.gpgsign", "false")
	Expect(os.WriteFile(filepath.Join(dir, "main.go"), []byte(content), 0o644)).To(Succeed())
	gitIn(dir, "add", ".")
	gitIn(dir, "commit", "--quiet", "-m", "initial")
	return dir, strings.TrimSpace(gitIn(dir, "rev-parse", "HEAD"))
}

// fakeChild is a RunCommand standing in for `gavel test|lint --result-fd 4`:
// it records its spec, writes result (when set) zstd-compressed to fd 4, then
// keeps "serving its UI" until its context is cancelled.
type fakeChild struct {
	result   *testui.Snapshot
	exitCode int
	mu       sync.Mutex
	spec     RunCommandSpec
	failed   []byte // the --failed file's content while the child ran
	checkout string // main.go in the checkout the child ran in
	stopped  chan struct{}
}

func newFakeChild(result *testui.Snapshot, exitCode int) *fakeChild {
	return &fakeChild{result: result, exitCode: exitCode, stopped: make(chan struct{})}
}

func (c *fakeChild) run(ctx context.Context, spec RunCommandSpec) (int, error) {
	defer close(c.stopped)
	c.mu.Lock()
	c.spec = spec
	if data, err := os.ReadFile(filepath.Join(spec.Dir, "main.go")); err == nil {
		c.checkout = string(data)
	}
	for _, arg := range spec.Args {
		if path, ok := strings.CutPrefix(arg, "--failed="); ok {
			c.failed, _ = os.ReadFile(path)
		}
	}
	c.mu.Unlock()
	if len(spec.ExtraFiles) != 2 {
		return 0, fmt.Errorf("want the UI listener and the result pipe, got %d extra files", len(spec.ExtraFiles))
	}
	var writeErr error
	if c.result != nil {
		data, err := json.Marshal(c.result)
		writeErr = errors.Join(err, snapshots.EncodeZstd(spec.ExtraFiles[1], data))
	}
	if err := errors.Join(writeErr, closeFiles(spec.ExtraFiles)); err != nil || c.result == nil {
		return c.exitCode, err
	}
	<-ctx.Done()
	return c.exitCode, nil
}

func (c *fakeChild) recorded() (RunCommandSpec, []byte, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.spec, c.failed, c.checkout
}

var _ = Describe("gavel-run", func() {
	const (
		repoName   = "acme"
		gavelPath  = "/opt/gavel/bin/gavel"
		source     = "package main\n\nfunc main() {}\n"
		remoteExit = 3
	)
	canned := testui.Snapshot{Tests: []parsers.Test{{Name: "TestOffloaded", Package: "example.com/acme", Failed: true}}}

	It("reuses the retained base pack only on the same push target", func() {
		GinkgoT().Setenv("LC_ALL", "C")
		f := newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavelPath, RunCommand: func(ctx context.Context, spec RunCommandSpec) (int, error) {
			return newFakeChild(&canned, remoteExit).run(ctx, spec)
		}})
		gitRoot, sha := committedRepo(source)
		var gitLog bytes.Buffer
		options := remote.RunOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: GinkgoWriter, GitOutput: &gitLog,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Base: &remote.SourceBase{SHA: sha, Main: sha}, Frameworks: []string{"go"}},
		}
		_, code, err := remote.Run(GinkgoT().Context(), options)
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(remoteExit))
		Expect(gitLog.String()).To(ContainSubstring("Writing objects:"))

		gitLog.Reset()
		_, code, err = remote.Run(GinkgoT().Context(), options)
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(remoteExit))
		Expect(gitLog.String()).NotTo(ContainSubstring("Writing objects:"))

		gitLog.Reset()
		options.Runner.URL = strings.TrimSuffix(options.Runner.URL, "/"+repoName) + "/another"
		_, code, err = remote.Run(GinkgoT().Context(), options)
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(remoteExit))
		Expect(gitLog.String()).To(ContainSubstring("Writing objects:"))
	})

	It("downloads the result while the child still runs, stops it on shutdown and returns its exit code", func() {
		GinkgoT().Setenv("LC_ALL", "C")
		f := newRunFixture()
		repoDir := GinkgoT().TempDir()
		pipelineArtifacts := GinkgoT().TempDir()
		// The real hooks, with a job gavel that records any job the push pipeline runs.
		fakeJobGavel(pipelineArtifacts)
		child := newFakeChild(&canned, remoteExit)
		f.serve(Options{RepoDir: repoDir, GavelPath: gavelPath, RunCommand: child.run})
		gitRoot, sha := committedRepo(source)
		failed := []byte(`{"tests":[{"name":"TestAdd","failed":true}]}`)

		var uiURL, uiToken string
		var stderr, gitLog bytes.Buffer
		var pushResults []error
		childRunningAtResult := false
		snapshot, exitCode, err := remote.Run(context.Background(), remote.RunOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: &stderr, GitOutput: &gitLog,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Base: &remote.SourceBase{SHA: sha, Main: sha}, Frameworks: []string{"go"}, Tags: []string{"integration"}, Timeout: "5m",
				Paths: []string{"pkg/sub"}, PassThrough: []string{"-run", "TestAdd"}, Focus: "TestA,dd", ExtraArgs: []string{"-race"}, Bench: ".", Failed: failed},
			OnPhase: func(phase remote.Phase) {
				if phase.Name == remote.PhaseRunning {
					Expect(gitLog.String()).To(ContainSubstring("Writing objects:"))
					Expect(pushResults).To(Equal([]error{nil}))
				}
			},
			OnPushDone: func(err error) { pushResults = append(pushResults, err) },
			OnUI:       func(url, token string) { uiURL, uiToken = url, token },
			OnResult: func(got *testui.Snapshot) error {
				Expect(got.Tests).To(Equal(canned.Tests))
				childRunningAtResult = !isClosed(child.stopped)
				return nil
			},
		})
		Expect(err).NotTo(HaveOccurred(), "Git output: %s\nremote stderr: %s", gitLog.String(), stderr.String())
		Expect(stderr.String()).NotTo(ContainSubstring("Writing objects:"))
		Expect(childRunningAtResult).To(BeTrue(), "the result arrives before the child is stopped")
		Expect(exitCode).To(Equal(remoteExit))
		Expect(snapshot.Tests).To(Equal(canned.Tests))

		spec, failedFile, checkout := child.recorded()
		Expect(checkout).To(Equal(source))
		Expect(spec.Args).To(Equal([]string{gavelPath, "test",
			"--work-dir", spec.Dir, "--no-remote",
			"--ui", "--ui-listener-fd", "3", "--result-fd", "4", "--no-progress", "--prepare",
			"--skip-hooks", "--framework=go", "--tags=integration", "--timeout=5m",
			"--focus=TestA,dd", "--extra-args=-race", "--bench=.", "--failed=" + filepath.Join(filepath.Dir(spec.Dir), "failed.json"),
			"pkg/sub", "--", "-run", "TestAdd",
		}))
		Expect(failedFile).To(Equal(failed))
		Expect(uiToken).To(HaveLen(64))
		Expect(spec.Env).To(ContainElement("GAVEL_UI_TOKEN=" + uiToken))
		Expect(uiURL).To(HavePrefix("http://127.0.0.1:"))

		bareRepo := filepath.Join(repoDir, repoName+".git")
		Expect(strings.TrimSpace(gitIn(bareRepo, "for-each-ref", remote.OffloadRefPrefix))).To(BeEmpty(), "offload ref must be deleted after the run")
		Expect(strings.Fields(gitIn(bareRepo, "for-each-ref", "--format=%(objectname)", remote.BaseRefPrefix+"main"))).To(Equal([]string{sha}))
		Expect(filepath.Dir(spec.Dir)).NotTo(BeADirectory(), "run directory must be removed after the run")
		Expect(os.ReadDir(pipelineArtifacts)).To(BeEmpty(), "an offload push must not run the push pipeline")
	})

	It("stops the child when the client goes away after the result", func() {
		f := newRunFixture()
		child := newFakeChild(&canned, 0)
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavelPath, RunCommand: child.run})
		gitRoot, sha := committedRepo(source)

		_, _, err := remote.Run(context.Background(), remote.RunOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: GinkgoWriter,
			Job:      remote.Job{Kind: remote.KindLint, SHA: sha, Linters: []string{"golangci-lint"}},
			OnResult: func(*testui.Snapshot) error { return errors.New("cannot store the result") },
		})

		Expect(err).To(MatchError(ContainSubstring("cannot store the result")))
		Eventually(child.stopped).Should(BeClosed(), "closing the session stops the child")
		spec, _, _ := child.recorded()
		Expect(spec.Args).To(Equal([]string{gavelPath, "lint",
			"--work-dir", spec.Dir, "--no-remote",
			"--ui", "--ui-listener-fd", "3", "--result-fd", "4", "--no-progress", "--prepare",
			"--linters=golangci-lint",
		}), "a lint job prepares its environment but has no hooks to skip")
		Eventually(filepath.Dir(spec.Dir)).ShouldNot(BeADirectory())
	})

	It("reports a child that exits without a result as an error with its exit code", func() {
		f := newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavelPath, RunCommand: newFakeChild(nil, 2).run})
		gitRoot, sha := committedRepo(source)

		_, exitCode, err := remote.Run(context.Background(), remote.RunOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: GinkgoWriter,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Frameworks: []string{"go"}},
		})

		Expect(err).To(MatchError(ContainSubstring("gavel test exited 2 without a result")))
		Expect(exitCode).To(Equal(2))
	})

	It("refuses gavel-run on a hosted push server", func() {
		f := newRunFixture()
		authorizer := &recordingAuthorizer{user: uuid.New(), key: f.signer.PublicKey(), allowed: repoName}
		f.serve(Options{RepoDir: GinkgoT().TempDir(), Authorizer: authorizer})

		_, stderr, exit := f.runRaw("gavel-run "+repoName, "")

		Expect(exit).To(Equal(1))
		Expect(stderr).To(ContainSubstring("gavel-run is not available on a hosted push server"))
		Expect(authorizer.asked).To(BeEmpty(), "no repository is resolved for a refused gavel-run")
	})

	It("fails before pushing when the runner speaks another protocol", func() {
		f := newRunFixture()
		repoDir := GinkgoT().TempDir()
		bareRepo := filepath.Join(repoDir, repoName+".git")
		Expect(ensureBareRepo(bareRepo)).To(Succeed())
		server := f.newServer(Options{RepoDir: repoDir, GavelPath: gavelPath, RunCommand: newFakeChild(&canned, 0).run})
		reportVersion(server, remote.RunnerInfo{Version: "v0.1.0", Protocol: remote.ProtocolVersion + 1, OS: "linux", Arch: "amd64"})
		f.start(server)
		gitRoot, sha := committedRepo(source)

		_, _, err := remote.Run(context.Background(), remote.RunOptions{
			Runner: f.runner(), Name: "builder", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: GinkgoWriter,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Frameworks: []string{"go"}},
		})

		Expect(err).To(MatchError(fmt.Sprintf("runner builder runs gavel v0.1.0 (protocol %d); this client is %s (protocol %d) — run: gavel remote update builder",
			remote.ProtocolVersion+1, testVersion, remote.ProtocolVersion)))
		Expect(strings.TrimSpace(gitIn(bareRepo, "for-each-ref"))).To(BeEmpty(), "nothing is pushed to a mismatched runner")
	})

	It("warns and runs when only the runner's version differs", func() {
		f := newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavelPath, RunCommand: newFakeChild(&canned, 0).run, Version: "v0.0.1-older"})
		gitRoot, sha := committedRepo(source)
		var stderr bytes.Buffer

		snapshot, _, err := remote.Run(context.Background(), remote.RunOptions{
			Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: &stderr,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Frameworks: []string{"go"}},
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(snapshot.Tests).To(Equal(canned.Tests))
		Expect(stderr.String()).To(ContainSubstring("warning: runner local runs gavel v0.0.1-older; this client is " + testVersion))
	})

	It("rejects a job of another protocol before resolving it", func() {
		f := newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavelPath, RunCommand: newFakeChild(&canned, 0).run})
		job, err := json.Marshal(remote.Job{Kind: remote.KindTest, SHA: strings.Repeat("a", 40), Ref: remote.OffloadRefPrefix + "old-client"})
		Expect(err).NotTo(HaveOccurred())

		stdout, _, exit := f.runRaw("gavel-run "+repoName, string(job)+"\n")

		var event remote.Event
		Expect(json.Unmarshal([]byte(stdout), &event)).To(Succeed())
		Expect(exit).To(Equal(1))
		Expect(event.Event).To(Equal(remote.EventError))
		Expect(event.Error).To(ContainSubstring(fmt.Sprintf("runs gavel %s (protocol %d); this client speaks protocol 0 — run: gavel remote update", testVersion, remote.ProtocolVersion)))
	})
})

var _ = Describe("resultDelivery", func() {
	DescribeTable("explains a job that ended without the client getting its result",
		func(delivery resultDelivery, want string) {
			Expect(delivery.failure(remote.KindTest, 2)).To(MatchError(want))
		},
		Entry("the child wrote no result", resultDelivery{}, "gavel test exited 2 without a result"),
		Entry("the session closed before the result was sent", resultDelivery{produced: true, sendErr: io.EOF, sessionClosed: true},
			"gavel test exited 2; result not delivered: session closed"),
		Entry("sending the result failed on a live session", resultDelivery{produced: true, sendErr: errors.New("broken pipe")},
			"gavel test exited 2; result not delivered: broken pipe"),
	)
})

// reportVersion makes server answer gavel-version with info.
func reportVersion(server *Server, info remote.RunnerInfo) {
	inner := server.srv.Handler
	server.srv.Handler = func(sess ssh.Session) {
		if sess.RawCommand() != remote.VersionCommand {
			inner(sess)
			return
		}
		Expect(json.NewEncoder(sess).Encode(info)).To(Succeed())
		Expect(sess.Exit(0)).To(Succeed())
	}
}

// runRaw runs command on the fixture's server as its client, writing stdin.
func (f runFixture) runRaw(command, stdin string) (stdout, stderr string, exit int) {
	hostKeys, err := knownhosts.New(f.knownHosts)
	Expect(err).NotTo(HaveOccurred())
	client, err := gossh.Dial("tcp", f.addr, &gossh.ClientConfig{User: "git", Auth: []gossh.AuthMethod{gossh.PublicKeys(f.signer)}, HostKeyCallback: hostKeys})
	Expect(err).NotTo(HaveOccurred())
	defer client.Close()
	session, err := client.NewSession()
	Expect(err).NotTo(HaveOccurred())
	var out, errOut bytes.Buffer
	session.Stdin, session.Stdout, session.Stderr = strings.NewReader(stdin), &out, &errOut
	err = session.Run(command)
	var exitErr *gossh.ExitError
	if err != nil {
		Expect(errors.As(err, &exitErr)).To(BeTrue(), "want an exit status, got %v", err)
		exit = exitErr.ExitStatus()
	}
	return out.String(), errOut.String(), exit
}

func isClosed(ch chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}
