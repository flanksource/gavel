package remote

import (
	"strings"

	"github.com/flanksource/gavel/remote/job"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ValidatePushedJob", func() {
	sha1 := strings.Repeat("a", 40)
	valid := func(mutate func(*job.Job)) job.Job {
		j := job.Job{Kind: job.KindTest, SHA: sha1, Ref: OffloadRefPrefix + "run-1", Frameworks: []string{"go"}}
		mutate(&j)
		return j
	}

	DescribeTable("accepts a pushed commit",
		func(j job.Job) { Expect(ValidatePushedJob(j)).To(Succeed()) },
		Entry("sha1 object id", valid(func(*job.Job) {})),
		Entry("sha256 object id", valid(func(j *job.Job) { j.SHA = strings.Repeat("0", 64) })),
		Entry("a source base", valid(func(j *job.Job) { j.Base = &job.SourceBase{SHA: sha1, Main: sha1} })),
	)

	DescribeTable("rejects a job whose commit the runner must not check out",
		func(j job.Job, reason string) { Expect(ValidatePushedJob(j)).To(MatchError(ContainSubstring(reason))) },
		Entry("short sha", valid(func(j *job.Job) { j.SHA = "abc123" }), "job sha"),
		Entry("branch name as sha", valid(func(j *job.Job) { j.SHA = "main" }), "job sha"),
		Entry("ref outside the offload namespace", valid(func(j *job.Job) { j.Ref = "refs/heads/main" }), "job ref"),
		Entry("ref escaping the namespace", valid(func(j *job.Job) { j.Ref = OffloadRefPrefix + "../heads/main" }), "job ref"),
		Entry("abbreviated source base", valid(func(j *job.Job) { j.Base = &job.SourceBase{SHA: "abc"} }), "source base"),
		Entry("an invalid job on a valid commit", valid(func(j *job.Job) { j.Kind = "exec" }), "job kind"),
	)
})
