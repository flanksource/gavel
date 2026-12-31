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

var _ = DescribeTable("ProtocolMismatch says how to update the runner",
	func(proxy *ProxyInfo, advice string) {
		info := RunnerInfo{Version: "v1.1.0", Protocol: 2, Proxy: proxy}
		Expect(ProtocolMismatch("builder", info, "v1.0.0", 1)).To(MatchError(
			"runner builder runs gavel v1.1.0 (protocol 2); this client is v1.0.0 (protocol 1) — " + advice))
	},
	Entry("a plain runner", nil, "run gavel remote update builder"),
	Entry("a builder on a host", &ProxyInfo{}, "run gavel remote update builder"),
	Entry("a builder on Kubernetes", &ProxyInfo{Kubernetes: true}, "upgrade the gavel-proxy Helm chart on its cluster"),
)
