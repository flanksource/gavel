package verify

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/logger"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote runners", func() {
	const image = "ghcr.io/acme/runner:1"
	sshURL := "ssh://builder.lan:2222/acme/app"
	httpsURL := "https://ci.example/gavel/app.git"
	kubernetesTools := func(tools ...KubernetesTool) RemoteRunner {
		return RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Tools: tools}}
	}

	It("validates a proxy runner and preserves its workspace through form edits", func() {
		cfg := RemoteRunner{Proxy: &ProxyRunner{SSHRunner: SSHRunner{URL: "ssh://ws@builder.lan:2222/acme/app"}, Workspace: "warm"}}
		Expect(cfg.Validate()).To(Succeed())
		Expect(cfg.Kind()).To(Equal("proxy"))
		Expect(NewRunnerForm(cfg).Runtime).To(Equal("proxy"))
		parsed, err := ParseGavelConfig("config.yaml", []byte(`remote:
  runners:
    hosted:
      proxy:
        url: ssh://ws@builder.lan:2222/acme/app
        workspace: warm
        identity: /keys/worker
        knownHosts: /keys/hosts
`))
		Expect(err).NotTo(HaveOccurred())
		cfg.Proxy.Identity = "/keys/worker"
		cfg.Proxy.KnownHosts = "/keys/hosts"
		Expect(parsed.Remote.Runners["hosted"]).To(Equal(cfg))
		edited, err := NewRunnerForm(cfg).Runner(RemoteRunner{})
		Expect(err).NotTo(HaveOccurred())
		Expect(edited.Proxy).To(Equal(cfg.Proxy))
		cfg.Proxy.Workspace = "../escape"
		Expect(cfg.Validate()).To(HaveOccurred())
	})
	It("replaces runners of every kind per name across layers", func() {
		home, err := ParseGavelConfig("home/.gavel.yaml", []byte(`remote:
  runners:
    linux:
      docker: {image: home/runner:1, network: host}
      sync: {mode: rsync, exclude: [node_modules/]}
    pod:
      kubernetes: {namespace: ci, image: home/runner:1}
    builder:
      ssh: {url: "ssh://builder.lan:2222/acme/app", identity: ~/.ssh/home}
`))
		Expect(err).NotTo(HaveOccurred())
		repo, err := ParseGavelConfig("repo/.gavel.yaml", []byte(`remote:
  runners:
    linux:
      docker: {image: repo/runner:2}
      workdir: /work
    hosted:
      https: {url: "https://ci.example/gavel/app.git"}
`))
		Expect(err).NotTo(HaveOccurred())

		Expect(MergeGavelConfig(home, repo).Remote.Runners).To(Equal(map[string]RemoteRunner{
			"linux":   {Docker: &DockerRunner{Image: "repo/runner:2"}, WorkDir: "/work"},
			"pod":     {Kubernetes: &KubernetesRunner{Namespace: "ci", Image: "home/runner:1"}},
			"builder": {SSH: &SSHRunner{URL: sshURL, Identity: "~/.ssh/home"}},
			"hosted":  {HTTPS: &HTTPSRunner{URL: httpsURL}},
		}))
	})

	It("defaults the work dir, sync mode, down paths and linked checkouts", func() {
		runner := RemoteRunner{Docker: &DockerRunner{Image: image}}
		Expect([]any{runner.Root(), runner.SyncMode(), runner.DownPaths(), runner.SyncLinks()}).
			To(Equal([]any{"/workspace", SyncAuto, []string{".gavel/"}, true}))
	})

	It("syncs no linked checkouts when sync.links is false in YAML", func() {
		cfg, err := ParseGavelConfig("repo/.gavel.yaml", []byte(`remote:
  runners:
    linux:
      docker: {image: runner}
      sync: {links: false}
`))
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.Remote.Runners["linux"].SyncLinks()).To(BeFalse())
	})

	It("pulls nothing back when sync.down is an explicit empty list in YAML", func() {
		cfg, err := ParseGavelConfig("repo/.gavel.yaml", []byte(`remote:
  runners:
    linux:
      docker: {image: runner}
      sync: {down: []}
`))
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.Remote.Runners["linux"].DownPaths()).To(BeEmpty())
	})

	It("reports each runner's kind and whether it can run fixture steps", func() {
		type kind struct {
			Kind    string
			CanExec bool
		}
		describe := func(r RemoteRunner) kind { return kind{r.Kind(), r.CanExec()} }
		Expect([]kind{
			describe(RemoteRunner{SSH: &SSHRunner{URL: sshURL}}),
			describe(RemoteRunner{HTTPS: &HTTPSRunner{URL: httpsURL}}),
			describe(RemoteRunner{Docker: &DockerRunner{Image: image}}),
			describe(RemoteRunner{Kubernetes: &KubernetesRunner{Image: image}}),
		}).To(Equal([]kind{{RunnerSSH, true}, {RunnerHTTPS, false}, {RunnerDocker, true}, {RunnerKubernetes, true}}))
	})

	DescribeTable("accepts a valid runner", func(runner RemoteRunner) {
		Expect(runner.Validate()).To(Succeed())
	},
		Entry("ssh", RemoteRunner{SSH: &SSHRunner{URL: sshURL, Identity: "~/.ssh/id"}, Sync: RemoteRunnerSync{Mode: SyncGit, Down: []string{"out/**"}}}),
		Entry("https", RemoteRunner{HTTPS: &HTTPSRunner{URL: httpsURL}}),
		Entry("docker", RemoteRunner{Docker: &DockerRunner{Image: image, Binary: "podman"}, Sync: RemoteRunnerSync{Mode: SyncGit}}),
		Entry("kubernetes", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Connection: "connection://k8s-dev"}, WorkDir: "/w"}),
		Entry("kubernetes on a kubeconfig context", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Context: "kind-dev"}}),
		Entry("kubernetes with tools", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Tools: []KubernetesTool{
			{Name: "acme-cli", Image: "registry.example/acme/tool:v1", Path: "/usr/local/bin/acme-cli"}}}}),
		Entry("doublestar glob down paths", RemoteRunner{Docker: &DockerRunner{Image: image}, Sync: RemoteRunnerSync{Down: []string{"out/**", "*.xml", "reports/**/junit-*.xml", ".gavel/"}}}),
	)

	DescribeTable("rejects an invalid runner", func(runner RemoteRunner, wantErr string) {
		Expect(runner.Validate()).To(MatchError(ContainSubstring(wantErr)))
	},
		Entry("no kind", RemoteRunner{}, "set one of ssh, https, docker, kubernetes or proxy"),
		Entry("two kinds", RemoteRunner{Docker: &DockerRunner{Image: image}, Kubernetes: &KubernetesRunner{Image: image}}, "exactly one of ssh, https, docker, kubernetes or proxy, not docker and kubernetes"),
		Entry("rsync on ssh", RemoteRunner{SSH: &SSHRunner{URL: sshURL}, Sync: RemoteRunnerSync{Mode: SyncRsync}}, "ssh runners sync with git"),
		Entry("workdir on ssh", RemoteRunner{SSH: &SSHRunner{URL: sshURL}, WorkDir: "/w"}, "an ssh runner manages its own workspaces"),
		Entry("ssh url with another scheme", RemoteRunner{SSH: &SSHRunner{URL: httpsURL}}, "scheme must be ssh"),
		Entry("sync on https", RemoteRunner{HTTPS: &HTTPSRunner{URL: httpsURL}, Sync: RemoteRunnerSync{Down: []string{"out/"}}}, "an https runner runs the pushed commit"),
		Entry("workdir on https", RemoteRunner{HTTPS: &HTTPSRunner{URL: httpsURL}, WorkDir: "/w"}, "an https runner runs the pushed commit"),
		Entry("https url with another scheme", RemoteRunner{HTTPS: &HTTPSRunner{URL: sshURL}}, "scheme must be https"),
		Entry("https url without a host", RemoteRunner{HTTPS: &HTTPSRunner{URL: "https:///app.git"}}, "missing host"),
		Entry("docker without image", RemoteRunner{Docker: &DockerRunner{}}, "docker.image is required"),
		Entry("kubernetes without image", RemoteRunner{Kubernetes: &KubernetesRunner{}}, "kubernetes.image is required"),
		Entry("unknown container binary", RemoteRunner{Docker: &DockerRunner{Image: image, Binary: "nerdctl"}}, `docker.binary "nerdctl"`),
		Entry("unknown sync mode", RemoteRunner{Docker: &DockerRunner{Image: image}, Sync: RemoteRunnerSync{Mode: "scp"}}, `sync.mode "scp"`),
		Entry("relative work dir", RemoteRunner{Docker: &DockerRunner{Image: image}, WorkDir: "work"}, "workdir"),
		Entry("down path escaping the source", RemoteRunner{Docker: &DockerRunner{Image: image}, Sync: RemoteRunnerSync{Down: []string{"../etc"}}}, `sync.down "../etc"`),
		Entry("glob down path escaping the source", RemoteRunner{Docker: &DockerRunner{Image: image}, Sync: RemoteRunnerSync{Down: []string{"out/**/../../.."}}}, "inside the source directory"),
		Entry("malformed glob down path", RemoteRunner{Docker: &DockerRunner{Image: image}, Sync: RemoteRunnerSync{Down: []string{"out/[a-"}}}, "not a valid glob"),
		Entry("kubernetes context and connection", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image, Context: "a", Connection: "connection://b"}}, "one of context and connection"),
		Entry("absolute down path", RemoteRunner{Docker: &DockerRunner{Image: image}, Sync: RemoteRunnerSync{Down: []string{"/etc"}}}, `sync.down "/etc"`),
		Entry("reserved env", RemoteRunner{Docker: &DockerRunner{Image: image}, Env: RemoteEnv{Set: map[string]string{"PATH": "/x"}}}, `"PATH" is reserved`),
		Entry("invalid resource quantity", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image,
			Resources: KubernetesResources{Requests: ResourceList{Memory: "lots"}}}}, `kubernetes.resources.requests.memory "lots"`),
		Entry("request above its explicit limit", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image,
			Resources: KubernetesResources{Requests: ResourceList{EphemeralStorage: "50Gi"}, Limits: ResourceList{EphemeralStorage: "10Gi"}}}},
			"ephemeralStorage request 50Gi is above its limit 10Gi"),
		Entry("request above its explicit cpu limit", RemoteRunner{Kubernetes: &KubernetesRunner{Image: image,
			Resources: KubernetesResources{Requests: ResourceList{CPU: "4"}, Limits: ResourceList{CPU: "2"}}}}, "cpu request 4 is above its limit 2"),
		Entry("sync.exclude on ssh", RemoteRunner{SSH: &SSHRunner{URL: sshURL}, Sync: RemoteRunnerSync{Exclude: []string{"node_modules/"}}}, "sync.exclude: ssh runners sync a git snapshot"),
		Entry("sync.exclude on https", RemoteRunner{HTTPS: &HTTPSRunner{URL: httpsURL}, Sync: RemoteRunnerSync{Exclude: []string{"node_modules/"}}}, "an https runner runs the pushed commit"),
		Entry("tool without a name", kubernetesTools(KubernetesTool{Image: image, Path: "/bin/x"}), `kubernetes.tools[0].name "": lowercase letters`),
		Entry("tool name that is not a DNS label", kubernetesTools(KubernetesTool{Name: "ACME_cli", Image: image, Path: "/bin/x"}), `kubernetes.tools[0].name "ACME_cli"`),
		Entry("tool without an image", kubernetesTools(KubernetesTool{Name: "x", Path: "/bin/x"}), "kubernetes.tools[0].image is required"),
		Entry("tool with a relative path", kubernetesTools(KubernetesTool{Name: "x", Image: image, Path: "bin/x"}), `kubernetes.tools[0].path "bin/x" must be absolute`),
		Entry("two tools of one name", kubernetesTools(KubernetesTool{Name: "x", Image: image, Path: "/bin/x"}, KubernetesTool{Name: "x", Image: image, Path: "/bin/y"}),
			`kubernetes.tools[1].name "x" is already used by kubernetes.tools[0]`),
	)

	DescribeTable("parses a name=image#path tool", func(spec string, want KubernetesTool, wantErr string) {
		got, err := ParseKubernetesTool(spec)
		if wantErr != "" {
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{got, got.String()}).To(Equal([]any{want, spec}))
	},
		Entry("an image with a registry port and tag", "acme-cli=registry.example:5000/acme/tool:v1#/usr/local/bin/acme-cli",
			KubernetesTool{Name: "acme-cli", Image: "registry.example:5000/acme/tool:v1", Path: "/usr/local/bin/acme-cli"}, ""),
		Entry("no path", "acme-cli=registry.example/acme/tool:v1", KubernetesTool{}, `tool "acme-cli=registry.example/acme/tool:v1": want name=image#/absolute/path/in/image`),
		Entry("no name", "registry.example/acme/tool:v1#/bin/tool", KubernetesTool{}, "want name=image#/absolute/path/in/image"),
		Entry("a relative path", "tool=registry.example/acme/tool:v1#bin/tool", KubernetesTool{}, `path "bin/tool" must be absolute`),
	)

	It("raises an unset limit to a request above its default, keeping the default otherwise", func() {
		k := KubernetesRunner{Image: image, Resources: KubernetesResources{Requests: ResourceList{CPU: "4", Memory: "64Mi"}}}
		Expect(RemoteRunner{Kubernetes: &k}.Validate()).To(Succeed())
		Expect(k.EffectiveResources().Limits).To(Equal(ResourceList{CPU: "4", Memory: "8Gi", EphemeralStorage: "20Gi"}))
	})

	It("fills each unset kubernetes resource with its default, keeping the ones set", func() {
		k := KubernetesRunner{Image: image, Resources: KubernetesResources{Requests: ResourceList{Memory: "1Gi"}, Limits: ResourceList{CPU: "8"}}}
		Expect(k.EffectiveResources()).To(Equal(KubernetesResources{
			Requests: ResourceList{CPU: "100m", Memory: "1Gi"},
			Limits:   ResourceList{CPU: "8", Memory: "8Gi", EphemeralStorage: "20Gi"},
		}))
		Expect(KubernetesRunner{}.EffectiveResources()).To(Equal(DefaultKubernetesResources))
	})

	DescribeTable("refuses a config naming a runner that cannot name a container or pod", func(name string) {
		_, err := ParseGavelConfig("repo/.gavel.yaml", []byte("remote:\n  runners:\n    "+name+":\n      docker: {image: runner}\n"))
		Expect(err).To(MatchError(ContainSubstring(`remote runner "` + name + `": a name is lowercase letters, digits and '-'`)))
	},
		Entry("uppercase", "Linux"),
		Entry("underscore", "linux_1"),
		Entry("leading dash", "-linux"),
		Entry("longer than 50 characters", "a123456789b123456789c123456789d123456789e123456789f"),
	)

	It("refuses a config whose runner does not validate, naming it", func() {
		_, err := ParseGavelConfig("repo/.gavel.yaml", []byte("remote:\n  runners:\n    hosted:\n      https: {url: \"https://ci.example/app.git\"}\n      workdir: /w\n"))
		Expect(err).To(MatchError(ContainSubstring("repo/.gavel.yaml: remote runner hosted: sync and workdir")))
	})

	Describe("a shipped top-level url", func() {
		var warnings bytes.Buffer
		BeforeEach(func() {
			warnings.Reset()
			logger.SetOutput(&warnings)
			DeferCleanup(func() { logger.SetOutput(nil) })
		})
		load := func(document string) (GavelConfig, string, error) {
			path := filepath.Join(GinkgoT().TempDir(), GavelConfigFileName)
			Expect(os.WriteFile(path, []byte(document), 0o600)).To(Succeed())
			cfg, err := LoadSingleGavelConfig(path)
			return cfg, path, err
		}

		It("moves under ssh or https by scheme, warning once for the file", func() {
			cfg, path, err := load(`remote:
  runners:
    builder:
      url: ssh://builder.lan:2222/acme/app
      identity: ~/.ssh/id
      knownHosts: ~/.gavel/known_hosts
      uiHost: builder.tail.net
      env: {set: {GOFLAGS: -mod=mod}}
    hosted:
      url: https://ci.example/gavel/app.git
`)
			Expect(err).NotTo(HaveOccurred())
			Expect(cfg.Remote.Runners).To(Equal(map[string]RemoteRunner{
				"builder": {SSH: &SSHRunner{URL: sshURL, Identity: "~/.ssh/id", KnownHosts: "~/.gavel/known_hosts"},
					Env: RemoteEnv{Set: map[string]string{"GOFLAGS": "-mod=mod"}}},
				"hosted": {HTTPS: &HTTPSRunner{URL: httpsURL}},
			}))
			want := path + ": remote.runners.builder, remote.runners.hosted: top-level url is deprecated; " +
				"run gavel remote edit builder, gavel remote edit hosted to rewrite it"
			Expect(warnings.String()).To(ContainSubstring(want))
			Expect(bytes.Count(warnings.Bytes(), []byte("top-level url is deprecated"))).To(Equal(1))
			Expect(warnings.String()).To(ContainSubstring("remote.runners.builder: uiHost is deprecated and ignored"))
			Expect(warnings.String()).NotTo(ContainSubstring("unknown field"))
		})

		DescribeTable("refuses what it cannot translate", func(runner, wantErr string) {
			_, _, err := load("remote:\n  runners:\n    builder:\n" + runner)
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
		},
			Entry("another scheme", "      url: git://builder.lan/app\n", `remote.runners.builder: url "git://builder.lan/app": scheme must be ssh or https`),
			Entry("a url beside a kind", "      url: ssh://builder.lan/app\n      docker: {image: runner}\n", "top-level url cannot be combined with docker"),
			Entry("ssh keys on an https url", "      url: https://ci.example/app.git\n      identity: ~/.ssh/id\n", "identity and knownHosts apply to ssh urls"),
		)
	})
})
