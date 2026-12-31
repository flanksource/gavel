package verify

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a builder's dashboard address", func() {
	const private = "http://builder.lan:58817/PRIVATEPRIVATEPRIVATEPRIVATE/"
	runner := func(dashboard string) RemoteRunner {
		return RemoteRunner{SSH: &SSHRunner{URL: "ssh://me@builder.lan:2223", Proxy: true, Dashboard: dashboard}}
	}

	DescribeTable("must be http(s) with a path, which its error does not repeat", func(raw string, ok bool) {
		err := runner(raw).Validate()
		if ok {
			Expect(err).NotTo(HaveOccurred())
			return
		}
		Expect(err).To(MatchError(And(ContainSubstring("ssh.dashboard: want http(s)://host[:port]/<private path>/"), Not(ContainSubstring("PRIVATE")))))
	},
		Entry("the reported one", private, true),
		Entry("behind https", "https://builds.example/PRIVATE", true),
		Entry("without a path", "http://builder.lan:58817", false),
		Entry("with an empty path", "http://builder.lan:58817/", false),
		Entry("of another scheme", "ssh://builder.lan/PRIVATE/", false),
		Entry("with a query", private+"?x=1", false),
		Entry("unreadable", "http://builder.lan:port/PRIVATE/", false),
	)

	It("is only for a gavel-proxy builder", func() {
		plain := runner(private)
		plain.SSH.Proxy = false
		Expect(plain.Validate()).To(MatchError(ContainSubstring("set ssh.proxy: true too")))
	})

	It("is masked in what is shown, and the config keeps it", func() {
		config := GavelConfig{Remote: RemoteConfig{Runners: map[string]RemoteRunner{"builder": runner(private), "plain": runner("")}}}
		Expect(config.Masked().Remote.Runners).To(Equal(map[string]RemoteRunner{"builder": runner("http://builder.lan:58817/[masked]/"), "plain": runner("")}))
		Expect(config.Remote.Runners["builder"].SSH.Dashboard).To(Equal(private))
		Expect(MaskDashboard(private + "?storage.view=jobs&jobs.id=a")).To(Equal("http://builder.lan:58817/[masked]/?storage.view=jobs&jobs.id=a"))
	})
})
