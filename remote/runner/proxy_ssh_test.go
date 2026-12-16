package runner

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/kinds/gobuild"
	_ "github.com/flanksource/gavel/fixtures/types"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
	"github.com/gliderlabs/ssh"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
)

func workerGuest(sess ssh.Session) {
	defer GinkgoRecover()
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(sess.RawCommand(), "workspace-v1 "))
	Expect(err).NotTo(HaveOccurred())
	var req workerRequest
	Expect(json.Unmarshal(data, &req)).To(Succeed())
	Expect(req.Op).To(Equal("channel"))
	switch req.Argv[0] {
	case TarCommand:
		err = RunTarCommand(req.Argv[1:], sess, sess)
	case fixtures.WorkerCommand:
		Expect(req.Argv).To(Equal([]string{fixtures.WorkerCommand, "--stdio"}))
		err = fixtures.RunWorker(fixtures.WorkerIO{Input: sess, Output: sess, Stdio: true})
	default:
		Fail("unexpected guest command")
	}
	Expect(err).NotTo(HaveOccurred())
}

var _ = It("runs a typed Go fixture across hosted worker SSH channels and downloads its output", func(ctx SpecContext) {
	_, key, err := ed25519.GenerateKey(nil)
	Expect(err).NotTo(HaveOccurred())
	signer, err := gossh.NewSignerFromKey(key)
	Expect(err).NotTo(HaveOccurred())
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	srv := &ssh.Server{Handler: workerGuest, PublicKeyHandler: func(_ ssh.Context, k ssh.PublicKey) bool { return ssh.KeysEqual(k, signer.PublicKey()) }}
	srv.AddHostKey(signer)
	go srv.Serve(ln)
	DeferCleanup(srv.Close)
	client, err := gossh.Dial("tcp", ln.Addr().String(), &gossh.ClientConfig{User: "ws", HostKeyCallback: gossh.FixedHostKey(signer.PublicKey()), Auth: []gossh.AuthMethod{gossh.PublicKeys(signer)}})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(client.Close)
	dir := localRepo()
	Expect(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/sample\n\ngo 1.24\n"), 0600)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, "main.go"), []byte(`package main
import "os"
func main(){
 draft,err:=os.ReadFile("notes.txt")
 if err!=nil{panic(err)}
 if err=os.WriteFile("result.txt",append(draft,os.Getenv("FIXTURE_TARGET")...),0600);err!=nil{panic(err)}
}`), 0600)).To(Succeed())
	snapshot, err := remote.SnapshotCommit(ctx, dir)
	Expect(err).NotTo(HaveOccurred())
	const name = "gavel-runner"
	cfg := verify.RemoteRunner{Env: verify.RemoteEnv{Set: map[string]string{"FIXTURE_TARGET": "hosted"}}, Proxy: &verify.ProxyRunner{SSHRunner: verify.SSHRunner{URL: "ssh://ws@localhost:2222/acme/app"}}}
	p := &proxyRunner{proxyTarget: proxyTarget{name: name, cfg: cfg}, client: client, root: filepath.Join(GinkgoT().TempDir(), "run"), local: dir, platform: runnerapi.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}}
	Expect(p.checkout(ctx, snapshot.SHA)).To(Succeed())
	res := &executionResolver{parent: NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{name: cfg}}, Options{WorkDir: dir}), active: map[string]*proxyRunner{name: p}}
	tree, err := fixtures.ParseFixtureDocuments(filepath.Join(dir, "check.fixture.yaml"), []byte(`kind: Fixture
name: Hosted run
steps:
  - id: copy
    kind: go
    run: .
    runsOn: gavel-runner
    sync:
      down: [result.txt]
`))
	Expect(err).NotTo(HaveOccurred())
	results, _, err := fixtures.RunNodes(ctx, tree.Children, fixtures.RunOptions{WorkDir: dir, Runners: res})
	Expect(err).NotTo(HaveOccurred())
	Expect(results).To(HaveLen(1))
	Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
	Expect(os.ReadFile(filepath.Join(dir, "result.txt"))).To(Equal([]byte("draft\nhosted")))
})
