//go:build !windows

package testrunner

import (
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/exec"
	commonsCtx "github.com/flanksource/commons/context"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Test process exit", func() {
	It("reaps a surviving child when the runner fails before its deadline", func(ctx SpecContext) {
		process := exec.NewExec("sh", "-c", "sleep 60 </dev/null >/dev/null 2>&1 &\necho $!\nexit 1").WithProcessGroup()
		process.SucceedOnNonZero = true
		DeferCleanup(process.KillTree)
		orch := &TestOrchestrator{RunOptions: RunOptions{TestTimeout: time.Minute}}
		runCtx, settle, outcome := orch.supervisePackage(commonsCtx.NewContext(ctx), process, "vault", nil)
		defer settle()
		result := process.WithContext(runCtx).Run().Result()
		Expect(result.ExitCode).To(Equal(1))
		child, err := strconv.Atoi(strings.TrimSpace(result.Stdout))
		Expect(err).NotTo(HaveOccurred())
		Expect(processAlive(child)).To(BeTrue())
		settle()
		Expect(outcome.TimedOut()).To(BeFalse())
		Expect(outcome.interrupted).NotTo(HaveOccurred())
		Eventually(func() bool { return processAlive(child) }).WithTimeout(3 * time.Second).Should(BeFalse())
	})
})
