package prwatch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/internal/ttyrender"
	"github.com/flanksource/gavel/pr/model"
)

type WatchOptions struct {
	Context       context.Context
	FetchSnapshot func(context.Context, WatchOptions) (*PRWatchResult, error)
	github.Options
	PRNumber int
	RunID    int64
	JobID    int64
	Interval time.Duration
	Follow   bool
	// FailFast stops --follow at the first definitive failure instead of waiting
	// for every remaining check. Off by default: the default contract of --follow
	// is a complete picture of the run.
	FailFast     bool
	Logs         bool // fetch failing job log tails (extra API quota)
	TailLogs     int
	Comments     []string
	Actions      []string
	ExpectedHead string
	WholePR      bool
}

// ErrHeadMismatch is the error Run returns when the PR's head is not the
// expected pushed head.
var ErrHeadMismatch = errors.New("head mismatch")

// Run reads the PR's (or Actions run's) status once, or with Follow until it
// settles, and returns it with its exit code: 0 only when it is green on
// everything opts asks about. A status that could not be read or cannot pass —
// a refused option, a provider failure, a head other than ExpectedHead, a
// selector matching nothing — is an error, with the snapshot it read when
// there is one.
func Run(opts WatchOptions) (*PRWatchResult, int, error) {
	if err := opts.validate(); err != nil {
		return nil, 1, err
	}
	if opts.Context == nil {
		opts.Context = context.Background()
	}
	fetch := opts.fetcher()
	logger.Debugf("starting watch (pr=%d, interval=%s, follow=%t)", opts.PRNumber, opts.Interval, opts.Follow)

	var (
		render ttyrender.State
		isTTY  = ttyrender.IsTerminal(os.Stderr)
	)

	for {
		if err := opts.Context.Err(); err != nil {
			return nil, 1, fmt.Errorf("watch PR #%d: %w", opts.PRNumber, err)
		}
		result, err := fetch(opts.Context, opts)
		if err != nil {
			if opts.WholePR || !opts.Follow || opts.FetchSnapshot != nil || opts.RunID != 0 {
				return nil, 1, err
			}
			logger.Errorf("fetch failed: %v, retrying in %s", err, opts.Interval)
			if !waitForPoll(opts) {
				return nil, 1, fmt.Errorf("watch PR #%d after fetch failed with %v: %w", opts.PRNumber, err, opts.Context.Err())
			}
			continue
		}
		returned, code, settled, err := judge(opts, result)
		if err != nil || settled {
			// The caller prints the completed report to stdout. Painting the
			// final frame to stderr as well would show it twice to anyone
			// merging the two streams; on a TTY it also has to be erased so
			// the stdout copy does not stack under the last live frame.
			if isTTY && opts.Follow {
				if err := render.Clear(os.Stderr); err != nil {
					logger.Warnf("render: %v", err)
				}
			}
			return returned, code, err
		}

		if isTTY {
			frame := result.Pretty().ANSI()
			if !strings.HasSuffix(frame, "\n") {
				frame += "\n"
			}
			frame += fmt.Sprintf("Polling in %s...\n\n", opts.Interval)
			if err := render.Write(os.Stderr, frame); err != nil {
				logger.Warnf("render: %v", err)
			}
		} else {
			// A reader that cannot redraw gets a heartbeat, not the frame again.
			// The frame is printed once at the end by the caller.
			fmt.Fprintln(os.Stderr, followProgressLine(result, opts.Interval))
		}

		if !waitForPoll(opts) {
			return result, 1, fmt.Errorf("watch PR #%d before it settled: %w", opts.PRNumber, opts.Context.Err())
		}
	}
}

func (opts WatchOptions) validate() error {
	if opts.RunID != 0 && (opts.PRNumber != 0 || opts.WholePR || len(opts.Comments) > 0) {
		return errors.New("an Actions run target cannot be combined with a PR number, --whole-pr or --comments")
	}
	if opts.WholePR && (len(opts.Actions) > 0 || len(opts.Comments) > 0) {
		return errors.New("--whole-pr cannot be scoped to selected checks or comments")
	}
	return nil
}

