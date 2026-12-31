package provider

import (
	"strings"

	"github.com/flanksource/commons-db/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PR cache attribution", func() {
	DescribeTable("binds the pull request to the exact checkout without forwarding URL credentials", func(link, repo string) {
		sha := strings.Repeat("a", 40)
		t := RunTarget{HeadSHA: sha, Branch: "topic"}
		Expect(t.CacheEnvironment(link, 14)).To(Equal([]types.EnvVar{
			{Name: "GAVEL_PR_HOST", ValueStatic: "example.org"},
			{Name: "GAVEL_PR_NUMBER", ValueStatic: "14"}, {Name: "GAVEL_PR_REPO", ValueStatic: repo},
			{Name: "GAVEL_PR_SHA", ValueStatic: sha}, {Name: "GAVEL_PR_BRANCH", ValueStatic: "topic"},
		}))
	},
		Entry("GitHub", "https://example.org/acme/core/pull/14?query=ignored", "acme/core"),
		Entry("Azure DevOps", "https://user:token@example.org/acme/_git/core/pullrequest/14", "acme/_git/core"),
		Entry("GitLab, in a subgroup", "https://user:token@example.org/acme/team/core/-/merge_requests/14", "acme/team/core"),
	)
	It("names nothing for another pull request", func() {
		t := RunTarget{HeadSHA: strings.Repeat("a", 40)}
		Expect(t.CacheEnvironment("https://example.org/acme/core/-/merge_requests/15", 14)).To(BeNil())
	})
})
