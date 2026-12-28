// Package admission is gavel serve's workspace webhook: a mutating admission webhook that gives a
// pod asking for one a checked-out, prepared workspace. It signs workspace grants and patches the
// pod with workspace.gavel.dev CSI ephemeral volumes, a gavel-prepare init container, cache
// environment and node affinity to workspace nodes.
package admission

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
)

// The labels and annotations a pod asks for a workspace with.
const (
	// LabelWorkspace selects the pod and names its profile: job or workspace.
	LabelWorkspace = "gavel.dev/workspace"
	// LabelRun and LabelOrg identify a sandbox job pod's run, set by sandbox's jobSpec.
	LabelRun = "gavel.dev/run"
	LabelOrg = "gavel.dev/org"
	// NamespaceLabelOrg is the organization an administrator assigns a namespace's opt-in pods to.
	NamespaceLabelOrg = "gavel.dev/org"

	AnnotationRepo      = "gavel.dev/repo"
	AnnotationRef       = "gavel.dev/ref"
	AnnotationRun       = "gavel.dev/run"
	AnnotationMountPath = "gavel.dev/mount-path"
	AnnotationPrepare   = "gavel.dev/prepare"
)

// Profile is the kind of pod asking for a workspace.
type Profile string

const (
	// ProfileJob is a gavel sandbox job pod: its run's workspace replaces its workspace emptyDir.
	ProfileJob Profile = "job"
	// ProfileWorkspace is an opt-in pod naming a repository and a ref or run in annotations.
	ProfileWorkspace Profile = "workspace"
)

// DefaultMountPath is where an opt-in pod's workspace is mounted without gavel.dev/mount-path.
const DefaultMountPath = "/workspace"

// Denial is a pod the webhook refuses, with the field at fault.
type Denial struct {
	Field, Reason string
}

func (d Denial) Error() string { return d.Field + ": " + d.Reason }

func deny(field, format string, args ...any) Denial {
	return Denial{Field: field, Reason: fmt.Sprintf(format, args...)}
}

// Request is what a pod asks for, read from its labels and annotations.
type Request struct {
	Profile                   Profile
	Namespace, ServiceAccount string
	// Org is a job pod's organization, from its label; an opt-in pod's comes from its namespace.
	Org uuid.UUID
	// Repo is an opt-in pod's repository; a job's is its run's.
	Repo string
	// Ref and Run are the source: exactly one for an opt-in pod, Run for a job.
	Ref       string
	Run       uuid.UUID
	MountPath string
	// Prepare are the frameworks and linters gavel-prepare prepares; empty is every detected one.
	Prepare []string
}

var prepareName = regexp.MustCompile(`^[a-z0-9][a-z0-9 _-]*$`)

// ParseRequest reads the workspace pod in namespace asks for, denying a missing or invalid label
// or annotation.
func ParseRequest(pod *corev1.Pod, namespace string) (Request, error) {
	req := Request{Profile: Profile(pod.Labels[LabelWorkspace]), Namespace: namespace, ServiceAccount: pod.Spec.ServiceAccountName}
	if req.ServiceAccount == "" {
		req.ServiceAccount = "default"
	}
	switch req.Profile {
	case ProfileJob:
		return parseJob(pod, req)
	case ProfileWorkspace:
		return parseWorkspace(pod, req)
	default:
		return Request{}, deny("metadata.labels["+LabelWorkspace+"]", "must be job or workspace, got %q", req.Profile)
	}
}

func parseJob(pod *corev1.Pod, req Request) (Request, error) {
	var err error
	if req.Run, err = uuid.Parse(pod.Labels[LabelRun]); err != nil {
		return Request{}, deny("metadata.labels["+LabelRun+"]", "a job pod needs its run's ID, got %q", pod.Labels[LabelRun])
	}
	if req.Org, err = uuid.Parse(pod.Labels[LabelOrg]); err != nil {
		return Request{}, deny("metadata.labels["+LabelOrg+"]", "a job pod needs its organization's ID, got %q", pod.Labels[LabelOrg])
	}
	req.MountPath = DefaultMountPath
	return req, nil
}

func parseWorkspace(pod *corev1.Pod, req Request) (Request, error) {
	const orgReason = "a workspace pod can't name its organization: it comes from its namespace's " + NamespaceLabelOrg + " label"
	if _, ok := pod.Labels[LabelOrg]; ok {
		return Request{}, deny("metadata.labels["+LabelOrg+"]", orgReason)
	}
	if _, ok := pod.Annotations[LabelOrg]; ok {
		return Request{}, deny("metadata.annotations["+LabelOrg+"]", orgReason)
	}
	annotations := pod.Annotations
	if req.Repo = annotations[AnnotationRepo]; !proxygrant.IsRepositoryName(req.Repo) {
		return Request{}, deny("metadata.annotations["+AnnotationRepo+"]", "must be a lowercase <owner>/<repo>, got %q", req.Repo)
	}
	ref, hasRef := annotations[AnnotationRef]
	run, hasRun := annotations[AnnotationRun]
	if hasRef == hasRun {
		return Request{}, deny("metadata.annotations["+AnnotationRef+"]", "set exactly one of %s and %s", AnnotationRef, AnnotationRun)
	}
	if hasRef && !proxygrant.ValidRef(ref) {
		return Request{}, deny("metadata.annotations["+AnnotationRef+"]", "not a valid git ref: %q", ref)
	}
	req.Ref = ref
	if hasRun {
		parsed, err := uuid.Parse(run)
		if err != nil {
			return Request{}, deny("metadata.annotations["+AnnotationRun+"]", "must be a run ID, got %q", run)
		}
		req.Run = parsed
	}
	return parsePreparation(annotations, req)
}

// parsePreparation reads where an opt-in pod's workspace is mounted and what is prepared in it.
func parsePreparation(annotations map[string]string, req Request) (Request, error) {
	req.MountPath = DefaultMountPath
	if mount, ok := annotations[AnnotationMountPath]; ok {
		if !path.IsAbs(mount) || path.Clean(mount) != mount || mount == "/" || mount == sandbox.CacheMount {
			return Request{}, deny("metadata.annotations["+AnnotationMountPath+"]", "must be a clean absolute path other than / and %s, got %q", sandbox.CacheMount, mount)
		}
		req.MountPath = mount
	}
	if list, ok := annotations[AnnotationPrepare]; ok {
		for _, name := range strings.Split(list, ",") {
			if name = strings.TrimSpace(name); !prepareName.MatchString(name) {
				return Request{}, deny("metadata.annotations["+AnnotationPrepare+"]", "must be a comma-separated list of framework and linter names, got %q", list)
			}
			req.Prepare = append(req.Prepare, name)
		}
	}
	return req, nil
}
