package target

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/remotecommand"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("drivers", func() {
	const image = "ghcr.io/acme/runner:1"

	It("starts a docker target labelled with its name and spec, sleeping in place of the entrypoint", func() {
		Expect(dockerRunArgs("linux", verify.DockerTarget{Image: image, Network: "bridge", Volumes: []string{"/cache:/cache"}}, "0123abcd")).To(Equal([]string{
			"run", "-d", "--name", "gavel-target-linux", "--label", "gavel.dev/target=linux", "--label", "gavel.dev/spec=0123abcd",
			"--network", "bridge", "-v", "/cache:/cache", "--entrypoint", "sleep", image, "infinity",
		}))
	})

	DescribeTable("execs in a docker target with stdin, a work dir and env from a file",
		func(req targetapi.ExecRequest, envFile string, want []string) {
			Expect(dockerExecArgs("gavel-target-linux", req, envFile)).To(Equal(want))
		},
		Entry("piped", targetapi.ExecRequest{Argv: []string{"go", "test"}, Dir: "/workspace/src", Env: map[string]string{"TOKEN": "s3cret"}}, "/tmp/gavel-target-env-1",
			[]string{"exec", "-i", "-w", "/workspace/src", "--env-file", "/tmp/gavel-target-env-1", "gavel-target-linux", "go", "test"}),
		Entry("on a terminal", targetapi.ExecRequest{Argv: []string{"bash", "-i"}, TTY: true}, "",
			[]string{"exec", "-i", "-t", "gavel-target-linux", "bash", "-i"}),
	)

	It("runs a pod exec on a terminal without a separate stderr, fed the local terminal's sizes", func() {
		sizes := make(chan targetapi.TerminalSize, 1)
		sizes <- targetapi.TerminalSize{Width: 120, Height: 40}
		req := targetapi.ExecRequest{Argv: []string{"bash", "-i"}, TTY: true, Resize: sizes, Stdin: strings.NewReader(""), Stdout: GinkgoWriter, Stderr: GinkgoWriter}
		options := streamOptions(req)
		Expect([]any{podExecOptions(req), options.Stderr, options.TerminalSizeQueue.Next()}).To(Equal([]any{
			&corev1.PodExecOptions{Container: "gavel", Command: []string{"bash", "-i"}, TTY: true, Stdin: true, Stdout: true},
			nil, &remotecommand.TerminalSize{Width: 120, Height: 40},
		}))
	})

	It("hashes only the runtime spec, so sync and env changes keep a running target", func() {
		base := verify.RemoteTarget{Docker: &verify.DockerTarget{Image: image}}
		hash := func(t verify.RemoteTarget) string {
			h, err := SpecHash(t)
			Expect(err).NotTo(HaveOccurred())
			return h
		}
		synced := base
		synced.Sync = verify.RemoteTargetSync{Mode: verify.SyncGit}
		retagged := verify.RemoteTarget{Docker: &verify.DockerTarget{Image: image + "-next"}}
		Expect([]bool{hash(base) == hash(synced), hash(base) == hash(retagged), len(hash(base)) == 16}).To(Equal([]bool{true, false, true}))
	})

	It("refuses a target name that cannot name a container or pod", func() {
		_, err := Open(context.Background(), "Linux_1", verify.RemoteTarget{Docker: &verify.DockerTarget{Image: image}}, Options{})
		Expect(err).To(MatchError(ContainSubstring(`remote target "Linux_1"`)))
	})

	It("builds a bare sleeping pod with labels, resources, service account and node selector", func() {
		pod, err := targetPod("linux", "ci", "0123abcd", verify.KubernetesTarget{Image: image, ServiceAccount: "runner",
			Resources: verify.TargetResources{CPU: "2", Memory: "4Gi"}, NodeSelector: map[string]string{"pool": "ci"}})
		Expect(err).NotTo(HaveOccurred())
		resources := corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("2"), corev1.ResourceMemory: resource.MustParse("4Gi")}
		Expect(pod).To(Equal(&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "gavel-target-linux", Namespace: "ci",
				Labels: map[string]string{"gavel.dev/target": "linux", "gavel.dev/spec": "0123abcd"}},
			Spec: corev1.PodSpec{RestartPolicy: corev1.RestartPolicyNever, ServiceAccountName: "runner", NodeSelector: map[string]string{"pool": "ci"},
				Containers: []corev1.Container{{Name: "gavel", Image: image, Command: []string{"sleep", "infinity"},
					Resources: corev1.ResourceRequirements{Requests: resources, Limits: resources}}}},
		}))
	})

	It("refuses an invalid pod resource quantity", func() {
		_, err := targetPod("linux", "ci", "x", verify.KubernetesTarget{Image: image, Resources: verify.TargetResources{Memory: "lots"}})
		Expect(err).To(MatchError(ContainSubstring(`kubernetes.resources.memory "lots"`)))
	})

	DescribeTable("wraps a pod exec in sh only for a dir or env file", func(dir, envFile string, want []string) {
		Expect(wrapExec([]string{"go", "test", "./..."}, dir, envFile)).To(Equal(want))
	},
		Entry("plain", "", "", []string{"go", "test", "./..."}),
		Entry("dir", "/work space", "", []string{"sh", "-c", "cd '/work space' && exec go test ./..."}),
		Entry("dir and env file", "/w", "/tmp/gavel-env-1", []string{"sh", "-c",
			`__gavel_env=/tmp/gavel-env-1; trap 'rm -f -- "$__gavel_env"' EXIT; . "$__gavel_env" && rm -f -- "$__gavel_env" && cd /w && exec go test ./...`}),
	)

	DescribeTable("parses the probe", func(out string, want Capabilities) {
		Expect(ParseProbe(out)).To(Equal(want))
	},
		Entry("linux arm64 with every tool", "Linux\naarch64\n/root\nyes\nyes\nyes\n",
			Capabilities{Platform: targetapi.Platform{OS: "linux", Arch: "arm64"}, Home: "/root", HasRsync: true, HasGit: true, HasTar: true}),
		Entry("linux amd64 with git only", "Linux\nx86_64\n/home/gavel\nno\nyes\nno\n",
			Capabilities{Platform: targetapi.Platform{OS: "linux", Arch: "amd64"}, Home: "/home/gavel", HasGit: true}),
	)

	It("refuses an unsupported probed platform", func() {
		_, err := ParseProbe("Linux\nriscv64\n/root\nyes\nyes\nyes\n")
		Expect(err).To(MatchError(ContainSubstring(`unsupported runner architecture "riscv64"`)))
	})
})
