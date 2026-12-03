package git

import (
	"os/exec"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CommitsInRange", func() {
	// Plain subjects: the parser moves a conventional prefix into CommitType.
	subjects := []string{"first", "second", "third"}
	var dir string

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		run := func(args ...string) {
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(out))
		}
		run("init", "-q")
		run("config", "user.email", "dev@example.com")
		run("config", "user.name", "Dev")
		for _, subject := range subjects {
			run("commit", "-q", "--allow-empty", "-m", subject)
		}
	})

	subjectsOf := func(opts CommitRangeOptions) []string {
		commits, err := CommitsInRange(dir, opts)
		Expect(err).NotTo(HaveOccurred())
		out := make([]string, 0, len(commits))
		for _, commit := range commits {
			out = append(out, commit.Subject)
		}
		return out
	}

	It("reads every commit of the spec newest first when Max is unset", func() {
		Expect(subjectsOf(CommitRangeOptions{Spec: "HEAD"})).To(Equal([]string{subjects[2], subjects[1], subjects[0]}))
	})

	It("caps the commits at Max, keeping the newest", func() {
		Expect(subjectsOf(CommitRangeOptions{Spec: "HEAD", Max: 2})).To(Equal([]string{subjects[2], subjects[1]}))
	})

	DescribeTable("refuses an invalid selection",
		func(opts CommitRangeOptions) {
			_, err := CommitsInRange(dir, opts)
			Expect(err).To(HaveOccurred())
		},
		Entry("an empty spec", CommitRangeOptions{}),
		Entry("an option-like spec", CommitRangeOptions{Spec: "--all"}),
		Entry("a negative max", CommitRangeOptions{Spec: "HEAD", Max: -1}),
	)
})
