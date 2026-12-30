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

func plan(cfg verify.RemoteConfig, in PlanInput) ([]Assignment, error) {
	placements, err := Place(cfg, in)
	return Assignments(cfg, placements), err
}

var _ = Describe("Assignments", func() {
	input := PlanInput{
		Frameworks: []string{"go", "vitest"},
		Linters:    []string{"golangci-lint", "eslint"},
		Changed:    []string{"pkg/api/server.go", "ui/src/app.tsx"},
		Env:        map[string]string{"STAGE": "dev"},
		CI:         true,
	}

	DescribeTable("assigns frameworks and linters to runners",
		func(in PlanInput, rules []verify.RemoteRule, want []Assignment) {
			got, err := plan(remoteConfig(rules...), in)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(want))
		},
		Entry("framework match", input,
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}}},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go"}}}),
		Entry("framework spellings match by canonical name", PlanInput{Frameworks: []string{"go test"}},
			[]verify.RemoteRule{{Runner: "linux", Frameworks: []string{"go"}}},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"go test"}}}),
		Entry("linter match", input,
			[]verify.RemoteRule{{Runner: "mac", Linters: []string{"eslint", "ruff"}}},
			[]Assignment{{Runner: "mac", Config: mac, Linters: []string{"eslint"}}}),
		Entry("first matching rule wins, runners ordered by their first work", input,
			[]verify.RemoteRule{
				{Runner: "mac", Frameworks: []string{"vitest"}},
				{Runner: "linux", Frameworks: []string{"go", "vitest"}, Linters: []string{"golangci-lint"}},
			},
			[]Assignment{
				{Runner: "linux", Config: linux, Frameworks: []string{"go"}, Linters: []string{"golangci-lint"}},
				{Runner: "mac", Config: mac, Frameworks: []string{"vitest"}},
			}),
		Entry("a local rule keeps work here though a later rule lists it", input,
			[]verify.RemoteRule{
				{Runner: verify.LocalRunner, Frameworks: []string{"go"}},
				{Runner: "linux", Frameworks: []string{"go", "vitest"}},
			},
			[]Assignment{{Runner: "linux", Config: linux, Frameworks: []string{"vitest"}}}),
		Entry("without routing the first of several runners takes the work", input,
			[]verify.RemoteRule{{Runners: []string{"mac", "linux"}, Linters: []string{"eslint"}}},
			[]Assignment{{Runner: "mac", Config: mac, Linters: []string{"eslint"}}}),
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
		got, err := plan(cfg, PlanInput{Frameworks: []string{"go"}, Linters: []string{"eslint"}, Force: AnyRunner})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Assignment{{Runner: "mac", Config: mac, Frameworks: []string{"go"}, Linters: []string{"eslint"}}}))
	})

	DescribeTable("rejects plans that cannot be honoured",
		func(cfg verify.RemoteConfig, in PlanInput, wantErr string) {
			_, err := plan(cfg, in)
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
