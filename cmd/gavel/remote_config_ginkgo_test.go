package main

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/verify"
)

var _ = Describe("remote add, edit and rm", func() {
	const (
		image    = "golang:1.24"
		httpsURL = "https://ci.example/gavel"
	)
	var path string
	BeforeEach(func() {
		path = filepath.Join(os.Getenv("HOME"), verify.GavelConfigFileName)
	})
	read := func(name string) verify.RemoteRunner {
		GinkgoHelper()
		r, found, err := verify.ReadRunner(path, name)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue(), "remote runner %s in %s", name, path)
		return r
	}
	add := func(opts RemoteAddOptions) error {
		opts.Yes = true
		_, err := runRemoteAdd(context.Background(), opts)
		return err
	}
	edit := func(opts RemoteAddOptions) error {
		opts.Yes = true
		_, err := runRemoteEdit(context.Background(), RemoteEditOptions(opts))
		return err
	}

	DescribeTable("writes a runner of each configured runtime from flags alone, without asking",
		func(opts RemoteAddOptions, want verify.RemoteRunner) {
			opts.Args = []string{"r1"}
			Expect(add(opts)).To(Succeed())
			Expect(read("r1")).To(Equal(want))
		},
		Entry("podman", RemoteAddOptions{Runtime: "podman", Image: image, Volume: []string{"/cache:/cache"},
			SyncDown: []string{".gavel/", "out/**"}, EnvSet: []string{"MODE=a=b"}, Workdir: "/workspace"},
			verify.RemoteRunner{Docker: &verify.DockerRunner{Image: image, Binary: "podman", Volumes: []string{"/cache:/cache"}},
				Sync: verify.RemoteRunnerSync{Down: []string{".gavel/", "out/**"}}, Env: verify.RemoteEnv{Set: map[string]string{"MODE": "a=b"}}}),
		Entry("kubernetes", RemoteAddOptions{Runtime: "kubernetes", Image: image, Context: "kind-dev", Namespace: "ci", CPULimit: "4"},
			verify.RemoteRunner{Kubernetes: &verify.KubernetesRunner{Image: image, Context: "kind-dev", Namespace: "ci", Resources: verify.KubernetesResources{
				Requests: verify.ResourceList{CPU: "100m", Memory: "128Mi"}, Limits: verify.ResourceList{CPU: "4", Memory: "8Gi", EphemeralStorage: "20Gi"}}}}),
		Entry("substrate", RemoteAddOptions{Runtime: "substrate", Backend: "dev"},
			verify.RemoteRunner{Substrate: &verify.SubstrateRunner{Backend: "dev"}}),
		Entry("https", RemoteAddOptions{Runtime: "https", URL: httpsURL, EnvForward: []string{"CI"}},
			verify.RemoteRunner{HTTPS: &verify.HTTPSRunner{URL: httpsURL}, Env: verify.RemoteEnv{Forward: []string{"CI"}}}),
	)

	It("changes a dashboard port only to a valid one, and keeps it when none is given", func() {
		Expect(verify.UpsertRunner(path, "builder", verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://builder.example:2222/acme/app", DashboardPort: 58817}})).To(Succeed())
		port := func(n int) *int { return &n }
		for _, refused := range []int{-1, 0, 65536} {
			Expect(edit(RemoteAddOptions{Args: []string{"builder"}, DashboardPort: port(refused)})).To(MatchError(ContainSubstring("want a port from 1 to 65535")))
		}
		Expect(edit(RemoteAddOptions{Args: []string{"builder"}, Identity: "~/.ssh/ci"})).To(Succeed())
		Expect(read("builder").SSH.DashboardPort).To(BeEquivalentTo(58817))
		Expect(edit(RemoteAddOptions{Args: []string{"builder"}, DashboardPort: port(58818)})).To(Succeed())
		Expect(read("builder").SSH.DashboardPort).To(BeEquivalentTo(58818))
	})

	It("refuses to add over an existing runner unless --force replaces it", func() {
		Expect(add(RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker", Image: image, Network: "host"})).To(Succeed())
		Expect(add(RemoteAddOptions{Args: []string{"linux"}, Runtime: "https", URL: httpsURL})).
			To(MatchError(ContainSubstring("remote runner linux is already in " + path)))
		Expect(read("linux")).To(Equal(verify.RemoteRunner{Docker: &verify.DockerRunner{Image: image, Network: "host"}}))

		Expect(add(RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker", Image: image + "-next", Force: true})).To(Succeed())
		Expect(read("linux")).To(Equal(verify.RemoteRunner{Docker: &verify.DockerRunner{Image: image + "-next"}}))
	})

	It("edits only the values given as flags, including an ssh runner's identity", func() {
		Expect(add(RemoteAddOptions{Args: []string{"pods"}, Runtime: "kubernetes", Image: image, Context: "kind-dev",
			Namespace: "ci", SyncMode: "git", MemoryLimit: "16Gi", EphemeralStorageRequest: "1Gi"})).To(Succeed())
		Expect(edit(RemoteAddOptions{Args: []string{"pods"}, Connection: "connection://k8s"})).To(Succeed())
		Expect(read("pods")).To(Equal(verify.RemoteRunner{
			Kubernetes: &verify.KubernetesRunner{Image: image, Connection: "connection://k8s", Namespace: "ci", Resources: verify.KubernetesResources{
				Requests: verify.ResourceList{CPU: "100m", Memory: "128Mi", EphemeralStorage: "1Gi"},
				Limits:   verify.ResourceList{CPU: "2", Memory: "16Gi", EphemeralStorage: "20Gi"},
			}},
			Sync: verify.RemoteRunnerSync{Mode: verify.SyncGit},
		}))

		ssh := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://me@builder.example:2222/acme/app", KnownHosts: "~/.gavel/known_hosts"}}
		Expect(verify.UpsertRunner(path, "builder", ssh)).To(Succeed())
		Expect(edit(RemoteAddOptions{Args: []string{"builder"}, Identity: "~/.ssh/ci", EnvForward: []string{"CI"}})).To(Succeed())
		ssh.SSH.Identity, ssh.Env = "~/.ssh/ci", verify.RemoteEnv{Forward: []string{"CI"}}
		Expect(read("builder")).To(Equal(ssh))
	})

	It("writes kubernetes tools from --tool and keeps them through an edit of another field", func() {
		const tool = "acme-cli=registry.example:5000/acme/tool:v1#/usr/local/bin/acme-cli"
		Expect(add(RemoteAddOptions{Args: []string{"pods"}, Runtime: "kubernetes", Image: image, Tool: []string{tool}})).To(Succeed())
		Expect(edit(RemoteAddOptions{Args: []string{"pods"}, Namespace: "ci"})).To(Succeed())
		Expect(read("pods").Kubernetes.Tools).To(Equal([]verify.KubernetesTool{
			{Name: "acme-cli", Image: "registry.example:5000/acme/tool:v1", Path: "/usr/local/bin/acme-cli"}}))
	})

	DescribeTable("fails rather than asking or writing a flag the runtime ignores",
		func(opts RemoteAddOptions, isEdit bool, wantErr string) {
			var err error
			if isEdit {
				err = edit(opts)
			} else {
				err = add(opts)
			}
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
			Expect(path).NotTo(BeAnExistingFile())
		},
		Entry("no runtime", RemoteAddOptions{Args: []string{"linux"}}, false, "set --runtime"),
		Entry("no image", RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker"}, false, "set --image"),
		Entry("no https url", RemoteAddOptions{Args: []string{"hosted"}, Runtime: "https"}, false, "set --url"),
		Entry("ssh without a host", RemoteAddOptions{Args: []string{"builder"}, Runtime: "ssh"}, false, "usage: gavel remote add builder <[user@]host[:sshport]>"),
		Entry("no name", RemoteAddOptions{Runtime: "docker", Image: image}, false, "usage: gavel remote add <name>"),
		Entry("a host for a container", RemoteAddOptions{Args: []string{"linux", "me@builder.example"}, Runtime: "docker"}, false, "a host argument is only for ssh runners"),
		Entry("container flags for ssh", RemoteAddOptions{Args: []string{"builder", "me@builder.example"}, Image: image, Project: true}, false, "--image, --project: not for new ssh runners"),
		Entry("ssh flags for docker", RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker", Image: image, System: true, Port: 2222}, false, "--port, --system: not for docker runners"),
		Entry("docker flags for kubernetes", RemoteAddOptions{Args: []string{"pods"}, Runtime: "kubernetes", Image: image, Network: "host"}, false, "--network: not for kubernetes runners"),
		Entry("start for https", RemoteAddOptions{Args: []string{"hosted"}, Runtime: "https", URL: httpsURL, Start: true}, false, "--start: not for https runners"),
		Entry("an invalid value", RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker", Image: image, SyncMode: "scp"}, false, `sync.mode "scp"`),
		Entry("a tool for docker", RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker", Image: image, Tool: []string{"x=img#/x"}}, false, "--tool: not for docker runners"),
		Entry("a tool without a path", RemoteAddOptions{Args: []string{"pods"}, Runtime: "kubernetes", Image: image, Tool: []string{"x=img:1"}}, false,
			`--tool: tool "x=img:1": want name=image#/absolute/path/in/image`),
		Entry("both cluster flags", RemoteAddOptions{Args: []string{"pods"}, Context: "a", Connection: "connection://b"}, false, "set one of --context and --connection"),
		Entry("editing a missing runner", RemoteAddOptions{Args: []string{"linux"}, Image: image}, true, "no remote runner linux in "),
		Entry("force on edit", RemoteAddOptions{Args: []string{"linux"}, Force: true}, true, "--force is for add"),
	)

	It("removes a container runner from the config and refuses ssh-only flags for it", func() {
		Expect(add(RemoteAddOptions{Args: []string{"linux"}, Runtime: "docker", Image: image})).To(Succeed())
		_, err := runRemoteRemove(context.Background(), RemoteRemoveOptions{Args: []string{"linux"}, Uninstall: true, SSHPort: 22})
		Expect(err).To(MatchError("remote runner linux is docker: --uninstall: only for ssh runners"))
		_, err = runRemoteRemove(context.Background(), RemoteRemoveOptions{Args: []string{"linux"}, SSHPort: 22})
		Expect(err).NotTo(HaveOccurred())
		_, found, err := verify.ReadRunner(path, "linux")
		Expect([]any{found, err}).To(Equal([]any{false, nil}))
	})
})

var _ = Describe("remote verbs on each runner kind", func() {
	DescribeTable("fail naming the kind a verb does not work on",
		func(verb, kind, wantErr string) {
			err := checkVerbKind(verb, "r1", kind)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(wantErr))
		},
		Entry("start on https", "start", verify.RunnerHTTPS, "gavel remote start: runner r1 is https: start works on ssh, docker, kubernetes, substrate runners "+
			"(an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in)"),
		Entry("stop on https", "stop", verify.RunnerHTTPS, "gavel remote stop: runner r1 is https: stop works on ssh, docker, kubernetes, substrate runners "+
			"(an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in)"),
		Entry("update on https", "update", verify.RunnerHTTPS, "gavel remote update: runner r1 is https: update works on ssh, docker, kubernetes, substrate runners "+
			"(an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in)"),
		Entry("sync on https", "sync", verify.RunnerHTTPS, "gavel remote sync: runner r1 is https: sync works on ssh, docker, kubernetes, substrate runners "+
			"(an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in)"),
		Entry("exec on https", "exec", verify.RunnerHTTPS, "gavel remote exec: runner r1 is https: exec works on ssh, docker, kubernetes, substrate runners "+
			"(an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in)"),
		Entry("shell on ssh", "shell", verify.RunnerSSH, "gavel remote shell: runner r1 is ssh: shell works on docker, kubernetes runners (ssh runners run gavel subcommands only)"),
		Entry("shell on https", "shell", verify.RunnerHTTPS, "gavel remote shell: runner r1 is https: shell works on docker, kubernetes runners "+
			"(an https runner is a gavel endpoint gavel test and lint push to, with nothing to start, sync or run commands in)"),
		Entry("exec on ssh reaches its driver", "exec", verify.RunnerSSH, ""),
		Entry("start on ssh reaches its driver", "start", verify.RunnerSSH, ""),
		Entry("shell on kubernetes", "shell", verify.RunnerKubernetes, ""),
		Entry("sync on docker", "sync", verify.RunnerDocker, ""),
	)

	It("refuses update and start on an https runner before contacting anything", func() {
		path := filepath.Join(os.Getenv("HOME"), verify.GavelConfigFileName)
		Expect(verify.UpsertRunner(path, "hosted", verify.RemoteRunner{HTTPS: &verify.HTTPSRunner{URL: "https://ci.example/gavel"}})).To(Succeed())
		_, updateErr := runRemoteUpdate(context.Background(), RemoteUpdateOptions{Args: []string{"hosted"}, SSHPort: 22})
		_, startErr := runRemoteStart(context.Background(), RemoteStartOptions{Args: []string{"hosted"}})
		Expect([]error{updateErr, startErr}).To(HaveExactElements(
			MatchError(ContainSubstring("gavel remote update: runner hosted is https")),
			MatchError(ContainSubstring("gavel remote start: runner hosted is https")),
		))
	})

	It("lists every kind with where it runs, its work dir and sync", func() {
		Expect(runnerRows(map[string]verify.RemoteRunner{
			"builder": {SSH: &verify.SSHRunner{URL: "ssh://builder.example:2222/acme/app", DashboardPort: 58817}},
			"hosted":  {HTTPS: &verify.HTTPSRunner{URL: "https://ci.example/gavel"}},
			"linux":   {Docker: &verify.DockerRunner{Image: "golang:1.24"}, Sync: verify.RemoteRunnerSync{Mode: verify.SyncRsync}},
			"pods":    {Kubernetes: &verify.KubernetesRunner{Image: "golang:1.25"}, WorkDir: "/w"},
		})).To(Equal(RunnerRows{
			{Name: "builder", Kind: "ssh", Where: "ssh://builder.example:2222/acme/app", Sync: "git", DashboardPort: 58817},
			{Name: "hosted", Kind: "https", Where: "https://ci.example/gavel"},
			{Name: "linux", Kind: "docker", Where: "golang:1.24", WorkDir: "/workspace", Sync: "rsync"},
			{Name: "pods", Kind: "kubernetes", Where: "golang:1.25", WorkDir: "/w", Sync: "auto"},
		}))
	})
})
