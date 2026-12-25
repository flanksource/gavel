package main

import (
	"errors"
	"strings"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("remote runner logs", func() {
	const missingYacc = `pkg/datemath/datemath.go:3: running "goyacc": exec: "goyacc": executable file not found in $PATH`
	const missingCorepack = `webapp/embed.go:9: running "corepack": exec: "corepack": executable file not found in $PATH`

	BeforeEach(func() {
		DeferCleanup(func(previous bool) { clicky.Flags.NoProgress = previous }, clicky.Flags.NoProgress)
		clicky.Flags.NoProgress = false
	})

	It("retains the severity of prepare diagnostics alongside ordinary runner output", func() {
		group := clicky.StartGroup[struct{}]("remote logs")
		step := group.StartStep("remote:builder (go test)")
		log := newRemoteLog(step.Task(), "builder")
		lines := []struct{ level, message string }{
			{"info", "08:21:11.151 INF ===== prepare: go generate . ====="},
			{"info", "restored toolchains webapp (11.173s)"},
			{"error", missingYacc},
			{"error", missingCorepack},
			{"error", "08:21:11.991 ERR Command test failed"},
			{"error", "Error: prepare go generate .: exit status 1"},
			{"error", "prepare go generate .: exit status 1"},
			{"info", "08:21:12.019 INF gavel job: gavel test stopped after shutdown with exit code 1"},
			{"warn", "08:21:12.021 \x1b[33mWRN\x1b[0m cache full"},
			{"warn", "warning: 90% disk usage"},
			{"info", "    calc_test.go:35: got the expected error"},
			{"error", "pkg/calc.go:15:6: undefined: total"},
			{"error", `exec: "tool": executable file not found in $PATH`},
			{"error", "fatal: failed to fetch"},
		}
		var output strings.Builder
		for _, line := range lines {
			output.WriteString(line.message + "\r\n")
		}
		_, err := log.Write([]byte(output.String()))
		log.Flush()
		step.Finish(errors.New("prepare go generate .: exit status 1"))
		Expect(err).NotTo(HaveOccurred())

		entries := clickytask.SnapshotTask(step.Task(), group.Group).Logs
		Expect(entries).To(HaveLen(len(lines)))
		for i, line := range lines {
			Expect(entries[i].Message).To(Equal(line.message))
			Expect(entries[i].Level).To(Equal(line.level), "%s", line.message)
		}
		rendered := step.Task().Pretty()
		for _, message := range []string{missingYacc, missingCorepack} {
			Expect(rendered.Children).To(ContainElement(SatisfyAll(
				HaveField("Content", "\n"+message), HaveField("Style", "text-red-600"),
			)))
		}
	})

	It("keeps the runner prefix and raw diagnostics with progress disabled", func() {
		clicky.Flags.NoProgress = true
		var output strings.Builder
		DeferCleanup(logger.SetOutput, logger.GetOutput())
		logger.SetOutput(&output)
		log := newRemoteLog(nil, "builder")
		_, err := log.Write([]byte(missingYacc + "\n" + missingCorepack))
		Expect(err).NotTo(HaveOccurred())
		log.Flush()
		Expect(output.String()).To(Equal("[builder] " + missingYacc + "\n[builder] " + missingCorepack + "\n"))
	})
})
