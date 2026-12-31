package serve

import (
	"encoding/json"
	"runtime"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a gavel-proxy builder's ssh listener", func() {
	setenv := func(env map[string]string) {
		for name, value := range env {
			GinkgoT().Setenv(name, value)
		}
	}

	DescribeTable("answers gavel-version as a builder, with what its unit or pod sets",
		func(env map[string]string, want remote.ProxyInfo) {
			setenv(env)
			fixture := newRunFixture()
			fixture.start(fixture.newServer(Options{ProxySocket: "/run/gavel-proxy/control.sock"}))
			stdout, stderr, code := fixture.runRaw(remote.VersionCommand, "")
			Expect([]any{stderr, code}).To(Equal([]any{"", 0}))
			var info remote.RunnerInfo
			Expect(json.Unmarshal([]byte(stdout), &info)).To(Succeed())
			Expect(info.Proxy).To(Equal(&want))
			Expect([]any{info.Protocol, info.OS, info.Arch}).To(Equal([]any{job.ProtocolVersion, runtime.GOOS, runtime.GOARCH}))
		},
		Entry("a host without an API", nil, remote.ProxyInfo{}),
		Entry("a host with an API", map[string]string{ProxyAPIPortEnv: "2224"}, remote.ProxyInfo{APIPort: 2224}),
		Entry("a pod with an API", map[string]string{ProxyAPIPortEnv: "2224", ProxyKubernetesEnv: "true"}, remote.ProxyInfo{APIPort: 2224, Kubernetes: true}),
	)

	DescribeTable("does not start with a value it cannot read",
		func(name, value, want string) {
			setenv(map[string]string{name: value})
			_, err := NewServer(Options{ProxySocket: "/run/gavel-proxy/control.sock", Version: "v1.2.3"})
			Expect(err).To(MatchError(want))
		},
		Entry("a port that is not a number", ProxyAPIPortEnv, "https", `GAVEL_PROXY_API_PORT "https": want a port from 1 to 65535`),
		Entry("a port out of range", ProxyAPIPortEnv, "70000", `GAVEL_PROXY_API_PORT "70000": want a port from 1 to 65535`),
		Entry("an empty port", ProxyAPIPortEnv, "", `GAVEL_PROXY_API_PORT "": want a port from 1 to 65535`),
		Entry("not a boolean", ProxyKubernetesEnv, "yes", `GAVEL_PROXY_KUBERNETES "yes": want true or false`),
	)

	It("is not what a plain runner answers, whatever its environment holds", func() {
		setenv(map[string]string{ProxyAPIPortEnv: "https"})
		server := newRunFixture().newServer(Options{RepoDir: GinkgoT().TempDir(), WorkRoot: GinkgoT().TempDir()})
		DeferCleanup(server.Close)
		Expect(runnerInfo(server.opts).Proxy).To(BeNil())
	})
})
