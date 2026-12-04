package rollout_test

import (
	"testing"
	"time"

	"github.com/flanksource/gavel/externalissues/rollout"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRollout(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "externalissues rollout") }

var (
	t0 = time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)
	t1 = t0.Add(24 * time.Hour)
	t2 = t0.Add(48 * time.Hour)
)

func commit(sha, subject string, at time.Time) rollout.Commit {
	return rollout.Commit{SHA: sha, Subject: subject, Date: at}
}

func branch(id string, commits ...rollout.Commit) rollout.Branch {
	return rollout.Branch{ID: id, Repo: "repo", Ref: "refs/heads/" + id, Label: id, Group: "release", HeadSHA: "head-" + id, Commits: commits}
}

func statuses(issue rollout.IssueRollout) []rollout.Status {
	out := []rollout.Status{}
	for _, c := range issue.Cells {
		out = append(out, c.Status)
	}
	return out
}

var _ = Describe("Compute", func() {
	It("reports present and absent per branch, in branch order", func() {
		report, err := rollout.Compute([]string{"ABC-1"}, []rollout.Branch{
			branch("main", commit("a1", "ABC-1 fix", t0)),
			branch("v2", commit("b1", "unrelated", t0)),
			branch("v1", commit("c1", "ABC-1 fix", t0)),
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(report.Branches).To(HaveLen(3))
		Expect([]string{report.Branches[0].ID, report.Branches[1].ID, report.Branches[2].ID}).To(Equal([]string{"main", "v2", "v1"}))
		Expect(report.Branches[0]).To(Equal(rollout.BranchInfo{ID: "main", Repo: "repo", Ref: "refs/heads/main", Label: "main", Group: "release", HeadSHA: "head-main"}))
		Expect(report.Issues).To(HaveLen(1))
		Expect(statuses(report.Issues[0])).To(Equal([]rollout.Status{rollout.Present, rollout.Absent, rollout.Present}))
		Expect(report.Issues[0].Summary).To(Equal(rollout.Summary{Present: 2, Total: 3}))
		Expect(report.Issues[0].Cells[1].Commits).To(BeEmpty())
		Expect(report.Issues[0].Cells[1].FirstAt).To(BeNil())
		Expect(report.Issues[0].Cells[1].LastAt).To(BeNil())
	})

	It("matches keys in the body and handles several keys on one branch", func() {
		c := commit("a1", "ABC-2 first", t0)
		c.Body = "also fixes ABC-1"
		report, err := rollout.Compute([]string{"ABC-2", "ABC-1"}, []rollout.Branch{branch("main", c)})
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{report.Issues[0].Key, report.Issues[1].Key}).To(Equal([]string{"ABC-1", "ABC-2"}))
		Expect(statuses(report.Issues[0])).To(Equal([]rollout.Status{rollout.Present}))
		Expect(statuses(report.Issues[1])).To(Equal([]rollout.Status{rollout.Present}))
	})

	It("counts a port with a different SHA as present on both branches", func() {
		orig := commit("aaa1111", "ABC-1 fix", t0)
		port := commit("bbb2222", "ABC-1 fix", t1)
		port.PortedFrom = []string{orig.SHA}
		report, err := rollout.Compute([]string{"ABC-1"}, []rollout.Branch{branch("main", orig), branch("v1", port)})
		Expect(err).NotTo(HaveOccurred())
		Expect(statuses(report.Issues[0])).To(Equal([]rollout.Status{rollout.Present, rollout.Present}))
		Expect(report.Issues[0].Cells[1].Commits[0].SHA).To(Equal(port.SHA))
	})

	It("lists an unseen key with all-absent cells", func() {
		report, err := rollout.Compute([]string{"ZZZ-9"}, []rollout.Branch{branch("main", commit("a1", "ABC-1", t0)), branch("v1")})
		Expect(err).NotTo(HaveOccurred())
		Expect(statuses(report.Issues[0])).To(Equal([]rollout.Status{rollout.Absent, rollout.Absent}))
		Expect(report.Issues[0].Summary).To(Equal(rollout.Summary{Present: 0, Total: 2}))
	})

	It("marks an unreadable branch unavailable without failing the others", func() {
		const reason = `ref "refs/heads/prod" not found`
		broken := branch("prod")
		broken.Error = reason
		report, err := rollout.Compute([]string{"ABC-1"}, []rollout.Branch{branch("main", commit("a1", "ABC-1 fix", t0)), broken})
		Expect(err).NotTo(HaveOccurred())
		Expect(statuses(report.Issues[0])).To(Equal([]rollout.Status{rollout.Present, rollout.Unavailable}))
		Expect(report.Issues[0].Summary).To(Equal(rollout.Summary{Present: 1, Total: 1, Unavailable: 1}))
		Expect(report.Branches[1].Error).To(Equal(reason))
	})

	It("orders commits newest first and sets FirstAt/LastAt to the oldest and newest", func() {
		report, err := rollout.Compute([]string{"ABC-1"}, []rollout.Branch{branch("main",
			commit("mid", "ABC-1 b", t1), commit("old", "ABC-1 a", t0), commit("new", "ABC-1 c", t2))})
		Expect(err).NotTo(HaveOccurred())
		cell := report.Issues[0].Cells[0]
		Expect([]string{cell.Commits[0].SHA, cell.Commits[1].SHA, cell.Commits[2].SHA}).To(Equal([]string{"new", "mid", "old"}))
		Expect(*cell.FirstAt).To(Equal(t0))
		Expect(*cell.LastAt).To(Equal(t2))
	})

	It("sorts and de-duplicates requested keys", func() {
		report, err := rollout.Compute([]string{"B-2", "A-1", "B-2"}, []rollout.Branch{branch("main")})
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{report.Issues[0].Key, report.Issues[1].Key}).To(Equal([]string{"A-1", "B-2"}))
		Expect(report.Issues).To(HaveLen(2))
	})

	DescribeTable("rejects bad input",
		func(keys []string, branches []rollout.Branch, msg string) {
			_, err := rollout.Compute(keys, branches)
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
		Entry("duplicate branch ID", []string{"ABC-1"}, []rollout.Branch{branch("main"), branch("main")}, `duplicate branch ID "main"`),
		Entry("empty branch ID", []string{"ABC-1"}, []rollout.Branch{branch("")}, "empty ID"),
		Entry("lowercase key", []string{"abc-1"}, []rollout.Branch{branch("main")}, `invalid issue key "abc-1"`),
		Entry("excluded project key", []string{"UTF-8"}, []rollout.Branch{branch("main")}, `invalid issue key "UTF-8"`),
		Entry("empty key", []string{""}, []rollout.Branch{branch("main")}, "invalid issue key"),
	)
})
