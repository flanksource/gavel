package verify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// DefaultTargetImage is the gavel runner image a new target is offered.
const DefaultTargetImage = "ghcr.io/flanksource/gavel-runner:latest"

// Target runtimes a TargetForm chooses between.
const (
	RuntimeDocker     = "docker"
	RuntimePodman     = "podman"
	RuntimeKubernetes = "kubernetes"
)

const connectionRefPrefix = "connection://"

// TargetForm is the flat shape `gavel remote target add/edit` fills from
// flags or a schema form; Target maps it onto a RemoteTarget.
type TargetForm struct {
	Name    string   `json:"name,omitempty"`
	Runtime string   `json:"runtime,omitempty"`
	Image   string   `json:"image,omitempty"`
	Network string   `json:"network,omitempty"`
	Volumes []string `json:"volumes,omitempty"`
	// Cluster is a kubeconfig context or a connection:// ref.
	Cluster     string            `json:"cluster,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
	WorkDir     string            `json:"workdir,omitempty"`
	SyncMode    string            `json:"syncMode,omitempty"`
	SyncDown    []string          `json:"syncDown,omitempty"`
	SyncExclude []string          `json:"syncExclude,omitempty"`
	EnvForward  []string          `json:"envForward,omitempty"`
	EnvSet      map[string]string `json:"envSet,omitempty"`
}

// NewTargetForm is the form showing t, with the work dir, sync mode and down
// paths at their effective values.
func NewTargetForm(t RemoteTarget) TargetForm {
	f := TargetForm{WorkDir: t.Root(), SyncMode: t.SyncMode(), SyncDown: t.DownPaths(),
		SyncExclude: t.Sync.Exclude, EnvForward: t.Env.Forward, EnvSet: t.Env.Set}
	switch {
	case t.Docker != nil:
		f.Runtime, f.Image, f.Network, f.Volumes = RuntimeDocker, t.Docker.Image, t.Docker.Network, t.Docker.Volumes
		if t.Docker.Binary == RuntimePodman {
			f.Runtime = RuntimePodman
		}
	case t.Kubernetes != nil:
		f.Runtime, f.Image, f.Namespace, f.Cluster = RuntimeKubernetes, t.Kubernetes.Image, t.Kubernetes.Namespace, t.Kubernetes.Context
		if t.Kubernetes.Connection != "" {
			f.Cluster = t.Kubernetes.Connection
		}
	}
	return f
}

// Merge is f with every non-empty field of over replacing f's.
func (f TargetForm) Merge(over TargetForm) TargetForm {
	base, top := reflect.ValueOf(&f).Elem(), reflect.ValueOf(over)
	for i := range top.NumField() {
		if !top.Field(i).IsZero() {
			base.Field(i).Set(top.Field(i))
		}
	}
	return f
}

// Missing names the required values f lacks.
func (f TargetForm) Missing() []string {
	var missing []string
	if f.Runtime == "" {
		missing = append(missing, "runtime")
	}
	if f.Image == "" {
		missing = append(missing, "image")
	}
	return missing
}

// Target is base with f applied: base keeps the fields the form does not
// show (service account, resources, node selector), and values equal to
// the defaults are left unset.
func (f TargetForm) Target(base RemoteTarget) (RemoteTarget, error) {
	t := base
	t.Docker, t.Kubernetes = nil, nil
	switch f.Runtime {
	case RuntimeDocker, RuntimePodman:
		d := DockerTarget{}
		if base.Docker != nil {
			d = *base.Docker
		}
		d.Image, d.Network, d.Volumes, d.Binary = f.Image, f.Network, f.Volumes, ""
		if f.Runtime == RuntimePodman {
			d.Binary = RuntimePodman
		}
		t.Docker = &d
	case RuntimeKubernetes:
		k := KubernetesTarget{}
		if base.Kubernetes != nil {
			k = *base.Kubernetes
		}
		k.Image, k.Namespace, k.Context, k.Connection = f.Image, f.Namespace, f.Cluster, ""
		if strings.HasPrefix(f.Cluster, connectionRefPrefix) {
			k.Context, k.Connection = "", f.Cluster
		}
		t.Kubernetes = &k
	default:
		return RemoteTarget{}, fmt.Errorf("runtime %q: want docker, podman or kubernetes", f.Runtime)
	}
	t.WorkDir = unlessDefault(f.WorkDir, defaultTargetRoot)
	t.Sync = RemoteTargetSync{Mode: unlessDefault(f.SyncMode, SyncAuto), Exclude: f.SyncExclude, Down: f.SyncDown}
	if slices.Equal(f.SyncDown, RemoteTarget{}.DownPaths()) {
		t.Sync.Down = nil
	}
	t.Env = RemoteEnv{Forward: f.EnvForward, Set: f.EnvSet}
	if len(f.EnvSet) == 0 {
		t.Env.Set = nil
	}
	return t, nil
}

func unlessDefault(value, def string) string {
	if value == def {
		return ""
	}
	return value
}

// Values is f as the values of a TargetFormSchema form.
func (f TargetForm) Values() (map[string]any, error) {
	data, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	var values map[string]any
	return values, json.Unmarshal(data, &values)
}

// ParseTargetForm reads the values a TargetFormSchema form returns; a key the
// form does not declare is an error.
func ParseTargetForm(values map[string]any) (TargetForm, error) {
	data, err := json.Marshal(values)
	if err != nil {
		return TargetForm{}, fmt.Errorf("target form: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var f TargetForm
	if err := decoder.Decode(&f); err != nil {
		return TargetForm{}, fmt.Errorf("target form: %w", err)
	}
	return f, nil
}
