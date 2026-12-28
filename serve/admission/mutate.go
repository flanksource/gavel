package admission

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/sandbox"
	corev1 "k8s.io/api/core/v1"
)

const (
	// WorkspaceNodeLabel marks the nodes running gavel-proxyd's CSI plugin on a btrfs pool.
	WorkspaceNodeLabel = "gavel.dev/workspace-node"
	// PreparedEnv tells gavel runner exec the workspace is mounted and prepared.
	PreparedEnv = "GAVEL_WORKSPACE_PREPARED"

	// csiDriver is gavel-proxy's node plugin, which reads a volume's workspace grant from its
	// attribute grantAttribute.
	csiDriver      = "workspace.gavel.dev"
	grantAttribute = "grant"

	jobVolume        = "workspace"
	jobContainer     = "runner"
	workspaceVolume  = "gavel-workspace"
	cacheVolume      = "gavel-cache"
	prepareContainer = "gavel-prepare"
)

// cacheEnv is sandbox.CacheEnv by name, so equal pods get equal patches.
func cacheEnv() []corev1.EnvVar {
	env := make([]corev1.EnvVar, 0, len(sandbox.CacheEnv))
	for _, name := range slices.Sorted(maps.Keys(sandbox.CacheEnv)) {
		env = append(env, corev1.EnvVar{Name: name, Value: sandbox.CacheEnv[name]})
	}
	return env
}

// PatchOp is one RFC 6902 JSON patch operation.
type PatchOp struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value"`
}

// MutateOptions are a parsed Request and the grants signed for it.
type MutateOptions struct {
	Request        Request
	WorkspaceGrant string
	CacheGrant     string
	// PrepareImage runs an opt-in pod's gavel-prepare; a job's runs the runner's image.
	PrepareImage string
}

// Mutate is the JSON patch giving pod its workspace: the workspace volume (replacing a job's
// workspace emptyDir), one cache volume mounted at /cache with the cache environment in every
// container, the gavel-prepare init container first, GAVEL_WORKSPACE_PREPARED=1, and a required
// node affinity to workspace nodes.
func Mutate(pod *corev1.Pod, opts MutateOptions) ([]PatchOp, error) {
	if opts.WorkspaceGrant == "" || opts.CacheGrant == "" {
		return nil, fmt.Errorf("mutate pod %s/%s: both grants are required", opts.Request.Namespace, pod.Name)
	}
	if err := checkFree(pod, opts.Request.Profile); err != nil {
		return nil, err
	}
	ops, prepare, workspace, err := volumeOps(pod, opts)
	if err != nil {
		return nil, err
	}
	ops = append(ops, containerOps(pod.Spec.Containers, workspace)...)
	ops = append(ops, prependOp("/spec/initContainers", len(pod.Spec.InitContainers), prepare))
	return append(ops, affinityOps(pod.Spec.Affinity)...), nil
}

// volumeOps add the profile's workspace and the cache volume, and return its gavel-prepare and
// the workspace mount every container gets: none for a job, whose runner mounts the workspace
// volume the patch replaces its emptyDir with.
func volumeOps(pod *corev1.Pod, opts MutateOptions) ([]PatchOp, corev1.Container, *corev1.VolumeMount, error) {
	cache := csiVolume(cacheVolume, opts.CacheGrant)
	switch opts.Request.Profile {
	case ProfileJob:
		index, runner, err := jobParts(pod)
		if err != nil {
			return nil, corev1.Container{}, nil, err
		}
		ops := []PatchOp{{Op: "replace", Path: "/spec/volumes/" + strconv.Itoa(index), Value: csiVolume(jobVolume, opts.WorkspaceGrant)}}
		return append(ops, appendOps("/spec/volumes", len(pod.Spec.Volumes), cache)...), jobPrepare(runner, opts.Request), nil, nil
	case ProfileWorkspace:
		if opts.PrepareImage == "" {
			return nil, corev1.Container{}, nil, fmt.Errorf("mutate pod %s/%s: an opt-in pod's gavel-prepare needs an image", opts.Request.Namespace, pod.Name)
		}
		mount := corev1.VolumeMount{Name: workspaceVolume, MountPath: opts.Request.MountPath}
		ops := appendOps("/spec/volumes", len(pod.Spec.Volumes), csiVolume(workspaceVolume, opts.WorkspaceGrant), cache)
		return ops, workspacePrepare(opts.PrepareImage, mount, opts.Request), &mount, nil
	default:
		return nil, corev1.Container{}, nil, fmt.Errorf("mutate pod %s/%s: unknown profile %q", opts.Request.Namespace, pod.Name, opts.Request.Profile)
	}
}

