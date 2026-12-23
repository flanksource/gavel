package runner

import (
	"context"
	"io"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/remotecommand"

	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("drivers", func() {
	const image = "ghcr.io/acme/runner:1"

	It("starts a docker runner labelled with its name and spec, sleeping in place of the entrypoint", func() {
		Expect(dockerRunArgs("linux", verify.DockerRunner{Image: image, Network: "bridge", Volumes: []string{"/cache:/cache"}}, "0123abcd")).To(Equal([]string{
			"run", "-d", "--name", "gavel-runner-linux", "--label", "gavel.dev/runner=linux", "--label", "gavel.dev/spec=0123abcd",
			"--network", "bridge", "-v", "/cache:/cache", "--entrypoint", "sleep", image, "infinity",
		}))
	})

	DescribeTable("execs in a docker runner with stdin, a work dir and env from a file",
		func(req runnerapi.ExecRequest, envFile string, want []string) {
			Expect(dockerExecArgs("gavel-runner-linux", req, envFile)).To(Equal(want))
		},
		Entry("piped", runnerapi.ExecRequest{Argv: []string{"go", "test"}, Dir: "/workspace/src", Env: map[string]string{"TOKEN": "s3cret"}}, "/tmp/gavel-runner-env-1",
			[]string{"exec", "-i", "-w", "/workspace/src", "--env-file", "/tmp/gavel-runner-env-1", "gavel-runner-linux", "go", "test"}),
		Entry("on a terminal", runnerapi.ExecRequest{Argv: []string{"bash", "-i"}, TTY: true}, "",
			[]string{"exec", "-i", "-t", "gavel-runner-linux", "bash", "-i"}),
	)

	It("runs a pod exec on a terminal without a separate stderr, fed the local terminal's sizes", func() {
		sizes := make(chan runnerapi.TerminalSize, 1)
		sizes <- runnerapi.TerminalSize{Width: 120, Height: 40}
		req := runnerapi.ExecRequest{Argv: []string{"bash", "-i"}, TTY: true, Resize: sizes, Stdin: strings.NewReader(""), Stdout: GinkgoWriter, Stderr: GinkgoWriter}
		options := streamOptions(req)
		Expect([]any{podExecOptions(req), options.Stderr, options.TerminalSizeQueue.Next()}).To(Equal([]any{
			&corev1.PodExecOptions{Container: "gavel", Command: []string{"bash", "-i"}, TTY: true, Stdin: true, Stdout: true},
			nil, &remotecommand.TerminalSize{Width: 120, Height: 40},
		}))
	})

	It("hashes only the runtime spec, so sync and env changes keep a running runner", func() {
		base := verify.RemoteRunner{Docker: &verify.DockerRunner{Image: image}}
		hash := func(t verify.RemoteRunner) string {
			h, err := SpecHash(t)
			Expect(err).NotTo(HaveOccurred())
			return h
		}
		synced := base
		synced.Sync = verify.RemoteRunnerSync{Mode: verify.SyncGit}
		retagged := verify.RemoteRunner{Docker: &verify.DockerRunner{Image: image + "-next"}}
		Expect([]bool{hash(base) == hash(synced), hash(base) == hash(retagged), len(hash(base)) == 16}).To(Equal([]bool{true, false, true}))
	})

	It("refuses a runner name that cannot name a container or pod", func() {
		_, err := Open(context.Background(), "Linux_1", verify.RemoteRunner{Docker: &verify.DockerRunner{Image: image}}, Options{})
		Expect(err).To(MatchError(ContainSubstring(`remote runner "Linux_1"`)))
	})

	It("builds a bare sleeping pod with labels, resources, service account and node selector", func() {
		pod, err := runnerPod("linux", "ci", "0123abcd", verify.KubernetesRunner{Image: image, ServiceAccount: "runner",
			Resources:    verify.KubernetesResources{Requests: verify.ResourceList{Memory: "1Gi", EphemeralStorage: "5Gi"}, Limits: verify.ResourceList{CPU: "4"}},
			NodeSelector: map[string]string{"pool": "ci"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(pod).To(Equal(&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "gavel-runner-linux", Namespace: "ci",
				Labels: map[string]string{"gavel.dev/runner": "linux", "gavel.dev/spec": "0123abcd"}},
			Spec: corev1.PodSpec{RestartPolicy: corev1.RestartPolicyNever, ServiceAccountName: "runner", NodeSelector: map[string]string{"pool": "ci"},
				Containers: []corev1.Container{{Name: "gavel", Image: image, Command: []string{"sleep", "infinity"},
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("100m"), corev1.ResourceMemory: resource.MustParse("1Gi"),
							corev1.ResourceEphemeralStorage: resource.MustParse("5Gi")},
						Limits: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("4"), corev1.ResourceMemory: resource.MustParse("8Gi"),
							corev1.ResourceEphemeralStorage: resource.MustParse("20Gi")},
					}}}},
		}))
	})

	It("copies each tool from its image into a shared dir by an init container", func() {
		tool := verify.KubernetesTool{Name: "acme-cli", Image: "registry.example/acme/tool:v1", Path: "/usr/local/bin/acme-cli"}
		pod, err := runnerPod("linux", "ci", "x", verify.KubernetesRunner{Image: image, Tools: []verify.KubernetesTool{tool}})
		Expect(err).NotTo(HaveOccurred())
		mount := []corev1.VolumeMount{{Name: "gavel-tools", MountPath: "/opt/gavel/tools"}}
		Expect([]any{pod.Spec.Volumes, pod.Spec.InitContainers, pod.Spec.Containers[0].VolumeMounts}).To(Equal([]any{
			[]corev1.Volume{{Name: "gavel-tools", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}}},
			[]corev1.Container{{Name: "tool-acme-cli", Image: tool.Image, Command: []string{"cp", "/usr/local/bin/acme-cli", "/opt/gavel/tools/acme-cli"}, VolumeMounts: mount}},
			mount,
		}))
	})

	It("fails fast on a tool image that cannot be pulled, naming the image", func() {
		pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "gavel-runner-linux"}, Status: corev1.PodStatus{
			InitContainerStatuses: []corev1.ContainerStatus{{Name: "tool-acme-cli", Image: "registry.example/acme/tool:v9",
				State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ErrImagePull", Message: "not found"}}}}}}
		Expect(imagePullError("linux", pod)).To(MatchError("remote runner linux: pod gavel-runner-linux cannot pull registry.example/acme/tool:v9 (container tool-acme-cli): ErrImagePull: not found"))
		Expect(imagePullError("linux", &corev1.Pod{})).To(Succeed())
	})

	It("adds no tools volume or init container to a runner without tools", func() {
		pod, err := runnerPod("linux", "ci", "x", verify.KubernetesRunner{Image: image})
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{pod.Spec.Volumes, pod.Spec.InitContainers, pod.Spec.Containers[0].VolumeMounts}).To(Equal([]any{
			[]corev1.Volume(nil), []corev1.Container(nil), []corev1.VolumeMount(nil)}))
	})

	It("hashes the tools, so adding or changing one recreates the pod", func() {
		hash := func(tools ...verify.KubernetesTool) string {
			h, err := SpecHash(verify.RemoteRunner{Kubernetes: &verify.KubernetesRunner{Image: image, Tools: tools}})
			Expect(err).NotTo(HaveOccurred())
			return h
		}
		v1 := verify.KubernetesTool{Name: "acme-cli", Image: "registry.example/acme/tool:v1", Path: "/usr/local/bin/acme-cli"}
		v2 := v1
		v2.Image = "registry.example/acme/tool:v2"
		Expect([]bool{hash() == hash(v1), hash(v1) == hash(v2), hash(v1) == hash(v1)}).To(Equal([]bool{false, false, true}))
	})

	DescribeTable("puts the tools dir first on PATH of a pod exec only when the runner has tools", func(tools []verify.KubernetesTool, want []string) {
		Expect(withToolsPath(tools, []string{"acme-cli", "version"})).To(Equal(want))
	},
		Entry("no tools", nil, []string{"acme-cli", "version"}),
		Entry("tools", []verify.KubernetesTool{{Name: "acme-cli", Image: image, Path: "/acme-cli"}},
			[]string{"sh", "-c", `PATH=/opt/gavel/tools:$PATH; export PATH; exec "$@"`, "sh", "acme-cli", "version"}),
	)

	It("leaves the ephemeral-storage request unset by default, for kubernetes to set to the limit", func() {
		pod, err := runnerPod("linux", "ci", "x", verify.KubernetesRunner{Image: image})
		Expect(err).NotTo(HaveOccurred())
		Expect(pod.Spec.Containers[0].Resources.Requests).NotTo(HaveKey(corev1.ResourceEphemeralStorage))
	})

	It("refuses an invalid pod resource quantity", func() {
		_, err := runnerPod("linux", "ci", "x", verify.KubernetesRunner{Image: image, Resources: verify.KubernetesResources{Limits: verify.ResourceList{Memory: "lots"}}})
		Expect(err).To(MatchError(ContainSubstring(`kubernetes.resources.limits.memory "lots"`)))
	})

	It("hashes the effective resources, so writing out a default keeps a running pod", func() {
		implicit, err := SpecHash(verify.RemoteRunner{Kubernetes: &verify.KubernetesRunner{Image: image}})
		Expect(err).NotTo(HaveOccurred())
		explicit, err := SpecHash(verify.RemoteRunner{Kubernetes: &verify.KubernetesRunner{Image: image, Resources: verify.DefaultKubernetesResources}})
		Expect(err).NotTo(HaveOccurred())
		Expect(explicit).To(Equal(implicit))
	})

	DescribeTable("wraps a pod exec in sh only for a dir or env file", func(dir, envFile string, want []string) {
		Expect(wrapExec([]string{"go", "test", "./..."}, dir, envFile)).To(Equal(want))
	},
		Entry("plain", "", "", []string{"go", "test", "./..."}),
		Entry("dir", "/work space", "", []string{"sh", "-c", "cd '/work space' && exec go test ./..."}),
		Entry("dir and env file", "/w", "/tmp/gavel-env-1", []string{"sh", "-c",
			`__gavel_env=/tmp/gavel-env-1; trap 'rm -f -- "$__gavel_env"' EXIT; . "$__gavel_env" && rm -f -- "$__gavel_env" && cd /w && exec go test ./...`}),
	)

	It("probes a runner's platform and sync tools through provision's probe", func() {
		probe := fakeExecer{stdout: "Linux\naarch64\n/root\nyes\nno\nno\nno\nno\nyes\n"}
		Expect(Probe(context.Background(), probe)).To(Equal(Capabilities{Platform: runnerapi.Platform{OS: "linux", Arch: "arm64"}, Home: "/root", HasGit: true, HasTar: true}))
	})
})

// fakeExecer answers every command with stdout and exit code 0.
type fakeExecer struct{ stdout string }

func (e fakeExecer) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	_, err := io.WriteString(req.Stdout, e.stdout)
	return 0, err
}
