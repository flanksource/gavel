package prwatch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("whole PR verification", func() {
	It("returns provider errors to the fixture without retrying inaccessible status", func() {
		requests := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			requests++
			w.WriteHeader(http.StatusUnauthorized)
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		result, code, err := Run(WatchOptions{Context: ctx, Options: github.Options{Token: "fixture-token", Repo: "acme/service"}, PRNumber: 27, WholePR: true, Follow: true, Interval: time.Millisecond})
		Expect(err).To(HaveOccurred())
		Expect(code).To(Equal(1))
		Expect(result).To(BeNil())
		Expect(requests).To(Equal(1))
	})
	DescribeTable("does not pass incomplete or stale PR evidence", func(head string, checks model.StatusChecks, unresolved bool, want int) {
		result := &PRWatchResult{PR: &model.PRInfo{State: "OPEN", Mergeable: "MERGEABLE", MergeState: "CLEAN", HeadRefOID: head, StatusCheckRollup: checks}}
		if unresolved {
			result.PR.ReviewThreads = []model.PRComment{{ThreadID: "native", ID: 1, IsReviewThread: true, IsOutdated: true}}
		}
		_, code, _ := Run(WatchOptions{Context: context.Background(), ExpectedHead: "pushed-head", WholePR: true, FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) { return result, nil }})
		Expect(code).To(Equal(want))
	},
		Entry("old green head", "old-head", model.StatusChecks{{Status: "COMPLETED", Conclusion: "SUCCESS"}}, false, 1),
		Entry("checks not registered", "pushed-head", model.StatusChecks{}, false, 1),
		Entry("unresolved feedback", "pushed-head", model.StatusChecks{{Status: "COMPLETED", Conclusion: "SUCCESS"}}, true, 1),
		Entry("whole PR green", "pushed-head", model.StatusChecks{{Status: "COMPLETED", Conclusion: "SUCCESS"}}, false, 0),
	)
	DescribeTable("rejects unresolved merge policies and lint findings, erroring only on those that can never pass", func(state string, lint int, cannotPass bool) {
		result := &PRWatchResult{PR: &model.PRInfo{State: "OPEN", Mergeable: "MERGEABLE", MergeState: state, StatusCheckRollup: model.StatusChecks{{Status: "COMPLETED", Conclusion: "SUCCESS"}}}, GavelResults: []*GavelResultsSummary{{LintViolations: lint}}}
		_, code, err := Run(WatchOptions{WholePR: true, FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) { return result, nil }})
		if cannotPass {
			Expect(err).To(MatchError(ContainSubstring("cannot pass verification")))
		} else {
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(code).To(Equal(1))
	}, Entry("blocked policy", "BLOCKED", 0, true), Entry("unknown merge state", "UNKNOWN", 0, false), Entry("lint findings", "CLEAN", 1, true))
	DescribeTable("uses the full lint verdict even when the last finding is outside the preview", func(severity string, success bool, want int) {
		artifact := fmt.Sprintf(`{"lint":[{"linter":"uir","success":%t,"violations":[%s{"severity":%q}]}]}`,
			success, strings.Repeat(`{"severity":"warning"},`, maxDetailItems), severity)
		summary := ComputeGavelSummary([]byte(artifact), github.GavelArtifact{})
		Expect(summary.LintViolations).To(Equal(maxDetailItems + 1))
		Expect(summary.Lint[0].Violations).To(HaveLen(maxDetailItems))
		result := &PRWatchResult{
			PR: &model.PRInfo{State: "OPEN", Mergeable: "MERGEABLE", MergeState: "CLEAN",
				StatusCheckRollup: model.StatusChecks{{Status: "COMPLETED", Conclusion: "SUCCESS"}}},
			GavelResults: []*GavelResultsSummary{summary},
		}
		_, code, _, err := judge(WatchOptions{WholePR: true}, result)
		Expect(code).To(Equal(want))
		if want == 0 {
			Expect(err).NotTo(HaveOccurred())
		} else {
			Expect(err).To(HaveOccurred())
		}
	},
		Entry("warnings only", "warning", true, 0),
		Entry("informational finding", "info", true, 0),
		Entry("error", "error", true, 1),
		Entry("missing severity", "", true, 1),
		Entry("unknown severity", "fatal", true, 1),
		Entry("failed linter", "warning", false, 1),
	)
	It("waits for checks and mergeability at the pushed head", func() {
		polls := 0
		result := &PRWatchResult{PR: &model.PRInfo{State: "OPEN", HeadRefOID: "pushed", Mergeable: "UNKNOWN", MergeState: "UNKNOWN"}}
		_, code, err := Run(WatchOptions{Context: context.Background(), ExpectedHead: "pushed", WholePR: true, Follow: true, Interval: time.Millisecond, FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) {
			polls++
			if polls == 2 {
				result.PR.Mergeable, result.PR.MergeState = "MERGEABLE", "CLEAN"
				result.PR.StatusCheckRollup = model.StatusChecks{{Status: "COMPLETED", Conclusion: "SUCCESS"}}
			}
			return result, nil
		}})
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(0))
		Expect(polls).To(Equal(2))
	})
	It("returns a head mismatch as an error naming both SHAs, alongside the snapshot it read", func() {
		snapshot := &PRWatchResult{PR: &model.PRInfo{Number: 7, State: "OPEN", HeadRefOID: "remote-sha"}}
		result, code, err := Run(WatchOptions{Context: context.Background(), ExpectedHead: "local-sha",
			FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) { return snapshot, nil }})
		Expect(err).To(MatchError(SatisfyAll(ContainSubstring("remote-sha"), ContainSubstring("local-sha"))))
		Expect(errors.Is(err, ErrHeadMismatch)).To(BeTrue())
		Expect(code).To(Equal(1))
		Expect(result).To(BeIdenticalTo(snapshot))
	})
	DescribeTable("returns why it could not read a status as an error, not on stderr",
		func(opts WatchOptions, reason string) {
			opts.Context = context.Background()
			result, code, err := Run(opts)
			Expect(err).To(MatchError(ContainSubstring(reason)))
			Expect(code).To(Equal(1))
			Expect(result).To(BeNil())
		},
		Entry("a provider failure", WatchOptions{FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) {
			return nil, fmt.Errorf("HTTP 403")
		}}, "HTTP 403"),
		Entry("an empty snapshot", WatchOptions{FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) {
			return &PRWatchResult{}, nil
		}}, "no PR or Actions snapshot"),
		Entry("a run target with a PR number", WatchOptions{RunID: 9, PRNumber: 7}, "cannot be combined"),
		Entry("a narrowed whole-PR gate", WatchOptions{WholePR: true, Actions: []string{"lint"}}, "--whole-pr cannot be scoped"),
	)
	It("returns a whole-PR gate that cannot pass as an error, alongside the snapshot", func() {
		snapshot := &PRWatchResult{PR: &model.PRInfo{State: "CLOSED", MergeState: "CLEAN", Mergeable: "MERGEABLE"}}
		result, code, err := Run(WatchOptions{Context: context.Background(), WholePR: true,
			FetchSnapshot: func(context.Context, WatchOptions) (*PRWatchResult, error) { return snapshot, nil }})
		Expect(err).To(MatchError(ContainSubstring("state=CLOSED")))
		Expect(code).To(Equal(1))
		Expect(result).To(BeIdenticalTo(snapshot))
	})
	It("discards artifacts from an earlier PR revision", func() {
		pr := &model.PRInfo{StatusCheckRollup: model.StatusChecks{{DetailsURL: "https://github.com/acme/service/actions/runs/92/job/1"}}}
		current := github.GavelArtifact{RunID: 92}
		Expect(currentPRArtifacts(pr, []github.GavelArtifact{{RunID: 91}, current})).To(Equal([]github.GavelArtifact{current}))
	})
})
