package testrunner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/exec"
	commonsCtx "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Adaptive test supervision", func() {
	It("stops an owned process group and leaves its peer running", func(ctx SpecContext) {
		file := filepath.Join(GinkgoT().TempDir(), "child.pid")
		process := exec.NewExec("sh", "-c", "sleep 60 &\nprintf '%s' \"$!\" > \"$1\"\nwait", "test", file).WithProcessGroup()
		peer := exec.NewExec("sleep", "60").WithProcessGroup()
		peerDone := make(chan struct{})
		go func() {
			defer close(peerDone)
			peer.Run()
		}()
		Eventually(peer.IsRunning).WithContext(ctx).Should(BeTrue())
		DeferCleanup(func() {
			Expect(peer.Terminate()).To(Succeed())
			Eventually(peerDone).Should(BeClosed())
		})

		swap := make(chan struct{})
		watch := func(ctx context.Context, _ func() bool) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-swap:
				return slots.ErrHostSwapping
			}
		}
		runCtx, settle, outcome := (&TestOrchestrator{}).supervisePackage(commonsCtx.NewContext(ctx), process, "test-package", watch)
		completed := make(chan *exec.ExecResult, 1)
		go func() { completed <- process.WithContext(runCtx).Run().Result() }()
		DeferCleanup(settle)
		var childPID int
		Eventually(func() error {
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			childPID, err = strconv.Atoi(string(data))
			return err
		}).WithContext(ctx).Should(Succeed())
		close(swap)
		Eventually(completed).WithContext(ctx).Should(Receive(HaveField("ExitCode", Not(BeZero()))))
		settle()
		Expect(errors.Is(outcome.interrupted, slots.ErrHostSwapping)).To(BeTrue())
		Expect(outcome.TimedOut()).To(BeFalse())
		Eventually(func() bool { return processAlive(childPID) }).WithContext(ctx).Should(BeFalse())
		Expect(peer.IsRunning()).To(BeTrue())
	}, SpecTimeout(10*time.Second))

	It("keeps completed Go outcomes and records unfinished tests separately", func() {
		const jsonStream = `{"Action":"run","Package":"example.com/test","Test":"TestCompleted"}
{"Action":"pass","Package":"example.com/test","Test":"TestCompleted"}
{"Action":"run","Package":"example.com/test","Test":"TestInFlight"}
`
		parsed, err := parsers.ParseGoTestBatch(strings.NewReader(jsonStream), "", nil)
		Expect(err).NotTo(HaveOccurred())
		results := (interruptedPackage{
			framework: parsers.GoTest, path: ".", result: &exec.ExecResult{ExitCode: 1}, cause: slots.ErrHostSwapping,
		}).apply(parsed["example.com/test"])
		stampAttempts(results, attemptStamp{ExitCode: 1})
		Expect(results.All()).To(ConsistOf(
			And(HaveField("Name", "TestCompleted"), HaveField("Passed", true), HaveField("Interruption", "")),
			And(HaveField("Name", "TestInFlight"), HaveField("Failed", true), HaveField("Interruption", slots.HostSwapping),
				HaveField("Attempts", HaveExactElements(HaveField("Interruption", slots.HostSwapping)))),
		))
	})

	It("creates a rerunnable package result when a killed browser runner leaves no report", func() {
		run := &runners.TestRun{Framework: parsers.Playwright, ReportPath: filepath.Join(GinkgoT().TempDir(), "report.json")}
		process := &exec.ExecResult{ExitCode: 1, Command: "playwright", Stderr: "browser closed"}
		results, err := (&TestOrchestrator{}).parseTestResults(run, process, ".")
		Expect(err).To(MatchError(ContainSubstring("open playwright report")))
		results = (interruptedPackage{
			framework: parsers.Playwright, path: ".", result: process, cause: slots.ErrHostSwapping,
		}).apply(results)
		output, err := json.Marshal(results.All())
		Expect(err).NotTo(HaveOccurred())
		Expect(string(output)).To(ContainSubstring(`"interruption":"host-swapping","package_interruption":true`))
		Expect(results.All()).To(HaveExactElements(And(HaveField("Failed", true), HaveField("PackagePath", "."), HaveField("Stderr", "browser closed"))))
	})
})
