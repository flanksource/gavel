package verify

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A gavel-proxy builder's settings", func() {
	const sshURL = "ssh://builder.example:2223"

	DescribeTable("are checked", func(s SSHRunner, refusal string) {
		s.URL = sshURL
		err := RemoteRunner{SSH: &s}.Validate()
		if refusal == "" {
			Expect(err).NotTo(HaveOccurred())
			return
		}
		Expect(err).To(MatchError(ContainSubstring(refusal)))
	},
		Entry("a builder reached over ssh", SSHRunner{Proxy: true}, ""),
		Entry("a builder reached over its API", SSHRunner{Proxy: true, API: "https://builder.example:2224"}, ""),
		Entry("an API without a builder", SSHRunner{API: "https://builder.example:2224"}, "set ssh.proxy: true too"),
		Entry("plain http", SSHRunner{Proxy: true, API: "http://builder.example:2224"}, "want https://host[:port]"),
		Entry("a path", SSHRunner{Proxy: true, API: "https://builder.example/api"}, "want https://host[:port]"),
		Entry("credentials", SSHRunner{Proxy: true, API: "https://me:secret@builder.example"}, "want https://host[:port]"),
	)

	It("are not for a hosted workspace runner", func() {
		for _, s := range []SSHRunner{{Proxy: true}, {API: "https://builder.example:2224"}} {
			s.URL = "ssh://ws@builder.example:2222/acme/app"
			Expect(RemoteRunner{Proxy: &ProxyRunner{SSHRunner: s}}.Validate()).To(MatchError(ContainSubstring("only for ssh runners")))
		}
	})

	It("survive an edit of the runner's form", func() {
		existing := RemoteRunner{SSH: &SSHRunner{URL: sshURL, Proxy: true, API: "https://builder.example:2224"}}
		form := NewRunnerForm(existing)
		form.Identity = "~/.ssh/ci"
		edited, err := form.Runner(existing)
		Expect(err).NotTo(HaveOccurred())
		Expect(edited).To(Equal(RemoteRunner{SSH: &SSHRunner{URL: sshURL, Proxy: true, API: "https://builder.example:2224", Identity: "~/.ssh/ci"}}))
	})

	It("can be routed to", func() {
		Expect(RemoteRunner{SSH: &SSHRunner{URL: sshURL, Proxy: true}}.Routable()).To(Succeed())
	})
})