func (opts WatchOptions) fetcher() func(context.Context, WatchOptions) (*PRWatchResult, error) {
	switch {
	case opts.FetchSnapshot != nil:
		return opts.FetchSnapshot
	case opts.RunID != 0:
		return fetchActionsSnapshot
	}
	return fetchGitHubSnapshot
}

// judge weighs one fetched snapshot against opts. settled reports that Run
// returns now, with the result and code judge returns; an error always
// settles it.
func judge(opts WatchOptions, result *PRWatchResult) (*PRWatchResult, int, bool, error) {
	if result == nil || result.PR == nil && len(result.Runs) == 0 {
		return nil, 1, true, errors.New("provider returned no PR or Actions snapshot")
	}
	pr := result.PR
	if opts.WholePR && pr == nil {
		return nil, 1, true, errors.New("--whole-pr requires a PR snapshot")
	}
	if opts.ExpectedHead != "" && pr != nil && pr.HeadRefOID != opts.ExpectedHead {
		return result, 1, true, fmt.Errorf("%w: PR #%d head %s does not match expected pushed head %s", ErrHeadMismatch, pr.Number, pr.HeadRefOID, opts.ExpectedHead)
	}
	if opts.WholePR && wholePRBlocked(result) {
		return result, 1, true, fmt.Errorf("the PR cannot pass verification (state=%s, merge=%s, reviews=%s): closed, conflicting, blocked, cancelled, or lint findings", pr.State, pr.MergeState, pr.ReviewDecision)
	}
	filters := newResultFilters(opts.Comments, opts.Actions)
	unresolved, err := applyFilters(opts, filters, result)
	if err != nil {
		return nil, 1, true, err
	}
	wholeIncomplete := opts.WholePR && (!wholePRComplete(result) || unresolved > 0)
	if !opts.Follow {
		if wholeIncomplete || opts.WholePR && !followDone(filters, result, false) || filters.hasCommentFilters() && unresolved > 0 {
			return result, 1, true, nil
		}
		return result, statusExitCode(result), true, nil
	}
	done := followDone(filters, result, opts.FailFast)
	if opts.WholePR {
		done = !wholeIncomplete && followDone(filters, result, false) || opts.FailFast && (result.HasTerminalFailure() || unresolved > 0 || statusExitCode(result) != 0 && pr.StatusCheckRollup.AllComplete())
	}
	switch {
	case !done:
		return result, 0, false, nil
	case wholeIncomplete:
		return result, 1, true, nil
	}
	return result, statusExitCode(result), true, nil
}

// applyFilters narrows result to the selected checks and comments and returns
// its unresolved review threads: every one for --whole-pr, else the selected.
//
// It fails loudly when a selector was given but matched nothing, rather than
// printing "No checks found" and exiting 0 — a silent empty masks a mistyped
// selector (and would false-green a verification fixture built from it).
// Under --follow it was worse than silent: an empty filtered set satisfied the
// completion gate on the very first poll, so a typo — or simply a push whose
// checks GitHub had not registered yet — returned 0 before CI had run a single
// step. Both no-match predicates are scoped to a selector that pruned a
// non-empty set down to nothing, so a PR whose checks or comments have not
// appeared yet still keeps polling.
func applyFilters(opts WatchOptions, filters resultFilters, result *PRWatchResult) (int, error) {
	pr, runs := result.PR, result.Runs
	unresolved := 0
	if opts.WholePR {
		for _, thread := range pr.ReviewThreads {
			if !thread.IsResolved {
				unresolved++
			}
		}
	}
	preChecks, preRuns, preComments := 0, len(runs), len(result.Comments)
	if pr != nil {
		preChecks = len(pr.StatusCheckRollup)
	}
	var selectorOptions []string
	if filters.hasActionFilters() {
		selectorOptions = actionSelectorOptions(pr, runs)
	}
	filters.apply(result)
	if filters.noActionMatch(preChecks, preRuns, result) {
		return 0, fmt.Errorf("--actions %s matched no checks or workflows.\nAvailable selectors: %s",
			strings.Join(opts.Actions, ","), strings.Join(selectorOptions, ", "))
	}
	if filters.noCommentMatch(preComments, result) {
		return 0, fmt.Errorf("--comments %s matched no comments on PR #%d", strings.Join(opts.Comments, ","), opts.PRNumber)
	}
	if !opts.WholePR {
		unresolved = result.UnresolvedComments()
	}
	return unresolved, nil
}

