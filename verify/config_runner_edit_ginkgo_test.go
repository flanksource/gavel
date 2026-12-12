package verify

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const commentedHomeConfig = `# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      url: ssh://old.lan:2222/acme/api
      identity: ~/.ssh/old
    # the other box
    other:
      url: ssh://other.lan:2222/acme/api
  rules:
    - runner: other
      frameworks: [go]
# trailing comment
`

var _ = Describe("home runner config edits", func() {
	var home, path string
	newBuilder := RemoteRunner{URL: "ssh://new.lan:2299/acme/api", Identity: "~/.ssh/id_ed25519", KnownHosts: "~/.gavel/known_hosts"}

	BeforeEach(func() {
		home = GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		path = filepath.Join(home, GavelConfigFileName)
	})

	write := func(content string) { Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed()) }
	read := func() string {
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}

	It("replaces an existing runner, keeping every comment and unrelated key byte-for-byte", func() {
		write(commentedHomeConfig)
		Expect(UpsertHomeRunner("builder", newBuilder)).To(Succeed())
		Expect(read()).To(Equal(`# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      url: ssh://new.lan:2299/acme/api
      identity: ~/.ssh/id_ed25519
      knownHosts: ~/.gavel/known_hosts
    # the other box
    other:
      url: ssh://other.lan:2222/acme/api
  rules:
    - runner: other
      frameworks: [go]
# trailing comment
`))
		info, err := os.Stat(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))
	})

	It("adds a new runner after the existing ones", func() {
		write(commentedHomeConfig)
		Expect(UpsertHomeRunner("fresh", RemoteRunner{URL: "ssh://fresh.lan:2222/api"})).To(Succeed())
		Expect(read()).To(Equal(`# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      url: ssh://old.lan:2222/acme/api
      identity: ~/.ssh/old
    # the other box
    other:
      url: ssh://other.lan:2222/acme/api
    fresh:
      url: ssh://fresh.lan:2222/api
  rules:
    - runner: other
      frameworks: [go]
# trailing comment
`))
	})

	It("appends a remote section to a config without one and creates a missing file", func() {
		write("# mine\nssh:\n  cmd: make check\n")
		Expect(UpsertHomeRunner("builder", newBuilder)).To(Succeed())
		Expect(read()).To(Equal("# mine\nssh:\n  cmd: make check\nremote:\n  runners:\n    builder:\n      url: ssh://new.lan:2299/acme/api\n      identity: ~/.ssh/id_ed25519\n      knownHosts: ~/.gavel/known_hosts\n"))

		Expect(os.Remove(path)).To(Succeed())
		Expect(UpsertHomeRunner("builder", RemoteRunner{URL: "ssh://new.lan/api"})).To(Succeed())
		Expect(read()).To(Equal("remote:\n  runners:\n    builder:\n      url: ssh://new.lan/api\n"))
	})

	It("removes a runner, keeping the comments around it", func() {
		write(commentedHomeConfig)
		Expect(RemoveHomeRunner("other")).To(Succeed())
		Expect(read()).To(Equal(`# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      url: ssh://old.lan:2222/acme/api
      identity: ~/.ssh/old
    # the other box
  rules:
    - runner: other
      frameworks: [go]
# trailing comment
`))
	})

	It("drops the emptied remote section when the last runner is removed", func() {
		write("# mine\nremote:\n  runners:\n    builder:\n      url: ssh://old.lan/api\nssh:\n  cmd: make check\n")
		Expect(RemoveHomeRunner("builder")).To(Succeed())
		Expect(read()).To(Equal("# mine\nssh:\n  cmd: make check\n"))
		_, err := LoadSingleGavelConfig(path)
		Expect(err).NotTo(HaveOccurred())
	})

	It("fails on a runner that is not configured", func() {
		write(commentedHomeConfig)
		Expect(RemoveHomeRunner("missing")).To(MatchError(ContainSubstring("remote.runners.missing is not set")))
	})

	It("rejects an edit whose result does not validate, leaving the file untouched", func() {
		invalid := "storage: [not, an, object]\n"
		write(invalid)
		Expect(UpsertHomeRunner("builder", newBuilder)).To(HaveOccurred())
		Expect(read()).To(Equal(invalid))
	})

	It("reads one runner from ~/.gavel.yaml alone, reporting a missing runner or file as absent", func() {
		type lookup struct {
			Runner RemoteRunner
			Found  bool
		}
		read := func(name string) lookup {
			runner, found, err := HomeRunner(name)
			Expect(err).NotTo(HaveOccurred())
			return lookup{runner, found}
		}
		Expect(read("builder")).To(Equal(lookup{}))
		write(commentedHomeConfig)
		Expect([]lookup{read("builder"), read("missing")}).To(Equal([]lookup{
			{Runner: RemoteRunner{URL: "ssh://old.lan:2222/acme/api", Identity: "~/.ssh/old"}, Found: true}, {},
		}))
	})

	It("rejects a runner with an invalid url", func() {
		write(commentedHomeConfig)
		Expect(UpsertHomeRunner("builder", RemoteRunner{URL: "http://old.lan/api"})).To(MatchError(ContainSubstring("scheme must be ssh")))
		Expect(read()).To(Equal(commentedHomeConfig))
	})

	It("refuses to splice into a flow-style remote section", func() {
		write("remote: {runners: {}}\n")
		Expect(UpsertHomeRunner("builder", newBuilder)).To(MatchError(ContainSubstring("flow style")))
	})
})
