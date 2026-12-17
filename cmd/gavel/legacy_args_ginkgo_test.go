package main

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

// adapted parses line against a command with the given string, list and bool
// flags, and returns what the command would have run with.
func adapted(adapter argAdapter, line ...string) (args []string, cmd *cobra.Command, err error) {
	cmd = &cobra.Command{Use: "probe", SilenceErrors: true, SilenceUsage: true, RunE: func(_ *cobra.Command, got []string) error {
		args = got
		return nil
	}}
	for _, name := range []string{"title", "body", "to", "step", "repo"} {
		cmd.Flags().String(name, "", "")
	}
	for _, name := range []string{"path", "file"} {
		cmd.Flags().StringSlice(name, nil, "")
	}
	cmd.Flags().Bool("follow", false, "")
	adaptArgs(cmd, adapter)
	cmd.SetArgs(line)
	err = cmd.ExecuteContext(GinkgoT().Context())
	return args, cmd, err
}

var _ = Describe("command lines from before the entities", func() {
	DescribeTable("set the flags their arguments stand for",
		func(adapter argAdapter, line, wantArgs []string, flag, want string) {
			args, cmd, err := adapted(adapter, line...)
			Expect(err).NotTo(HaveOccurred())
			Expect(args).To(HaveExactElements(wantArgs))
			Expect(cmd.Flags().Lookup(flag).Value.String()).To(Equal(want))
		},
		Entry("todo create words", joinInto("title", 0), []string{"Fix", "flaky parser"}, []string{}, "title", "Fix flaky parser"),
		Entry("todo create --title wins", joinInto("title", 0), []string{"ignored", "--title", "Kept"}, []string{}, "title", "Kept"),
		Entry("todo comment words", joinInto("body", 1), []string{"90ec80f0", "looks", "good"}, []string{"90ec80f0"}, "body", "looks good"),
		Entry("todo comment on several", joinInto("body", 1), []string{"a1", "b2", "--body", "done"}, []string{"a1", "b2"}, "body", "done"),
		Entry("todo link", secondInto("to"), []string{"a1", "b2"}, []string{"a1"}, "to", "b2"),
		Entry("todo sync paths", eachInto("path"), []string{"./a,b", "./c"}, []string{}, "path", `["./a,b",./c]`),
		Entry("todo import files", eachInto("file"), []string{"a.md"}, []string{}, "file", "[a.md]"),
		Entry("todo run in the foreground", argAdapter(foregroundRun), []string{"90ec80f0"}, []string{"90ec80f0"}, "follow", "true"),
		Entry("todo run in the background", argAdapter(foregroundRun), []string{"90ec80f0", "--follow=false"}, []string{"90ec80f0"}, "follow", "false"),
		Entry("todo run with a leading step", argAdapter(foregroundRun), []string{"plan", "90ec80f0"}, []string{"90ec80f0"}, "step", "plan"),
		Entry("a PR as repository and number", argAdapter(repoAndNumber), []string{"acme/widgets", "123"}, []string{"123"}, "repo", "acme/widgets"),
	)

	It("rejects a second PR argument that is not a number", func() {
		_, _, err := adapted(repoAndNumber, "acme/widgets", "main")
		Expect(err).To(MatchError(ContainSubstring(`invalid PR number "main"`)))
	})

	It("accepts todo run's deprecated --runtime-profile and names a retired flag's replacement", func() {
		Expect(mountEntityTree()).To(Succeed())
		run, err := generatedCommand(rootCmd, "todo run")
		Expect(err).NotTo(HaveOccurred())
		Expect(run.Flags().Lookup("runtime-profile").Deprecated).To(ContainSubstring("use --preset"))
		Expect(run.Flags().Lookup("follow").DefValue).To(Equal("true"))
		Expect(run.FlagErrorFunc()(run, errors.New("unknown flag: --mode"))).To(MatchError(ContainSubstring("--mode was retired from gavel todo run; use --step")))
	})

	DescribeTable("turn pr status --ai-fix into pr ai-fix",
		func(line, want []string) { Expect(prAIFixArgs(line)).To(Equal(want)) },
		Entry("with its own flags", []string{"pr", "status", "42", "--ai-fix", "--worktree", "--ai-fix-max-iterations=3"}, []string{"pr", "ai-fix", "42", "--worktree", "--max-iterations=3"}),
		Entry("after a root flag", []string{"--cwd", "/src", "pr", "status", "--ai-fix", "--ai-fix-max-iterations", "3"}, []string{"--cwd", "/src", "pr", "ai-fix", "--max-iterations", "3"}),
		Entry("turned off", []string{"pr", "status", "42", "--ai-fix=false"}, []string{"pr", "status", "42"}),
		Entry("not asked for", []string{"pr", "status", "42", "--follow"}, []string{"pr", "status", "42", "--follow"}),
		Entry("on another command", []string{"lint", "--ai-fix"}, []string{"lint", "--ai-fix"}),
	)

	DescribeTable("still name a command", func(path ...string) {
		Expect(mountEntityTree()).To(Succeed())
		cmd, rest, err := rootCmd.Find(path)
		Expect(err).NotTo(HaveOccurred())
		Expect(rest).To(BeEmpty())
		Expect(cmd.Runnable() || cmd.HasSubCommands()).To(BeTrue())
	},
		Entry(nil, "todos", "create"), Entry(nil, "todos", "new"), Entry(nil, "todos", "run"), Entry(nil, "todos", "list"),
		Entry(nil, "todos", "labels", "rm"), Entry(nil, "todos", "plan", "approve"), Entry(nil, "todos", "land"),
		Entry(nil, "projects", "ls"), Entry(nil, "projects", "create"), Entry(nil, "projects", "rm"), Entry(nil, "projects", "get"),
		Entry(nil, "pr", "resolve"), Entry(nil, "pr", "comment"), Entry(nil, "pr", "blame"),
		Entry(nil, "git", "rebase", "start"), Entry(nil, "git", "rebase", "abort"), Entry(nil, "git", "merge"),
		Entry(nil, "git", "worktree", "rebase-start"), Entry(nil, "git", "branch", "rebase"), Entry(nil, "git", "branch", "delete-plan"),
	)
})
