package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// localRunner is a `gavel ssh serve` process on this machine with a home of its own.
type localRunner struct {
	home, url string
	process   *exec.Cmd
	log       *bytes.Buffer
}

// startLocalRunner starts a runner with two slots that accepts the key at
// identity, and adds its host key to known.
func startLocalRunner(identity ssh.PublicKey, known string, env ...string) *localRunner {
	GinkgoHelper()
	home, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	r := &localRunner{home: home, log: &bytes.Buffer{}}
	authorized, hostKeyPath := filepath.Join(home, "authorized_keys"), filepath.Join(home, "host_key")
	Expect(os.WriteFile(authorized, ssh.MarshalAuthorizedKey(identity), 0o600)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {global: 2}\n"), 0o600)).To(Succeed())
	hostKey, err := serve.LoadOrGenerateHostKey(hostKeyPath)
	Expect(err).NotTo(HaveOccurred())
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	addr := listener.Addr().String()
	Expect(listener.Close()).To(Succeed())
	_, port, err := net.SplitHostPort(addr)
	Expect(err).NotTo(HaveOccurred())

	r.url = "ssh://" + addr + "/acme/routed"
	r.process = refRepo{clone: home}.gavel(append([]string{"HOME=" + home, "XDG_CACHE_HOME=" + filepath.Join(home, "cache")}, env...),
		"ssh", "serve", "--host", "127.0.0.1", "--port", port, "--host-key", hostKeyPath, "--authorized-keys", authorized, "--repo-dir", filepath.Join(home, "repos"))
	r.process.Stdout, r.process.Stderr = r.log, r.log
	Expect(r.process.Start()).To(Succeed())
	DeferCleanup(func() {
		_ = r.process.Process.Kill()
		_ = r.process.Wait()
		AddReportEntry("runner "+home, r.log.String(), ReportEntryVisibilityFailureOrVerbose)
	})
	Eventually(func() error {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			err = conn.Close()
		}
		return err
	}, 30*time.Second, 100*time.Millisecond).Should(Succeed())
	file, err := os.OpenFile(known, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	Expect(err).NotTo(HaveOccurred())
	_, err = fmt.Fprintln(file, knownhosts.Line([]string{knownhosts.Normalize(addr)}, hostKey.PublicKey()))
	Expect(err).NotTo(HaveOccurred())
	Expect(file.Close()).To(Succeed())
	return r
}

var _ = Describe("remote.router with real runners", func() {
	const packages = 17 // the last is the module's root
	var repo, ran, identity string
	var env []string
	var builder, spare *localRunner

	BeforeEach(func() {
		dir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		repo, ran, identity = filepath.Join(dir, "repo"), filepath.Join(dir, "ran"), filepath.Join(dir, "id")
		public, private, err := ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		block, err := ssh.MarshalPrivateKey(private, "")
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(identity, pem.EncodeToMemory(block), 0o600)).To(Succeed())
		key, err := ssh.NewPublicKey(public)
		Expect(err).NotTo(HaveOccurred())
		known := filepath.Join(dir, "known_hosts")
		assets := filepath.Join(dir, "assets")
		for path, body := range map[string]string{"pr/prui.js": "export default {}", "pr/prui.css": "", "testrunner/testui.js": "export default {}",
			"editor/index.html": "<main></main>", "editor/page-runtime/sw.js": ""} {
			Expect(os.MkdirAll(filepath.Dir(filepath.Join(assets, path)), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(assets, path), []byte(body), 0o600)).To(Succeed())
		}
		// The tests note where they ran, on whichever machine that is.
		env = []string{"ROUTE_RAN=" + ran, "GOWORK=off", "GOFLAGS=", "GAVEL_WEB_ASSET_DIR=" + assets, slots.HeldEnv + "=", slots.CountEnv + "="}
		builder, spare = startLocalRunner(key, known, env...), startLocalRunner(key, known, env...)

		write := func(name, content string) {
			path := filepath.Join(repo, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
			Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		}
		write("go.mod", "module example.com/routed\n\ngo 1.22\n")
		write("untested/untested.go", "package untested\n")
		for i := range packages {
			dir := fmt.Sprintf("p%02d", i)
			if i == packages-1 {
				dir = "."
			}
			write(filepath.Join(dir, "p_test.go"), fmt.Sprintf(`package p
import ("fmt"; "os"; "testing"; "time")
func TestP%02[1]d(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil { t.Fatal(err) }
	file, err := os.OpenFile(os.Getenv("ROUTE_RAN"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil { t.Fatal(err) }
	fmt.Fprintln(file, dir)
	if err := file.Close(); err != nil { t.Fatal(err) }
	time.Sleep(2 * time.Second)
}
`, i))
		}
		write(".gavel.yaml", fmt.Sprintf(`remote:
  router: {runners: [builder, spare], minGain: 0s}
  runners:
    builder: {ssh: {url: %q, identity: %q, knownHosts: %q}}
    spare: {ssh: {url: %q, identity: %q, knownHosts: %q}}
`, builder.url, identity, known, spare.url, identity, known))
		git := refRepo{}
		git.git(repo, "init", "-q")
		git.git(repo, "add", "-A")
		git.git(repo, "commit", "-qm", "init")

		home := filepath.Join(dir, "home")
		Expect(os.MkdirAll(home, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {global: 1}\n"), 0o600)).To(Succeed())
		env = append(env, "HOME="+home, "XDG_CACHE_HOME="+filepath.Join(home, "cache"))
	})

	ranIn := func(dir string) func() int {
		return func() int {
			data, _ := os.ReadFile(ran)
			return strings.Count(string(data), dir)
		}
	}
	// test runs gavel test in the repository, and during while it does.
	test := func(during func()) testui.Snapshot {
		GinkgoHelper()
		result := filepath.Join(filepath.Dir(repo), "result.json")
		cmd := refRepo{clone: repo}.gavel(env, "test", "--no-progress", "--format", "json="+result)
		var output bytes.Buffer
		cmd.Stdout, cmd.Stderr = &output, &output
		DeferCleanup(func() { AddReportEntry("gavel test", output.String(), ReportEntryVisibilityFailureOrVerbose) })
		Expect(cmd.Start()).To(Succeed())
		if during != nil {
			during()
		}
		Expect(cmd.Wait()).To(Succeed(), "a lost runner must not fail the run")
		data, err := os.ReadFile(result)
		Expect(err).NotTo(HaveOccurred())
		var snapshot testui.Snapshot
		Expect(json.Unmarshal(data, &snapshot)).To(Succeed())
		return snapshot
	}
	expectEachOnce := func(snapshot testui.Snapshot) {
		GinkgoHelper()
		var want, got []string
		for i := range packages {
			want = append(want, fmt.Sprintf("TestP%02d", i))
		}
		for _, leaf := range collectLeaves(snapshot.Tests, func(parsers.Test) bool { return true }) {
			Expect(leaf.Passed).To(BeTrue(), "%s: %s", leaf.Name, leaf.Message)
			got = append(got, leaf.Name)
		}
		Expect(got).To(ConsistOf(want))
	}

	It("spreads a module over this machine and both runners, testing each package once", func() {
		snapshot := test(nil)
		expectEachOnce(snapshot)
		data, err := os.ReadFile(ran)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Fields(string(data))).To(HaveLen(packages), "no package ran twice")
		Expect(ranIn(builder.home)()+ranIn(spare.home)()).To(BeNumerically(">", packages/2), "one slot here, four away")
		Expect(snapshot.Metadata.Routes).To(HaveEach(HaveField("Outcome", Or(Equal(status.RouteDone), Equal(status.RouteBusy)))))
	})

	It("finishes without a runner that dies with work on it", func() {
		snapshot := test(func() {
			Eventually(ranIn(builder.home), 90*time.Second, 50*time.Millisecond).Should(BeNumerically(">", 0))
			Expect(builder.process.Process.Kill()).To(Succeed())
		})
		expectEachOnce(snapshot)
		Expect(snapshot.Metadata.Routes).To(ContainElement(And(HaveField("Target", "builder"), HaveField("Outcome", status.RouteLost))))
	})
})
