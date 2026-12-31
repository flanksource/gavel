package main

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/remote/provision"
)

var _ = Describe("the job that remote attach follows", func() {
	ended := time.Now()
	tests := client.Job{ID: "7f3a2c91d0e1", State: client.StateRunning, Command: "gavel __run-job --stdio", Description: "gavel test git"}
	lint := client.Job{ID: "7f3a2c91ffff", State: client.StateQueued, Command: "gavel __run-job --stdio", Description: "gavel lint", Queue: &builderapi.Queue{Ahead: 1, Limit: 2}}
	prepare := client.Job{ID: "aa11", State: client.StateRunning, Command: "gavel __prepare", Description: "gavel __prepare"}
	done := client.Job{ID: "bb22bb22bb22", State: client.StateSuccess, Finished: &ended}
	down := errors.New("builder is out of reach")

	find := func(id string, failure error, jobs ...client.Job) (foundJob, error) {
		return jobFinder{id: id, builders: []string{"builder"}, list: func(context.Context, string) ([]client.Job, error) { return jobs, failure },
			choose: func(context.Context, []foundJob) (foundJob, bool, error) { return foundJob{}, false, nil }}.job(context.Background())
	}

	DescribeTable("is", func(id string, jobs []client.Job, want string) {
		found, err := find(id, nil, jobs...)
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{found.runner, found.ID}).To(Equal([]string{"builder", want}))
	},
		Entry("the only one that has not ended, whatever prepares a workspace", "", []client.Job{done, prepare, tests}, tests.ID),
		Entry("one that waits", "", []client.Job{lint}, lint.ID),
		Entry("the one a unique start of an ID names, also when it has ended", "bb2", []client.Job{done, tests}, done.ID),
		Entry("the one with exactly the ID that another's starts with", "7f3a", []client.Job{tests, {ID: "7f3a", Finished: &ended}}, "7f3a"),
	)

	DescribeTable("is not guessed", func(id string, failure error, jobs []client.Job, want string) {
		_, err := find(id, failure, jobs...)
		Expect(err).To(MatchError(want))
	},
		Entry("among several", "", nil, []client.Job{tests, lint}, "you have 2 jobs that run or wait, name one:\n"+
			"  gavel remote attach 7f3a2c91d --runner builder   # 7f3a2c91d on builder (running): gavel test git\n"+
			"  gavel remote attach 7f3a2c91f --runner builder   # 7f3a2c91f on builder (queued, 1 ahead of you): gavel lint"),
		Entry("from an ambiguous ID", "7f3a", nil, []client.Job{tests, lint}, "job 7f3a is not unique, name one of these:\n"+
			"  gavel remote attach 7f3a2c91d --runner builder   # 7f3a2c91d on builder (running): gavel test git\n"+
			"  gavel remote attach 7f3a2c91f --runner builder   # 7f3a2c91f on builder (queued, 1 ahead of you): gavel lint"),
		Entry("without any", "", nil, []client.Job{done}, "none of your jobs of this repository runs or waits on builder. Name one that has ended by its ID to see its result"),
		Entry("from an unknown ID", "cc", nil, []client.Job{done}, "no job cc among your 1 of this repository that builder still knows: gavel remote status lists those that run"),
		Entry("when a builder did not answer", "", down, nil, "found no job to follow, but not every builder answered: builder is out of reach"),
	)
})

var _ = Describe("remote status output", func() {
	It("counts a runner whose version differs as ok, and prints each once where it cannot redraw", func() {
		view := &statusView{rows: provision.StatusReport{{Name: "beta", State: provision.StateChecking}, {Name: "builder", State: provision.StateChecking}}}
		view.set(provision.StatusRow{Name: "builder", Authorized: true, Match: provision.MatchVersion})
		Expect(view.RenderLive(nil).String()).To(Equal("builder: Online, gavel version differs"))
		Expect(view.RenderLive(nil).IsEmpty()).To(BeTrue())
		view.set(provision.StatusRow{Name: "beta", Match: provision.MatchUnreachable})
		Expect(view.RenderFinal(nil).String()).To(Equal("2 runners checked: 1 ok, 1 with a problem"))
		Expect(statusSummary(view.rows[1:])).To(Equal("1 runner checked, all ok"))
	})

	It("is not watched where nothing can be redrawn", func() {
		Expect(watchRemoteStatus(context.Background(), nil, nil, "", false)).To(MatchError(ContainSubstring("--watch redraws the terminal")))
	})
})

var _ = Describe("remote help", func() {
	It("has a gap between every term and what it means", func() {
		text := remoteIntro().String()
		Expect(text).To(And(ContainSubstring("  kubernetes  a bare pod"), ContainSubstring("  start/stop  docker/kubernetes"), ContainSubstring("  workspaces  list a runner's")))
		for line := range strings.SplitSeq(text, "\n") {
			if strings.HasPrefix(line, "  ") {
				Expect(regexp.MustCompile(`^  \S+ {2,}\S`).MatchString(line)).To(BeTrue(), line)
			}
		}
	})
})
