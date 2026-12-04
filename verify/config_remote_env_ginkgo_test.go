package verify

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RemoteConfig.ResolveEnv", func() {
	const runner = "builder"
	clientEnv := map[string]string{"NPM_TOKEN": "npm-secret", "AWS_REGION": "eu-west-1", "AWS_PROFILE": "dev", "PATH": "/usr/bin", "OTHER": "x"}
	environ := func() []string {
		var out []string
		for name, value := range clientEnv {
			out = append(out, name+"="+value)
		}
		return out
	}
	lookup := func(name string) (string, bool) { value, ok := clientEnv[name]; return value, ok }
	config := func(global, own RemoteEnv) RemoteConfig {
		return RemoteConfig{Env: global, Runners: map[string]RemoteRunner{runner: {URL: "ssh://builder.lan/acme/app", Env: own}}}
	}

	DescribeTable("resolves forwarded and set variables",
		func(global, own RemoteEnv, want map[string]string) {
			Expect(config(global, own).ResolveEnv(runner, lookup, environ())).To(Equal(want))
		},
		Entry("nothing configured", RemoteEnv{}, RemoteEnv{}, map[string]string(nil)),
		Entry("global and runner forwards are unioned",
			RemoteEnv{Forward: []string{"NPM_TOKEN"}}, RemoteEnv{Forward: []string{"OTHER"}},
			map[string]string{"NPM_TOKEN": "npm-secret", "OTHER": "x"}),
		Entry("a prefix glob forwards every match",
			RemoteEnv{Forward: []string{"AWS_*"}}, RemoteEnv{},
			map[string]string{"AWS_REGION": "eu-west-1", "AWS_PROFILE": "dev"}),
		Entry("a glob matching nothing forwards nothing",
			RemoteEnv{Forward: []string{"GCP_*"}}, RemoteEnv{}, map[string]string(nil)),
		Entry("the runner's set value wins",
			RemoteEnv{Set: map[string]string{"GOFLAGS": "-mod=mod", "CI_FLAG": "0"}}, RemoteEnv{Set: map[string]string{"CI_FLAG": "1"}},
			map[string]string{"GOFLAGS": "-mod=mod", "CI_FLAG": "1"}),
	)

	DescribeTable("refuses an ambiguous or unsafe environment",
		func(global, own RemoteEnv, wantErr string) {
			_, err := config(global, own).ResolveEnv(runner, lookup, environ())
			Expect(err).To(MatchError(ContainSubstring(wantErr)))
		},
		Entry("an unset exact name", RemoteEnv{Forward: []string{"MISSING_TOKEN"}}, RemoteEnv{}, "MISSING_TOKEN is not set"),
		Entry("a name both forwarded and set", RemoteEnv{Forward: []string{"NPM_TOKEN"}}, RemoteEnv{Set: map[string]string{"NPM_TOKEN": "literal"}}, "both forwarded and set"),
		Entry("a reserved forward", RemoteEnv{Forward: []string{"PATH"}}, RemoteEnv{}, `"PATH" is reserved`),
		Entry("a reserved prefix set", RemoteEnv{}, RemoteEnv{Set: map[string]string{"LD_PRELOAD": "/x.so"}}, `"LD_PRELOAD" is reserved`),
		Entry("a reserved git variable", RemoteEnv{Set: map[string]string{"GIT_DIR": "/x"}}, RemoteEnv{}, `"GIT_DIR" is reserved`),
		Entry("the remote UI token", RemoteEnv{Set: map[string]string{"GAVEL_UI_TOKEN": "x"}}, RemoteEnv{}, `"GAVEL_UI_TOKEN" is reserved`),
		Entry("an invalid name", RemoteEnv{Set: map[string]string{"A-B": "x"}}, RemoteEnv{}, `env name "A-B"`),
		Entry("a bare glob", RemoteEnv{Forward: []string{"*"}}, RemoteEnv{}, `pattern "*"`),
	)

	It("skips reserved variables a glob matches", func() {
		env, err := config(RemoteEnv{Forward: []string{"P*"}}, RemoteEnv{}).ResolveEnv(runner, lookup, environ())
		Expect(err).NotTo(HaveOccurred())
		Expect(env).To(BeNil())
	})

	It("fails for an unknown runner", func() {
		_, err := config(RemoteEnv{}, RemoteEnv{}).ResolveEnv("missing", lookup, environ())
		Expect(err).To(MatchError(ContainSubstring(`remote runner "missing" is not configured`)))
	})

	It("appends forwards and merges set values by key across layers", func() {
		base := GavelConfig{Remote: RemoteConfig{Env: RemoteEnv{Forward: []string{"NPM_TOKEN"}, Set: map[string]string{"A": "1", "B": "1"}}}}
		override := GavelConfig{Remote: RemoteConfig{Env: RemoteEnv{Forward: []string{"AWS_*", "NPM_TOKEN"}, Set: map[string]string{"B": "2"}}}}
		Expect(MergeGavelConfig(base, override).Remote.Env).To(Equal(RemoteEnv{
			Forward: []string{"NPM_TOKEN", "AWS_*"},
			Set:     map[string]string{"A": "1", "B": "2"},
		}))
	})
})
