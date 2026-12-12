package verify

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const commentedRunnerConfig = `# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      ssh:
        url: ssh://old.lan:2222/acme/api
        identity: ~/.ssh/old
    # the docker box
    linux:
      docker:
        image: golang:1.24 # pinned
  rules:
    - runner: linux
      frameworks: [go]
# trailing comment
`

var _ = Describe("runner config edits", func() {
	var path string
	newBuilder := RemoteRunner{SSH: &SSHRunner{URL: "ssh://new.lan:2299/acme/api", Identity: "~/.ssh/id_ed25519", KnownHosts: "~/.gavel/known_hosts"}}
	pod := RemoteRunner{Kubernetes: &KubernetesRunner{Image: "ghcr.io/acme/runner:1", Namespace: "ci", Context: "kind-dev"}}

	BeforeEach(func() {
		path = filepath.Join(GinkgoT().TempDir(), GavelConfigFileName)
	})

	write := func(content string) { Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed()) }
	read := func() string {
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}

	It("replaces an existing runner, keeping every comment and unrelated key byte-for-byte", func() {
		write(commentedRunnerConfig)
		Expect(UpsertRunner(path, "builder", newBuilder)).To(Succeed())
		Expect(read()).To(Equal(`# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      ssh:
        url: ssh://new.lan:2299/acme/api
        identity: ~/.ssh/id_ed25519
        knownHosts: ~/.gavel/known_hosts
    # the docker box
    linux:
      docker:
        image: golang:1.24 # pinned
  rules:
    - runner: linux
      frameworks: [go]
# trailing comment
`))
		info, err := os.Stat(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))
	})

	It("rewrites a runner with a shipped top-level url into the new shape", func() {
		write("remote:\n  runners:\n    builder:\n      url: ssh://old.lan/api # legacy\n      identity: ~/.ssh/old\n")
		Expect(UpsertRunner(path, "builder", newBuilder)).To(Succeed())
		Expect(read()).To(Equal("remote:\n  runners:\n    builder:\n      ssh:\n        url: ssh://new.lan:2299/acme/api\n        identity: ~/.ssh/id_ed25519\n        knownHosts: ~/.gavel/known_hosts\n"))
	})

	It("adds a new runner after the existing ones", func() {
		write(commentedRunnerConfig)
		Expect(UpsertRunner(path, "pod", pod)).To(Succeed())
		Expect(read()).To(Equal(`# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      ssh:
        url: ssh://old.lan:2222/acme/api
        identity: ~/.ssh/old
    # the docker box
    linux:
      docker:
        image: golang:1.24 # pinned
    pod:
      kubernetes:
        context: kind-dev
        namespace: ci
        image: ghcr.io/acme/runner:1
  rules:
    - runner: linux
      frameworks: [go]
# trailing comment
`))
	})

	It("appends a remote section to a config without one and creates a missing file", func() {
		write("# mine\nssh:\n  cmd: make check\n")
		Expect(UpsertRunner(path, "builder", newBuilder)).To(Succeed())
		Expect(read()).To(Equal("# mine\nssh:\n  cmd: make check\nremote:\n  runners:\n    builder:\n      ssh:\n        url: ssh://new.lan:2299/acme/api\n        identity: ~/.ssh/id_ed25519\n        knownHosts: ~/.gavel/known_hosts\n"))

		Expect(os.Remove(path)).To(Succeed())
		Expect(UpsertRunner(path, "hosted", RemoteRunner{HTTPS: &HTTPSRunner{URL: "https://ci.example/api.git"}})).To(Succeed())
		Expect(read()).To(Equal("remote:\n  runners:\n    hosted:\n      https:\n        url: https://ci.example/api.git\n"))
	})

	It("removes a runner, keeping the comments around it", func() {
		write(commentedRunnerConfig)
		Expect(RemoveRunner(path, "linux")).To(Succeed())
		Expect(read()).To(Equal(`# home gavel config
ssh:
  cmd: make check # keep this inline comment

remote:
  # runners I offload to
  runners:
    # the old builder
    builder:
      ssh:
        url: ssh://old.lan:2222/acme/api
        identity: ~/.ssh/old
    # the docker box
  rules:
    - runner: linux
      frameworks: [go]
# trailing comment
`))
		Expect(RemoveRunner(path, "linux")).To(MatchError(ContainSubstring("remote.runners.linux is not set")))
	})

	It("drops the emptied remote section when the last runner is removed", func() {
		write("# mine\nremote:\n  runners:\n    builder:\n      ssh: {url: ssh://old.lan/api}\nssh:\n  cmd: make check\n")
		Expect(RemoveRunner(path, "builder")).To(Succeed())
		Expect(read()).To(Equal("# mine\nssh:\n  cmd: make check\n"))
		_, err := LoadSingleGavelConfig(path)
		Expect(err).NotTo(HaveOccurred())
	})

	It("rejects an edit whose result does not validate, leaving the file untouched", func() {
		invalid := "storage: [not, an, object]\n"
		write(invalid)
		Expect(UpsertRunner(path, "builder", newBuilder)).To(HaveOccurred())
		Expect(read()).To(Equal(invalid))
	})

	It("reads one runner from that file alone, reporting a missing runner or file as absent", func() {
		type lookup struct {
			Runner RemoteRunner
			Found  bool
		}
		lookupRunner := func(name string) lookup {
			runner, found, err := ReadRunner(path, name)
			Expect(err).NotTo(HaveOccurred())
			return lookup{runner, found}
		}
		Expect(lookupRunner("builder")).To(Equal(lookup{}))
		write(commentedRunnerConfig)
		Expect([]lookup{lookupRunner("builder"), lookupRunner("missing")}).To(Equal([]lookup{
			{Runner: RemoteRunner{SSH: &SSHRunner{URL: "ssh://old.lan:2222/acme/api", Identity: "~/.ssh/old"}}, Found: true}, {},
		}))
	})

	It("refuses an invalid runner or name, leaving the file untouched", func() {
		write(commentedRunnerConfig)
		Expect(UpsertRunner(path, "builder", RemoteRunner{SSH: &SSHRunner{URL: "http://old.lan/api"}})).To(MatchError(ContainSubstring("scheme must be ssh")))
		Expect(UpsertRunner(path, "pod", RemoteRunner{Kubernetes: &KubernetesRunner{Image: "x", Context: "a", Connection: "connection://b"}})).
			To(MatchError(ContainSubstring("context and connection")))
		Expect(UpsertRunner(path, "Bad_Name", pod)).To(MatchError(ContainSubstring(`"Bad_Name"`)))
		Expect(read()).To(Equal(commentedRunnerConfig))
	})

	It("refuses to splice into a flow-style remote section", func() {
		write("remote: {runners: {}}\n")
		Expect(UpsertRunner(path, "builder", newBuilder)).To(MatchError(ContainSubstring("flow style")))
	})

	It("renders the YAML a runner is written as", func() {
		Expect(RunnerYAML("pod", pod)).To(Equal("remote:\n  runners:\n    pod:\n      kubernetes:\n        context: kind-dev\n        namespace: ci\n        image: ghcr.io/acme/runner:1\n"))
	})
})