func waitForPoll(opts WatchOptions) bool {
	timer := time.NewTimer(opts.Interval)
	defer timer.Stop()
	select {
	case <-opts.Context.Done():
		return false
	case <-timer.C:
		return true
	}
}

func fetchGitHubSnapshot(ctx context.Context, opts WatchOptions) (*PRWatchResult, error) {
	pr, err := github.FetchPRWithRequirements(opts.Options, opts.PRNumber)
	if err != nil {
		return nil, err
	}
	allComments := append(append([]model.PRComment{}, pr.Comments...), pr.ReviewThreads...)
	artifacts := github.FindGavelArtifacts(allComments)
	if opts.WholePR {
		artifacts = currentPRArtifacts(pr, artifacts)
	}
	gavelResultsCh := make(chan []*GavelResultsSummary, 1)
	go func() { gavelResultsCh <- FetchGavelArtifacts(opts.Options, artifacts) }()
	runs, err := fetchRuns(opts, pr)
	gavelResults := <-gavelResultsCh
	if err != nil {
		return nil, err
	}
	annotateReproduceCommands(gavelResults, opts.Repo, pr.Number)
	comments := removeRenderedArtifactComments(MergeAndFilter(pr.Comments, pr.ReviewThreads), gavelResults)
	clientOptions := opts.Options
	clientOptions.Context = ctx
	fetchCodeQLFindings(clientOptions, pr)
	return &PRWatchResult{PR: pr, Runs: runs, Conflicts: github.DetectMergeConflicts(opts.Options, pr), GavelResults: gavelResults, Comments: comments}, nil
}

// followDone reports whether --follow has seen everything it was asked to wait
// for. failFast short-circuits the completion gate once a failure can no longer
// change, so a test job that goes red at two minutes is not held behind a scan
// that runs for seven.
func followDone(filters resultFilters, result *PRWatchResult, failFast bool) bool {
	if failFast && result.HasTerminalFailure() {
		return true
	}
	if result != nil && result.PR != nil && result.PR.Provider == "azuredevops" {
		if result.PR.State != "OPEN" {
			return true
		}
		if filters.hasCommentFilters() {
			if result.UnresolvedComments() > 0 {
				return false
			}
			if !filters.hasActionFilters() {
				return true
			}
		}
		r := result.PR.MergeReadiness
		if r == nil {
			return true
		}
		if r.WaitingForMerge {
			return false
		}
		if !filters.hasActionFilters() && r.WaitingForBuilds {
			return false
		}
		if len(result.PR.StatusCheckRollup) == 0 {
			return !filters.hasActionFilters()
		}
		return result.PR.StatusCheckRollup.AllComplete()
	}
	return filters.isComplete(result)
}

