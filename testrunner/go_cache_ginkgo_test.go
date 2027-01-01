package testrunner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/exec"
	"github.com/flanksource/gavel/testrunner/parsers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Go cache reports to gavel-proxy", func() {
	It("reports why a package ran, then that it was cached, keeping diagnostics out of the output", func() {
		var reports [][]parsers.GoCachePackage
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			// A GOCACHEPROG helper on this machine posts its own totals to the bare endpoint.
			if r.URL.Path != "/session/go-build/packages" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			var report []parsers.GoCachePackage
			Expect(json.NewDecoder(r.Body).Decode(&report)).To(Succeed())
			reports = append(reports, report)
			w.WriteHeader(http.StatusNoContent)
		}))
		DeferCleanup(proxy.Close)
		GinkgoT().Setenv(goCacheReportEnv, proxy.URL+"/session/go-build/")
		workDir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(workDir, "go.mod"), []byte("module example.com/proxied\n\ngo 1.24\n"), 0o600)).To(Succeed())
		// Under -trimpath only its content tells this binary from an earlier run's, which the Go cache may hold.
		code := fmt.Sprintf("package app\n\nimport \"testing\"\n\nfunc TestApp(t *testing.T) { t.Log(%q) }\n", workDir)
		Expect(os.WriteFile(filepath.Join(workDir, "app_test.go"), []byte(code), 0o600)).To(Succeed())
		GinkgoT().Setenv("GOWORK", "off")
		var tee bytes.Buffer
		for range 2 {
			o := &TestOrchestrator{
				RunOptions: RunOptions{WorkDir: workDir, Frameworks: []string{"go"}, StartingPaths: []string{"."}, OutputTee: &tee},
				registry:   DefaultRegistry(workDir),
			}
			results, err := o.Run()
			Expect(err).NotTo(HaveOccurred())
			Expect(results.Failed()).To(BeEmpty())
		}
		Expect(reports).To(HaveLen(2))
		Expect(reports[0]).To(ConsistOf(And(
			HaveField("Package", "example.com/proxied"), HaveField("Cached", false), HaveField("Reason", parsers.GoCacheNewBinary))))
		Expect(reports[1]).To(ConsistOf(And(HaveField("Cached", true), HaveField("Reason", BeEmpty()))))
		Expect(tee.String()).NotTo(ContainSubstring(parsers.GoTestCachePrefix))
	})

	It("appends to the GODEBUG a run already has", func() {
		GinkgoT().Setenv("GODEBUG", "http2client=0")
		process := exec.NewExec("go")
		(&goCacheReport{}).instrument(process)
		Expect(process.Env).To(HaveKeyWithValue("GODEBUG", "http2client=0,gocachetest=1"))
		process = exec.NewExec("go").WithEnv(map[string]string{"GODEBUG": "madvdontneed=1"})
		(&goCacheReport{}).instrument(process)
		Expect(process.Env).To(HaveKeyWithValue("GODEBUG", "madvdontneed=1,gocachetest=1"))
	})

	It("leaves runs outside a proxy alone", func() {
		GinkgoT().Setenv(goCacheReportEnv, "")
		report := newGoCacheReport()
		process := exec.NewExec("go")
		report.instrument(process)
		Expect(process.Env).NotTo(HaveKey("GODEBUG"))
		Expect(report.collect("", "testcache: kept\n")).To(Equal("testcache: kept\n"))
	})

	It("drops diagnostics split across writes and passes everything else through at once", func() {
		var out bytes.Buffer
		filter, flush := (&goCacheReport{}).tee(&out)
		for _, part := range []string{"compi", "ling\ntest", "cache: pkg: test ID", " 1 => 2\ntesting", "\nlast"} {
			Expect(filter.Write([]byte(part))).To(Equal(len(part)))
		}
		Expect(out.String()).To(Equal("compiling\ntesting\nlast"))
		Expect(flush()).To(Succeed())
		Expect(out.String()).To(Equal("compiling\ntesting\nlast"))
	})

	DescribeTable("keeps output that only resembles a diagnostic", func(want string, parts ...string) {
		var out bytes.Buffer
		filter, flush := (&goCacheReport{}).tee(&out)
		for _, part := range parts {
			Expect(filter.Write([]byte(part))).To(Equal(len(part)))
		}
		Expect(flush()).To(Succeed())
		Expect(out.String()).To(Equal(want))
	},
		Entry("an unfinished last line", "ok\ntest", "ok\n", "test"),
		Entry("the prefix in a later write of an ordinary line", "see testcache: docs\n", "see ", "testcache: docs\n"),
		Entry("but not an unfinished diagnostic", "ok\n", "ok\n", "testcache: pkg: test ID"),
	)
})
