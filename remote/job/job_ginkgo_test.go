package job

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Job", func() {
	valid := func(mutate func(*Job)) Job {
		job := Job{Protocol: ProtocolVersion, Kind: KindTest, Frameworks: []string{"go"}, Tags: []string{"integration"}, ChangedFiles: []string{"pkg/a.go"}, Timeout: "5m"}
		mutate(&job)
		return job
	}

	It("round-trips protocol 4 with its environment and cell selection", func() {
		job := valid(func(j *Job) {
			j.Cell, j.AssignedFrameworks = "DB=a,partition=api", true
			j.Env = map[string]string{"NPM_TOKEN": "line one\nline two", "AWS_REGION": "eu-west-1"}
			j.Failed = json.RawMessage(`{"tests":[]}`)
		})
		data, err := json.Marshal(job)
		Expect(err).NotTo(HaveOccurred())
		var decoded Job
		Expect(json.Unmarshal(data, &decoded)).To(Succeed())
		Expect(decoded).To(Equal(job))
		Expect(decoded.Protocol).To(Equal(4))
		Expect(SelectorArgs(decoded)).To(ContainElements("--cell=DB=a,partition=api", "--assigned-framework=go"))
		Expect(string(data)).NotTo(ContainSubstring(`"sha"`), "a job run in a synced source names no commit")
	})

	It("tells the child when its paths are the packages themselves", func() {
		paths := []string{"pkg", "pkg/sub"}
		trees := valid(func(j *Job) { j.Paths = paths })
		Expect(ChildArgs("gavel", trees, "/src", "")).NotTo(ContainElements("--exact-packages", "--whole-suites"))
		packages := valid(func(j *Job) { j.Paths, j.Packages, j.WholeSuites = paths, true, true })
		Expect(packages.Validate()).To(Succeed())
		args := ChildArgs("gavel", packages, "/src", "")
		Expect(args).To(ContainElements("--exact-packages", "--whole-suites"))
		Expect(args[len(args)-2:]).To(Equal(paths))
	})

	DescribeTable("accepts well-formed jobs",
		func(job Job) { Expect(job.Validate()).To(Succeed()) },
		Entry("test job", valid(func(*Job) {})),
		Entry("lint job", valid(func(j *Job) { j.Kind, j.Frameworks, j.Linters = KindLint, nil, []string{"golangci-lint"} })),
		Entry("test selectors", valid(func(j *Job) {
			j.Paths, j.PassThrough, j.Focus, j.ExtraArgs, j.Bench = []string{"pkg/sub", "...", "."}, []string{"-run", "TestA,B"}, "-x,y", []string{"-race"}, "."
			j.Failed = []byte(`{"tests":[]}`)
		})),
		Entry("an environment", valid(func(j *Job) { j.Env = map[string]string{"NPM_TOKEN": "x"} })),
	)

	DescribeTable("rejects jobs a runner must not run",
		func(job Job, reason string) { Expect(job.Validate()).To(MatchError(ContainSubstring(reason))) },
		Entry("unknown kind", valid(func(j *Job) { j.Kind = "exec" }), "job kind"),
		Entry("cell and shard", valid(func(j *Job) { j.Cell, j.Shard = "DB=a", "1/2" }), "conflicts"),
		Entry("matrix selector on lint", valid(func(j *Job) { j.Kind, j.Frameworks, j.NoMatrix = KindLint, nil, true }), "test selector"),
		Entry("no recursion on lint", valid(func(j *Job) { j.Kind, j.Frameworks, j.NoRecurse = KindLint, nil, true }), "test selector"),
		Entry("packages on a lint job", valid(func(j *Job) { j.Kind, j.Frameworks, j.Paths, j.Packages = KindLint, nil, []string{"pkg"}, true }), "test selector"),
		Entry("packages without paths", valid(func(j *Job) { j.Packages = true }), "lists none in paths"),
		Entry("linters on a test job", valid(func(j *Job) { j.Linters = []string{"ruff"} }), "send them as a lint job"),
		Entry("frameworks on a lint job", valid(func(j *Job) { j.Kind = KindLint }), "send them as a test job"),
		Entry("flag-like framework", valid(func(j *Job) { j.Frameworks = []string{"--exec=rm"} }), "frameworks value"),
		Entry("flag-like changed file", valid(func(j *Job) { j.ChangedFiles = []string{"-rf"} }), "changedFiles value"),
		Entry("comma that the child would split", valid(func(j *Job) { j.Linters, j.Frameworks, j.Kind = []string{"ruff,eslint"}, nil, KindLint }), "linters value"),
		Entry("unparseable timeout", valid(func(j *Job) { j.Timeout = "soon" }), "job timeout"),
		Entry("absolute path", valid(func(j *Job) { j.Paths = []string{"/etc"} }), "clean relative path"),
		Entry("path escaping the checkout", valid(func(j *Job) { j.Paths = []string{"../other"} }), "may not leave the checkout"),
		Entry("flag-like path", valid(func(j *Job) { j.Paths = []string{"--exec=rm"} }), "may not start with '-'"),
		Entry("extra arg the child would split", valid(func(j *Job) { j.ExtraArgs = []string{"-count=1,-v"} }), "extraArgs value"),
		Entry("test selector on a lint job", valid(func(j *Job) { j.Kind, j.Frameworks, j.Focus = KindLint, nil, "TestA" }), "lint job sets a test selector"),
		Entry("malformed failed snapshot", valid(func(j *Job) { j.Failed = []byte("{") }), "job failed"),
		Entry("a reserved env name", valid(func(j *Job) { j.Env = map[string]string{"PATH": "/tmp"} }), `job env: env name "PATH" is reserved`),
		Entry("a reserved env name listed for a push", valid(func(j *Job) { j.EnvNames = []string{"GIT_DIR"} }), `job envNames: env name "GIT_DIR" is reserved`),
	)
})
