package admission

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
)

var (
	testOrg = uuid.MustParse("6f1c2c1e-1d7a-4b55-9d0e-2b8c4f3e9a10")
	testRun = uuid.MustParse("0b9f8e7d-6c5b-4a39-8281-7f6e5d4c3b2a")
)

const (
	testWorkspaceGrant = "WORKSPACE-GRANT"
	testCacheGrant     = "CACHE-GRANT"
	testPrepareImage   = "ghcr.io/flanksource/gavel-runner:v1"
	testSHA            = "0123456789abcdef0123456789abcdef01234567"
)

// jobPod is a sandbox job pod as sandbox/kubernetes.go jobSpec describes it, once admitted.
func jobPod() *corev1.Pod {
	tenGi := resource.MustParse("10Gi")
	resources := corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("2"), corev1.ResourceMemory: resource.MustParse("4Gi")}
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "gavel-run-1", Namespace: "gavel-sandbox", Labels: map[string]string{
			"app.kubernetes.io/name": "gavel-runner", LabelWorkspace: "job", LabelRun: testRun.String(), LabelOrg: testOrg.String(),
		}},
		Spec: corev1.PodSpec{
			ServiceAccountName: "default",
			Containers: []corev1.Container{{
				Name: "runner", Image: testPrepareImage, ImagePullPolicy: corev1.PullIfNotPresent,
				Command: []string{"gavel", "runner", "exec", "--run", testRun.String()},
				Env:     []corev1.EnvVar{{Name: "GAVEL_SERVER", Value: "https://gavel.example.com"}},
				EnvFrom: []corev1.EnvFromSource{{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "gavel-run-1"}}}},
				SecurityContext: &corev1.SecurityContext{
					AllowPrivilegeEscalation: ptr(false), ReadOnlyRootFilesystem: ptr(true),
					Capabilities: &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
				},
				Resources: corev1.ResourceRequirements{Requests: resources, Limits: resources},
				VolumeMounts: []corev1.VolumeMount{
					{Name: "workspace", MountPath: "/workspace"}, {Name: "tmp", MountPath: "/tmp"}, {Name: "home", MountPath: "/home/gavel"},
				},
			}},
			Volumes: []corev1.Volume{
				{Name: "workspace", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: &tenGi}}},
				{Name: "tmp", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}},
				{Name: "home", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}},
			},
		},
	}
}

// workspacePod is an opt-in pod with two containers, an init container of its own and a node
// affinity, which the patch must extend rather than replace.
func workspacePod() *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "build", Namespace: "ci", Labels: map[string]string{LabelWorkspace: "workspace"},
			Annotations: map[string]string{AnnotationRepo: "acme/widget", AnnotationRef: "refs/heads/main", AnnotationPrepare: "go,golangci-lint"},
		},
		Spec: corev1.PodSpec{
			ServiceAccountName: "builder",
			InitContainers:     []corev1.Container{{Name: "setup", Image: "busybox"}},
			Containers: []corev1.Container{
				{Name: "build", Image: "golang:1.24"},
				{Name: "sidecar", Image: "busybox", Env: []corev1.EnvVar{{Name: "A", Value: "b"}},
					VolumeMounts: []corev1.VolumeMount{{Name: "scratch", MountPath: "/scratch"}}},
			},
			Volumes: []corev1.Volume{{Name: "scratch", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}}},
			Affinity: &corev1.Affinity{NodeAffinity: &corev1.NodeAffinity{RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
				NodeSelectorTerms: []corev1.NodeSelectorTerm{
					{MatchExpressions: []corev1.NodeSelectorRequirement{{Key: "zone", Operator: corev1.NodeSelectorOpIn, Values: []string{"a"}}}},
					{MatchFields: []corev1.NodeSelectorRequirement{{Key: "metadata.name", Operator: corev1.NodeSelectorOpIn, Values: []string{"node-1"}}}},
				},
			}}},
		},
	}
}

