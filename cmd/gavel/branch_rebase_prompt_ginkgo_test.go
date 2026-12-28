package main

import (
	"io/fs"
	"regexp"
	"strings"

	"github.com/flanksource/gavel/prompts/library"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("branch-rebase.prompt commands", func() {
	It("names only commands and flags this binary has", func() {
		raw, err := fs.ReadFile(library.FS, "branch-rebase.prompt")
		Expect(err).NotTo(HaveOccurred())
		calls := regexp.MustCompile(`\{\{shq gavelExecutable\}\} ([a-z -]*rebase-[a-z]+)([^:\n`+"`"+`]*)`).FindAllStringSubmatch(string(raw), -1)
		Expect(calls).To(HaveLen(8))
		for _, call := range calls {
			path := strings.Fields(call[1])
			command, rest, err := rootCmd.Find(path)
			Expect(err).NotTo(HaveOccurred(), call[0])
			Expect(rest).To(BeEmpty(), call[0])
			Expect(command.Name()).To(Equal(path[len(path)-1]))
			for _, flag := range regexp.MustCompile(`--([a-z-]+)`).FindAllStringSubmatch(call[2], -1) {
				Expect(command.Flags().Lookup(flag[1])).NotTo(BeNil(), "%s has no --%s", call[1], flag[1])
			}
		}
	})
})
