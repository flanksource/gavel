package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Auto-merge state", func() {
	const selection = "autoMergeRequest { mergeMethod enabledAt }"
	enabled := &model.AutoMergeInfo{Method: "SQUASH", EnabledAt: "2026-11-03T04:00:00Z"}

	It("is requested by both dashboard searches and listed with each PR", func() {
		Expect(prSearchQuery).To(ContainSubstring(selection))
		Expect(prSearchQueryWithStatus).To(ContainSubstring(selection))
		var page searchResult
		Expect(json.Unmarshal([]byte(`{"nodes":[
			{"number":1,"autoMergeRequest":{"mergeMethod":"SQUASH","enabledAt":"2026-11-03T04:00:00Z"}},
			{"number":2,"autoMergeRequest":null}]}`), &page)).To(Succeed())
		Expect(page.items(PRSearchOptions{})).To(HaveExactElements(
			HaveField("AutoMerge", enabled), HaveField("AutoMerge", BeNil())))
	})

	It("is read with a PR's live activity", func(ctx SpecContext) {
		Expect(prActivityFields).To(ContainSubstring(selection))
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"r0":{"pullRequest":{"number":17,"autoMergeRequest":{"mergeMethod":"SQUASH","enabledAt":"2026-11-03T04:00:00Z"}}}}}`))
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		rows, _, err := FetchPRActivities(Options{Context: ctx, Token: "test-token"}, []PRListItem{{Repo: "acme/first", Number: 17}})
		Expect(err).NotTo(HaveOccurred())
		Expect(rows).To(HaveExactElements(HaveField("PR.AutoMerge", enabled)))
	})
})