// checkFree denies a pod that already has a volume or init container the patch adds.
func checkFree(pod *corev1.Pod, profile Profile) error {
	names := []string{cacheVolume}
	if profile == ProfileWorkspace {
		names = append(names, workspaceVolume)
	}
	for _, volume := range pod.Spec.Volumes {
		if slices.Contains(names, volume.Name) {
			return deny("spec.volumes["+volume.Name+"]", "the pod already has a volume the webhook adds")
		}
	}
	for _, c := range pod.Spec.InitContainers {
		if c.Name == prepareContainer {
			return deny("spec.initContainers["+prepareContainer+"]", "the pod already has the init container the webhook adds")
		}
	}
	return nil
}

// jobParts are a job pod's workspace emptyDir index and its runner container.
func jobParts(pod *corev1.Pod) (int, corev1.Container, error) {
	index := slices.IndexFunc(pod.Spec.Volumes, func(v corev1.Volume) bool { return v.Name == jobVolume && v.EmptyDir != nil })
	if index < 0 {
		return 0, corev1.Container{}, deny("spec.volumes["+jobVolume+"]", "a job pod needs the workspace emptyDir the workspace volume replaces")
	}
	runner := slices.IndexFunc(pod.Spec.Containers, func(c corev1.Container) bool { return c.Name == jobContainer })
	if runner < 0 {
		return 0, corev1.Container{}, deny("spec.containers["+jobContainer+"]", "a job pod needs the runner container gavel-prepare copies")
	}
	return index, pod.Spec.Containers[runner], nil
}

// jobPrepare runs gavel-prepare as the runner does: its image, security context, resources and
// mounts, but none of its secrets.
func jobPrepare(runner corev1.Container, req Request) corev1.Container {
	return corev1.Container{
		Name: prepareContainer, Image: runner.Image, ImagePullPolicy: runner.ImagePullPolicy,
		Command:         prepareCommand(req),
		Env:             prepareEnv(),
		SecurityContext: runner.SecurityContext, Resources: runner.Resources,
		VolumeMounts: append(slices.Clone(runner.VolumeMounts), corev1.VolumeMount{Name: cacheVolume, MountPath: sandbox.CacheMount}),
	}
}

// workspacePrepare runs an opt-in pod's gavel-prepare unprivileged as the workspace's owner,
// uid 1000, which gavel-proxyd gives the volume.
func workspacePrepare(image string, workspace corev1.VolumeMount, req Request) corev1.Container {
	return corev1.Container{
		Name: prepareContainer, Image: image, Command: prepareCommand(req), Env: prepareEnv(),
		SecurityContext: &corev1.SecurityContext{
			RunAsNonRoot: ptr(true), RunAsUser: ptr(int64(1000)), RunAsGroup: ptr(int64(1000)),
			AllowPrivilegeEscalation: ptr(false),
			Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
			SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
		},
		VolumeMounts: []corev1.VolumeMount{workspace, {Name: cacheVolume, MountPath: sandbox.CacheMount}},
	}
}

func prepareCommand(req Request) []string {
	command := []string{"gavel", "runner", "prepare", "--dir", req.MountPath + "/src"}
	if len(req.Prepare) > 0 {
		command = append(command, "--frameworks", strings.Join(req.Prepare, ","))
	}
	return command
}

