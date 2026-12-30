package remote

import (
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Place", func() {
	routed := func(when string, rules ...verify.RemoteRule) verify.RemoteConfig {
		cfg := remoteConfig(rules...)
		cfg.Router = &verify.RemoteRouter{Runners: []string{"linux"}, When: when}
		return cfg
	}
	input := PlanInput{Frameworks: []string{"go", "vitest"}, Linters: []string{"eslint"}, CI: true}

	It("leaves unclaimed work to this machine and the pool, and narrows it by rule", func() {
		got, err := Place(routed("ci",
			verify.RemoteRule{Runner: verify.LocalRunner, Frameworks: []string{"vitest"}},
			verify.RemoteRule{Runners: []string{verify.LocalRunner, "mac"}, Linters: []string{"eslint"}},
		), input)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Placement{
			{Kind: job.KindTest, Name: "go", Candidates: []string{"local", "linux"}},
			{Kind: job.KindTest, Name: "vitest", Candidates: []string{"local"}, Ruled: true},
			{Kind: job.KindLint, Name: "eslint", Candidates: []string{"local", "mac"}, Ruled: true},
		}))
	})

	It("keeps unclaimed work here when the router's condition is false", func() {
		got, err := Place(routed("!ci", verify.RemoteRule{Runners: []string{"mac", "linux"}, Linters: []string{"eslint"}}), input)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Placement{
			{Kind: job.KindTest, Name: "go", Candidates: []string{"local"}},
			{Kind: job.KindTest, Name: "vitest", Candidates: []string{"local"}},
			{Kind: job.KindLint, Name: "eslint", Candidates: []string{"mac"}, Ruled: true},
		}))
	})

	It("sends everything to a forced runner though a router is configured", func() {
		in := input
		in.Force = "mac"
		got, err := Place(routed(""), in)
		Expect(err).NotTo(HaveOccurred())
		for _, placement := range got {
			Expect(placement.Candidates).To(Equal([]string{"mac"}))
		}
		Expect(got).To(HaveLen(3))
	})

	It("refuses a runner that cannot take shards in a rule that leaves the router a choice", func() {
		cfg := routed("", verify.RemoteRule{Runners: []string{verify.LocalRunner, "hosted"}, Linters: []string{"eslint"}})
		cfg.Runners["hosted"] = verify.RemoteRunner{HTTPS: &verify.HTTPSRunner{URL: "https://hosted.example"}}
		_, err := Place(cfg, input)
		Expect(err).To(MatchError(And(ContainSubstring("hosted"), ContainSubstring("https runner"))))
		cfg.Rules[0].Runners = []string{"hosted"}
		_, err = Place(cfg, input)
		Expect(err).NotTo(HaveOccurred(), "alone it gets a whole job, as ever")
	})

	It("refuses a router condition that does not compile", func() {
		_, err := Place(routed("branch"), input)
		Expect(err).To(MatchError(ContainSubstring(`remote.router: when "branch"`)))
	})
})
