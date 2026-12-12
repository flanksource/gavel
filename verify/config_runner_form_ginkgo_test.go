package verify

import (
	"encoding/json"

	"github.com/flanksource/clicky/schemaform"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("target form", func() {
	const image = "ghcr.io/acme/runner:1"
	defaults := NewTargetForm(RemoteTarget{})

	DescribeTable("maps a filled form to the target it writes, dropping values equal to the defaults",
		func(form TargetForm, want RemoteTarget) {
			Expect(defaults.Merge(form).Target(RemoteTarget{})).To(Equal(want))
		},
		Entry("podman with docker-only fields",
			TargetForm{Runtime: RuntimePodman, Image: image, Network: "host", Volumes: []string{"/cache:/cache"}, Namespace: "ignored"},
			RemoteTarget{Docker: &DockerTarget{Image: image, Binary: "podman", Network: "host", Volumes: []string{"/cache:/cache"}}}),
		Entry("kubernetes on a catalog connection",
			TargetForm{Runtime: RuntimeKubernetes, Image: image, Cluster: "connection://ops/k8s", Namespace: "ci", Network: "ignored"},
			RemoteTarget{Kubernetes: &KubernetesTarget{Image: image, Connection: "connection://ops/k8s", Namespace: "ci"}}),
		Entry("kubernetes on a kubeconfig context with sync and env",
			TargetForm{Runtime: RuntimeKubernetes, Image: image, Cluster: "kind-dev", WorkDir: "/w", SyncMode: SyncGit,
				SyncDown: []string{"out/**"}, SyncExclude: []string{"node_modules/"}, EnvForward: []string{"GITHUB_*"}, EnvSet: map[string]string{"CI": "true"}},
			RemoteTarget{Kubernetes: &KubernetesTarget{Image: image, Context: "kind-dev"}, WorkDir: "/w",
				Sync: RemoteTargetSync{Mode: SyncGit, Down: []string{"out/**"}, Exclude: []string{"node_modules/"}},
				Env:  RemoteEnv{Forward: []string{"GITHUB_*"}, Set: map[string]string{"CI": "true"}}}),
	)

	It("edits a target without losing the fields the form does not show", func() {
		existing := RemoteTarget{Kubernetes: &KubernetesTarget{Image: image, Namespace: "ci", ServiceAccount: "runner",
			Resources: TargetResources{CPU: "2"}, NodeSelector: map[string]string{"pool": "ci"}}, Sync: RemoteTargetSync{Mode: SyncRsync}}
		edited := NewTargetForm(existing).Merge(TargetForm{Image: image + "-next"})
		want := existing
		want.Kubernetes = &KubernetesTarget{Image: image + "-next", Namespace: "ci", ServiceAccount: "runner",
			Resources: TargetResources{CPU: "2"}, NodeSelector: map[string]string{"pool": "ci"}}
		Expect(edited.Target(existing)).To(Equal(want))
	})

	It("refuses an unknown runtime", func() {
		_, err := TargetForm{Runtime: "lxc", Image: image}.Target(RemoteTarget{})
		Expect(err).To(MatchError(`runtime "lxc": want docker, podman or kubernetes`))
	})

	It("names the required values a form lacks", func() {
		Expect([][]string{TargetForm{}.Missing(), TargetForm{Runtime: RuntimeDocker}.Missing(), TargetForm{Runtime: RuntimeDocker, Image: image}.Missing()}).
			To(Equal([][]string{{"runtime", "image"}, {"image"}, nil}))
	})

	It("reads the values a schema form returns, refusing unknown keys", func() {
		form, err := ParseTargetForm(map[string]any{"name": "pod", "runtime": "kubernetes", "image": image, "cluster": "kind-dev",
			"syncDown": []any{".gavel/", "out/**"}, "envSet": map[string]any{"CI": "true"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(form).To(Equal(TargetForm{Name: "pod", Runtime: RuntimeKubernetes, Image: image, Cluster: "kind-dev",
			SyncDown: []string{".gavel/", "out/**"}, EnvSet: map[string]string{"CI": "true"}}))
		_, err = ParseTargetForm(map[string]any{"runtime": "docker", "replicas": 2})
		Expect(err).To(MatchError(ContainSubstring(`"replicas"`)))
	})

	DescribeTable("shows the fields of the chosen runtime only",
		func(runtime string, want []string) {
			raw := TargetFormSchema(TargetFormOptions{AskName: true,
				Clusters: []TargetFormChoice{{Value: "kind-dev", Label: "kind-dev (kubeconfig context)"}}})
			schema, err := schemaform.Parse(raw)
			Expect(err).NotTo(HaveOccurred())
			Expect(schemaform.Effective(schema, map[string]any{"runtime": runtime}).Keys).To(ConsistOf(want))
		},
		Entry("docker", RuntimeDocker, append(targetFormCommonKeys(), "network", "volumes")),
		Entry("podman", RuntimePodman, append(targetFormCommonKeys(), "network", "volumes")),
		Entry("kubernetes", RuntimeKubernetes, append(targetFormCommonKeys(), "cluster", "namespace")),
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
		Expect(json.Unmarshal(TargetFormSchema(TargetFormOptions{Clusters: []TargetFormChoice{
			{Value: "kind-dev", Label: "kind-dev (kubeconfig context)"}, {Value: "connection://k8s", Label: "k8s (connection)"}}}), &schema)).To(Succeed())
		cluster := schema.AllOf[1].Then.Properties["cluster"]
		Expect([]any{cluster["enum"], cluster["x-enum-labels"], schema.Properties["workdir"]["description"], schema.Properties["name"]}).To(Equal([]any{
			[]any{"kind-dev", "connection://k8s"},
			map[string]any{"kind-dev": "kind-dev (kubeconfig context)", "connection://k8s": "k8s (connection)"},
			"Absolute remote root; the workspace syncs to <workdir>/src.",
			map[string]any(nil),
		}))
	})
})

func targetFormCommonKeys() []string {
	return []string{"name", "runtime", "image", "workdir", "syncMode", "syncDown", "syncExclude", "envForward", "envSet"}
}
