package parsers

import (
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Go test cache diagnostics", func() {
	const pkg = "example.com/app"
	lookup := "testcache: " + pkg + ": test ID 505045 => 2a939f\n"
	resolved := "testcache: " + pkg + ": test ID 2a939f => input ID 838fa8 => 17ad0e\n"
	saved := "testcache: " + pkg + ": save test ID 2a939f => input ID 838fa8 => 17ad0e\n"

	DescribeTable("names why a package ran", func(stderr string, want GoCachePackage) {
		diagnostics, rest := ParseGoCacheDiagnostics(stderr)
		Expect(rest).To(BeEmpty())
		want.Package, want.Duration = pkg, time.Second
		Expect(diagnostics.Outcomes([]GoPackageRun{{Package: pkg, Duration: time.Second}})).To(Equal([]GoCachePackage{want}))
	},
		Entry("a test binary never seen before",
			strings.Repeat(lookup+"testcache: "+pkg+": input list not found: cache entry not found\n", 2)+saved,
			GoCachePackage{Reason: GoCacheNewBinary, Detail: "input list not found: cache entry not found"}),
		Entry("an input that changed",
			strings.Repeat(lookup+resolved+"testcache: "+pkg+": test output not found: cache entry not found\n", 2)+saved,
			GoCachePackage{Reason: GoCacheInputsChanged, Detail: "test output not found: cache entry not found"}),
		Entry("a flag that disables caching, which names no package",
			"testcache: caching disabled for test argument: -test.count=1\n",
			GoCachePackage{Reason: GoCacheUncacheable, Detail: "test argument: -test.count=1"}),
		Entry("a package outside any module",
			"testcache: caching disabled for package outside of module root, GOPATH, or GOROOT: "+pkg+"\n",
			GoCachePackage{Reason: GoCacheUncacheable, Detail: "outside a module"}),
		Entry("an input written moments before the lookup",
			lookup+"testcache: "+pkg+": input file /src/a.txt: file used as input is too new\n",
			GoCachePackage{Reason: GoCacheInputTooNew, Detail: "input file /src/a.txt: file used as input is too new"}),
		Entry("a run whose result could not be saved",
			lookup+"testcache: "+pkg+": input list not found: cache entry not found\n"+
				"testcache: "+pkg+": input file /src/a.txt: file used as input is too new\n",
			GoCachePackage{Reason: GoCacheNewBinary, Detail: "input list not found: cache entry not found", NotStored: GoCacheInputTooNew}),
		Entry("a missing cover profile",
			lookup+resolved+"testcache: "+pkg+": cached cover profile missing: cache entry not found\n",
			GoCachePackage{Reason: GoCacheCoverage, Detail: "cached cover profile missing: cache entry not found"}),
		Entry("no diagnostics at all", "", GoCachePackage{Reason: GoCacheUnknown}),
	)

	It("trusts go test's cached marker and keeps the rest of stderr", func() {
		diagnostics, rest := ParseGoCacheDiagnostics("compile warning\n" + lookup + "testcache: " + pkg + ": input list not found: miss\n" + lookup + resolved + "last line")
		Expect(rest).To(Equal("compile warning\nlast line"))
		Expect(diagnostics.Outcomes([]GoPackageRun{{Package: pkg, Cached: true}})).To(Equal([]GoCachePackage{{Package: pkg, Cached: true}}))
	})

	It("reads each package's outcome from the go test stream, skipping packages without tests", func() {
		input := `{"Action":"output","Package":"example.com/a","Output":"ok  \texample.com/a\t(cached)\n"}
{"Action":"pass","Package":"example.com/a","Elapsed":0}
{"Action":"output","Package":"example.com/b","Output":"FAIL\texample.com/b\t1.5s\n"}
{"Action":"fail","Package":"example.com/b","Elapsed":1.5}
{"Action":"skip","Package":"example.com/none","Elapsed":0}
{"Action":"run","Package":"example.com/killed","Test":"TestSlow"}
`
		Expect(GoPackageRuns(strings.NewReader(input))).To(Equal([]GoPackageRun{
			{Package: "example.com/a", Cached: true},
			{Package: "example.com/b", Failed: true, Duration: 1500 * time.Millisecond},
		}))
	})

	It("summarizes outcomes with the commonest reason first", func() {
		Expect(GoCacheSummary(nil)).To(BeEmpty())
		Expect(GoCacheSummary([]GoCachePackage{{Cached: true}, {Cached: true}})).To(Equal("Go cache: 2 cached, 0 ran"))
		Expect(GoCacheSummary([]GoCachePackage{
			{Cached: true}, {Reason: GoCacheInputsChanged}, {Reason: GoCacheNewBinary}, {Reason: GoCacheNewBinary}, {Reason: GoCacheUncacheable},
		})).To(Equal("Go cache: 1 cached, 4 ran (2 new binary, 1 inputs changed, 1 uncacheable)"))
	})
})
