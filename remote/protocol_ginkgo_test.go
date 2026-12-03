package remote

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Job.Validate", func() {
	sha1 := strings.Repeat("a", 40)
	valid := func(mutate func(*Job)) Job {
		job := Job{Kind: KindTest, SHA: sha1, Ref: OffloadRefPrefix + "run-1", Frameworks: []string{"go"}, Tags: []string{"integration"}, ChangedFiles: []string{"pkg/a.go"}, Timeout: "5m"}
		mutate(&job)
		return job
	}

	DescribeTable("accepts well-formed jobs",
		func(job Job) { Expect(job.Validate()).To(Succeed()) },
		Entry("test job", valid(func(*Job) {})),
		Entry("lint job", valid(func(j *Job) { j.Kind, j.Frameworks, j.Linters = KindLint, nil, []string{"golangci-lint"} })),
		Entry("sha256 object id", valid(func(j *Job) { j.SHA = strings.Repeat("0", 64) })),
		Entry("test selectors", valid(func(j *Job) {
			j.Paths, j.PassThrough, j.Focus, j.ExtraArgs, j.Bench = []string{"pkg/sub", "...", "."}, []string{"-run", "TestA,B"}, "-x,y", []string{"-race"}, "."
			j.Failed = []byte(`{"tests":[]}`)
		})),
		Entry("lint files and pass-through", valid(func(j *Job) {
			j.Kind, j.Frameworks, j.Linters, j.Paths, j.PassThrough = KindLint, nil, []string{"ruff"}, []string{"src/a.py"}, []string{"--select", "E"}
		})),
	)

	DescribeTable("rejects jobs the server must not run",
		func(job Job, reason string) { Expect(job.Validate()).To(MatchError(ContainSubstring(reason))) },
		Entry("unknown kind", valid(func(j *Job) { j.Kind = "exec" }), "job kind"),
		Entry("short sha", valid(func(j *Job) { j.SHA = "abc123" }), "job sha"),
		Entry("branch name as sha", valid(func(j *Job) { j.SHA = "main" }), "job sha"),
		Entry("ref outside the offload namespace", valid(func(j *Job) { j.Ref = "refs/heads/main" }), "job ref"),
		Entry("ref escaping the namespace", valid(func(j *Job) { j.Ref = OffloadRefPrefix + "../heads/main" }), "job ref"),
		Entry("linters on a test job", valid(func(j *Job) { j.Linters = []string{"ruff"} }), "send them as a lint job"),
		Entry("frameworks on a lint job", valid(func(j *Job) { j.Kind = KindLint }), "send them as a test job"),
		Entry("flag-like framework", valid(func(j *Job) { j.Frameworks = []string{"--exec=rm"} }), "frameworks value"),
		Entry("flag-like changed file", valid(func(j *Job) { j.ChangedFiles = []string{"-rf"} }), "changedFiles value"),
		Entry("flag-like tag", valid(func(j *Job) { j.Tags = []string{"-x"} }), "tags value"),
		Entry("comma that the child would split", valid(func(j *Job) { j.Linters, j.Frameworks, j.Kind = []string{"ruff,eslint"}, nil, KindLint }), "linters value"),
		Entry("unparseable timeout", valid(func(j *Job) { j.Timeout = "soon" }), "job timeout"),
		Entry("absolute path", valid(func(j *Job) { j.Paths = []string{"/etc"} }), "clean relative path"),
		Entry("unclean path", valid(func(j *Job) { j.Paths = []string{"./pkg"} }), "clean relative path"),
		Entry("path escaping the checkout", valid(func(j *Job) { j.Paths = []string{"../other"} }), "may not leave the checkout"),
		Entry("flag-like path", valid(func(j *Job) { j.Paths = []string{"--exec=rm"} }), "may not start with '-'"),
		Entry("extra arg the child would split", valid(func(j *Job) { j.ExtraArgs = []string{"-count=1,-v"} }), "extraArgs value"),
		Entry("test selector on a lint job", valid(func(j *Job) { j.Kind, j.Frameworks, j.Focus = KindLint, nil, "TestA" }), "lint job sets a test selector"),
		Entry("malformed failed snapshot", valid(func(j *Job) { j.Failed = []byte("{") }), "job failed"),
	)
})
