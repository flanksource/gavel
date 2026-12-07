package github

import (
	"context"
	"slices"

	"github.com/flanksource/gavel/internal/statecache"
	"github.com/flanksource/gavel/pr/model"
)

func useExactRunCache(opts Options, options RunLogOptions) bool {
	return statecache.IsReader(opts.context()) && options.PRNodeID != "" && options.JobID == 0
}

func terminalCheckIDs(checks model.StatusChecks, runID int64) []string {
	ids := make([]string, 0, len(checks))
	for _, check := range checks {
		if id, err := ExtractRunID(check.DetailsURL); err != nil || id != runID {
			continue
		}
		if check.Status != "COMPLETED" || check.Conclusion == "" || check.NodeID == "" {
			return nil
		}
		ids = append(ids, check.NodeID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func cachedRunAttempt(opts Options, repo, token string, run restRun, options RunLogOptions, checks []string) (*model.WorkflowRun, error) {
	key := statecache.Identity([]any{run.HeadSHA, options.PRNodeID, run.ID, run.RunAttempt, checks})
	ctx := statecache.CLI(opts.context(), nil)
	request := statecache.SingleRequest[model.WorkflowRun]{
		Domain: statecache.Terminal, Group: statecache.Identity([]string{"github-actions", githubAPIBase(), repo, token}),
		Key: key, Refresh: options.Revalidate,
		Load: func(ctx context.Context) (model.WorkflowRun, string, error) {
			requestOpts := opts
			requestOpts.Context = ctx
			jobs, stale, err := fetchRunJobs(requestOpts, jobLookup{RunID: run.ID, Attempt: run.RunAttempt})
			if err != nil {
				return model.WorkflowRun{}, "", err
			}
			result := run.toWorkflowRun(jobs)
			result.Stale = stale
			if !runSettled(result) || contradictedByChecks(result, options.Checks) {
				return *result, "", nil
			}
			return *result, statecache.Identity(result), nil
		},
	}
	value, err := statecache.ReadOne(ctx, request)
	if err == nil && !request.Refresh && contradictedByChecks(&value, options.Checks) {
		request.Refresh = true
		value, err = statecache.ReadOne(ctx, request)
	}
	return &value, err
}
