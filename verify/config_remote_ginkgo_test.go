package verify

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Remote config", func() {
	It("replaces runners per name across layers and appends rules in layer order", func() {
		home, err := parseGavelConfig("home/.gavel.yaml", []byte(`remote:
  runners:
    linux: {ssh: {url: "ssh://home-linux/acme/app", identity: ~/.ssh/home}}
    mac: {ssh: {url: "ssh://mac:2222/app"}}
  rules:
    - {name: home-go, runner: linux, frameworks: [go]}
`))
		Expect(err).NotTo(HaveOccurred())
		repo, err := parseGavelConfig("repo/.gavel.yaml", []byte(`remote:
  runners:
    linux: {ssh: {url: "ssh://repo-linux/acme/app"}}
  rules:
    - {name: repo-lint, runner: mac, linters: [eslint]}
`))
		Expect(err).NotTo(HaveOccurred())

		Expect(MergeGavelConfig(home, repo).Remote).To(Equal(RemoteConfig{
			Runners: map[string]RemoteRunner{
				"linux": {SSH: &SSHRunner{URL: "ssh://repo-linux/acme/app"}},
				"mac":   {SSH: &SSHRunner{URL: "ssh://mac:2222/app"}},
			},
			Rules: []RemoteRule{
				{Name: "home-go", Runner: "linux", Frameworks: []string{"go"}},
				{Name: "repo-lint", Runner: "mac", Linters: []string{"eslint"}},
			},
		}))
	})

	DescribeTable("parses runner urls", func(raw, host string, port int, repo string) {
		gotHost, gotPort, gotRepo, err := SSHRunner{URL: raw}.Parse()
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{gotHost, gotPort, gotRepo}).To(Equal([]any{host, port, repo}))
	},
		Entry("default port, owner/repo", "ssh://runner.example/acme/app", "runner.example", 22, "acme/app"),
		Entry("explicit port, single segment", "ssh://runner.example:2222/app", "runner.example", 2222, "app"),
		Entry("trailing slash", "ssh://10.0.0.5:22/app/", "10.0.0.5", 22, "app"),
		Entry("no repository path: the origin names it", "ssh://runner.example:2222", "runner.example", 2222, ""),
	)

	DescribeTable("rejects invalid runner urls", func(raw, wantErr string) {
		_, _, _, err := SSHRunner{URL: raw}.Parse()
		Expect(err).To(MatchError(ContainSubstring(wantErr)))
	},
		Entry("empty", "", "scheme must be ssh"),
		Entry("wrong scheme", "https://runner.example/app", "scheme must be ssh"),
		Entry("bare owner/repo", "acme/app", "scheme must be ssh"),
		Entry("missing host", "ssh:///app", "missing host"),
		Entry("bad port", "ssh://runner.example:99999/app", "invalid port"),
		Entry("too many segments", "ssh://runner.example/a/b/c", "repository path"),
	)
})
