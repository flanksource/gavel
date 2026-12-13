package job

import (
	"github.com/flanksource/gavel/linkeddeps"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Link", func() {
	sha := "0123456789abcdef0123456789abcdef01234567"

	It("round-trips through its string form", func() {
		link := Link{Path: "../clicky-ui", Repo: "flanksource/clicky-ui", SHA: sha}
		parsed, err := ParseLink(link.String())
		Expect(err).NotTo(HaveOccurred())
		Expect(parsed).To(Equal(link))
	})

	DescribeTable("refuses a malformed link",
		func(value, reason string) {
			_, err := ParseLink(value)
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("no repo", "../a", "want <path>=<repo>@<sha>"),
		Entry("no sha", "../a=a", "want <path>=<repo>@<sha>"),
		Entry("unclean path", "../a/../b=a@"+sha, "clean ../<dir>"),
		Entry("the parent itself", "..=a@"+sha, "clean ../<dir>"),
		Entry("three repo segments", "../a=x/y/z@"+sha, "<owner>/<repo>"),
	)
})

var _ = Describe("node links", func() {
	It("round-trips a node link through the child's --node-link value", func() {
		link := linkeddeps.NodeLink{Dir: "pr/ui", Package: "@flanksource/clicky-ui", Target: "../clicky-ui/packages/ui"}
		parsed, err := linkeddeps.ParseNodeLink(link.String())
		Expect(err).NotTo(HaveOccurred())
		Expect(parsed).To(Equal(link))
	})

	It("passes each node link to the child as --node-link", func() {
		j := Job{Kind: KindTest, NodeLinks: []linkeddeps.NodeLink{{Dir: ".", Package: "ui", Target: "../ui"}}}
		Expect(ChildArgs("gavel", j, "/src", "")).To(ContainElement("--node-link=.=ui=../ui"))
	})

	DescribeTable("refuses a node link that leaves where it belongs",
		func(link linkeddeps.NodeLink, reason string) {
			Expect(Job{Kind: KindTest, NodeLinks: []linkeddeps.NodeLink{link}}.Validate()).To(MatchError(ContainSubstring(reason)))
		},
		Entry("a dir outside the source", linkeddeps.NodeLink{Dir: "../x", Package: "ui", Target: "../ui"}, "inside the source"),
		Entry("a target inside the source", linkeddeps.NodeLink{Dir: ".", Package: "ui", Target: "vendor/ui"}, "beside the source"),
		Entry("a flag-like package", linkeddeps.NodeLink{Dir: ".", Package: "--exec", Target: "../ui"}, "node link package"),
	)
})
