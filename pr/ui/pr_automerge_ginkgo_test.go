package ui

import (
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Refreshing auto-merge state", func() {
	enabled := &model.AutoMergeInfo{Method: "SQUASH", EnabledAt: "2026-11-03T04:00:00Z"}

	DescribeTable("replaces what was held", func(ctx SpecContext, before, after *model.AutoMergeInfo) {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`[]`))
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
		now := time.Now()
		held := github.PRListItem{Repo: "acme/app", Number: 1, State: "OPEN", UpdatedAt: now, AutoMerge: before}
		current := &model.PRInfo{Number: 1, State: "OPEN", BaseRefName: "main", UpdatedAt: now, AutoMerge: after}

		detail := refreshPRRuns(github.Options{Context: ctx, Repo: "acme/app", Token: "test-token"},
			prDetail{PR: &model.PRInfo{Number: 1, State: "OPEN", BaseRefName: "main", AutoMerge: before}}, current)
		Expect(detail.PR.AutoMerge).To(Equal(after))

		row := PRRow{PRListItem: held}
		projectActivity(&row.PRListItem, current, nil)
		Expect(row.AutoMerge).To(Equal(after))

		server := &Server{prs: github.PRSearchResults{held}}
		server.publishPRSummary(row)
		Expect(server.prs[0].AutoMerge).To(Equal(after))
	},
		Entry("when it was enabled", nil, enabled),
		Entry("when it was disabled", enabled, nil),
	)
})
