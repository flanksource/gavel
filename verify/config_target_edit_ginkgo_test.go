package verify

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const commentedProjectConfig = `# project config
remote:
  # offload rules stay put
  rules:
    - runner: builder
      frameworks: [go]
  targets:
    # the docker box
    linux:
      docker:
        image: golang:1.24 # pinned
# trailing comment
`

var _ = Describe("target config edits", func() {
	var path string
	pod := RemoteTarget{Kubernetes: &KubernetesTarget{Image: "ghcr.io/acme/runner:1", Namespace: "ci", Context: "kind-dev"}}

	BeforeEach(func() {
		path = filepath.Join(GinkgoT().TempDir(), GavelConfigFileName)
		Expect(os.WriteFile(path, []byte(commentedProjectConfig), 0o644)).To(Succeed())
	})
	read := func() string {
		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}

	It("adds a target after the existing ones, keeping every comment byte-for-byte", func() {
		Expect(UpsertTarget(path, "pod", pod)).To(Succeed())
		Expect(read()).To(Equal(`# project config
remote:
  # offload rules stay put
  rules:
    - runner: builder
      frameworks: [go]
  targets:
    # the docker box
    linux:
      docker:
        image: golang:1.24 # pinned
    pod:
      kubernetes:
        context: kind-dev
        namespace: ci
        image: ghcr.io/acme/runner:1
# trailing comment
`))
	})

	It("replaces a target and reads it back from that file alone", func() {
		replaced := RemoteTarget{Docker: &DockerTarget{Image: "golang:1.25", Binary: "podman"}, Sync: RemoteTargetSync{Down: []string{"out/**"}}}
		Expect(UpsertTarget(path, "linux", replaced)).To(Succeed())
		got, found, err := ReadTarget(path, "linux")
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{got, found}).To(Equal([]any{replaced, true}))
	})

	It("removes a target, dropping the emptied targets key but keeping the rules", func() {
		Expect(RemoveTarget(path, "linux")).To(Succeed())
		Expect(read()).To(Equal(`# project config
remote:
  # offload rules stay put
  rules:
    - runner: builder
      frameworks: [go]
# trailing comment
`))
		Expect(RemoveTarget(path, "linux")).To(MatchError(ContainSubstring("remote.targets.linux is not set")))
	})

	It("refuses an invalid target, leaving the file untouched", func() {
		Expect(UpsertTarget(path, "pod", RemoteTarget{Kubernetes: &KubernetesTarget{Image: "x", Context: "a", Connection: "connection://b"}})).
			To(MatchError(ContainSubstring("context and connection")))
		Expect(UpsertTarget(path, "Bad_Name", pod)).To(MatchError(ContainSubstring(`"Bad_Name"`)))
		Expect(read()).To(Equal(commentedProjectConfig))
	})

	It("renders the YAML a target is written as", func() {
		Expect(TargetYAML("pod", pod)).To(Equal("remote:\n  targets:\n    pod:\n      kubernetes:\n        context: kind-dev\n        namespace: ci\n        image: ghcr.io/acme/runner:1\n"))
	})
})
