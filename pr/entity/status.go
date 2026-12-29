package entity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/readiness"
	"github.com/flanksource/gavel/prwatch"
)

// StatusOptions are `pr status`'s options: what to wait for, which checks and review threads
// count, and how much of the failed jobs' logs to include.
type StatusOptions struct {
	Selector
	HeadSHA  string   `flag:"head-sha" help:"Require this PR or workflow head SHA (HEAD resolves in the worktree, or the CLI's checkout)"`
	WholePR  bool     `flag:"whole-pr" help:"Require all checks and actionable review threads to be green"`
	Follow   bool     `flag:"follow" help:"Keep watching until the checks and review threads you filtered on are settled"`
	FailFast bool     `flag:"fail-fast" help:"With --follow, stop as soon as any check or job fails definitively instead of waiting for the rest"`
	Interval string   `flag:"interval" help:"Poll interval with --follow (e.g. 30s, 1m)" default:"30s"`
	Logs     bool     `flag:"logs" help:"Include the logs of failed, timed out and cancelled jobs (uses extra API quota)"`
	TailLogs int      `flag:"tail-logs" help:"Last N output lines per job log or step excerpt (0 for all, with --logs)" default:"100"`
	Comments []string `flag:"comments" help:"Filter review threads and comments by MatchItem patterns over comment ID and @author/@bot tokens, e.g. '1,2,!3,*,!@coderabbit'"`
	Actions  []string `flag:"actions" help:"Filter workflow actions by MatchItem patterns over run ID, workflow ID, workflow YAML path, workflow name, job ID, and job/check name"`
	Rules    bool     `flag:"rules" help:"Include the base branch's effective GitHub rulesets (GitHub only)"`
}

func (StatusOptions) ClickyActionFlags() {}

// Status is a PR's (or an Actions run's) watched status. ExitCode is 0 only when it is green on
// everything the call asked about: checks, jobs, gavel results and mergeability, plus review
// threads with --whole-pr or --comments.
type Status struct {
	Readiness *readiness.Status `json:"readiness,omitempty"`
	*prwatch.PRWatchResult
	ExitCode int `json:"exitCode"`
}

// Failure is the error a CLI call exits with after printing a status that is not green.
func (s *Status) Failure() error {
	if s == nil || s.ExitCode == 0 {
		return nil
	}
	if s.PR != nil {
		return fmt.Errorf("PR #%d is not green", s.PR.Number)
	}
	return errors.New("the Actions run is not green")
}

func (o StatusOptions) validate() (time.Duration, error) {
	switch {
	case o.WholePR && (len(o.Actions) > 0 || len(o.Comments) > 0):
		return 0, rejected(errors.New("--whole-pr cannot be narrowed with --actions or --comments"))
	case o.FailFast && !o.Follow:
		return 0, rejected(errors.New("--fail-fast requires --follow: without it a status returns after a single poll"))
	case o.TailLogs < 0:
		return 0, rejected(errors.New("--tail-logs must not be negative"))
	}
	interval, err := time.ParseDuration(o.Interval)
	if err != nil || interval <= 0 {
		return 0, rejected(fmt.Errorf("invalid --interval %q: expected a positive duration", o.Interval))
	}
	return interval, nil
}

// status watches the PR, or the Actions run or job its id is the URL of, once or until settled.
func (d Deps) status(ctx context.Context, id string, opts StatusOptions) (*Status, error) {
	interval, err := opts.validate()
	if err != nil {
		return nil, err
	}
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	if err := t.validateStatus(opts); err != nil {
		return nil, err
	}
	head, err := t.revision(ctx, opts.HeadSHA)
	if err != nil {
		return nil, err
	}
	watch := prwatch.WatchOptions{Context: ctx, PRNumber: t.PR, RunID: t.RunID, JobID: t.JobID, Interval: interval,
		Follow: opts.Follow, FailFast: opts.FailFast, Logs: opts.Logs, TailLogs: opts.TailLogs,
		Comments: opts.Comments, Actions: opts.Actions, ExpectedHead: head, WholePR: opts.WholePR}
	if t.watchesGitHub() {
		watch.Options = t.gitHubOptions()
	} else {
		watch.FetchSnapshot = t.fetchSnapshot
	}
	result, code, err := prwatch.Run(watch)
	if err != nil {
		if result != nil {
			return &Status{PRWatchResult: result, ExitCode: code}, err
		}
		return nil, err
	}
	if opts.Rules {
		if result.PR.MergeRules, err = github.FetchBranchRules(watch.Options, result.PR.BaseRefName); err != nil {
			return nil, err
		}
	}
	if opts.Logs && !result.HasRunNeedingLogs() {
		logger.Infof("--logs had no effect: no failed, timed out or cancelled jobs found")
	}
	status := &Status{PRWatchResult: result, ExitCode: code}
	if opts.WholePR && result != nil && result.PR != nil {
		assessment := assessStatus(result, head)
		status.Readiness = &assessment
	}
	return status, nil
}

