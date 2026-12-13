package main

import (
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/linkeddeps"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/testrunner"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

var _ = Describe("--node-link", func() {
	links := []linkeddeps.NodeLink{
		{Dir: "pr/ui", Package: "@flanksource/clicky-ui", Target: "../clicky-ui/packages/ui"},
		{Dir: ".", Package: "icons", Target: "../icons"},
	}
	var childArgs []string

	BeforeEach(func() {
		childArgs = nil
		for _, arg := range job.ChildArgs("gavel", job.Job{Kind: job.KindLint, NodeLinks: links}, "/src", "") {
			if strings.HasPrefix(arg, "--node-link=") {
				childArgs = append(childArgs, arg)
			}
		}
		Expect(childArgs).To(HaveLen(len(links)))
	})

	parsed := func(values []string) []linkeddeps.NodeLink {
		GinkgoHelper()
		got, err := linkeddeps.ParseNodeLinks(values)
		Expect(err).NotTo(HaveOccurred())
		return got
	}

	It("reaches gavel lint as the links the remote job carries", func() {
		root := &cobra.Command{Use: "gavel"}
		var captured LintOptions
		clicky.AddNamedCommand("lint", root, LintOptions{}, func(options LintOptions) (any, error) {
			captured = options
			return nil, nil
		})
		root.SetArgs(append([]string{"lint"}, childArgs...))
		Expect(root.Execute()).To(Succeed())
		Expect(parsed(captured.NodeLinks)).To(Equal(links))
	})

	It("reaches gavel test as the links the remote job carries", func() {
		root := &cobra.Command{Use: "gavel"}
		var captured testrunner.RunOptions
		clicky.AddNamedCommand("test", root, testrunner.RunOptions{}, func(options testrunner.RunOptions) (any, error) {
			captured = options
			return nil, nil
		})
		root.SetArgs(append([]string{"test"}, childArgs...))
		Expect(root.Execute()).To(Succeed())
		Expect(parsed(captured.NodeLinks)).To(Equal(links))
	})
})
