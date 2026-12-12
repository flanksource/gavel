// The in-process `gavel ssh serve` fixture the serve tests run clients against.
package serve

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
	"github.com/gliderlabs/ssh"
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
	return verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://" + f.addr + "/acme", Identity: f.keyPath, KnownHosts: f.knownHosts}}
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