// statusExitCode weighs every failure signal the status view renders, not just
// the head commit's rollup. A repo that reports gavel results through artifact
// comments rather than a required check has no failing rollup context at all,
// so a rollup-only exit code false-greens the whole run.
//
// Called after filters.apply, so --actions scopes the exit code to the checks,
// runs, and gavel artifacts the user asked to see. A merge conflict is the one
// signal filters never scope away: it blocks the merge no matter which checks
// the caller asked about.
func statusExitCode(result *PRWatchResult) int {
	if result == nil {
		return 0
	}
	if result.PR == nil {
		for _, run := range result.Runs {
			if run != nil && (actionsConclusionFailed(run.Conclusion) || strings.EqualFold(run.Conclusion, "CANCELLED") || model.RunNeedsJobLogs(run)) {
				return 1
			}
		}
	}
	if result.PR != nil && result.PR.Provider == "azuredevops" {
		if result.PR.State == "OPEN" && (result.PR.MergeReadiness == nil || result.PR.MergeReadiness.State != "ready") {
			return 1
		}
		for _, check := range result.PR.StatusCheckRollup {
			if check.Conclusion == "CANCELLED" {
				return 1
			}
		}
		for _, run := range result.Runs {
			if run == nil {
				continue
			}
			if len(run.Jobs) == 0 && (model.IsFailureConclusion(run.Conclusion) || run.Conclusion == "CANCELLED") {
				return 1
			}
			for _, job := range run.Jobs {
				if model.IsFailureConclusion(job.Conclusion) || job.Conclusion == "CANCELLED" {
					return 1
				}
			}
		}
	}
	if result.HasMergeConflict() {
		return 1
	}
	if result.PR != nil && result.PR.StatusCheckRollup.HasFailure() {
		return 1
	}
	if result.PR != nil {
		for _, check := range result.PR.StatusCheckRollup {
			if check.LintError != "" {
				return 1
			}
		}
	}
	for _, summary := range result.GavelResults {
		if summary != nil && summary.HasFailure() {
			return 1
		}
	}
	if result.HasFailedRun() {
		return 1
	}
	return 0
}

func fetchRuns(opts WatchOptions, pr *model.PRInfo) (map[int64]*model.WorkflowRun, error) {
	runs := make(map[int64]*model.WorkflowRun)
	seen := make(map[int64]bool)

	for _, check := range pr.StatusCheckRollup {
		runID, err := github.ExtractRunID(check.DetailsURL)
		if err != nil || seen[runID] {
			continue
		}
		seen[runID] = true

		run, err := github.FetchRunJobs(opts.Options, runID, github.RunLogOptions{
			FetchLogs: opts.Logs,
			TailLines: opts.TailLogs,
			Checks:    pr.StatusCheckRollup,
		})
		if err == nil && opts.WholePR && run.Stale != "" {
			err = fmt.Errorf("only an earlier copy is available: %s", run.Stale)
		}
		if err != nil {
			if opts.WholePR {
				return nil, fmt.Errorf("fetch PR workflow %d: %w", runID, err)
			}
			logger.Warnf("failed to fetch run %d: %v", runID, err)
			continue
		}
		if opts.WholePR && run.HeadSHA != pr.HeadRefOID {
			return nil, fmt.Errorf("workflow %d reports head %s, expected %s", runID, run.HeadSHA, pr.HeadRefOID)
		}

		if model.RunNeedsJobLogs(run) || newResultFilters(nil, opts.Actions).hasActionFilters() {
			if _, err := github.FetchWorkflowDefinition(opts.Options, run); err != nil {
				logger.Warnf("failed to fetch workflow definition for run %d: %v", runID, err)
			}
		}
		runs[runID] = run
	}
	return runs, nil
}

func wholePRBlocked(result *PRWatchResult) bool {
	pr := result.PR
	if pr.State != "OPEN" || result.HasMergeConflict() || pr.IsDraft {
		return true
	}
	if pr.Provider != "azuredevops" {
		if pr.ReviewDecision == model.ReviewRequired || pr.ReviewDecision == "CHANGES_REQUESTED" {
			return true
		}
		if pr.StatusCheckRollup.AllComplete() && pr.MergeState != "UNKNOWN" && pr.MergeState != "CLEAN" && pr.MergeState != "HAS_HOOKS" {
			return true
		}
	}
	if readiness := result.PR.MergeReadiness; readiness != nil && readiness.State != "ready" && !readiness.WaitingForBuilds && !readiness.WaitingForMerge {
		return true
	}
	for _, summary := range result.GavelResults {
		if summary != nil && summary.LintViolations > 0 {
			return true
		}
	}
	for _, check := range result.PR.StatusCheckRollup {
		if check.Conclusion == "CANCELLED" || check.Conclusion == "ACTION_REQUIRED" {
			return true
		}
	}
	return false
}

