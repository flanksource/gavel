package runner

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/verify"
)

var _ = Describe("Resolver reload", func() {
	https := verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"late": {HTTPS: &verify.HTTPSRunner{URL: "https://ci.example/gavel"}}}}
	docker := verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{"late": {Docker: &verify.DockerRunner{}}}}

	It("resolves a runner again from its reloaded config instead of the cached resolution", func() {
		current := https
		resolver := NewResolver(verify.RemoteConfig{}, Options{Reload: func() (verify.RemoteConfig, error) { return current, nil }})

		_, err := resolver.Resolve(context.Background(), "late")
		Expect(err).To(MatchError(ContainSubstring("remote runner late is https")))

		current = docker
		_, err = resolver.Resolve(context.Background(), "late")
		Expect(err).To(MatchError(And(ContainSubstring("remote runner late:"), Not(ContainSubstring("is https")))))
	})

	It("keeps the cached resolution while the runner's config is unchanged", func() {
		reloads := 0
		resolver := NewResolver(verify.RemoteConfig{}, Options{Reload: func() (verify.RemoteConfig, error) { reloads++; return https, nil }})
		_, first := resolver.Resolve(context.Background(), "late")
		_, second := resolver.Resolve(context.Background(), "late")
		Expect(second).To(BeIdenticalTo(first))
		Expect(reloads).To(Equal(2))
	})
})
