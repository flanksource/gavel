package provider

import (
	"github.com/flanksource/commons-db/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"strings"
)

var _ = Describe("PR cache attribution", func() {
	It("binds the pull request to the exact checkout without forwarding URL credentials", func() {
		sha := strings.Repeat("a", 40)
		t := RunTarget{HeadSHA: sha, Branch: "topic"}
		Expect(t.CacheEnvironment("https://example.org/acme/core/pull/14?query=ignored", 14)).To(Equal([]types.EnvVar{
			{Name: "GAVEL_PR_NUMBER", ValueStatic: "14"}, {Name: "GAVEL_PR_REPO", ValueStatic: "acme/core"},
			{Name: "GAVEL_PR_SHA", ValueStatic: sha}, {Name: "GAVEL_PR_BRANCH", ValueStatic: "topic"},
		}))
	})
})
