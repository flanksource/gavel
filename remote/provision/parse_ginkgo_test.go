package provision

import (
	"crypto/rand"
	"crypto/rsa"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
)

var _ = Describe("ParseTarget", func() {
	DescribeTable("parses [user@]host[:port]",
		func(raw string, want Target) {
			Expect(ParseTarget(raw)).To(Equal(want))
		},
		Entry("host only", "builder.lan", Target{Host: "builder.lan"}),
		Entry("user and port", "me@builder.lan:2200", Target{User: "me", Host: "builder.lan", Port: 2200}),
		Entry("bracketed IPv6 with port", "me@[::1]:22", Target{User: "me", Host: "::1", Port: 22}),
	)
	DescribeTable("rejects malformed targets",
		func(raw string) {
			_, err := ParseTarget(raw)
			Expect(err).To(HaveOccurred())
		},
		Entry("empty user", "@builder.lan"),
		Entry("empty host", "me@"),
		Entry("non-numeric port", "builder.lan:ssh"),
		Entry("option injection", "-oProxyCommand=x"),
	)
})

var _ = Describe("probe output", func() {
	DescribeTable("maps uname -m to GOARCH",
		func(uname, want string) {
			Expect(MapArch(uname)).To(Equal(want))
		},
		Entry("x86_64", "x86_64", "amd64"),
		Entry("amd64", "amd64", "amd64"),
		Entry("aarch64", "aarch64", "arm64"),
		Entry("arm64", "arm64", "arm64"),
	)
	It("rejects an unsupported architecture", func() {
		_, err := MapArch("riscv64")
		Expect(err).To(MatchError(ContainSubstring(`"riscv64"`)))
	})
	It("parses the probe script's lines", func() {
		Expect(ParseProbe("Linux\naarch64\n/home/me\nyes\nyes\nno\nno\nno\nyes\n")).To(Equal(Platform{
			OS: "linux", Arch: "arm64", Home: "/home/me", HasGit: true, HasSystemd: true, HasTar: true,
		}))
	})
	It("fails an ssh host without git, which gavel ssh serve needs", func() {
		runner := &fakeRunner{replies: map[string]string{"uname": "Darwin\narm64\n/Users/me\nno\nno\nyes\nyes\nyes\nyes\n"}}
		_, err := probeSSHHost(ctx(), SSH{Runner: runner, Target: Target{Host: "builder.lan"}})
		Expect(err).To(MatchError(ContainSubstring("probe builder.lan: git is not installed")))
	})
})

var _ = Describe("GavelCheckout", func() {
	checkout := func(module string) string {
		root := GinkgoT().TempDir()
		Expect(os.Mkdir(filepath.Join(root, ".git"), 0o755)).To(Succeed())
		if module != "" {
			Expect(os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+module+"\n\ngo 1.22\n"), 0o644)).To(Succeed())
		}
		Expect(os.MkdirAll(filepath.Join(root, "sub", "dir"), 0o755)).To(Succeed())
		return root
	}
	It("returns the git root of a gavel checkout from a subdirectory", func() {
		root := checkout(GavelModule)
		Expect(GavelCheckout(filepath.Join(root, "sub", "dir"))).To(Equal(root))
	})
	It("ignores a checkout of another module", func() {
		Expect(GavelCheckout(checkout("example.com/acme/app"))).To(BeEmpty())
	})
	It("ignores a git root without go.mod", func() {
		Expect(GavelCheckout(checkout(""))).To(BeEmpty())
	})
})

var _ = Describe("RepoFromOrigin", func() {
	DescribeTable("derives <owner>/<repo>",
		func(origin, want string) {
			Expect(RepoFromOrigin(origin)).To(Equal(want))
		},
		Entry("https", "https://github.com/acme/app.git", "acme/app"),
		Entry("scp-style", "git@example.com:acme/app.git", "acme/app"),
		Entry("ssh url with a group path", "ssh://git@example.com:2222/group/acme/app", "acme/app"),
	)
	It("fails on an empty origin", func() {
		_, err := RepoFromOrigin("")
		Expect(err).To(HaveOccurred())
	})
	It("falls back to the directory name outside a git checkout", func() {
		dir := filepath.Join(GinkgoT().TempDir(), "widgets")
		Expect(os.Mkdir(dir, 0o755)).To(Succeed())
		Expect(DefaultRepo(ctx(), &fakeRunner{}, dir)).To(Equal("widgets"))
	})
})

func rsaKeyLine(bits int, comment string) string {
	private, err := rsa.GenerateKey(rand.Reader, bits)
	Expect(err).NotTo(HaveOccurred())
	key, err := ssh.NewPublicKey(&private.PublicKey)
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))) + " " + comment
}

var _ = Describe("FindClientKey", func() {
	It("saves a relative --identity as an absolute path, so the runner config works from any directory", func() {
		dir := GinkgoT().TempDir()
		key := filepath.Join(dir, "client_key")
		line := hostKeyLine() + " smoke"
		Expect(os.WriteFile(key+".pub", []byte(line+"\n"), 0o600)).To(Succeed())
		wd, err := os.Getwd()
		Expect(err).NotTo(HaveOccurred())
		relative, err := filepath.Rel(wd, key)
		Expect(err).NotTo(HaveOccurred())

		Expect(FindClientKey(ctx(), &fakeRunner{}, dir, relative)).To(Equal(ClientKey{PublicKey: line, Identity: key}))
	})

	It("rejects an --identity the runner would refuse, before any ssh call", func() {
		dir := GinkgoT().TempDir()
		key := filepath.Join(dir, "id_rsa")
		Expect(os.WriteFile(key+".pub", []byte(rsaKeyLine(2048, "old@laptop")+"\n"), 0o600)).To(Succeed())

		_, err := FindClientKey(ctx(), &fakeRunner{}, dir, key)
		Expect(err).To(MatchError(ContainSubstring("--identity " + key + ".pub: unsupported SSH key: ssh-rsa keys must be at least 3072 bits, this one is 2048")))
		Expect(err).To(MatchError(ContainSubstring("ssh-keygen -t ed25519")))
	})

	It("skips ssh-agent keys the runner would refuse and picks the first acceptable one", func() {
		weak, good := rsaKeyLine(2048, "/Users/me/.ssh/id_rsa"), hostKeyLine()+" me@laptop"
		runner := &fakeRunner{replies: map[string]string{"-L": weak + "\n" + good + "\n"}}

		Expect(FindClientKey(ctx(), runner, GinkgoT().TempDir(), "")).To(Equal(ClientKey{PublicKey: good}))
	})

	It("fails with every refused ssh-agent key and the fix when none is acceptable", func() {
		weak := rsaKeyLine(2048, "/Users/me/.ssh/id_rsa")
		runner := &fakeRunner{replies: map[string]string{"-L": weak + "\n"}}

		_, err := FindClientKey(ctx(), runner, GinkgoT().TempDir(), "")
		Expect(err).To(MatchError(ErrNoClientKey))
		Expect(err.Error()).To(ContainSubstring("/Users/me/.ssh/id_rsa: unsupported SSH key: ssh-rsa keys must be at least 3072 bits, this one is 2048"))
		Expect(err.Error()).To(ContainSubstring("ssh-keygen -t ed25519"))
		Expect(err.Error()).To(ContainSubstring("--identity"))
	})
})
