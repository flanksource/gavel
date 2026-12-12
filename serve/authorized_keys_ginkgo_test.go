// Tests the local runner's key allowlist, `ssh authorize`/`ssh host-key` and
// the gavel-version handshake against a real in-process server.
package serve

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func newPublicKey() gossh.PublicKey {
	public, _, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	key, err := gossh.NewPublicKey(public)
	Expect(err).NotTo(HaveOccurred())
	return key
}

func authorizedLine(key gossh.PublicKey) string {
	return strings.TrimSpace(string(gossh.MarshalAuthorizedKey(key)))
}

var _ = Describe("local runner key authorization", func() {
	It("accepts a listed key and rejects an unlisted one as not authorized", func() {
		allowed, rejected := newRunFixture(), newRunFixture()
		allowed.serve(Options{RepoDir: GinkgoT().TempDir()})

		_, err := remote.Handshake(context.Background(), allowed.runner())
		Expect(err).NotTo(HaveOccurred())

		other := allowed.runner()
		other.SSH.Identity = rejected.keyPath
		_, err = remote.Handshake(context.Background(), other)
		Expect(err).To(MatchError(remote.ErrNotAuthorized))
		Expect(err.Error()).To(SatisfyAll(ContainSubstring("not authorized"), ContainSubstring("gavel remote add"), ContainSubstring("gavel ssh authorize")))
	})

	It("accepts a key authorized while the server runs, without a restart", func() {
		f, late := newRunFixture(), newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir()})
		runner := f.runner()
		runner.SSH.Identity = late.keyPath
		_, err := remote.Handshake(context.Background(), runner)
		Expect(err).To(MatchError(remote.ErrNotAuthorized))

		added, err := AuthorizeKey(f.authorizedKeys, late.signer.PublicKey(), "laptop", time.Now())
		Expect([]any{added, err}).To(Equal([]any{true, nil}))

		_, err = remote.Handshake(context.Background(), runner)
		Expect(err).NotTo(HaveOccurred())
	})

	It("skips a bad line, naming its line number, and keeps the valid keys", func() {
		first, second := newPublicKey(), newPublicKey()
		path := filepath.Join(GinkgoT().TempDir(), "authorized_keys")
		content := strings.Join([]string{authorizedLine(first), "", "# a comment", "not-a-key", authorizedLine(second)}, "\n")
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())

		keys, problems, err := readAuthorizedKeys(path)

		Expect(err).NotTo(HaveOccurred())
		Expect(keys).To(HaveLen(2))
		Expect(keys[0].Marshal()).To(Equal(first.Marshal()))
		Expect(keys[1].Marshal()).To(Equal(second.Marshal()))
		Expect(problems).To(HaveLen(1))
		Expect(problems[0].Error()).To(HavePrefix(path + ":4: "))
	})

	DescribeTable("refuses to start a local server without a key policy",
		func(opts Options, want []string) {
			opts.RepoDir, opts.HostKeyPath, opts.Version = GinkgoT().TempDir(), filepath.Join(GinkgoT().TempDir(), "ssh_host_key"), testVersion
			_, err := NewServer(opts)
			Expect(err).To(HaveOccurred())
			for _, part := range want {
				Expect(err.Error()).To(ContainSubstring(part))
			}
		},
		Entry("neither flag", Options{}, []string{"--authorized-keys", "--insecure-accept-any-key", "gavel ssh authorize"}),
		Entry("a missing authorized keys file", Options{AuthorizedKeys: "/nonexistent/authorized_keys"}, []string{"/nonexistent/authorized_keys", "gavel ssh authorize"}),
	)
})

var _ = Describe("AuthorizeKey", func() {
	It("appends a key once, whatever its comment, to a 0600 file in a 0700 directory", func() {
		dataDir := filepath.Join(GinkgoT().TempDir(), "data")
		path := filepath.Join(dataDir, "authorized_keys")
		key := newPublicKey()
		at := time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC)

		first, err := AuthorizeKey(path, key, "me@laptop", at)
		Expect(err).NotTo(HaveOccurred())
		second, err := AuthorizeKey(path, key, "other-comment", at.Add(time.Hour))
		Expect(err).NotTo(HaveOccurred())

		Expect([]bool{first, second}).To(Equal([]bool{true, false}))
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal(authorizedLine(key) + " gavel remote add me@laptop 2026-12-02T10:30:00Z\n"))
		info, err := os.Stat(path)
		Expect(err).NotTo(HaveOccurred())
		dirInfo, err := os.Stat(dataDir)
		Expect(err).NotTo(HaveOccurred())
		Expect([]os.FileMode{info.Mode().Perm(), dirInfo.Mode().Perm()}).To(Equal([]os.FileMode{0o600, 0o700}))
	})

	It("rejects input that is not exactly one strong public key", func() {
		key := authorizedLine(newPublicKey())
		_, _, err := ParseAuthorizeInput([]byte(key + "\n" + key + "\n"))
		Expect(err).To(MatchError(ContainSubstring("exactly one")))
		_, _, err = ParseAuthorizeInput([]byte("ssh-dss AAAA"))
		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("gavel-version handshake", func() {
	It("replies with the runner's version, commit, build date, protocol and platform", func() {
		f := newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), Version: "v9.9.9", Commit: "abc1234", Built: "2026-12-01T10:00:00Z"})

		info, err := remote.Handshake(context.Background(), f.runner())

		Expect(err).NotTo(HaveOccurred())
		Expect(info).To(Equal(remote.RunnerInfo{Version: "v9.9.9", Commit: "abc1234", Built: "2026-12-01T10:00:00Z", Protocol: job.ProtocolVersion, OS: runtime.GOOS, Arch: runtime.GOARCH}))
	})

	It("serves the host key HostPublicKey prints, generating it when missing", func() {
		f := newRunFixture()
		hostKeyPath := filepath.Join(GinkgoT().TempDir(), "data", "ssh_host_key")

		line, err := HostPublicKey(hostKeyPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(hostKeyPath).To(BeAnExistingFile())
		key, _, _, _, err := gossh.ParseAuthorizedKey([]byte(line))
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(f.knownHosts, []byte(knownhosts.Line([]string{knownhosts.Normalize(f.addr)}, key)+"\n"), 0o600)).To(Succeed())
		f.serve(Options{RepoDir: GinkgoT().TempDir(), HostKeyPath: hostKeyPath})

		_, err = remote.Handshake(context.Background(), f.runner())
		Expect(err).NotTo(HaveOccurred(), "the served host key matches the printed one")
	})
})
