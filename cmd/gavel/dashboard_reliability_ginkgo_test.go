package main

import (
	"io"
	"strings"

	"github.com/flanksource/commons/logger"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("dashboard log sink", func() {
	It("allows a second logger call to complete while the destination is blocked", func() {
		read, write := io.Pipe()
		DeferCleanup(read.Close)
		DeferCleanup(write.Close)
		previous := logger.GetOutput()
		logger.SetOutput(write)
		DeferCleanup(func() { logger.SetOutput(previous) })
		output, err := startDashboardLogOutput()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(output.close)
		var observed strings.Builder
		draining := make(chan struct{})
		DeferCleanup(func() {
			_ = write.Close()
			Eventually(draining).Should(BeClosed())
			Expect(observed.String()).To(And(ContainSubstring("first trace"), ContainSubstring("poll completed")))
		})
		logged := make(chan struct{})
		dbLog := logger.New("blocked-dashboard-output")
		dbLog.SetLogLevel("info")
		go func() {
			dbLog.Infof("first trace")
			dbLog.Infof("poll completed")
			close(logged)
		}()
		Eventually(logged).Should(BeClosed())
		Expect(output.primary.Stats().PendingRecords).To(Equal(2))
		go func() {
			defer close(draining)
			_, _ = io.Copy(&observed, read)
		}()
		Eventually(func() int { return output.primary.Stats().PendingRecords }).Should(BeZero())
	})
})
