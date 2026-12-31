package verify

import (
	"encoding/json"

	"github.com/flanksource/clicky/schemaform"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("runner form", func() {
	const (
		image  = "ghcr.io/acme/runner:1"
		sshURL = "ssh://me@builder.example:2222/acme/app"
	)
	defaults := NewRunnerForm(RemoteRunner{})

	DescribeTable("maps a filled form to the runner it writes, dropping values equal to the defaults",
		func(form RunnerForm, want RemoteRunner) {
			Expect(defaults.Merge(form).Runner(RemoteRunner{})).To(Equal(want))
		},
		Entry("podman with docker-only fields",
			RunnerForm{Runtime: RuntimePodman, Image: image, Network: "host", Volumes: []string{"/cache:/cache"}, Namespace: "ignored"},
			RemoteRunner{Docker: &DockerRunner{Image: image, Binary: "podman", Network: "host", Volumes: []string{"/cache:/cache"}}}),
		Entry("kubernetes on a catalog connection",
			RunnerForm{Runtime: RuntimeKubernetes, Image: image, Cluster: "connection://ops/k8s", Namespace: "ci", Network: "ignored"},
			RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Connection: "connection://ops/k8s", Namespace: "ci", Resources: DefaultKubernetesResources}}),
		Entry("kubernetes on a kubeconfig context with sync and env",
			RunnerForm{Runtime: RuntimeKubernetes, Image: image, Cluster: "kind-dev", WorkDir: "/w", SyncMode: SyncGit,
				SyncDown: []string{"out/**"}, SyncExclude: []string{"node_modules/"}, EnvForward: []string{"GITHUB_*"}, EnvSet: map[string]string{"CI": "true"}},
			RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Context: "kind-dev", Resources: DefaultKubernetesResources}, WorkDir: "/w",
				Sync: RemoteRunnerSync{Mode: SyncGit, Down: []string{"out/**"}, Exclude: []string{"node_modules/"}},
				Env:  RemoteEnv{Forward: []string{"GITHUB_*"}, Set: map[string]string{"CI": "true"}}}),
		Entry("kubernetes with a tool", RunnerForm{Runtime: RuntimeKubernetes, Image: image, Tools: []string{"acme-cli=registry.example/acme/tool:v1#/usr/local/bin/acme-cli"}},
			RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Resources: DefaultKubernetesResources,
				Tools: []KubernetesTool{{Name: "acme-cli", Image: "registry.example/acme/tool:v1", Path: "/usr/local/bin/acme-cli"}}}}),
		Entry("substrate", RunnerForm{Runtime: RuntimeSubstrate, Backend: "dev"},
			RemoteRunner{Substrate: &SubstrateRunner{Backend: "dev"}}),
		Entry("https with env", RunnerForm{Runtime: RuntimeHTTPS, URL: "https://ci.example/gavel", EnvForward: []string{"CI"}},
			RemoteRunner{HTTPS: &HTTPSRunner{URL: "https://ci.example/gavel"}, Env: RemoteEnv{Forward: []string{"CI"}}}),
	)

	It("edits an ssh runner's url and identity, keeping its known_hosts", func() {
		existing := RemoteRunner{SSH: &SSHRunner{URL: sshURL, KnownHosts: "~/.gavel/known_hosts", DashboardPort: 58817}}
		got, err := NewRunnerForm(existing).Merge(RunnerForm{Identity: "~/.ssh/ci"}).Runner(existing)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(RemoteRunner{SSH: &SSHRunner{URL: sshURL, Identity: "~/.ssh/ci", KnownHosts: "~/.gavel/known_hosts", DashboardPort: 58817}}))
	})

	It("refuses to write a new ssh runner without provisioning it", func() {
		_, err := defaults.Merge(RunnerForm{Runtime: RuntimeSSH, Host: "me@builder.example"}).Runner(RemoteRunner{})
		Expect(err).To(MatchError(ContainSubstring("add a new ssh runner with gavel remote add <name> <[user@]host[:sshport]>")))
	})

	It("edits a runner without losing the fields the form does not show, writing its effective resources", func() {
		existing := RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Namespace: "ci", ServiceAccount: "runner",
			Resources: KubernetesResources{Limits: ResourceList{CPU: "4"}}, NodeSelector: map[string]string{"pool": "ci"}}, Sync: RemoteRunnerSync{Mode: SyncRsync}}
		edited := NewRunnerForm(existing).Merge(RunnerForm{Image: image + "-next"})
		want := existing
		want.Kubernetes = &KubernetesRunner{Image: image + "-next", Namespace: "ci", ServiceAccount: "runner",
			Resources:    KubernetesResources{Requests: ResourceList{CPU: "100m", Memory: "128Mi"}, Limits: ResourceList{CPU: "4", Memory: "8Gi", EphemeralStorage: "20Gi"}},
			NodeSelector: map[string]string{"pool": "ci"}}
		Expect(edited.Runner(existing)).To(Equal(want))
	})

	It("prefills the kubernetes resources with their defaults and writes the values entered", func() {
		Expect([]string{defaults.CPURequest, defaults.CPULimit, defaults.MemoryRequest, defaults.MemoryLimit, defaults.EphemeralStorageRequest, defaults.EphemeralStorageLimit}).
			To(Equal([]string{"100m", "2", "128Mi", "8Gi", "", "20Gi"}))
		got, err := defaults.Merge(RunnerForm{Runtime: RuntimeKubernetes, Image: image, CPULimit: "4", EphemeralStorageRequest: "5Gi"}).Runner(RemoteRunner{})
		Expect(err).NotTo(HaveOccurred())
		Expect(got.Kubernetes.Resources).To(Equal(KubernetesResources{
			Requests: ResourceList{CPU: "100m", Memory: "128Mi", EphemeralStorage: "5Gi"},
			Limits:   ResourceList{CPU: "4", Memory: "8Gi", EphemeralStorage: "20Gi"},
		}))
	})

	It("refuses an unknown runtime", func() {
		_, err := RunnerForm{Runtime: "lxc", Image: image}.Runner(RemoteRunner{})
		Expect(err).To(MatchError(`runtime "lxc": want ssh, https, docker, podman, kubernetes, proxy or substrate`))
	})

	It("names the required values a form lacks for its runtime", func() {
		Expect([][]string{RunnerForm{}.Missing(), RunnerForm{Runtime: RuntimeDocker}.Missing(), RunnerForm{Runtime: RuntimeDocker, Image: image}.Missing(),
			RunnerForm{Runtime: RuntimeSSH}.Missing(), RunnerForm{Runtime: RuntimeSSH, URL: sshURL}.Missing(), RunnerForm{Runtime: RuntimeHTTPS}.Missing()}).
			To(Equal([][]string{{"runtime"}, {"image"}, nil, {"host"}, nil, {"url"}}))
	})

	It("reads the values a schema form returns, refusing unknown keys", func() {
		form, err := ParseRunnerForm(map[string]any{"name": "builder", "runtime": "ssh", "host": "me@builder.example", "port": float64(2222), "system": true})
		Expect(err).NotTo(HaveOccurred())
		Expect(form).To(Equal(RunnerForm{Name: "builder", Runtime: RuntimeSSH, Host: "me@builder.example", Port: 2222, System: true}))
		_, err = ParseRunnerForm(map[string]any{"runtime": "docker", "replicas": 2})
		Expect(err).To(MatchError(ContainSubstring(`"replicas"`)))
	})

	DescribeTable("shows and requires the fields of the chosen runtime only",
		func(edit bool, runtime string, wantKeys []string, wantRequired []string) {
			raw := RunnerFormSchema(RunnerFormOptions{AskName: true, Edit: edit,
				Clusters: []RunnerFormChoice{{Value: "kind-dev", Label: "kind-dev (kubeconfig context)"}}})
			schema, err := schemaform.Parse(raw)
			Expect(err).NotTo(HaveOccurred())
			effective := schemaform.Effective(schema, map[string]any{"runtime": runtime})
			Expect([][]string{effective.Keys, effective.Required}).To(HaveExactElements(ConsistOf(wantKeys), ConsistOf(wantRequired)))
		},
		Entry("a new ssh runner", false, RuntimeSSH, []string{"name", "runtime", "host", "port", "system", "identity"}, []string{"name", "runtime", "host"}),
		Entry("an ssh runner edited", true, RuntimeSSH, []string{"name", "runtime", "url", "identity", "dashboardPort", "syncDown", "envForward", "envSet"}, []string{"name", "runtime", "url"}),
		Entry("substrate", false, RuntimeSubstrate, []string{"name", "runtime", "backend", "workdir", "syncMode", "syncDown", "syncExclude", "envForward", "envSet"}, []string{"name", "runtime", "backend"}),
		Entry("https", false, RuntimeHTTPS, []string{"name", "runtime", "url", "envForward", "envSet"}, []string{"name", "runtime", "url"}),
		Entry("docker", false, RuntimeDocker, append(containerFormKeys(), "network", "volumes"), []string{"name", "runtime", "image"}),
		Entry("podman", false, RuntimePodman, append(containerFormKeys(), "network", "volumes"), []string{"name", "runtime", "image"}),
		Entry("kubernetes", false, RuntimeKubernetes, append(containerFormKeys(), "cluster", "namespace",
			"cpuRequest", "cpuLimit", "memoryRequest", "memoryLimit", "ephemeralStorageRequest", "ephemeralStorageLimit", "tools"), []string{"name", "runtime", "image"}),
	)

	It("offers the detected clusters and takes its descriptions from the config schema", func() {
		var schema struct {
			Properties map[string]map[string]any `json:"properties"`
			AllOf      []struct {
				Then struct {
					Properties map[string]map[string]any `json:"properties"`
				} `json:"then"`
			} `json:"allOf"`
		}
		Expect(json.Unmarshal(RunnerFormSchema(RunnerFormOptions{Clusters: []RunnerFormChoice{
			{Value: "kind-dev", Label: "kind-dev (kubeconfig context)"}, {Value: "connection://k8s", Label: "k8s (connection)"}}}), &schema)).To(Succeed())
		kubernetes := schema.AllOf[3].Then.Properties
		Expect([]any{kubernetes["cluster"]["enum"], kubernetes["cluster"]["x-enum-labels"], kubernetes["workdir"]["description"],
			kubernetes["ephemeralStorageLimit"]["default"], schema.Properties["name"]}).To(Equal([]any{
			[]any{"kind-dev", "connection://k8s"},
			map[string]any{"kind-dev": "kind-dev (kubeconfig context)", "connection://k8s": "k8s (connection)"},
			"Absolute remote root of a docker, kubernetes or substrate runner; the workspace syncs to <workdir>/src. An ssh runner manages its own workspaces.",
			"20Gi",
			map[string]any(nil),
		}))
	})
})

func containerFormKeys() []string {
	return []string{"name", "runtime", "image", "workdir", "syncMode", "syncDown", "syncExclude", "envForward", "envSet"}
}
