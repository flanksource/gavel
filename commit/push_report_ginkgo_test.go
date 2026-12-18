package commit

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/changereport"
	"github.com/flanksource/gavel/verify"
	"github.com/flanksource/repomap"
	"github.com/flanksource/repomap/changeclass"
)

var _ = Describe("prContent with pr.report", func() {
	var (
		calls  []PRContentInput
		deps   pushDeps
		sample changereport.Report
		in     PRContentInput
	)
	BeforeEach(func() {
		calls = nil
		sample = changereport.Report{Base: changereport.Ref{Name: "main"}, Head: changereport.Ref{Name: "HEAD"}}
		Expect(sample.Group([]changereport.Change{{ID: "a", Source: "code", Path: "a.go", Symbol: "A", Status: api.ChangeChanged, Category: changeclass.Behaviour, Severity: repomap.Medium}})).To(Succeed())
		deps = pushDeps{
			generatePRPrompt: func(_ context.Context, in PRContentInput) (PRContent, error) {
				calls = append(calls, in)
				return PRContent{Title: "feat: ai title", Body: "AI lead.", Branch: "feat/ai"}, nil
			},
			changeReport: func(_ context.Context, _, command, base, head string) (changereport.Report, error) {
				Expect([]string{command, base, head}).To(Equal([]string{"report", "main", "HEAD"}))
				return sample, nil
			},
		}
		in = PRContentInput{Commits: []PRCommitInput{{Message: "feat(order): log the order id\n\nbody"}}}
	})
	content := func(mode verify.PRReportMode) (PRContent, error) {
		opts := Options{PR: verify.PRConfig{Report: verify.PRReportConfig{Command: "report", Mode: mode}}}
		return prContent(context.Background(), opts, deps, in, "main")
	}

	It("leaves PR content to AI alone without a report command", func() {
		got, err := prContent(context.Background(), Options{}, deps, in, "main")
		Expect(err).NotTo(HaveOccurred())
		Expect(got.Title).To(Equal("feat: ai title"))
		Expect(calls).To(HaveLen(1))
		Expect(calls[0].Report).To(BeNil())
	})

	It("off: renders the report as the body and titles from the first commit, without AI", func() {
		Expect(content(verify.PRReportOff)).To(Equal(PRContent{Title: "feat(order): log the order id", Body: mustBody(sample, api.MarkdownPlatformGitHub), Branch: sanitizeBranchName("feat(order): log the order id")}))
		Expect(calls).To(BeEmpty())
	})

	It("summary: puts the AI lead above the report, rendered for the PR host", func() {
		deps.markdownPlatform = api.MarkdownPlatformAzureDevOps
		got, err := content(verify.PRReportSummary)
		Expect(err).NotTo(HaveOccurred())
		withLead := sample
		withLead.Summary = "AI lead."
		Expect(got).To(Equal(PRContent{Title: "feat: ai title", Body: mustBody(withLead, api.MarkdownPlatformAzureDevOps), Branch: "feat/ai"}))
		Expect(calls).To(HaveLen(1))
		Expect([]any{calls[0].Report != nil, calls[0].ReportBelow}).To(Equal([]any{true, true}))
	})

	It("full: lets AI write everything with the report as input", func() {
		Expect(content(verify.PRReportFull)).To(Equal(PRContent{Title: "feat: ai title", Body: "AI lead.", Branch: "feat/ai"}))
		Expect([]any{calls[0].Report != nil, calls[0].ReportBelow}).To(Equal([]any{true, false}))
	})

	It("refuses an unknown mode", func() {
		_, err := content("loud")
		Expect(err).To(MatchError(`unknown pr.report.mode "loud" (want off, summary or full)`))
	})
})

var _ = Describe("runChangeReport", func() {
	It("runs the command with BASE and HEAD and parses its report", func() {
		got, err := runChangeReport(context.Background(), GinkgoT().TempDir(), `printf '{"base":{"name":"%s"},"head":{"name":"%s"}}' "$BASE" "$HEAD"`, "main", "HEAD")
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(changereport.Report{Base: changereport.Ref{Name: "main"}, Head: changereport.Ref{Name: "HEAD"}}))
	})

	It("reports the command's stderr when it fails", func() {
		_, err := runChangeReport(context.Background(), GinkgoT().TempDir(), "echo broken >&2; exit 3", "main", "HEAD")
		Expect(err).To(MatchError(ContainSubstring("exit status 3: broken")))
	})

	It("refuses output that is not a change report", func() {
		_, err := runChangeReport(context.Background(), GinkgoT().TempDir(), `echo '{"groups":[{"category":"nope"}]}'`, "main", "HEAD")
		Expect(err).To(MatchError(ContainSubstring("does not match urn:gavel:change-report:v1")))
	})
})

func mustBody(report changereport.Report, platform api.MarkdownPlatform) string {
	body, err := report.Body(platform)
	Expect(err).NotTo(HaveOccurred())
	return body
}
