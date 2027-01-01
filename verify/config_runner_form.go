package verify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// DefaultRunnerImage is the gavel runner image a new container runner is offered.
const DefaultRunnerImage = "ghcr.io/flanksource/gavel-runner:latest"

// Runtimes a RunnerForm chooses between: ssh and https are the runner kinds
// of the same name, docker and podman both write a docker runner.
const (
	RuntimeProxy      = RunnerProxy
	RuntimeSSH        = RunnerSSH
	RuntimeHTTPS      = RunnerHTTPS
	RuntimeDocker     = "docker"
	RuntimePodman     = "podman"
	RuntimeKubernetes = RunnerKubernetes
	RuntimeSubstrate  = RunnerSubstrate
)

const connectionRefPrefix = "connection://"

// RunnerForm is the flat shape `gavel remote add/edit` fills from flags or a
// schema form; Runner maps it onto a RemoteRunner.
type RunnerForm struct {
	Workspace  string `json:"workspace,omitempty"`
	KnownHosts string `json:"knownHosts,omitempty"`
	Name       string `json:"name,omitempty"`
	Runtime    string `json:"runtime,omitempty"`
	// Backend is a substrate backend of captain's config.
	Backend string `json:"backend,omitempty"`
	// Host, Port and System are the inputs of provisioning a new ssh runner:
	// the bootstrap [user@]host[:sshport], the gavel ssh port and whether the
	// service is a root one. An existing ssh runner is edited through URL.
	DashboardPort uint16   `json:"dashboardPort,omitempty"`
	Host          string   `json:"host,omitempty"`
	Port          int      `json:"port,omitempty"`
	System        bool     `json:"system,omitempty"`
	URL           string   `json:"url,omitempty"`
	Identity      string   `json:"identity,omitempty"`
	Image         string   `json:"image,omitempty"`
	Network       string   `json:"network,omitempty"`
	Volumes       []string `json:"volumes,omitempty"`
	// Cluster is a kubeconfig context or a connection:// ref.
	Cluster     string            `json:"cluster,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
	WorkDir     string            `json:"workdir,omitempty"`
	SyncMode    string            `json:"syncMode,omitempty"`
	SyncDown    []string          `json:"syncDown,omitempty"`
	SyncExclude []string          `json:"syncExclude,omitempty"`
	EnvForward  []string          `json:"envForward,omitempty"`
	EnvSet      map[string]string `json:"envSet,omitempty"`
	// Kubernetes requests and limits; NewRunnerForm fills them with the
	// effective values, so the defaults show and are written.
	CPURequest              string `json:"cpuRequest,omitempty"`
	CPULimit                string `json:"cpuLimit,omitempty"`
	MemoryRequest           string `json:"memoryRequest,omitempty"`
	MemoryLimit             string `json:"memoryLimit,omitempty"`
	EphemeralStorageRequest string `json:"ephemeralStorageRequest,omitempty"`
	EphemeralStorageLimit   string `json:"ephemeralStorageLimit,omitempty"`
	// Tools are kubernetes tools as name=image#/path/in/image.
	Tools []string `json:"tools,omitempty"`
}

// NewRunnerForm is the form showing r, with the work dir, sync mode and down
// paths at their effective values.
func NewRunnerForm(r RemoteRunner) RunnerForm {
	f := RunnerForm{WorkDir: r.Root(), SyncMode: r.SyncMode(), SyncDown: r.DownPaths(),
		SyncExclude: r.Sync.Exclude, EnvForward: r.Env.Forward, EnvSet: r.Env.Set}
	k := KubernetesRunner{}
	if r.Kubernetes != nil {
		k = *r.Kubernetes
	}
	res := k.EffectiveResources()
	f.CPURequest, f.MemoryRequest, f.EphemeralStorageRequest = res.Requests.CPU, res.Requests.Memory, res.Requests.EphemeralStorage
	f.CPULimit, f.MemoryLimit, f.EphemeralStorageLimit = res.Limits.CPU, res.Limits.Memory, res.Limits.EphemeralStorage
	switch {
	case r.Proxy != nil:
		f.Runtime, f.URL, f.Identity, f.Workspace = RuntimeProxy, r.Proxy.URL, r.Proxy.Identity, r.Proxy.Workspace
		f.KnownHosts = r.Proxy.KnownHosts
		f.DashboardPort = r.Proxy.DashboardPort
	case r.SSH != nil:
		f.Runtime, f.URL, f.Identity = RuntimeSSH, r.SSH.URL, r.SSH.Identity
		f.DashboardPort = r.SSH.DashboardPort
	case r.HTTPS != nil:
		f.Runtime, f.URL = RuntimeHTTPS, r.HTTPS.URL
	case r.Substrate != nil:
		f.Runtime, f.Backend = RuntimeSubstrate, r.Substrate.Backend
	case r.Docker != nil:
		f.Runtime, f.Image, f.Network, f.Volumes = RuntimeDocker, r.Docker.Image, r.Docker.Network, r.Docker.Volumes
		if r.Docker.Binary == RuntimePodman {
			f.Runtime = RuntimePodman
		}
	case r.Kubernetes != nil:
		f.Runtime, f.Image, f.Namespace, f.Cluster = RuntimeKubernetes, r.Kubernetes.Image, r.Kubernetes.Namespace, r.Kubernetes.Context
		if r.Kubernetes.Connection != "" {
			f.Cluster = r.Kubernetes.Connection
		}
		for _, tool := range r.Kubernetes.Tools {
			f.Tools = append(f.Tools, tool.String())
		}
	}
	return f
}

// Merge is f with every non-empty field of over replacing f's.
func (f RunnerForm) Merge(over RunnerForm) RunnerForm {
	base, top := reflect.ValueOf(&f).Elem(), reflect.ValueOf(over)
	for i := range top.NumField() {
		if !top.Field(i).IsZero() {
			base.Field(i).Set(top.Field(i))
		}
	}
	return f
}

// Missing names the required values f lacks for its runtime.
func (f RunnerForm) Missing() []string {
	switch f.Runtime {
	case "":
		return []string{"runtime"}
	case RuntimeSSH:
		if f.Host == "" && f.URL == "" {
			return []string{"host"}
		}
	case RuntimeProxy, RuntimeHTTPS:
		if f.URL == "" {
			return []string{"url"}
		}
	case RuntimeSubstrate:
		if f.Backend == "" {
			return []string{"backend"}
		}
	default:
		if f.Image == "" {
			return []string{"image"}
		}
	}
	return nil
}

// Runner is base with f applied: base keeps the fields the form does not
// show (service account, node selector, known_hosts, ui host), and values
// equal to the defaults are left unset. A new ssh runner is provisioned, not
// written from a form, so ssh needs a URL.
func (f RunnerForm) Runner(base RemoteRunner) (RemoteRunner, error) {
	r := base
	r.Proxy = nil
	r.SSH, r.HTTPS, r.Docker, r.Kubernetes, r.Substrate = nil, nil, nil, nil, nil
	switch f.Runtime {
	case RuntimeSSH:
		if f.URL == "" {
			return RemoteRunner{}, fmt.Errorf("runtime ssh: url is required; add a new ssh runner with gavel remote add <name> <[user@]host[:sshport]>")
		}
		s := SSHRunner{}
		if base.SSH != nil {
			s = *base.SSH
		}
		s.URL, s.Identity = f.URL, f.Identity
		s.DashboardPort = f.DashboardPort
		r.SSH = &s
	case RuntimeProxy:
		p := ProxyRunner{}
		if base.Proxy != nil {
			p = *base.Proxy
		}
		p.Workspace, p.URL, p.Identity = f.Workspace, f.URL, f.Identity
		p.KnownHosts = f.KnownHosts
		p.DashboardPort = f.DashboardPort
		r.Proxy = &p
	case RuntimeHTTPS:
		r.HTTPS = &HTTPSRunner{URL: f.URL}
	case RuntimeSubstrate:
		r.Substrate = &SubstrateRunner{Backend: f.Backend}
	case RuntimeDocker, RuntimePodman:
		r.Docker = f.docker(base.Docker)
	case RuntimeKubernetes:
		k, err := f.kubernetes(base.Kubernetes)
		if err != nil {
			return RemoteRunner{}, err
		}
		r.Kubernetes = k
	default:
		return RemoteRunner{}, fmt.Errorf("runtime %q: want ssh, https, docker, podman, kubernetes, proxy or substrate", f.Runtime)
	}
	r.WorkDir = unlessDefault(f.WorkDir, defaultRunnerRoot)
	r.Sync = RemoteRunnerSync{Mode: unlessDefault(f.SyncMode, SyncAuto), Exclude: f.SyncExclude, Down: f.SyncDown}
	if slices.Equal(f.SyncDown, RemoteRunner{}.DownPaths()) {
		r.Sync.Down = nil
	}
	r.Env = RemoteEnv{Forward: f.EnvForward, Set: f.EnvSet}
	if len(f.EnvSet) == 0 {
		r.Env.Set = nil
	}
	return r, nil
}

func (f RunnerForm) docker(base *DockerRunner) *DockerRunner {
	d := DockerRunner{}
	if base != nil {
		d = *base
	}
	d.Image, d.Network, d.Volumes, d.Binary = f.Image, f.Network, f.Volumes, ""
	if f.Runtime == RuntimePodman {
		d.Binary = RuntimePodman
	}
	return &d
}

func (f RunnerForm) kubernetes(base *KubernetesRunner) (*KubernetesRunner, error) {
	k := KubernetesRunner{}
	if base != nil {
		k = *base
	}
	k.Image, k.Namespace, k.Context, k.Connection, k.Tools = f.Image, f.Namespace, f.Cluster, "", nil
	for _, spec := range f.Tools {
		tool, err := ParseKubernetesTool(spec)
		if err != nil {
			return nil, err
		}
		k.Tools = append(k.Tools, tool)
	}
	k.Resources = KubernetesResources{
		Requests: ResourceList{CPU: f.CPURequest, Memory: f.MemoryRequest, EphemeralStorage: f.EphemeralStorageRequest},
		Limits:   ResourceList{CPU: f.CPULimit, Memory: f.MemoryLimit, EphemeralStorage: f.EphemeralStorageLimit},
	}
	if strings.HasPrefix(f.Cluster, connectionRefPrefix) {
		k.Context, k.Connection = "", f.Cluster
	}
	return &k, nil
}

func unlessDefault(value, def string) string {
	if value == def {
		return ""
	}
	return value
}

// Values is f as the values of a RunnerFormSchema form.
func (f RunnerForm) Values() (map[string]any, error) {
	data, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	var values map[string]any
	return values, json.Unmarshal(data, &values)
}

// ParseRunnerForm reads the values a RunnerFormSchema form returns; a key the
// form does not declare is an error.
func ParseRunnerForm(values map[string]any) (RunnerForm, error) {
	data, err := json.Marshal(values)
	if err != nil {
		return RunnerForm{}, fmt.Errorf("runner form: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var f RunnerForm
	if err := decoder.Decode(&f); err != nil {
		return RunnerForm{}, fmt.Errorf("runner form: %w", err)
	}
	return f, nil
}
