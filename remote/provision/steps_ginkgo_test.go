package provision

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
)

func hostKeyLine() string {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	key, err := ssh.NewPublicKey(pub)
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))
}

func fingerprint(authorizedKey string) string {
	key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(authorizedKey))
	Expect(err).NotTo(HaveOccurred())
	return ssh.FingerprintSHA256(key)
}

var _ = Describe("ReplaceKnownHost", func() {
	It("creates the file 0600, appends new hosts and replaces the same host:port", func() {
		path := filepath.Join(GinkgoT().TempDir(), ".gavel", "known_hosts")
		oldKey, otherKey, newKey := hostKeyLine(), hostKeyLine(), hostKeyLine()
		Expect(ReplaceKnownHost(path, "builder.lan", 2222, oldKey)).To(Succeed())
		Expect(ReplaceKnownHost(path, "other.lan", 2222, otherKey)).To(Succeed())
		Expect(ReplaceKnownHost(path, "builder.lan", 2222, newKey)).To(Succeed())

		Expect(os.ReadFile(path)).To(Equal([]byte("[other.lan]:2222 " + otherKey + "\n[builder.lan]:2222 " + newKey + "\n")))
		info, err := os.Stat(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))
	})
	It("rejects output that is not a public key", func() {
		Expect(ReplaceKnownHost(filepath.Join(GinkgoT().TempDir(), "kh"), "builder.lan", 2222, "not a key")).To(MatchError(ContainSubstring("runner host key")))
	})
})

var _ = Describe("KnownHostCurrent", func() {
	DescribeTable("is true only when the file holds exactly the key's line for host:port",
		func(content func(key, other string) string, want bool) {
			path := filepath.Join(GinkgoT().TempDir(), "known_hosts")
			key, other := hostKeyLine(), hostKeyLine()
			if text := content(key, other); text != "" {
				Expect(os.WriteFile(path, []byte(text), 0o600)).To(Succeed())
			}
			Expect(KnownHostCurrent(path, "builder.lan", 2222, key)).To(Equal(want))
		},
		Entry("missing file", func(string, string) string { return "" }, false),
		Entry("the exact line", func(key, other string) string {
			return "[other.lan]:22 " + other + "\n[builder.lan]:2222 " + key + "\n"
		}, true),
		Entry("another key for host:port", func(_, other string) string { return "[builder.lan]:2222 " + other + "\n" }, false),
		Entry("the key on another port", func(key, _ string) string { return "[builder.lan]:22 " + key + "\n" }, false),
		Entry("a stale line beside the current one", func(key, other string) string {
			return "[builder.lan]:2222 " + other + "\n[builder.lan]:2222 " + key + "\n"
		}, false),
	)
})

// provisionFixture is a gavel checkout, a client home with an identity, and fakes for every seam.
type provisionFixture struct {
	root, home, hostKey, pubKey string
	runner                      *fakeRunner
	store                       *fakeStore
	handshaker                  *fakeHandshaker
	p                           *Provisioner
	stderr                      *strings.Builder
}

// The fixture's checkout build and explicit --binary both hold "bin".
var (
	binSum      = sha256.Sum256([]byte("bin"))
	sameHash    = hex.EncodeToString(binSum[:]) + "  /home/me/.gavel/bin/gavel\n"
	otherHash   = strings.Repeat("0", 64) + "  /home/me/.gavel/bin/gavel\n"
	missingHash = "missing\n"
)

