// The PR client of a repository a git connection reaches, through commons-db's provider: its pull
// requests' status (with CI, threads, reviewers and merge readiness), and opening, merging and resolving.
package provider

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/azuredevops"
	"github.com/flanksource/gavel/pr/model"
)

var prStates = map[git.PullRequestState]string{git.PullRequestOpen: "OPEN", git.PullRequestMerged: "MERGED", git.PullRequestClosed: "CLOSED"}

var prMergeable = map[string]string{"mergeable": "MERGEABLE", "conflicts": "CONFLICTING"}

// PRState is a pull request state as the dashboard spells it: OPEN, MERGED or CLOSED.
func PRState(state git.PullRequestState) string { return prStates[state] }

// PRMergeable is a pull request's mergeability as the dashboard spells it: MERGEABLE, CONFLICTING
// or UNKNOWN.
func PRMergeable(mergeability string) string {
	if spelled, ok := prMergeable[mergeability]; ok {
		return spelled
	}
	return "UNKNOWN"
}

// kinds names each connection type's PR client kind, as callers of Client.Kind compare it.
var kinds = map[string]string{models.ConnectionTypeAzureDevops: "azuredevops", models.ConnectionTypeGithub: "github", models.ConnectionTypeGitlab: "gitlab"}

// NewConnectionClient is the PR client of remote, a repository a git connection reaches;
// defaultBranch is its default branch as the caller knows it, "" when it doesn't.
func NewConnectionClient(remote *git.Repository, defaultBranch string) Client {
	return connectionClient{remote: remote, defaultBranch: defaultBranch}
}

type connectionClient struct {
	remote        *git.Repository
	defaultBranch string
	// workDir is the local checkout of remote the client was made in, if any.
	workDir string
}

func (c connectionClient) Kind() string { return kinds[c.remote.URL.Provider] }

// names spells each PR client kind as messages name its provider.
var names = map[string]string{"azuredevops": "Azure DevOps", "github": "GitHub", "gitlab": "GitLab"}

// Name is the provider client's PRs come from, as messages spell it: GitHub, Azure DevOps or GitLab.
func Name(client Client) string { return names[client.Kind()] }

func (c connectionClient) Preflight(ctx context.Context) error { return c.remote.Provider.Verify(ctx) }

// DefaultBranch is the default branch the client was given, else the one its provider names.
func (c connectionClient) DefaultBranch(ctx context.Context) (string, error) {
	if c.defaultBranch != "" {
		return c.defaultBranch, nil
	}
	info, err := c.repository(ctx)
	if err != nil {
		return "", err
	}
	if info.DefaultBranch == "" {
		return "", fmt.Errorf("%s names no default branch for %s", c.Kind(), c.remote.URL.Redacted())
	}
	return info.DefaultBranch, nil
}

// repository is the client's repository as its provider describes it.
func (c connectionClient) repository(ctx context.Context) (git.RepositoryInfo, error) {
	reader, ok := c.remote.Provider.(git.RepositoryReader)
	if !ok {
		return git.RepositoryInfo{}, fmt.Errorf("%s doesn't describe its repositories to gavel", c.Kind())
	}
	info, err := reader.Repository(ctx, c.remote.URL)
	if err != nil {
		return git.RepositoryInfo{}, fmt.Errorf("read repository %s: %w", c.remote.URL.Redacted(), err)
	}
	return info, nil
}

