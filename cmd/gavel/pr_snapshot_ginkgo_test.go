package main

import (
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("--pr narrowing", func() {
	It("rejects --pr alongside the other narrowing flags", func() {
		_, err := resolvePRFailed("12", workspace.Dirs{}, ".gavel/last.json", "", prNarrowTests)
		Expect(err).To(MatchError(ContainSubstring("--pr and --failed")))

		_, err = resolvePRFailed("12", workspace.Dirs{}, "", ".gavel/base.json", prNarrowLint)
		Expect(err).To(MatchError(ContainSubstring("--pr and --baseline")))
	})

	It("registers --pr on both test and lint", func() {
		for _, name := range []string{"test", "lint"} {
			command, _, err := rootCmd.Find([]string{name})
			Expect(err).NotTo(HaveOccurred())
			Expect(command.Flags().Lookup("pr")).NotTo(BeNil(), "gavel %s is missing --pr", name)
		}
	})
})