func authorizeJSON(authorized, added bool) string {
	data, err := json.Marshal(remote.AuthorizeResult{Path: "/home/me/.gavel/authorized_keys", Fingerprint: "SHA256:runner", Authorized: authorized, Added: added})
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

func installJSON(result service.InstallResult) string {
	result.Path = "/home/me/.config/systemd/user/gavel-ssh.service"
	data, err := json.Marshal(result)
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

var (
	freshInstall     = service.InstallResult{Wrote: true, Restarted: true}
	convergedInstall = service.InstallResult{WasRunning: true}
)

// versionLine is what gavel version prints.
func versionLine(version, commit, built string) string {
	return fmt.Sprintf("gavel %s (commit: %s, built: %s, go: go1.27.1)\n", version, commit, built)
}

// stagedCheck is how an uploaded gavel checks its own install before it replaces bin.
func stagedCheck(sudo, home, bin, install string) string {
	return sudo + home + "/.gavel/bin/gavel.new ssh install --port 2222" + install + " --restart --binary " + bin + " --check"
}

func newProvisionFixture(probe string) *provisionFixture {
	f := &provisionFixture{root: GinkgoT().TempDir(), home: GinkgoT().TempDir(), hostKey: hostKeyLine(), pubKey: hostKeyLine() + " me@laptop", stderr: &strings.Builder{}}
	Expect(os.Mkdir(filepath.Join(f.root, ".git"), 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(f.root, "go.mod"), []byte("module "+GavelModule+"\n"), 0o644)).To(Succeed())
	Expect(os.MkdirAll(filepath.Join(f.home, ".ssh"), 0o700)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(f.home, ".ssh", "id_ed25519.pub"), []byte(f.pubKey+"\n"), 0o600)).To(Succeed())
	f.runner = &fakeRunner{sshG: "user me\nhostname builder.lan\nport 22\n", replies: map[string]string{
		"uname": probe, "sha256sum": missingHash, ".new version": "gavel v1.2.3\n", "/gavel version": versionLine("v1.2.3", "unknown", "unknown"),
		"ssh authorize": authorizeJSON(true, true), "ssh authorize --check --format json": authorizeJSON(false, false),
		"ssh host-key": f.hostKey + "\n", "ssh install": installJSON(freshInstall),
	}}
	f.runner.onRun = func(name string, args []string) {
		if name == "make" {
			f.writeBuild(strings.TrimPrefix(args[3], "GOOS="), strings.TrimPrefix(args[4], "GOARCH="))
		}
	}
	f.store = &fakeStore{}
	f.handshaker = &fakeHandshaker{info: remote.RunnerInfo{Version: "v1.2.3", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}}
	f.p = &Provisioner{Runner: f.runner, Store: f.store, Handshake: f.handshaker.Handshake, HandshakeWait: 5 * time.Second, LocalHome: f.home, LocalVersion: "v1.2.3", WorkDir: f.root, BaseURL: DefaultReleaseBaseURL, HTTPClient: http.DefaultClient, Stderr: f.stderr}
	DeferCleanup(clicky.ClearGlobalTasks)
	return f
}

// writeBuild is the checkout's make build-cross output: a binary holding "bin".
func (f *provisionFixture) writeBuild(goos, goarch string) {
	Expect(os.MkdirAll(filepath.Join(f.root, ".bin"), 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(f.root, ".bin", "gavel_"+goos+"_"+goarch), []byte("bin"), 0o755)).To(Succeed())
}

func (f *provisionFixture) knownHosts() string { return filepath.Join(f.home, ".gavel", "known_hosts") }

const linuxSudoProbe = "Linux\nx86_64\n/home/me\nyes\nyes\nno\nyes\nno\nyes\n"

func sshCall(command string) []string {
	return []string{"ssh", "-o", "BatchMode=yes", "me@builder.lan", command}
}

func hashCall(bin string) string { return shellJoin([]string{"sh", "-c", runnerHashScript(bin)}) }

func uploaded(f *provisionFixture) bool {
	return slices.ContainsFunc(f.runner.calls, func(call []string) bool { return call[0] == "scp" })
}

// states maps each reported step to its state.
func states(steps []StepResult) map[string]StepState {
	out := map[string]StepState{}
	for _, step := range steps {
		out[step.Step] = step.State
	}
	return out
}

var _ = Describe("Status", func() {
	const url = "ssh://me@builder.lan:2222/acme/app"
	It("fails when no runner is configured instead of printing an empty table", func() {
		_, err := newProvisionFixture(linuxSudoProbe).p.Status(ctx(), StatusOptions{})
		Expect(err).To(MatchError(ContainSubstring("no remote runners are configured: add one with gavel remote add")))
	})
	DescribeTable("tells a refused key apart from an unreachable runner, and compares versions",
		func(info remote.RunnerInfo, handshakeErr error, want StatusRow) {
			f := newProvisionFixture(linuxSudoProbe)
			f.handshaker.info, f.handshaker.err = info, handshakeErr
			rows, err := f.p.Status(ctx(), StatusOptions{Runners: map[string]verify.RemoteRunner{"builder": {SSH: &verify.SSHRunner{URL: url, DashboardPort: 58817}}}})
			Expect(err).NotTo(HaveOccurred())
			want.DashboardPort = 58817
			Expect(rows[0].DashboardURL()).To(Equal("http://builder.lan:58817"))
			want.Name, want.Kind, want.URL = "builder", verify.RunnerSSH, url
			if handshakeErr != nil {
				want.Error = handshakeErr.Error()
			}
			Expect(rows).To(Equal(StatusReport{want}))
		},
		Entry("not authorized", remote.RunnerInfo{}, fmt.Errorf("ssh builder.lan:2222 as me: %w", remote.ErrNotAuthorized),
			StatusRow{Reachable: true, Match: MatchNotAuthorized, Hint: "Run gavel remote add builder <host> to authorize this client's key"}),
		Entry("unreachable", remote.RunnerInfo{}, errors.New("connect builder.lan:2222: connection refused"),
			StatusRow{Match: MatchUnreachable, Hint: "Check that its host is on and that this machine can reach it"}),
		Entry("protocol mismatch", remote.RunnerInfo{Version: "v1.2.3", Commit: "abc1234", Built: "2026-12-01T10:00:00Z", Protocol: job.ProtocolVersion + 1, OS: "linux", Arch: "amd64"}, nil,
			StatusRow{Reachable: true, Authorized: true, Version: "v1.2.3", Commit: "abc1234", Built: "2026-12-01T10:00:00Z", Protocol: job.ProtocolVersion + 1, Platform: "linux/amd64",
				Match: MatchProtocol, Hint: fmt.Sprintf("Run gavel remote update builder: it speaks protocol %d, this gavel %d", job.ProtocolVersion+1, job.ProtocolVersion)}),
		Entry("version mismatch", remote.RunnerInfo{Version: "v1.2.2", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}, nil,
			StatusRow{Reachable: true, Authorized: true, Version: "v1.2.2", Protocol: job.ProtocolVersion, Platform: "linux/amd64",
				Match: MatchVersion, Hint: "Run gavel remote update builder to give it this gavel's version, v1.2.3"}),
		Entry("matching version", remote.RunnerInfo{Version: "v1.2.3", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64"}, nil,
			StatusRow{Reachable: true, Authorized: true, Version: "v1.2.3", Protocol: job.ProtocolVersion, Platform: "linux/amd64", Match: MatchOK}),
	)
})
