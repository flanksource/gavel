package remote

import (
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	linux = verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://linux.example/acme/app"}}
	mac   = verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://mac.example:2222/app"}}
)

func remoteConfig(rules ...verify.RemoteRule) verify.RemoteConfig {
	return verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"linux": linux, "mac": mac}, Rules: rules}
}

var _ = Describe("Plan", func() {
	input := PlanInput{
		Frameworks: []string{"go", "vitest"},
		Linters:    []string{"golangci-lint", "eslint"},
		Changed:    []string{"pkg/api/server.go", "ui/src/app.tsx"},
		Env:        map[string]string{"STAGE": "dev"},
		CI:         true,
	}

	DescribeTable("assigns frameworks and linters to runners",
		func(in PlanInput, rules []verify.RemoteRule, want []Assignment) {
			got, err := Plan(remoteConfig(rules...), in)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(want))
		},
		Entry("framework match", input,
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}}},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go"}}}),
		Entry("negative selections leave excluded work for later rules", input,
			[]verify.RemoteRule{
				{Runner: "linux", Frameworks: []string{"-go-test"}, Linters: []string{"-eslint"}},
				{Runner: "mac", Frameworks: []string{"go"}, Linters: []string{"eslint"}},
			}, []Assignment{
				{Runner: "linux", Config: linux, Frameworks: []string{"vitest"}, Linters: []string{"golangci-lint"}},
				{Runner: "mac", Config: mac, Frameworks: []string{"go"}, Linters: []string{"eslint"}},
			}),
		Entry("exclusions take precedence and never expand an explicit include list", input,
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go", "-go test"}, Linters: []string{"eslint", "-ruff"}}},
			[]Assignment{{Runner: "linux", Config: linux, Linters: []string{"eslint"}}}),
		Entry("framework spellings match by canonical name", PlanInput{Frameworks: []string{"go test"}},
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}}},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go test"}}}),
		Entry("linter match", input,
			[]verify.RemoteRule{{Runner: "mac", Linters: []string{"eslint", "ruff"}}},
			[]Assignment{{Runner: "mac", Config: mac, Linters: []string{"eslint"}}}),
		Entry("first matching rule wins, runners ordered by first rule", input,
			[]verify.RemoteRule{
				{Runner: "mac", Frameworks: []string{"vitest"}},
				{Runner: "linux", Frameworks: []string{"go", "vitest"}, Linters: []string{"golangci-lint"}},
			},
			[]Assignment{
				{Runner: "mac", Config: mac, Frameworks: []string{"vitest"}},
				{Runner: "linux", Config: linux, Frameworks: []string{"go"}, Linters: []string{"golangci-lint"}},
			}),
		Entry("paths match a changed file", input,
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}, Paths: []string{"pkg/**/*.go"}}},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go"}}}),
		Entry("paths miss falls through to the next rule", input,
			[]verify.RemoteRule{
				{Runner: "mac", Frameworks: []string{"go"}, Paths: []string{"cmd/**"}},
				{Runner: "linux", Frameworks: []string{"go"}},
			},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go"}}}),
		Entry("paths never match an empty changed list", PlanInput{Frameworks: []string{"go"}},
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}, Paths: []string{"**"}}},
			[]Assignment(nil)),
		Entry("when true", input,
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"},
				When: `ci && env["STAGE"] == "dev" && "go" in frameworks && "eslint" in linters && changed.size() == 2 && os != ""`}},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go"}}}),
		Entry("when false", input,
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}, When: `!ci`}},
			[]Assignment(nil)),
		Entry("force assigns everything to one runner",
			PlanInput{Frameworks: []string{"go"}, Linters: []string{"eslint"}, Force: "mac"},
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}}},
			[]Assignment{{Runner: "mac", Config: mac, Frameworks: []string{"go"}, Linters: []string{"eslint"}}}),
	)

	It("assigns everything to the only configured runner for a bare --remote", func() {
		cfg := verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"mac": mac},
			Rules: []verify.RemoteRule{{Runner: "mac", Frameworks: []string{"vitest"}}}}
		got, err := Plan(cfg, PlanInput{Frameworks: []string{"go"}, Linters: []string{"eslint"}, Force: AnyRunner})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Assignment{{Runner: "mac", Config: mac, Frameworks: []string{"go"}, Linters: []string{"eslint"}}}))
	})

	DescribeTable("rejects plans that cannot be honoured",
		func(cfg verify.RemoteConfig, in PlanInput, wantErr string) {
			_, err := Plan(cfg, in)
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
		},
		Entry("unknown runner in a rule",
			remoteConfig(verify.RemoteRule{Name: "typo", Runner: "windows", Frameworks: []string{"go"}}), input,
			`rule "typo": unknown runner "windows" (known: linux, mac)`),
		Entry("unknown forced runner", remoteConfig(), PlanInput{Force: "windows"},
			`--remote "windows": unknown runner (known: linux, mac)`),
		Entry("force with no runners configured", verify.RemoteConfig{}, PlanInput{Force: "linux"},
			"no remote.runners are configured"),
		Entry("a bare --remote with several runners", remoteConfig(), PlanInput{Force: AnyRunner},
			"--remote: 2 runners are configured (linux, mac): name one with --remote=<runner>"),
		Entry("a bare --remote with no runners configured", verify.RemoteConfig{}, PlanInput{Force: AnyRunner},
			"--remote: no remote.runners are configured"),
		Entry("when does not compile",
			remoteConfig(verify.RemoteRule{Name: "broken", Runner: "linux", Frameworks: []string{"go"}, When: `ci &&`}), input,
			`rule "broken"`),
		Entry("when references an undeclared variable",
			remoteConfig(verify.RemoteRule{Name: "undeclared", Runner: "linux", Frameworks: []string{"go"}, When: `branch == "main"`}), input,
			`rule "undeclared"`),
		Entry("when fails to evaluate",
			remoteConfig(verify.RemoteRule{Name: "missing-env", Runner: "linux", Frameworks: []string{"go"}, When: `env["NOPE"] == "x"`}), input,
			`rule "missing-env"`),
		Entry("when is not a bool",
			remoteConfig(verify.RemoteRule{Name: "stringy", Runner: "linux", Frameworks: []string{"go"}, When: `os`}), input,
			`rule "stringy": when must be a bool`),
		Entry("unknown framework in a rule",
			remoteConfig(verify.RemoteRule{Name: "typo", Runner: "linux", Frameworks: []string{"gotest2"}}), input,
			`rule "typo": unknown framework "gotest2"`),
		Entry("invalid paths glob",
			remoteConfig(verify.RemoteRule{Name: "glob", Runner: "linux", Frameworks: []string{"go"}, Paths: []string{"[a"}}), input,
			`rule "glob": invalid paths glob "[a"`),
	)
})