func wholePRComplete(result *PRWatchResult) bool {
	pr := result.PR
	if pr.Provider == "azuredevops" {
		return pr.MergeReadiness != nil && pr.MergeReadiness.State == "ready" && pr.StatusCheckRollup.AllComplete()
	}
	return pr.Mergeable == "MERGEABLE" && (pr.MergeState == "CLEAN" || pr.MergeState == "HAS_HOOKS") && pr.StatusCheckRollup.AllComplete()
}

func currentPRArtifacts(pr *model.PRInfo, artifacts []github.GavelArtifact) []github.GavelArtifact {
	current := map[int64]bool{}
	for _, check := range pr.StatusCheckRollup {
		id, err := github.ExtractRunID(check.DetailsURL)
		if err == nil {
			current[id] = true
		}
	}
	var filtered []github.GavelArtifact
	for _, artifact := range artifacts {
		if current[artifact.RunID] {
			filtered = append(filtered, artifact)
		}
	}
	return filtered
}

// MergeAndFilter combines comments with thread state, extracts nitpick sub-comments, and filters noise.
func MergeAndFilter(comments []model.PRComment, threads []model.PRComment) []model.PRComment {
	comments = mergeThreadState(comments, threads)
	comments = annotateBots(comments)
	comments = extractNitpicks(comments)
	return filterActionableComments(comments)
}

func mergeThreadState(comments []model.PRComment, threads []model.PRComment) []model.PRComment {
	threadByID := make(map[int64]model.PRComment, len(threads))
	for _, t := range threads {
		threadByID[t.ID] = t
	}
	for i, c := range comments {
		if t, ok := threadByID[c.ID]; ok {
			comments[i].IsResolved = t.IsResolved
			comments[i].IsOutdated = t.IsOutdated
			if comments[i].Path == "" {
				comments[i].Path = t.Path
			}
			if comments[i].Line == 0 {
				comments[i].Line = t.Line
			}
			if comments[i].Severity == "" {
				comments[i].Severity = parseSeverityFromBadge(c.Body)
			}
		}
	}
	return comments
}

func extractNitpicks(comments []model.PRComment) []model.PRComment {
	var result []model.PRComment
	for _, c := range comments {
		result = append(result, c)
		if c.BotType == "coderabbit" {
			result = append(result, parseNitpickComments(c)...)
		}
	}
	return result
}

func filterActionableComments(comments []model.PRComment) []model.PRComment {
	var result []model.PRComment
	for _, c := range comments {
		if c.Severity != "" || c.Path != "" {
			result = append(result, c)
			continue
		}
		body := strings.TrimSpace(c.Body)
		if isNoiseComment(body) {
			continue
		}
		result = append(result, c)
	}
	return result
}

func isNoiseComment(body string) bool {
	if strings.HasPrefix(body, "> [!") {
		return true
	}
	if strings.HasPrefix(body, "**Actionable comments posted:") {
		return true
	}
	if strings.HasPrefix(body, "Actionable comments posted:") {
		return true
	}
	return reportsPullRequestClosed(body)
}

// reportsPullRequestClosed matches bot comments whose entire content is "this
// PR is closed, so I did nothing". They carry no action, but they arrive as
// ordinary top-level comments and would otherwise dominate the comment count
// on any merged PR.
func reportsPullRequestClosed(body string) bool {
	// CodeRabbit posts its closed-PR skip behind a failure marker; a review
	// that failed for any other reason stays visible.
	if strings.Contains(body, "auto-generated comment: failure by coderabbit.ai") &&
		strings.Contains(body, "The pull request is closed.") {
		return true
	}
	// rossjrw/pr-preview-action tear-down notice.
	return strings.Contains(body, "Preview removed because the pull request was closed.")
}
