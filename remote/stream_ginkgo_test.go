package remote

import (
	"context"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

var _ = Describe("Watch", func() {
	const token = "offload-token"
	var (
		server *testui.Server
		ui     *httptest.Server
		ctx    context.Context
	)

	BeforeEach(func() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(context.Background())
		DeferCleanup(cancel)
		server = testui.NewServer()
		server.SetToken(token)
		server.BeginRun("test")
		ui = httptest.NewServer(server.Handler())
		DeferCleanup(ui.Close)
	})

	It("fails with the HTTP status when the token is wrong", func() {
		snapshots, errs := Watch(ctx, http.DefaultClient, ui.URL, "wrong")
		Eventually(snapshots).Should(BeClosed())
		Eventually(errs).Should(Receive(MatchError(ContainSubstring("HTTP %d", http.StatusUnauthorized))))
	})

	It("streams the run's snapshots and ends cleanly when it is done", func() {
		snapshots, errs := Watch(ctx, http.DefaultClient, ui.URL, token)
		Eventually(snapshots).Should(Receive(HaveField("Status.Running", BeTrue())))

		server.SetResults([]parsers.Test{{Name: "TestRemote", Passed: true}})
		server.MarkDone()

		var last testui.Snapshot
		for snapshot := range snapshots {
			last = snapshot
		}
		Expect(last.Status.Running).To(BeFalse())
		Expect(last.Tests).To(ContainElement(HaveField("Name", "TestRemote")))
		Expect(errs).To(Receive(BeNil()))
	})
})