func prepareEnv() []corev1.EnvVar {
	return append(cacheEnv(), corev1.EnvVar{Name: "GAVEL_DB", Value: "off"})
}

func csiVolume(name, grant string) corev1.Volume {
	return corev1.Volume{Name: name, VolumeSource: corev1.VolumeSource{CSI: &corev1.CSIVolumeSource{
		Driver: csiDriver, VolumeAttributes: map[string]string{grantAttribute: grant},
	}}}
}

// containerOps mount the cache (and workspace, when there is one) in every container and set
// the cache environment and GAVEL_WORKSPACE_PREPARED=1.
func containerOps(containers []corev1.Container, workspace *corev1.VolumeMount) []PatchOp {
	mounts := []any{}
	if workspace != nil {
		mounts = append(mounts, *workspace)
	}
	mounts = append(mounts, corev1.VolumeMount{Name: cacheVolume, MountPath: sandbox.CacheMount})
	var env []any
	for _, v := range append(cacheEnv(), corev1.EnvVar{Name: PreparedEnv, Value: "1"}) {
		env = append(env, v)
	}
	var ops []PatchOp
	for i, c := range containers {
		base := "/spec/containers/" + strconv.Itoa(i)
		ops = append(ops, appendOps(base+"/volumeMounts", len(c.VolumeMounts), mounts...)...)
		ops = append(ops, appendOps(base+"/env", len(c.Env), env...)...)
	}
	return ops
}

// affinityOps require a workspace node: a new required node affinity, or the requirement added
// to every term of the pod's own, since terms are ORed.
func affinityOps(affinity *corev1.Affinity) []PatchOp {
	requirement := corev1.NodeSelectorRequirement{Key: WorkspaceNodeLabel, Operator: corev1.NodeSelectorOpIn, Values: []string{"true"}}
	term := corev1.NodeSelectorTerm{MatchExpressions: []corev1.NodeSelectorRequirement{requirement}}
	selector := &corev1.NodeSelector{NodeSelectorTerms: []corev1.NodeSelectorTerm{term}}
	const required = "/spec/affinity/nodeAffinity/requiredDuringSchedulingIgnoredDuringExecution"
	switch {
	case affinity == nil:
		return []PatchOp{{Op: "add", Path: "/spec/affinity", Value: corev1.Affinity{NodeAffinity: &corev1.NodeAffinity{RequiredDuringSchedulingIgnoredDuringExecution: selector}}}}
	case affinity.NodeAffinity == nil:
		return []PatchOp{{Op: "add", Path: "/spec/affinity/nodeAffinity", Value: corev1.NodeAffinity{RequiredDuringSchedulingIgnoredDuringExecution: selector}}}
	case affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution == nil:
		return []PatchOp{{Op: "add", Path: required, Value: selector}}
	}
	terms := affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms
	if len(terms) == 0 {
		return []PatchOp{{Op: "add", Path: required + "/nodeSelectorTerms", Value: selector.NodeSelectorTerms}}
	}
	var ops []PatchOp
	for i, t := range terms {
		ops = append(ops, appendOps(required+"/nodeSelectorTerms/"+strconv.Itoa(i)+"/matchExpressions", len(t.MatchExpressions), requirement)...)
	}
	return ops
}

// appendOps append values to the array at path, which has existing elements: one add of the
// whole array when it is empty or absent, else one add per value at its end.
func appendOps(path string, existing int, values ...any) []PatchOp {
	if existing == 0 {
		return []PatchOp{{Op: "add", Path: path, Value: values}}
	}
	ops := make([]PatchOp, 0, len(values))
	for _, value := range values {
		ops = append(ops, PatchOp{Op: "add", Path: path + "/-", Value: value})
	}
	return ops
}

// prependOp inserts value first in the array at path, which has existing elements.
func prependOp(path string, existing int, value any) PatchOp {
	if existing == 0 {
		return PatchOp{Op: "add", Path: path, Value: []any{value}}
	}
	return PatchOp{Op: "add", Path: path + "/0", Value: value}
}

func ptr[T any](value T) *T { return &value }
