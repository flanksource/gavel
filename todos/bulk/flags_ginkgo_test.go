package bulk

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Run flags", func() {
	It("contributes only the overrides that were set to the request layer", func() {
		Expect(api.IsEmpty(RunFlags{}.Spec())).To(BeTrue())

		spec := RunFlags{Model: "cli:opus:high", Effort: "High", MaxBudget: 2.5, MaxTurns: 7, Dirty: true}.Spec()

		Expect(spec.Name).To(Equal("cli:opus:high"))
		Expect(spec.Effort).To(Equal(api.Effort("high")))
		Expect(spec.Budget).To(SatisfyAll(HaveField("Cost", 2.5), HaveField("MaxTurns", 7)))
		Expect(spec.Setup.Checkout.Worktree).To(Equal(&shell.Worktree{Mode: shell.WorktreeNew, Uncommitted: shell.CloneClone, Ignored: shell.CloneClone}))
		Expect(spec.Workflow).To(BeNil())
	})

	It("forwards --force and --reuse-branch to the run options", func() {
		opts, err := DefaultRunResolver(context.Background(), RunRequest{Step: "run", Flags: RunFlags{Force: true, ReuseBranch: true}})
		Expect(err).NotTo(HaveOccurred())
		Expect(opts).To(SatisfyAll(HaveField("Concurrent", true), HaveField("ReuseBranch", true)))
	})

	DescribeTable("rejects combinations no resolution can honour",
		func(flags RunFlags, message string) {
			Expect(flags.Validate()).To(MatchError(ContainSubstring(message)))
		},
		Entry("presets cleared and named", RunFlags{NoPresets: true, Presets: []string{"review"}}, "mutually exclusive"),
		Entry("an unknown effort", RunFlags{Effort: "too-much"}, "--effort"),
	)

	It("defaults run's --commit to true when decoded from a request", func() {
		flags, err := clicky.BuildOpts[StepRunFlags](map[string]string{"step": "plan", "max-turns": "3"})
		Expect(err).NotTo(HaveOccurred())
		Expect(flags).To(SatisfyAll(HaveField("Commit", true), HaveField("Step", "plan"), HaveField("RunFlags.MaxTurns", 3)))
	})
})

var _ = Describe("Push flags", func() {
	It("defaults labels and plan on and refuses --issue for more than one TODO", func() {
		flags, err := clicky.BuildOpts[PushFlags](map[string]string{"issue": "owner/repo#12"})
		Expect(err).NotTo(HaveOccurred())
		Expect(flags).To(SatisfyAll(HaveField("Labels", true), HaveField("Plan", true)))
		Expect(flags.Validate(1)).To(Succeed())
		Expect(flags.Validate(2)).To(MatchError("--issue names a single issue but 2 TODOs were selected"))
	})
})

var _ = Describe("Reopen comment", func() {
	It("reads --comment-file and refuses it beside --comment", func() {
		file := filepath.Join(GinkgoT().TempDir(), "reason.md")
		Expect(os.WriteFile(file, []byte("  regressed on main\n"), 0o600)).To(Succeed())

		comment, err := ReopenFlags{CommentFile: file}.comment()
		Expect(err).NotTo(HaveOccurred())
		Expect(comment).To(Equal("regressed on main"))

		_, err = ReopenFlags{Comment: "inline", CommentFile: file}.comment()
		Expect(err).To(MatchError("--comment and --comment-file are mutually exclusive"))
		_, err = ReopenFlags{CommentFile: file + ".missing"}.comment()
		Expect(err).To(MatchError(ContainSubstring("read --comment-file")))
	})
})

var _ = Describe("Check concurrency", func() {
	inWorkspace := func(config string) Target {
		dir := GinkgoT().TempDir()
		if config != "" {
			Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte(config), 0o600)).To(Succeed())
		}
		return Target{Todo: &types.TODO{CWD: dir}}
	}

	BeforeEach(func() { GinkgoT().Setenv("HOME", GinkgoT().TempDir()) })

	DescribeTable("takes --concurrency, else the most conservative configured value",
		func(flag int, configs []string, want int) {
			targets := make([]Target, len(configs))
			for i, config := range configs {
				targets[i] = inWorkspace(config)
			}
			Expect(CheckConcurrency(CheckFlags{Concurrency: flag}, targets)).To(Equal(want))
		},
		Entry("the flag wins", 3, []string{"todos:\n  checkConcurrency: 1\n"}, 3),
		Entry("unconfigured is the checker's default", 0, []string{""}, todos.DefaultCheckConcurrency),
		Entry("the lowest workspace value bounds a mixed selection", 0, []string{"todos:\n  checkConcurrency: 6\n", "todos:\n  checkConcurrency: 2\n"}, 2),
	)

	It("rejects a negative --concurrency", func() {
		_, err := CheckConcurrency(CheckFlags{Concurrency: -1}, nil)
		Expect(err).To(MatchError(ContainSubstring("must not be negative")))
	})

	It("runs at most limit items at once and keeps the selection's order", func() {
		var inFlight, peak atomic.Int32
		targets := []Target{{Ref: "a"}, {Ref: "b"}, {Ref: "c"}, {Ref: "d"}}
		result := ApplyConcurrently(context.Background(), "check", targets, func(context.Context, todos.Provider, *types.TODO) (ItemResult, error) {
			now := inFlight.Add(1)
			for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
			}
			time.Sleep(20 * time.Millisecond)
			inFlight.Add(-1)
			return ItemResult{Status: "verified"}, nil
		}, 2)

		Expect(peak.Load()).To(BeEquivalentTo(2))
		Expect(result.Applied).To(Equal(4))
		Expect([]string{result.Results[0].Ref, result.Results[1].Ref, result.Results[2].Ref, result.Results[3].Ref}).To(Equal([]string{"a", "b", "c", "d"}))
	})
})
