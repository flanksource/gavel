package main

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/verify"
)

var _ = Describe("remote target add, edit and rm", func() {
	const image = "golang:1.24"
	var path string
	BeforeEach(func() {
		path = filepath.Join(os.Getenv("HOME"), verify.GavelConfigFileName)
	})
	read := func(name string) verify.RemoteTarget {
		GinkgoHelper()
		t, found, err := verify.ReadTarget(path, name)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue(), "remote target %s in %s", name, path)
		return t
	}
	add := func(opts RemoteTargetConfigOptions) error {
		opts.Yes = true
		_, err := configureTarget(context.Background(), opts, false)
		return err
	}

	It("writes a target from flags alone, without asking", func() {
		Expect(add(RemoteTargetConfigOptions{Args: []string{"linux"}, Runtime: "podman", Image: image, Volume: []string{"/cache:/cache"},
			SyncDown: []string{".gavel/", "out/**"}, EnvSet: []string{"MODE=a=b"}, Workdir: "/workspace"})).To(Succeed())
		Expect(read("linux")).To(Equal(verify.RemoteTarget{
			Docker: &verify.DockerTarget{Image: image, Binary: "podman", Volumes: []string{"/cache:/cache"}},
			Sync:   verify.RemoteTargetSync{Down: []string{".gavel/", "out/**"}},
			Env:    verify.RemoteEnv{Set: map[string]string{"MODE": "a=b"}},
		}))
	})

	It("refuses to add over an existing target unless --force replaces it", func() {
		Expect(add(RemoteTargetConfigOptions{Args: []string{"linux"}, Runtime: "docker", Image: image, Network: "host"})).To(Succeed())
		Expect(add(RemoteTargetConfigOptions{Args: []string{"linux"}, Runtime: "docker", Image: image + "-next"})).
			To(MatchError(ContainSubstring("remote target linux is already in " + path)))
		Expect(read("linux")).To(Equal(verify.RemoteTarget{Docker: &verify.DockerTarget{Image: image, Network: "host"}}))

		Expect(add(RemoteTargetConfigOptions{Args: []string{"linux"}, Runtime: "docker", Image: image + "-next", Force: true})).To(Succeed())
		Expect(read("linux")).To(Equal(verify.RemoteTarget{Docker: &verify.DockerTarget{Image: image + "-next"}}))
	})

	It("edits only the values given as flags", func() {
		Expect(add(RemoteTargetConfigOptions{Args: []string{"pods"}, Runtime: "kubernetes", Image: image, Context: "kind-dev",
			Namespace: "ci", SyncMode: "git"})).To(Succeed())
		_, err := configureTarget(context.Background(), RemoteTargetConfigOptions{Args: []string{"pods"}, Connection: "connection://k8s", Yes: true}, true)
		Expect(err).NotTo(HaveOccurred())
		Expect(read("pods")).To(Equal(verify.RemoteTarget{
			Kubernetes: &verify.KubernetesTarget{Image: image, Connection: "connection://k8s", Namespace: "ci"},
			Sync:       verify.RemoteTargetSync{Mode: verify.SyncGit},
		}))
	})

	DescribeTable("fails rather than asking without a terminal",
		func(opts RemoteTargetConfigOptions, edit bool, wantErr string) {
			opts.Yes = true
			_, err := configureTarget(context.Background(), opts, edit)
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
			Expect(path).NotTo(BeAnExistingFile())
		},
		Entry("no runtime or image", RemoteTargetConfigOptions{Args: []string{"linux"}}, false, "set --runtime and --image"),
		Entry("no name", RemoteTargetConfigOptions{Runtime: "docker", Image: image}, false, "usage: gavel remote target add <name>"),
		Entry("an invalid value", RemoteTargetConfigOptions{Args: []string{"linux"}, Runtime: "docker", Image: image, SyncMode: "scp"}, false, `sync.mode "scp"`),
		Entry("both cluster flags", RemoteTargetConfigOptions{Args: []string{"pods"}, Context: "a", Connection: "connection://b"}, false, "set one of --context and --connection"),
		Entry("editing a missing target", RemoteTargetConfigOptions{Args: []string{"linux"}, Image: image}, true, "no remote target linux in "),
	)

	It("removes a target from the config", func() {
		Expect(add(RemoteTargetConfigOptions{Args: []string{"linux"}, Runtime: "docker", Image: image})).To(Succeed())
		_, err := runRemoteTargetRemove(context.Background(), RemoteTargetRemoveOptions{Args: []string{"linux"}})
		Expect(err).NotTo(HaveOccurred())
		_, found, err := verify.ReadTarget(path, "linux")
		Expect([]any{found, err}).To(Equal([]any{false, nil}))
	})
})
