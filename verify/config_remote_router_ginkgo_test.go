package verify

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote router", func() {
	runners := map[string]RemoteRunner{
		"builder": {SSH: &SSHRunner{URL: "ssh://builder.lan:2222"}},
		"pods":    {Kubernetes: &KubernetesRunner{Image: "acme/runner:1"}, Sync: RemoteRunnerSync{Mode: SyncGit}},
		"unset":   {Docker: &DockerRunner{Image: "acme/runner:1"}},
		"hosted":  {HTTPS: &HTTPSRunner{URL: "https://ci.example/app.git"}},
		"sticky":  {Proxy: &ProxyRunner{SSHRunner: SSHRunner{URL: "ssh://ws@builder.lan:2222/acme/app"}}},
		"mirror":  {Docker: &DockerRunner{Image: "acme/runner:1"}, Sync: RemoteRunnerSync{Mode: SyncRsync}},
	}

	It("layers a repository's router over the home one, field by field", func() {
		home, err := ParseGavelConfig("home.yaml", []byte("remote: {router: {runners: [builder], minGain: 10s}}"))
		Expect(err).NotTo(HaveOccurred())
		repo, err := ParseGavelConfig("repo.yaml", []byte("remote: {router: {when: '!ci'}}"))
		Expect(err).NotTo(HaveOccurred())
		merged := MergeGavelConfig(home, repo).Remote.Router
		Expect(merged).To(Equal(&RemoteRouter{Runners: []string{"builder"}, When: "!ci", MinGain: "10s"}))
		Expect(merged.Gain()).To(Equal(10 * time.Second))
		Expect(RemoteRouter{}.Gain()).To(Equal(DefaultRouterMinGain))
	})

	It("has no pool without a router, and each pooled runner once", func() {
		Expect(RemoteConfig{Runners: runners}.RouterPool()).To(BeEmpty())
		Expect(RemoteConfig{Runners: runners, Router: &RemoteRouter{Runners: []string{"pods", "builder", "pods"}}}.RouterPool()).
			To(Equal([]string{"pods", "builder"}))
	})

	DescribeTable("refuses a pool member it cannot route to", func(name, reason string) {
		_, err := RemoteConfig{Runners: runners, Router: &RemoteRouter{Runners: []string{name}}}.RouterPool()
		Expect(err).To(MatchError(ContainSubstring(reason)))
	},
		Entry("not configured", "missing", `no runner named "missing"`),
		Entry("https", "hosted", "hosted: an https runner reports no load"),
		Entry("proxy", "sticky", "sticky: a proxy runner queues work"),
		Entry("rsync", "mirror", "mirror: set sync.mode: git"),
		Entry("a container left to pick rsync", "unset", "unset: set sync.mode: git"),
	)

	DescribeTable("lets no client name the runner's cache scope, lease or client", func(name string) {
		Expect(ValidateRemoteEnvName(name)).To(MatchError(ContainSubstring("reserved by the runner")))
	},
		Entry(nil, "GAVEL_PREPARE_SCOPE"),
		Entry(nil, "GAVEL_PREPARE_LEASE"),
		Entry(nil, "GAVEL_SERVE_CLIENT"),
	)

	DescribeTable("refuses an invalid config layer", func(source, reason string) {
		_, err := ParseGavelConfig("config.yaml", []byte(source))
		Expect(err).To(MatchError(ContainSubstring(reason)))
	},
		Entry("local in the pool", "remote: {router: {runners: [local]}}", "leave out local"),
		Entry("bad duration", "remote: {router: {minGain: soon}}", `minGain "soon"`),
		Entry("negative duration", "remote: {router: {minGain: -1s}}", `minGain "-1s"`),
		Entry("runner and runners", "remote: {rules: [{runner: a, runners: [b]}]}", `remote rule "#1": set one of runner and runners`),
		Entry("neither", "remote: {rules: [{name: slow, linters: [eslint]}]}", `remote rule "slow": set runner or runners`),
		Entry("a runner named local", "remote: {runners: {local: {docker: {image: x}}}}", "the name means this machine"),
	)
})