func (c connectionClient) OpenPRs(ctx context.Context) ([]model.PRInfo, error) {
	pulls, err := c.remote.Provider.ListPullRequests(ctx, c.remote.URL, git.ListPullRequestsOptions{State: git.PullRequestOpen})
	if err != nil {
		return nil, err
	}
	infos := make([]model.PRInfo, 0, len(pulls))
	for _, pull := range pulls {
		info, err := c.info(pull)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func (c connectionClient) CreatePR(ctx context.Context, in model.CreatePRInput) (*model.CreatePRResult, error) {
	if in.Base == "" {
		base, err := c.DefaultBranch(ctx)
		if err != nil {
			return nil, err
		}
		in.Base = base
	}
	pull, err := c.remote.Provider.OpenPullRequest(ctx, c.remote.URL, git.PullRequestRequest{Title: in.Title, Body: in.Body, Head: in.Head, Base: in.Base, Draft: in.Draft})
	if err != nil {
		return nil, err
	}
	return createdPR(pull), nil
}

// OpenPRFrom is the pull request open from branch on remote, a repository a git connection
// reaches, or nil when none is.
func OpenPRFrom(ctx context.Context, remote *git.Repository, branch string) (*model.CreatePRResult, error) {
	pulls, err := remote.Provider.ListPullRequests(ctx, remote.URL, git.ListPullRequestsOptions{Head: branch, State: git.PullRequestOpen})
	if err != nil {
		return nil, fmt.Errorf("list the open pull requests from %s on %s: %w", branch, remote.URL.Redacted(), err)
	}
	if len(pulls) == 0 {
		return nil, nil
	}
	return createdPR(pulls[0]), nil
}

// createdPR is pull as opening it answers.
func createdPR(pull git.PullRequest) *model.CreatePRResult {
	return &model.CreatePRResult{Number: pull.Number, URL: pull.URL, Title: pull.Title, State: PRState(pull.State), Base: pull.Base}
}

// MergePR merges pull request number's reviewed head with the commit message in carries, or with
// in.Auto has its provider merge it once its policies pass.
func (c connectionClient) MergePR(ctx context.Context, number int, in model.MergeInput) error {
	options := git.MergePullRequestOptions{Method: git.MergeMethod(in.Method), HeadSHA: in.HeadSHA,
		CommitMessage: strings.TrimSpace(strings.TrimSpace(in.CommitTitle) + "\n\n" + strings.TrimSpace(in.CommitBody))}
	if in.Auto {
		merger, ok := c.remote.Provider.(git.PullRequestAutoMerger)
		if !ok {
			return fmt.Errorf("%s pull requests can't be auto-merged through gavel", c.Kind())
		}
		check := AutoMergeCheck{Dir: c.workDir, Number: number, PR: func() (*model.PRInfo, error) {
			_, info, err := c.current(ctx, number)
			if err != nil {
				return nil, err
			}
			if in.HeadSHA != "" && in.HeadSHA != info.HeadRefOID {
				return nil, fmt.Errorf("PR head changed from %s to %s; refresh before merging", in.HeadSHA, info.HeadRefOID)
			}
			// Merge only the head that is verified.
			options.HeadSHA = info.HeadRefOID
			return &info, nil
		}}
		if err := VerifyAutoMerge(ctx, check); err != nil {
			return err
		}
		return merger.AutoMergePullRequest(ctx, c.remote.URL, number, options)
	}
	merger, ok := c.remote.Provider.(git.PullRequestMerger)
	if !ok {
		return fmt.Errorf("%s pull requests can't be merged through gavel", c.Kind())
	}
	return merger.MergePullRequest(ctx, c.remote.URL, number, options)
}

func (c connectionClient) ResolveThread(ctx context.Context, number int, thread string) error {
	writer, ok := c.remote.Provider.(git.PullRequestThreadWriter)
	if !ok {
		return fmt.Errorf("%s pull request threads can't be resolved through gavel", c.Kind())
	}
	current, err := writer.PullRequestThread(ctx, c.remote.URL, number, thread)
	if err != nil {
		return err
	}
	if current.Resolved {
		return nil
	}
	_, err = writer.ResolvePullRequestThread(ctx, c.remote.URL, number, thread, true)
	return err
}

// info is pull as the dashboard's PR model holds it, with the repository its head lives in, before
// its CI, threads, reviewers and readiness.
func (c connectionClient) info(pull git.PullRequest) (model.PRInfo, error) {
	info := model.PRInfo{Provider: c.Kind(), Number: pull.Number, Title: pull.Title, Body: pull.Body, State: PRState(pull.State),
		Mergeable: "UNKNOWN", HeadRefName: pull.Head, BaseRefName: pull.Base, HeadRefOID: pull.HeadSHA, Author: model.PRAuthor{Name: pull.Author}, URL: pull.URL}
	if metadata := pull.Metadata; metadata != nil {
		info.IsDraft, info.Author.AvatarURL, info.Author.Login, info.BaseRefOID = metadata.Draft, metadata.AuthorAvatarURL, metadata.AuthorLogin, metadata.BaseSHA
		info.Mergeable = PRMergeable(metadata.Mergeability)
	}
	if pull.HeadRepository != "" {
		source, err := c.remote.URL.SourceRepository(pull.HeadRepository)
		if err != nil {
			return model.PRInfo{}, fmt.Errorf("pull request %d's head repository: %w", pull.Number, err)
		}
		info.HeadRepositoryURL = source.Redacted()
	}
	return info, nil
}

// current is pull request number with its branches' current tips while it is open.
func (c connectionClient) current(ctx context.Context, number int) (git.PullRequest, model.PRInfo, error) {
	provider, repo := c.remote.Provider, c.remote.URL
	pull, err := provider.GetPullRequest(ctx, repo, number)
	if err != nil {
		return pull, model.PRInfo{}, fmt.Errorf("read pull request %d: %w", number, err)
	}
	info, err := c.info(pull)
	if err != nil {
		return pull, info, err
	}
	if reader, ok := provider.(git.PullRequestMergeSnapshotReader); ok && pull.State == git.PullRequestOpen {
		snapshot, err := reader.PullRequestMergeSnapshot(ctx, repo, number)
		if err != nil {
			return pull, info, fmt.Errorf("read pull request %d's branch tips: %w", number, err)
		}
		info.HeadRefOID = snapshot.Head
		info.BaseRefOID = cmp.Or(snapshot.Base, info.BaseRefOID)
	}
	return pull, info, nil
}

// Status is pull request number with its branches' current tips, merge readiness, reviewers and
// review decision, its threads when asked, and the CI its pipelines ran: a check per job, and when
// asked the log tails of failed steps.
func (c connectionClient) Status(ctx context.Context, number int, opts model.StatusOptions) (*model.StatusSnapshot, error) {
	if opts.TailLogs < 0 {
		return nil, fmt.Errorf("--tail-logs must not be negative")
	}
	provider, repo := c.remote.Provider, c.remote.URL
	pull, info, err := c.current(ctx, number)
	if err != nil {
		return nil, err
	}
	var review git.PullRequestReview
	if reader, ok := provider.(git.PullRequestReviewReader); ok {
		if review, err = reader.PullRequestReview(ctx, repo, number); err != nil {
			return nil, fmt.Errorf("read pull request %d's review: %w", number, err)
		}
		if info.Reviewers, err = prReviewers(review); err != nil {
			return nil, fmt.Errorf("pull request %d: %w", number, err)
		}
		info.ReviewDecision = reviewDecision(info.Reviewers, review.Policies)
	}
	if reader, ok := provider.(git.PullRequestReadinessReader); ok {
		readiness, err := reader.PullRequestReadiness(ctx, repo, number)
		if err != nil {
			return nil, fmt.Errorf("read pull request %d's merge readiness: %w", number, err)
		}
		if readiness.State != "" {
			info.MergeReadiness = &model.MergeReadiness{State: readiness.State, Reasons: readiness.Reasons,
				WaitingForBuilds: readiness.WaitingForBuilds, WaitingForMerge: readiness.WaitingForMerge}
		}
	}
	if reader, ok := provider.(git.PullRequestThreadReader); ok && opts.Threads {
		if info.ReviewThreads, err = threadComments(ctx, reader, repo, number); err != nil {
			return nil, err
		}
	}
	runs := map[int64]*model.WorkflowRun{}
	if reader, ok := provider.(git.PullRequestPipelineReader); ok {
		state, ok := executionStates[provider.Type()]
		if !ok {
			return nil, fmt.Errorf("%s pipeline states aren't known to gavel", provider.Type())
		}
		if runs, err = pipelineRuns(ctx, reader, state, repo, number, opts, &info); err != nil {
			return nil, err
		}
	}
	if reader, ok := provider.(git.PullRequestChecksReader); ok {
		if err := addCommitStatuses(ctx, reader, repo, pull, review, &info); err != nil {
			return nil, err
		}
	}
	return &model.StatusSnapshot{PR: &info, Runs: runs}, nil
}

// threadComments reads pull request number's threads as review thread comments.
func threadComments(ctx context.Context, reader git.PullRequestThreadReader, repo git.RepoURL, number int) ([]model.PRComment, error) {
	threads, err := reader.PullRequestThreads(ctx, repo, number)
	if err != nil {
		return nil, fmt.Errorf("read pull request %d's threads: %w", number, err)
	}
	var comments []model.PRComment
	for _, thread := range threads {
		for _, comment := range thread.Comments {
			id, err := strconv.ParseInt(comment.ID, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("thread %s comment ID %q: %w", thread.ID, comment.ID, err)
			}
			comments = append(comments, model.PRComment{ThreadID: thread.ID, ID: id, Body: comment.Body, Author: cmp.Or(comment.AuthorLogin, comment.Author),
				AuthorName: comment.Author, AvatarURL: comment.AuthorAvatarURL, URL: thread.URL, CreatedAt: comment.CreatedAt, Path: thread.Path, Line: thread.Line,
				IsResolved: thread.Resolved, IsReviewThread: true, CanResolve: true})
		}
	}
	return comments, nil
}

// checkStatuses spell commons-db's check states as the dashboard spells a commit status.
var checkStatuses = map[string][2]string{"success": {"COMPLETED", "SUCCESS"}, "failure": {"COMPLETED", "FAILURE"},
	"error": {"COMPLETED", "FAILURE"}, "pending": {"PENDING", ""}}

// addCommitStatuses adds to info's rollup each status posted on pull's head or on the pull request
// that isn't a pipeline job already there (GitLab posts one for every job) or one of review's
// policies (Azure DevOps reports its policies as statuses), which readiness and the review
// decision report.
func addCommitStatuses(ctx context.Context, reader git.PullRequestChecksReader, repo git.RepoURL, pull git.PullRequest, review git.PullRequestReview, info *model.PRInfo) error {
	checks, err := reader.PullRequestChecks(ctx, repo, pull)
	if err != nil {
		return fmt.Errorf("read pull request %d's commit statuses: %w", pull.Number, err)
	}
	shown := map[string]bool{}
	for _, check := range info.StatusCheckRollup {
		shown[check.Name] = true
	}
	for _, policy := range review.Policies {
		shown[policy.Name] = true
	}
	for _, check := range checks {
		if shown[check.Name] {
			continue
		}
		spelled, ok := checkStatuses[check.State]
		if !ok {
			return fmt.Errorf("pull request %d's commit status %s has unknown state %q", pull.Number, check.Name, check.State)
		}
		info.StatusCheckRollup = append(info.StatusCheckRollup, model.StatusCheck{Name: check.Name, Status: spelled[0],
			Conclusion: spelled[1], DetailsURL: check.URL})
		shown[check.Name] = true
	}
	return nil
}

// executionState is a provider's pipeline, job or step state and result as the dashboard spells
// a check's status and conclusion.
type executionState func(state, result string) (string, string, error)

// executionStates spell each provider's pipeline states as the dashboard does.
var executionStates = map[string]executionState{
	models.ConnectionTypeAzureDevops: azuredevops.ExecutionState,
	models.ConnectionTypeGitlab:      gitlabExecutionState,
}

// gitlabStatuses are GitLab pipeline and job statuses as the dashboard spells a check's status
// and conclusion. A manual job waits for someone to start it.
var gitlabStatuses = map[string][2]string{
	"created": {"QUEUED", ""}, "pending": {"QUEUED", ""}, "preparing": {"QUEUED", ""},
	"waiting_for_resource": {"QUEUED", ""}, "scheduled": {"QUEUED", ""}, "manual": {"WAITING", ""},
	"running": {"IN_PROGRESS", ""}, "canceling": {"IN_PROGRESS", ""},
	"success": {"COMPLETED", "SUCCESS"}, "failed": {"COMPLETED", "FAILURE"},
	"canceled": {"COMPLETED", "CANCELLED"}, "skipped": {"COMPLETED", "SKIPPED"},
}

// gitlabExecutionState spells a GitLab pipeline or job status, which has no separate result.
func gitlabExecutionState(status, _ string) (string, string, error) {
	spelled, ok := gitlabStatuses[status]
	if !ok {
		return "", "", fmt.Errorf("unexpected GitLab pipeline or job status %q", status)
	}
	return spelled[0], spelled[1], nil
}

// pipelineRuns reads the CI pull request number ran as workflow runs, with each state spelled by
// state, adding a check for each job, or for a run without jobs, to info's rollup.
func pipelineRuns(ctx context.Context, reader git.PullRequestPipelineReader, state executionState, repo git.RepoURL, number int, opts model.StatusOptions, info *model.PRInfo) (map[int64]*model.WorkflowRun, error) {
	executions, err := reader.PullRequestExecutions(ctx, repo, number)
	if err != nil {
		return nil, fmt.Errorf("read pull request %d's CI: %w", number, err)
	}
	runs := make(map[int64]*model.WorkflowRun, len(executions))
	for _, execution := range executions {
		id, err := strconv.ParseInt(execution.ID, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("pipeline execution ID %q: %w", execution.ID, err)
		}
		pipeline, _ := strconv.ParseInt(execution.Pipeline, 10, 64)
		status, conclusion, err := state(execution.Status, execution.Result)
		if err != nil {
			return nil, fmt.Errorf("pipeline execution %s: %w", execution.ID, err)
		}
		run := &model.WorkflowRun{DatabaseID: id, WorkflowID: pipeline, Name: execution.PipelineName, Status: status, Conclusion: conclusion,
			URL: execution.URL, HeadSHA: execution.SHA}
		for _, job := range execution.Jobs {
			converted, err := pipelineJob(ctx, reader, state, execution, job, opts)
			if err != nil {
				return nil, err
			}
			run.Jobs = append(run.Jobs, converted)
			info.StatusCheckRollup = append(info.StatusCheckRollup, model.StatusCheck{RunID: id, JobID: job.ID, Name: job.Name,
				WorkflowName: run.Name, Status: converted.Status, Conclusion: converted.Conclusion, DetailsURL: job.URL})
		}
		if len(execution.Jobs) == 0 {
			info.StatusCheckRollup = append(info.StatusCheckRollup, model.StatusCheck{RunID: id, Name: run.Name, WorkflowName: run.Name,
				Status: status, Conclusion: conclusion, DetailsURL: run.URL})
		}
		runs[id] = run
	}
	return runs, nil
}

// pipelineJob is job as the PR model holds it, with, when opts asks for logs, the log tails of its
// failed steps, or its own when it failed without steps.
func pipelineJob(ctx context.Context, reader git.PullRequestPipelineReader, state executionState, execution git.PullRequestExecution, job git.PipelineJob, opts model.StatusOptions) (model.Job, error) {
	status, conclusion, err := state(job.Status, job.Result)
	if err != nil {
		return model.Job{}, fmt.Errorf("job %s: %w", job.ID, err)
	}
	converted := model.Job{NativeID: job.ID, Name: job.Name, Status: status, Conclusion: conclusion, StartedAt: job.StartedAt,
		CompletedAt: job.FinishedAt, URL: job.URL}
	tail := func(log string) (string, error) {
		logs, err := reader.PipelineLog(ctx, execution.Repository, execution.ID, log, opts.TailLogs)
		if err != nil {
			return "", fmt.Errorf("read the log of job %s: %w", job.Name, err)
		}
		return logs, nil
	}
	for _, step := range job.Steps {
		status, conclusion, err := state(step.Status, step.Result)
		if err != nil {
			return model.Job{}, fmt.Errorf("step %s: %w", step.Name, err)
		}
		converted.Steps = append(converted.Steps, model.Step{Name: step.Name, Number: step.Number, Status: status, Conclusion: conclusion})
		if opts.Logs && model.NeedsJobLogs(conclusion) && step.LogID != "" {
			if converted.Steps[len(converted.Steps)-1].Logs, err = tail(step.LogID); err != nil {
				return model.Job{}, err
			}
		}
	}
	if opts.Logs && model.NeedsJobLogs(conclusion) && len(job.Steps) == 0 && job.LogID != "" {
		if converted.Logs, err = tail(job.LogID); err != nil {
			return model.Job{}, err
		}
	}
	return converted, nil
}
