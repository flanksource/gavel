package main

import (
	"context"
	"errors"

	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("UI hold", func() {
	It("skips a failed run's UI hold, still publishing its error, when the run itself was stopped", func() {
		parent, cancel := context.WithCancel(context.Background())
		stop, stopSignals := notifyStopSignals(parent)
		DeferCleanup(stopSignals)
		cancel()
		server := testui.NewServer()
		runErr := errors.New("go test ./slow: context canceled")
		held := false

		holdFailedRunUI(server, stop, runErr, func() { held = true })

		Expect([]any{held, server.Snapshot().Error, server.Snapshot().Status.Running}).To(Equal([]any{false, runErr.Error(), false}))
	})
})
