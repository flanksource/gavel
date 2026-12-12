package verify

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote targets", func() {
	const image = "ghcr.io/acme/runner:1"

	It("replaces targets per name across layers", func() {
		home, err := parseGavelConfig("home/.gavel.yaml", []byte(`remote:
  targets:
    linux:
      docker: {image: home/runner:1, network: host}
      sync: {mode: rsync, exclude: [node_modules/]}
    pod:
      kubernetes: {namespace: ci, image: home/runner:1}
`))
		Expect(err).NotTo(HaveOccurred())
		repo, err := parseGavelConfig("repo/.gavel.yaml", []byte(`remote:
  targets:
    linux:
      docker: {image: repo/runner:2}
      workdir: /work
`))
		Expect(err).NotTo(HaveOccurred())

		Expect(MergeGavelConfig(home, repo).Remote.Targets).To(Equal(map[string]RemoteTarget{
			"linux": {Docker: &DockerTarget{Image: "repo/runner:2"}, WorkDir: "/work"},
			"pod":   {Kubernetes: &KubernetesTarget{Namespace: "ci", Image: "home/runner:1"}},
		}))
	})

	It("defaults the work dir, sync mode and down paths", func() {
		target := RemoteTarget{Docker: &DockerTarget{Image: image}}
		Expect([]any{target.Root(), target.SourceDir(), target.SyncMode(), target.DownPaths()}).
			To(Equal([]any{"/workspace", "/workspace/src", SyncAuto, []string{".gavel/"}}))
	})

	It("pulls nothing back when sync.down is an explicit empty list in YAML", func() {
		cfg, err := parseGavelConfig("repo/.gavel.yaml", []byte(`remote:
  targets:
    linux:
      docker: {image: runner}
      sync: {down: []}
`))
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.Remote.Targets["linux"].DownPaths()).To(BeEmpty())
	})

	DescribeTable("accepts a valid target", func(target RemoteTarget) {
		Expect(target.Validate()).To(Succeed())
	},
		Entry("docker", RemoteTarget{Docker: &DockerTarget{Image: image, Binary: "podman"}, Sync: RemoteTargetSync{Mode: SyncGit}}),
		Entry("kubernetes", RemoteTarget{Kubernetes: &KubernetesTarget{Image: image, Connection: "connection://k8s-dev"}, WorkDir: "/w"}),
		Entry("kubernetes on a kubeconfig context", RemoteTarget{Kubernetes: &KubernetesTarget{Image: image, Context: "kind-dev"}}),
		Entry("doublestar glob down paths", RemoteTarget{Docker: &DockerTarget{Image: image}, Sync: RemoteTargetSync{Down: []string{"out/**", "*.xml", "reports/**/junit-*.xml", ".gavel/"}}}),
	)

	DescribeTable("rejects an invalid target", func(target RemoteTarget, wantErr string) {
		Expect(target.Validate()).To(MatchError(ContainSubstring(wantErr)))
	},
		Entry("neither runtime", RemoteTarget{}, "exactly one of docker or kubernetes"),
		Entry("both runtimes", RemoteTarget{Docker: &DockerTarget{Image: image}, Kubernetes: &KubernetesTarget{Image: image}}, "exactly one of docker or kubernetes"),
		Entry("docker without image", RemoteTarget{Docker: &DockerTarget{}}, "docker.image is required"),
		Entry("kubernetes without image", RemoteTarget{Kubernetes: &KubernetesTarget{}}, "kubernetes.image is required"),
		Entry("unknown container binary", RemoteTarget{Docker: &DockerTarget{Image: image, Binary: "nerdctl"}}, `docker.binary "nerdctl"`),
		Entry("unknown sync mode", RemoteTarget{Docker: &DockerTarget{Image: image}, Sync: RemoteTargetSync{Mode: "scp"}}, `sync.mode "scp"`),
		Entry("relative work dir", RemoteTarget{Docker: &DockerTarget{Image: image}, WorkDir: "work"}, "workdir"),
		Entry("down path escaping the source", RemoteTarget{Docker: &DockerTarget{Image: image}, Sync: RemoteTargetSync{Down: []string{"../etc"}}}, `sync.down "../etc"`),
		Entry("glob down path escaping the source", RemoteTarget{Docker: &DockerTarget{Image: image}, Sync: RemoteTargetSync{Down: []string{"out/**/../../.."}}}, "inside the source directory"),
		Entry("malformed glob down path", RemoteTarget{Docker: &DockerTarget{Image: image}, Sync: RemoteTargetSync{Down: []string{"out/[a-"}}}, "not a valid glob"),
		Entry("kubernetes context and connection", RemoteTarget{Kubernetes: &KubernetesTarget{Image: image, Context: "a", Connection: "connection://b"}}, "one of context and connection"),
		Entry("absolute down path", RemoteTarget{Docker: &DockerTarget{Image: image}, Sync: RemoteTargetSync{Down: []string{"/etc"}}}, `sync.down "/etc"`),
		Entry("reserved env", RemoteTarget{Docker: &DockerTarget{Image: image}, Env: RemoteEnv{Set: map[string]string{"PATH": "/x"}}}, `"PATH" is reserved`),
	)
})
