package testrunner

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("test cells", func() {
	var repo string

	write := func(name, content string) {
		GinkgoHelper()
		path := filepath.Join(repo, name)
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
	}
	pkg := func(dir, test, body string) {
		GinkgoHelper()
		write(dir+"/x_test.go", fmt.Sprintf("package %s\nimport (\"testing\"; \"os\")\nfunc %s(t *testing.T) { _ = os.Args; %s }\n", filepath.Base(dir), test, body))
	}
	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("GOWORK", "off")
		GinkgoT().Setenv("GOFLAGS", "-mod=mod")
		repo = GinkgoT().TempDir()
		write("go.mod", "module example.com/cells\n\ngo 1.22\n")
		out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
	})

	run := func(opts RunOptions) ([]parsers.Test, error) {
		GinkgoHelper()
		dirs, err := workspace.Resolve(repo)
		Expect(err).NotTo(HaveOccurred())
		opts.WorkDir, opts.Dirs, opts.Recursive = repo, dirs, true
		result, err := Run(opts)
		tests, _ := result.([]parsers.Test)
		return tests, err
	}
	// leaves are the tests below nodes, as "TestName", or "TestName!" when it failed.
	leaves := func(nodes []parsers.Test) []string {
		var names []string
		var walk func([]parsers.Test)
		walk = func(tests []parsers.Test) {
			for _, test := range tests {
				if len(test.Children) > 0 {
					walk(test.Children)
					continue
				}
				name := test.Name
				if test.Failed {
					name += "!"
				}
				names = append(names, name)
			}
		}
		walk(nodes)
		slices.Sort(names)
		return names
	}

	It("repeats the suite in every combination, each with its own environment", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [postgres, sqlite]}}}\n")
		pkg("a", "TestDB", `if os.Getenv("DB") != "postgres" { t.Fatal(os.Getenv("DB")) }`)
		tests, err := run(RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(tests).To(HaveExactElements(HaveField("Name", "DB=postgres"), HaveField("Name", "DB=sqlite")))
		Expect(leaves(tests[:1])).To(Equal([]string{"TestDB"}))
		Expect(leaves(tests[1:])).To(Equal([]string{"TestDB!"}))
		Expect(tests[0].Failed).To(BeFalse())
		Expect(tests[1].Failed).To(BeTrue(), "a combination's node rolls its tests up")
	})

	It("counts and streams the tests of every cell", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [postgres, sqlite]}}, parallel: 2}\n")
		pkg("a", "TestDB", "")
		var summary parsers.TestSummary
		updates := make(chan []parsers.Test, 64)
		_, err := run(RunOptions{SummaryOut: &summary, Updates: updates})
		Expect(err).NotTo(HaveOccurred())
		Expect(summary.Passed).To(Equal(2))
		var last []parsers.Test
		for update := range updates {
			last = update
		}
		Expect(leaves(last)).To(Equal([]string{"TestDB", "TestDB"}))
	})

	It("gives each partition its paths and one without paths the rest, nested modules included", func() {
		write(".gavel.yaml", "test:\n  partitions:\n    - {name: slow, paths: [./e2e, ./tools], env: {SLOW: \"1\"}}\n    - {name: rest}\n")
		pkg("e2e", "TestE2E", `if os.Getenv("SLOW") != "1" { t.Fatal("not slow") }`)
		pkg("unit", "TestUnit", `if os.Getenv("SLOW") != "" { t.Fatal("slow") }`)
		write("tools/go.mod", "module example.com/tools\n\ngo 1.22\n")
		pkg("tools/gen", "TestTool", "")
		tests, err := run(RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(tests).To(HaveExactElements(HaveField("Name", "partition=slow"), HaveField("Name", "partition=rest")))
		Expect(leaves(tests[:1])).To(Equal([]string{"TestE2E", "TestTool"}))
		Expect(leaves(tests[1:])).To(Equal([]string{"TestUnit"}))
	})

	It("runs every package in exactly one shard, and all of them in a local run", func() {
		write(".gavel.yaml", "test: {shards: 3}\n")
		var want []string
		for i := range 7 {
			name := fmt.Sprintf("p%d", i)
			pkg(name, "Test"+strings.ToUpper(name), "")
			want = append(want, "Test"+strings.ToUpper(name))
		}
		write("tools/go.mod", "module example.com/tools\n\ngo 1.22\n")
		pkg("tools/gen", "TestTool", "")
		want = append(want, "TestTool")

		var got []string
		for shard := 1; shard <= 3; shard++ {
			tests, err := run(RunOptions{Cell: fmt.Sprintf("shard=%d/3", shard)})
			Expect(err).NotTo(HaveOccurred())
			Expect(len(leaves(tests))).To(BeNumerically(">=", 2))
			got = append(got, leaves(tests)...)
		}
		slices.Sort(got)
		Expect(got).To(Equal(want))

		tests, err := run(RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(Equal(want))
	})

	It("runs a package with ordinary and Ginkgo tests in one shard", func() {
		scoped := func(shard int) map[Framework][]string {
			o := &TestOrchestrator{RunOptions: RunOptions{WorkDir: repo, scope: cellScope{shard: shard, shards: 2}}}
			packages := map[Framework][]string{parsers.GoTest: {"./a", "./b", "./c", "./d"}, parsers.Ginkgo: {"./b", "./d"}}
			_, err := o.ownPackages(packages)
			Expect(err).NotTo(HaveOccurred())
			return packages
		}
		first, second := scoped(1), scoped(2)
		Expect(slices.Concat(first[parsers.GoTest], second[parsers.GoTest])).To(ConsistOf("./a", "./b", "./c", "./d"))
		for _, shard := range []map[Framework][]string{first, second} {
			for _, pkg := range []string{"./b", "./d"} {
				Expect(slices.Contains(shard[parsers.Ginkgo], pkg)).To(Equal(slices.Contains(shard[parsers.GoTest], pkg)))
			}
		}
	})

	It("fails a populated shard when the focus matches no tests", func() {
		pkg("one", "TestOne", "")
		pkg("two", "TestTwo", "")
		_, err := run(RunOptions{Shard: "1/2", Focus: "NoSuchTest"})
		Expect(err).To(MatchError(ErrNoTestsExecuted))
	})

	It("accepts a remote-only implicit partition but not an empty path", func() {
		write(".gavel.yaml", "test: {partitions: [{name: api, paths: [./api]}]}\n")
		pkg("api", "TestOne", "")
		opts := RunOptions{RemoteFrameworks: []string{"go test"}}
		_, err := run(opts)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Remove(filepath.Join(repo, "api/x_test.go"))).To(Succeed())
		pkg("elsewhere", "TestOther", "")
		_, err = run(opts)
		Expect(err).To(MatchError(ErrNoTestsExecuted))
	})

	It("excludes the claimed Ginkgo bootstrap from a mixed remainder", func() {
		write(".gavel.yaml", "test: {partitions: [{name: specs, paths: [./api], framework: [ginkgo]}, {name: rest}]}\n")
		pkg("api", "TestOrdinary", "")
		write("api/suite_test.go", "package api\nimport \"testing\"\nfunc RunSpecs(t *testing.T) { t.Fatal() }\nfunc TestSuite(t *testing.T) { RunSpecs(t) }\n")
		tests, err := run(RunOptions{Cell: "partition=rest"})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(ConsistOf("TestOrdinary"))
	})

	It("reruns a recorded module only in the matching root of a new checkout", func() {
		for _, module := range []string{"one", "two"} {
			write(module+"/go.mod", "module example.com/"+module+"\n\ngo 1.22\n")
			pkg(module+"/api", "TestAPI", "")
		}
		saved := filepath.Join(repo, "failed.json")
		write("failed.json", `{"git":{"root":"/ci/checkout"},"tests":[{"name":"TestAPI","framework":"go test","package_path":"./api","work_dir":"/ci/checkout/one","failed":true}]}`)
		tests, err := run(RunOptions{Failed: saved})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(Equal([]string{"TestAPI"}))
	})

	It("rejects a passing namesake in a different execution root", func() {
		test := parsers.Test{Framework: parsers.GoTest, PackagePath: "./api", Name: "TestAPI", WorkDir: filepath.Join(repo, "one")}
		opts := RunOptions{WorkDir: repo, scope: cellScope{failures: map[Framework][]parsers.Test{parsers.GoTest: {test}}}}
		test.WorkDir = filepath.Join(repo, "two")
		Expect(opts.checkRerun([]parsers.Test{test})).To(MatchError(ContainSubstring("TestAPI")))
	})

	It("resolves local cell names after removing partitions and shards", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [a, b]}}, shards: 2, partitions: [{name: api, paths: [./api]}]}\n")
		opts := RunOptions{WorkDir: repo, StartingPaths: []string{"./api"}, Rerun: RerunSource{WorkDir: repo, Cell: "DB=b"}}
		cells, err := opts.cells()
		Expect(err).NotTo(HaveOccurred())
		Expect(cells).To(HaveLen(1))
		Expect(cells[0].Env()["DB"]).To(Equal("b"))
	})

	It("reports an empty partition alongside a passing one", func() {
		write(".gavel.yaml", "test: {partitions: [{name: api, paths: [./api]}, {name: rest}]}\n")
		pkg("api", "TestOne", "")
		_, err := run(RunOptions{})
		Expect(err).To(MatchError(ContainSubstring("partition=rest")))
		Expect(err).To(MatchError(ErrNoTestsExecuted))
	})

	It("leaves Go packages to rest under a browser-only path", func() {
		write(".gavel.yaml", "test: {partitions: [{name: browser, paths: [./web], framework: [playwright]}, {name: rest}]}\n")
		pkg("web", "TestAPI", "")
		pkg("other", "TestOther", "")
		tests, err := run(RunOptions{Cell: "partition=rest"})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(ConsistOf("TestAPI", "TestOther"))
	})

	It("discovers modules nested below a partition directory only in that partition", func() {
		write(".gavel.yaml", "test: {partitions: [{name: services, paths: [./services]}, {name: rest}]}\n")
		pkg("services", "TestRoot", "")
		pkg("other", "TestOther", "")
		write("services/api/go.mod", "module example.com/api\n\ngo 1.22\n")
		pkg("services/api", "TestNested", "")
		tests, err := run(RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests[:1])).To(ConsistOf("TestNested", "TestRoot"))
		Expect(leaves(tests[1:])).To(Equal([]string{"TestOther"}))
	})

	It("uses the matrix axis over inherited runtime defaults", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [sqlite]}}}\n")
		pkg("db", "TestDB", `if os.Getenv("DB") != "sqlite" { t.Fatal(os.Getenv("DB")) }`)
		tests, err := run(RunOptions{Runtime: processruntime.Options{Env: map[string]string{"DB": "postgres"}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(Equal([]string{"TestDB"}))
	})

	It("reruns only recorded failing cells with their partition environment and tags", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [a, b]}}, partitions: [{name: api, paths: [./api], tags: [integration], env: {MODE: slow}}, {name: rest}]}\n")
		write("api/api_test.go", "//go:build integration\n\npackage api\nimport (\"testing\"; \"os\")\nfunc TestAPI(t *testing.T) { if os.Getenv(\"DB\") == \"b\" && os.Getenv(\"MODE\") == \"slow\" { t.Fatal() } }\n")
		pkg("other", "TestOther", `if os.Getenv("DB") == "a" { t.Fatal() }`)
		first, err := run(RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(first)).To(ContainElements("TestAPI!", "TestOther!"))
		data, err := json.Marshal(map[string]any{"tests": first})
		Expect(err).NotTo(HaveOccurred())
		saved := filepath.Join(GinkgoT().TempDir(), "failed.json")
		Expect(os.WriteFile(saved, data, 0o600)).To(Succeed())
		pkg("other", "TestOther", "")
		tests, err := run(RunOptions{Failed: saved})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(ConsistOf("TestAPI!", "TestOther"))
	})

	It("fails when a previously failing test disappears from an otherwise passing cell", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [sqlite]}}}\n")
		pkg("api", "TestStillHere", "")
		saved := filepath.Join(GinkgoT().TempDir(), "failed.json")
		writeFailure := func(name string) parsers.Test {
			return parsers.Test{Cell: "DB=sqlite", Name: name, PackagePath: "./api", Framework: parsers.GoTest, Failed: true}
		}
		data, err := json.Marshal(map[string]any{"tests": []parsers.Test{writeFailure("TestStillHere"), writeFailure("TestMissing")}})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(saved, data, 0o600)).To(Succeed())
		_, err = run(RunOptions{Failed: saved})
		Expect(err).To(MatchError(ContainSubstring("TestMissing")))
		var missing int
		for _, shard := range []string{"1/2", "2/2"} {
			_, err = run(RunOptions{Failed: saved, Shard: shard})
			if err != nil {
				Expect(err).To(MatchError(ContainSubstring("TestMissing")))
				missing++
			}
		}
		Expect(missing).To(Equal(1))
	})

	It("passes a shard that drew no packages", func() {
		pkg("only", "TestOnly", "")
		var ran []string
		for _, shard := range []string{"1/2", "2/2"} {
			tests, err := run(RunOptions{Shard: shard})
			Expect(err).NotTo(HaveOccurred())
			ran = append(ran, leaves(tests)...)
		}
		Expect(ran).To(Equal([]string{"TestOnly"}))
	})

	It("fails a shard of a suite that has no tests at all", func() {
		for _, opts := range []RunOptions{{Shard: "1/2"}, {Cell: "shard=2/2"}} {
			write(".gavel.yaml", "test: {shards: 2}\n")
			if opts.Shard != "" {
				write(".gavel.yaml", "test: {}\n")
			}
			_, err := run(opts)
			Expect(err).To(MatchError(ErrNoTestsExecuted))
		}
	})

	It("fails every shard of a suite whose only fixture files declare no fixtures", func() {
		write("README.md", "# Nothing to run\n")
		for _, shard := range []string{"1/2", "2/2"} {
			_, err := run(RunOptions{Shard: shard, Fixtures: true, FixtureFiles: []string{"**/*.md"}})
			Expect(err).To(MatchError(ErrNoTestsExecuted), shard)
		}
	})

	It("passes a shard that left the only fixtures to another", func() {
		write("checks.md", "# Checks\n\n| Name | Command | CEL |\n|------|---------|-----|\n| passes | printf hello | stdout == \"hello\" |\n")
		var ran []string
		for _, shard := range []string{"1/2", "2/2"} {
			tests, err := run(RunOptions{Shard: shard, Fixtures: true, FixtureFiles: []string{"**/*.md"}})
			Expect(err).NotTo(HaveOccurred(), shard)
			ran = append(ran, leaves(tests)...)
		}
		Expect(ran).To(HaveLen(1))
	})

	It("reruns a nested module's test with the settings of the cell it ran in", func() {
		write(".gavel.yaml", "test:\n  shards: 3\n  matrix: {axes: {DB: [a, b]}}\n  partitions:\n    - {name: slow, paths: [./e2e, ./tools], env: {SLOW: \"1\"}}\n    - {name: rest}\n")
		pkg("e2e", "TestE2E", "")
		write("tools/go.mod", "module example.com/tools\n\ngo 1.22\n")
		pkg("tools/gen", "TestTool", `if os.Getenv("SLOW")+os.Getenv("DB") != "1b" { t.Fatal(os.Getenv("SLOW"), os.Getenv("DB")) }`)
		dirs, err := workspace.Resolve(repo)
		Expect(err).NotTo(HaveOccurred())
		for _, opts := range []RunOptions{
			{Rerun: RerunSource{WorkDir: repo, Cell: "DB=b,partition=slow"}},
			{Rerun: RerunSource{WorkDir: repo, Cell: "DB=b,partition=slow,shard=1/3"}},
			{Rerun: RerunSource{WorkDir: repo}, Cell: "DB=b,partition=slow,shard=2/3"},
		} {
			opts.WorkDir, opts.Dirs, opts.StartingPaths = filepath.Join(repo, "tools"), dirs, []string{"./gen"}
			result, err := Run(opts)
			Expect(err).NotTo(HaveOccurred())
			tests := result.([]parsers.Test)
			Expect(leaves(tests)).To(Equal([]string{"TestTool"}))
			Expect(tests[0].Cell).To(Equal(opts.Rerun.Cell), "results go back below the node they were rerun from")
		}
	})

	It("shards every combination with --shard", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [a, b]}}}\n")
		pkg("one", "TestOne", "")
		pkg("two", "TestTwo", "")
		var ran []string
		for _, shard := range []string{"1/2", "2/2"} {
			tests, err := run(RunOptions{Shard: shard})
			Expect(err).NotTo(HaveOccurred())
			Expect(leaves(tests)).To(HaveLen(2))
			ran = append(ran, leaves(tests)...)
		}
		Expect(ran).To(ConsistOf("TestOne", "TestOne", "TestTwo", "TestTwo"))
	})

	It("reruns failures in the shard that has them and passes the other", func() {
		pkg("one", "TestOne", "t.Fatal()")
		pkg("two", "TestTwo", "")
		failed, err := run(RunOptions{})
		Expect(err).NotTo(HaveOccurred())
		data, err := json.Marshal(map[string]any{"tests": failed})
		Expect(err).NotTo(HaveOccurred())
		saved := filepath.Join(GinkgoT().TempDir(), "failed.json")
		Expect(os.WriteFile(saved, data, 0o600)).To(Succeed())
		var ran []string
		for _, shard := range []string{"1/2", "2/2"} {
			tests, err := run(RunOptions{Shard: shard, Failed: saved})
			Expect(err).NotTo(HaveOccurred())
			ran = append(ran, leaves(tests)...)
		}
		Expect(ran).To(Equal([]string{"TestOne!"}))
	})

	It("accepts a shard count past 32 bits", func() {
		pkg("one", "TestOne", "")
		_, err := run(RunOptions{Shard: "1/4294967296"})
		Expect(err).NotTo(HaveOccurred())
	})

	It("still fails when no cell ran a test", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [a, b]}}}\n")
		_, err := run(RunOptions{})
		Expect(err).To(MatchError(ErrNoTestsExecuted))
	})

	It("repeats chosen paths in each combination without partitioning them", func() {
		write(".gavel.yaml", "test:\n  matrix: {axes: {DB: [a, b]}}\n  partitions: [{name: one, paths: [./one]}, {name: rest}]\n")
		pkg("one", "TestOne", "")
		pkg("two", "TestTwo", "")
		tests, err := run(RunOptions{StartingPaths: []string{"./two"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(tests).To(HaveExactElements(HaveField("Name", "DB=a"), HaveField("Name", "DB=b")))
		Expect(leaves(tests)).To(Equal([]string{"TestTwo", "TestTwo"}))
	})

	It("runs the suite once with --no-matrix", func() {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [a, b]}}}\n")
		pkg("one", "TestOne", `if os.Getenv("DB") != "" { t.Fatal() }`)
		tests, err := run(RunOptions{NoMatrix: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(leaves(tests)).To(Equal([]string{"TestOne"}))
	})

	DescribeTable("refuses", func(opts RunOptions, message string) {
		write(".gavel.yaml", "test: {matrix: {axes: {DB: [a]}}}\n")
		_, err := run(opts)
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("an unknown cell", RunOptions{Cell: "DB=b"}, `no test cell "DB=b"`),
		Entry("a cell with --no-matrix", RunOptions{Cell: "DB=a", NoMatrix: true}, "--no-matrix"),
		Entry("a cell with a shard", RunOptions{Cell: "DB=a", Shard: "1/2"}, "--shard"),
		Entry("a shard past the last", RunOptions{Shard: "3/2"}, "want <shard>/<shards>"),
		Entry("a malformed shard", RunOptions{Shard: "2"}, "want <shard>/<shards>"),
	)
})