// mutateParsed parses pod's request and mutates it with the test grants.
func mutateParsed(pod *corev1.Pod) ([]PatchOp, error) {
	req, err := ParseRequest(pod, pod.Namespace)
	if err != nil {
		return nil, err
	}
	return Mutate(pod, MutateOptions{Request: req, WorkspaceGrant: testWorkspaceGrant, CacheGrant: testCacheGrant, PrepareImage: testPrepareImage})
}

// applied is pod with patch applied by the API machinery's JSON patch, as the API server would.
func applied(pod *corev1.Pod, patch []PatchOp) *corev1.Pod {
	data, err := json.Marshal(patch)
	Expect(err).NotTo(HaveOccurred())
	client := fake.NewClientset(pod.DeepCopy())
	patched, err := client.CoreV1().Pods(pod.Namespace).Patch(context.Background(), pod.Name, types.JSONPatchType, data, metav1.PatchOptions{})
	Expect(err).NotTo(HaveOccurred(), string(data))
	return patched
}

func golden(name string) string {
	data, err := os.ReadFile(filepath.Join("testdata", name))
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

var wantCacheEnv = []corev1.EnvVar{
	{Name: "GOCACHE", Value: "/cache/go-build"}, {Name: "GOLANGCI_LINT_CACHE", Value: "/cache/golangci-lint"}, {Name: "GOMODCACHE", Value: "/cache/go-mod"},
	{Name: "npm_config_enable_global_virtual_store", Value: "false"}, {Name: "npm_config_package_import_method", Value: "copy"}, {Name: "npm_config_store_dir", Value: "/cache/pnpm"},
	{Name: "pnpm_config_enable_global_virtual_store", Value: "false"}, {Name: "pnpm_config_package_import_method", Value: "copy"}, {Name: "pnpm_config_store_dir", Value: "/cache/pnpm"},
}

func wantCSIVolume(name, grant string) corev1.Volume {
	return corev1.Volume{Name: name, VolumeSource: corev1.VolumeSource{CSI: &corev1.CSIVolumeSource{
		Driver: "workspace.gavel.dev", VolumeAttributes: map[string]string{"grant": grant},
	}}}
}

var _ = Describe("Mutate", func() {
	workspaceNode := corev1.NodeSelectorRequirement{Key: "gavel.dev/workspace-node", Operator: corev1.NodeSelectorOpIn, Values: []string{"true"}}

	It("gives a sandbox job pod its run's workspace, the cache volume and a gavel-prepare init container", func() {
		pod := jobPod()
		patch, err := mutateParsed(pod)
		Expect(err).NotTo(HaveOccurred())
		data, err := json.Marshal(patch)
		Expect(err).NotTo(HaveOccurred())
		Expect(data).To(MatchJSON(golden("job.patch.json")))

		spec := applied(pod, patch).Spec
		Expect(spec.Volumes).To(Equal([]corev1.Volume{
			wantCSIVolume("workspace", testWorkspaceGrant), pod.Spec.Volumes[1], pod.Spec.Volumes[2], wantCSIVolume("gavel-cache", testCacheGrant),
		}))
		runner := spec.Containers[0]
		Expect(runner.Env).To(Equal(append(append([]corev1.EnvVar{pod.Spec.Containers[0].Env[0]}, wantCacheEnv...), corev1.EnvVar{Name: "GAVEL_WORKSPACE_PREPARED", Value: "1"})))
		Expect(runner.VolumeMounts).To(Equal(append(pod.Spec.Containers[0].VolumeMounts, corev1.VolumeMount{Name: "gavel-cache", MountPath: "/cache"})))
		Expect(spec.InitContainers).To(Equal([]corev1.Container{{
			Name: "gavel-prepare", Image: testPrepareImage, ImagePullPolicy: corev1.PullIfNotPresent,
			Command:         []string{"gavel", "runner", "prepare", "--dir", "/workspace/src"},
			Env:             append(append([]corev1.EnvVar{}, wantCacheEnv...), corev1.EnvVar{Name: "GAVEL_DB", Value: "off"}),
			SecurityContext: pod.Spec.Containers[0].SecurityContext, Resources: pod.Spec.Containers[0].Resources,
			VolumeMounts: runner.VolumeMounts,
		}}), "the runner's image, security context, resources and mounts, without its secrets")
		Expect(spec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms).To(Equal(
			[]corev1.NodeSelectorTerm{{MatchExpressions: []corev1.NodeSelectorRequirement{workspaceNode}}}))
	})

	It("adds an opt-in pod's workspace and caches to every container and requires a workspace node in every term", func() {
		pod := workspacePod()
		patch, err := mutateParsed(pod)
		Expect(err).NotTo(HaveOccurred())
		data, err := json.Marshal(patch)
		Expect(err).NotTo(HaveOccurred())
		Expect(data).To(MatchJSON(golden("workspace.patch.json")))

		spec := applied(pod, patch).Spec
		Expect(spec.Volumes).To(Equal([]corev1.Volume{pod.Spec.Volumes[0], wantCSIVolume("gavel-workspace", testWorkspaceGrant), wantCSIVolume("gavel-cache", testCacheGrant)}))
		mounts := []corev1.VolumeMount{{Name: "gavel-workspace", MountPath: "/workspace"}, {Name: "gavel-cache", MountPath: "/cache"}}
		prepared := append(append([]corev1.EnvVar{}, wantCacheEnv...), corev1.EnvVar{Name: "GAVEL_WORKSPACE_PREPARED", Value: "1"})
		Expect(spec.Containers[0].VolumeMounts).To(Equal(mounts))
		Expect(spec.Containers[0].Env).To(Equal(prepared))
		Expect(spec.Containers[1].VolumeMounts).To(Equal(append([]corev1.VolumeMount{pod.Spec.Containers[1].VolumeMounts[0]}, mounts...)))
		Expect(spec.Containers[1].Env).To(Equal(append([]corev1.EnvVar{{Name: "A", Value: "b"}}, prepared...)))
		Expect(spec.InitContainers).To(HaveLen(2))
		Expect(spec.InitContainers[0].Command).To(Equal([]string{"gavel", "runner", "prepare", "--dir", "/workspace/src", "--frameworks", "go,golangci-lint"}))
		Expect(spec.InitContainers[0].Image).To(Equal(testPrepareImage))
		Expect(spec.InitContainers[0].VolumeMounts).To(Equal(mounts))
		Expect(spec.InitContainers[1].Name).To(Equal("setup"), "gavel-prepare runs first, so the pod's own init containers see the prepared workspace")
		terms := spec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms
		Expect(terms[0].MatchExpressions).To(Equal(append(pod.Spec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0].MatchExpressions, workspaceNode)))
		Expect(terms[1].MatchExpressions).To(Equal([]corev1.NodeSelectorRequirement{workspaceNode}))
		Expect(terms[1].MatchFields).To(HaveLen(1))
	})

	It("mounts an opt-in workspace at its gavel.dev/mount-path", func() {
		pod := workspacePod()
		pod.Annotations[AnnotationMountPath] = "/src/app"
		patch, err := mutateParsed(pod)
		Expect(err).NotTo(HaveOccurred())
		patched := applied(pod, patch)
		Expect(patched.Spec.Containers[0].VolumeMounts[0]).To(Equal(corev1.VolumeMount{Name: "gavel-workspace", MountPath: "/src/app"}))
		Expect(patched.Spec.InitContainers[0].Command).To(ContainElements("--dir", "/src/app/src"))
	})

	DescribeTable("denies a pod whose request it can't honour, naming the field",
		func(pod func() *corev1.Pod, change func(*corev1.Pod), want string) {
			p := pod()
			change(p)
			_, err := mutateParsed(p)
			Expect(err).To(BeAssignableToTypeOf(Denial{}))
			Expect(err).To(MatchError(want))
		},
		Entry("an unknown profile", workspacePod, func(p *corev1.Pod) { p.Labels[LabelWorkspace] = "substrate-worker" },
			`metadata.labels[gavel.dev/workspace]: must be job or workspace, got "substrate-worker"`),
		Entry("a job without its run", jobPod, func(p *corev1.Pod) { delete(p.Labels, LabelRun) },
			`metadata.labels[gavel.dev/run]: a job pod needs its run's ID, got ""`),
		Entry("a job whose org isn't a UUID", jobPod, func(p *corev1.Pod) { p.Labels[LabelOrg] = "acme" },
			`metadata.labels[gavel.dev/org]: a job pod needs its organization's ID, got "acme"`),
		Entry("a job without a workspace emptyDir", jobPod, func(p *corev1.Pod) { p.Spec.Volumes = p.Spec.Volumes[1:] },
			`spec.volumes[workspace]: a job pod needs the workspace emptyDir the workspace volume replaces`),
		Entry("a job without its runner", jobPod, func(p *corev1.Pod) { p.Spec.Containers[0].Name = "main" },
			`spec.containers[runner]: a job pod needs the runner container gavel-prepare copies`),
		Entry("an opt-in pod that sets its own organization", workspacePod, func(p *corev1.Pod) { p.Labels[LabelOrg] = testOrg.String() },
			`metadata.labels[gavel.dev/org]: a workspace pod can't name its organization: it comes from its namespace's gavel.dev/org label`),
		Entry("an opt-in pod that annotates its own organization", workspacePod, func(p *corev1.Pod) { p.Annotations[LabelOrg] = testOrg.String() },
			`metadata.annotations[gavel.dev/org]: a workspace pod can't name its organization: it comes from its namespace's gavel.dev/org label`),
		Entry("no repository", workspacePod, func(p *corev1.Pod) { delete(p.Annotations, AnnotationRepo) },
			`metadata.annotations[gavel.dev/repo]: must be a lowercase <owner>/<repo>, got ""`),
		Entry("a repository that isn't canonical", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationRepo] = "Acme/Widget" },
			`metadata.annotations[gavel.dev/repo]: must be a lowercase <owner>/<repo>, got "Acme/Widget"`),
		Entry("both a ref and a run", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationRun] = testRun.String() },
			`metadata.annotations[gavel.dev/ref]: set exactly one of gavel.dev/ref and gavel.dev/run`),
		Entry("neither a ref nor a run", workspacePod, func(p *corev1.Pod) { delete(p.Annotations, AnnotationRef) },
			`metadata.annotations[gavel.dev/ref]: set exactly one of gavel.dev/ref and gavel.dev/run`),
		Entry("a ref git refuses", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationRef] = "main..dev" },
			`metadata.annotations[gavel.dev/ref]: not a valid git ref: "main..dev"`),
		Entry("a ref git reads as an option", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationRef] = "--all" },
			`metadata.annotations[gavel.dev/ref]: not a valid git ref: "--all"`),
		Entry("a run that isn't a UUID", workspacePod, func(p *corev1.Pod) {
			delete(p.Annotations, AnnotationRef)
			p.Annotations[AnnotationRun] = "run-7"
		}, `metadata.annotations[gavel.dev/run]: must be a run ID, got "run-7"`),
		Entry("a relative mount path", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationMountPath] = "workspace" },
			`metadata.annotations[gavel.dev/mount-path]: must be a clean absolute path other than / and /cache, got "workspace"`),
		Entry("the cache's mount path", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationMountPath] = "/cache" },
			`metadata.annotations[gavel.dev/mount-path]: must be a clean absolute path other than / and /cache, got "/cache"`),
		Entry("an empty prepare entry", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationPrepare] = "go,,eslint" },
			`metadata.annotations[gavel.dev/prepare]: must be a comma-separated list of framework and linter names, got "go,,eslint"`),
		Entry("a volume named like the workspace's", workspacePod, func(p *corev1.Pod) { p.Spec.Volumes[0].Name = "gavel-workspace" },
			`spec.volumes[gavel-workspace]: the pod already has a volume the webhook adds`),
		Entry("a gavel-prepare init container of its own", workspacePod, func(p *corev1.Pod) { p.Spec.InitContainers[0].Name = "gavel-prepare" },
			`spec.initContainers[gavel-prepare]: the pod already has the init container the webhook adds`),
	)
})
