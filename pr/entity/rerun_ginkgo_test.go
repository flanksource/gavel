package entity

import (
	"context"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("rerun", func() {
	const (
		pr     = "https://github.com/acme/widgets/pull/1"
		runRef = "https://github.com/acme/widgets/actions/runs/101"
	)
	run := func(name, status string, conclusions ...string) *model.WorkflowRun {
		r := &model.WorkflowRun{Name: name, Status: status}
		for _, conclusion := range conclusions {
			r.Jobs = append(r.Jobs, model.Job{Name: name + "-" + conclusion, Conclusion: conclusion})
		}
		return r
	}
	rerun := func(id string, all bool, runs map[int64]*model.WorkflowRun) (*Rerun, []string, error) {
		stub := &stubPRs{prs: map[int]*model.PRInfo{1: {Number: 1, State: "OPEN"}}, runs: map[int]map[int64]*model.WorkflowRun{1: runs}}
		result, err := stub.deps().rerun(entity.ContextWithOperationSurface(context.Background(), "mcp"), id, RerunOptions{All: all})
		return result, stub.recorded(), err
	}

	It("reruns the failed and cancelled jobs of finished runs, and lists the runs still going", func() {
		result, calls, err := rerun(pr, false, map[int64]*model.WorkflowRun{
			10: run("CI", "completed", "success", "failure", "cancelled"),
			11: run("Docs", "completed", "success"),
			12: run("E2E", "in_progress", "failure"),
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(calls).To(Equal([]string{"rerun {RunID:10 JobID:0 All:false}"}))
		Expect(result.Started).To(Equal([]RerunRun{{ID: 10, Name: "CI", Jobs: []string{"CI-failure", "CI-cancelled"}}}))
		Expect(result.Running).To(Equal([]RerunRun{{ID: 12, Name: "E2E", Jobs: []string{"E2E-failure"}}}))
		Expect(result.Pretty().String()).To(And(
			ContainSubstring("rerunning CI (CI-failure, CI-cancelled)"),
			ContainSubstring("still running, not rerun: E2E"),
		))
	})

	It("reruns every finished run with --all", func() {
		_, calls, err := rerun(pr, true, map[int64]*model.WorkflowRun{11: run("Docs", "completed", "success")})
		Expect(err).NotTo(HaveOccurred())
		Expect(calls).To(Equal([]string{"rerun {RunID:11 JobID:0 All:true}"}))
	})

	DescribeTable("reruns nothing and says why", func(all bool, runs map[int64]*model.WorkflowRun, message string) {
		_, calls, err := rerun(pr, all, runs)
		Expect(err).To(MatchError(ContainSubstring(message)))
		Expect(calls).To(BeEmpty())
	},
		Entry("nothing failed", false, map[int64]*model.WorkflowRun{11: run("Docs", "completed", "success")}, "no failed, timed out or cancelled jobs to rerun"),
		Entry("the failed run is still going", false, map[int64]*model.WorkflowRun{10: run("CI", "in_progress", "failure")}, "CI of PR #1 is still running"),
		Entry("there are no runs", true, nil, "no workflow runs to rerun"),
	)

	It("reports a refused run together with what was rerun", func() {
		result, _, err := rerun(pr, false, map[int64]*model.WorkflowRun{
			10: run("CI", "completed", "failure"), refusedRun: run("Docs", "completed", "failure"),
		})
		Expect(err).To(MatchError(And(ContainSubstring("run 500 refused"), ContainSubstring("CI was rerun"))))
		Expect(result.Started).To(HaveLen(1))
	})

	DescribeTable("reruns what an Actions URL names", func(ref string, all bool, call string) {
		_, calls, err := rerun(ref, all, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(calls).To(Equal([]string{call}))
	},
		Entry("a run's failed jobs", runRef, false, "rerun {RunID:101 JobID:0 All:false}"),
		Entry("a whole run", runRef, true, "rerun {RunID:101 JobID:0 All:true}"),
		Entry("one job", runRef+"/job/8", false, "rerun {RunID:101 JobID:8 All:false}"),
	)

	It("refuses --all with a job URL", func() {
		_, calls, err := rerun(runRef+"/job/8", true, nil)
		Expect(err).To(MatchError(ContainSubstring("--all reruns a whole run")))
		Expect(calls).To(BeEmpty())
	})
})