func assessStatus(result *prwatch.PRWatchResult, head string) readiness.Status {
	in := readiness.Input{Snapshot: &model.StatusSnapshot{PR: result.PR, Runs: result.Runs}, Expected: head}
	active := readiness.CurrentRuns(in.Snapshot)
	e := &in.Evidence
	for _, artifact := range result.GavelResults {
		if artifact == nil || artifact.Outdated || (result.Runs[artifact.RunID] != nil && !active[artifact.RunID]) {
			continue
		}
		e.Tests.Total += artifact.TestsTotal
		e.Tests.Passed += artifact.TestsPassed
		e.Tests.Failed += artifact.TestsFailed
		e.Tests.Skipped += artifact.TestsSkipped
		for _, failure := range artifact.Failures {
			e.Tests.Failures = append(e.Tests.Failures, failure.FullName())
		}
		e.Lint.Linters += artifact.LintLinters
		e.Lint.Violations += artifact.LintViolations
		for _, l := range artifact.Lint {
			if l != nil && (l.TimedOut || (!l.Success && l.Error != "")) {
				e.Lint.Failed++
			}
		}
		if artifact.Error != "" {
			e.Errors = append(e.Errors, fmt.Sprintf("artifact %d: %s", artifact.ArtifactID, artifact.Error))
		}
		if artifact.BenchRegressions > 0 {
			e.Errors = append(e.Errors, fmt.Sprintf("artifact %d: %d benchmark regressions", artifact.ArtifactID, artifact.BenchRegressions))
		}
	}
	return readiness.Evaluate(in)
}

// validateStatus refuses the options the target's kind cannot honour.
func (t target) validateStatus(opts StatusOptions) error {
	if t.RunID != 0 && (opts.WholePR || len(opts.Comments) > 0 || opts.Rules) {
		return rejected(errors.New("actions URLs do not support --whole-pr, --comments or --rules; name a PR"))
	}
	if t.RunID != 0 && provider.InJob() {
		return rejected(errors.New("actions URLs are not supported inside a sandbox job; name its PR"))
	}
	if opts.Rules && !t.watchesGitHub() {
		return rejected(fmt.Errorf("--rules is only supported for GitHub PRs outside a sandbox job, not %s", provider.Name(t.client)))
	}
	return nil
}

// watchesGitHub reports whether prwatch reads the target from GitHub itself, with the gavel
// results, conflicts and CodeQL findings only GitHub carries, rather than through the client.
func (t target) watchesGitHub() bool {
	return t.client.Kind() == "github" && !provider.InJob()
}

// gitHubOptions is the GitHub repository the target names, else its checkout's origin.
func (t target) gitHubOptions() github.Options {
	if t.Repo != "" {
		return github.Options{Repo: t.Repo}
	}
	return github.Options{WorkDir: t.dir}
}

// fetchSnapshot is one poll of the target through its client: Azure DevOps, GitLab, or a sandbox
// job's run API.
func (t target) fetchSnapshot(ctx context.Context, watch prwatch.WatchOptions) (*prwatch.PRWatchResult, error) {
	snapshot, err := t.client.Status(ctx, watch.PRNumber, model.StatusOptions{Logs: watch.Logs, TailLogs: watch.TailLogs, Threads: true})
	if err != nil {
		return nil, err
	}
	if snapshot == nil || snapshot.PR == nil {
		return nil, fmt.Errorf("%s returned no PR #%d", provider.Name(t.client), watch.PRNumber)
	}
	return &prwatch.PRWatchResult{PR: snapshot.PR, Runs: snapshot.Runs, Comments: snapshot.PR.ReviewThreads}, nil
}
