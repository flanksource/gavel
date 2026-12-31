package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

const workflowSnapshotTTL = 30 * time.Minute

// pollMaxAge lets processes refreshing the same record in the background share
// one read. It is just under the fastest refresh interval, so a due refresh is
// never skipped.
const pollMaxAge = 4 * time.Second

// sharedAge is how old an unfinished record may be: a read someone waits for
// always asks GitHub.
func sharedAge(ctx context.Context) time.Duration {
	if limit.PriorityOf(ctx) == limit.Scheduled {
		return pollMaxAge
	}
	return 0
}

type workflowReader struct {
	opts               Options
	token, repo, scope string
}

func newWorkflowReader(opts Options) (workflowReader, error) {
	if err := opts.context().Err(); err != nil {
		return workflowReader{}, err
	}
	token, err := opts.token()
	if err != nil {
		return workflowReader{}, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return workflowReader{}, err
	}
	return workflowReader{opts: opts, token: token, repo: repo, scope: opts.readScope(token)}, nil
}

func (r workflowReader) request(name, id string) resource.Request {
	return resource.Request{Name: name, Scope: r.scope, ID: strings.ToLower(r.repo) + "/" + id, TTL: workflowSnapshotTTL}
}

// RunLogOptions selects an exact job and controls which log tail to attach.
type RunLogOptions struct {
	JobID     int64
	FetchLogs bool
	TailLines int
	// Checks is the PR's current check rollup. Re-running a workflow keeps its
	// run ID, so a cached completed run these checks contradict is revalidated.
	Checks model.StatusChecks
	// Revalidate asks GitHub for the run even when it is cached as completed.
	Revalidate bool
}

func FetchRunJobs(opts Options, runID int64, logOpts RunLogOptions) (*model.WorkflowRun, error) {
	if runID <= 0 || logOpts.JobID < 0 {
		return nil, fmt.Errorf("invalid workflow run %d or job %d", runID, logOpts.JobID)
	}
	reader, err := newWorkflowReader(opts)
	if err != nil {
		return nil, err
	}
	result, err := reader.readRun(opts.context(), runID, logOpts)
	if err != nil {
		return nil, err
	}
	if logOpts.FetchLogs {
		FetchAndAttachLogs(opts, &result, logOpts.TailLines)
	}
	if err := opts.context().Err(); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r workflowReader) readRun(ctx context.Context, runID int64, opts RunLogOptions) (model.WorkflowRun, error) {
	id := strconv.FormatInt(runID, 10)
	if opts.JobID != 0 {
		id += "/job/" + strconv.FormatInt(opts.JobID, 10)
	}
	req := r.request("workflow-runs", id)
	cached, found, err := resource.Peek[model.WorkflowRun](ctx, req)
	if err != nil {
		return model.WorkflowRun{}, err
	}
	contradicted := opts.Revalidate || (found && opts.JobID == 0 && contradictedByChecks(&cached, opts.Checks))
	req.Refresh = contradicted
	req.Force = !contradicted && found && !runSettled(&cached)
	if !contradicted {
		req.MaxAge = sharedAge(ctx)
	}
	loaded := false
	load := func(ctx resource.LoadContext) (model.WorkflowRun, error) {
		loaded = true
		observedAt := time.Now().UTC()
		result, err := r.loadRun(ctx, runID, opts, &cached, observedAt)
		if opts.JobID == 0 && workflowAccessDenied(err) && ctx.Err() == nil {
			err = errors.Join(err, r.opts.cacheStore().SaveWorkflowRun(ctx, cache.WorkflowRunCache{
				ReadScope: r.scope, Repo: r.repo, RunID: runID, FetchedAt: observedAt,
			}))
		}
		return result, err
	}
	result, err := resource.Read(ctx, req, load)
	// A caller may share a cold load whose checks did not rule out a durable snapshot.
	if err == nil && !loaded && !req.Refresh && !req.Force && opts.JobID == 0 && contradictedByChecks(&result, opts.Checks) {
		cached = result
		req.Refresh = true
		result, err = resource.Read(ctx, req, load)
	}
	if err == nil {
		return result, nil
	}
	if ctx.Err() != nil {
		return model.WorkflowRun{}, ctx.Err()
	}
	if workflowAccessDenied(err) {
		err = errors.Join(err, resource.Delete[model.WorkflowRun](ctx, req), r.invalidateJobs(ctx, runID, opts.JobID, cached.Jobs))
		return model.WorkflowRun{}, err
	}
	if reason := transientRESTError(err); reason != "" {
		cached, lookupErr := r.lastRun(ctx, req, runID, opts.JobID)
		if cached != nil {
			cached.Stale, cached.RetryAt = reason, RetryAt(err)
			logger.Warnf("serving last successful workflow run %d: %s", runID, reason)
			return *cached, nil
		}
		err = errors.Join(err, lookupErr)
	}
	return model.WorkflowRun{}, err
}

func (r workflowReader) lastRun(ctx context.Context, req resource.Request, runID, jobID int64) (*model.WorkflowRun, error) {
	cached, found, err := resource.Peek[model.WorkflowRun](ctx, req)
	if found {
		return &cached, nil
	}
	if err != nil || jobID != 0 {
		return nil, err
	}
	return r.loadCompletedRun(ctx, runID)
}

func (r workflowReader) loadRun(ctx resource.LoadContext, runID int64, opts RunLogOptions, previous *model.WorkflowRun, observedAt time.Time) (model.WorkflowRun, error) {
	if opts.JobID == 0 && previous.DatabaseID == 0 {
		cached, err := r.loadCompletedRun(ctx, runID)
		if err != nil {
			return model.WorkflowRun{}, err
		}
		if cached != nil {
			if !opts.Revalidate && !contradictedByChecks(cached, opts.Checks) {
				return *cached, r.seedJobs(ctx, runID, cached.Jobs)
			}
			previous = cached
		}
	}
	run, err := r.fetchRun(ctx, runID)
	if err != nil {
		return model.WorkflowRun{}, err
	}
	if opts.JobID != 0 {
		job, err := r.readJob(ctx, runID, opts.JobID)
		if err != nil {
			return model.WorkflowRun{}, err
		}
		run.Jobs = []model.Job{job}
		return run, nil
	}
	if run.Status == "completed" && run.Attempt > 0 && run.Attempt == previous.Attempt &&
		run.DatabaseID == previous.DatabaseID && runSettled(previous) && !contradictedByChecks(previous, opts.Checks) {
		run.Jobs = previous.Jobs
	} else {
		run.Jobs, err = r.fetchRunAttemptJobs(ctx, runID, run.Attempt)
		if err != nil {
			return model.WorkflowRun{}, err
		}
	}
	if err := r.persistRun(ctx, &run, observedAt); err != nil {
		return model.WorkflowRun{}, err
	}
	return run, r.seedJobs(ctx, runID, run.Jobs)
}

func (r workflowReader) invalidateJobs(ctx context.Context, runID, jobID int64, jobs []model.Job) error {
	if jobID != 0 {
		return resource.Delete[model.Job](ctx, r.jobRequest(runID, jobID))
	}
	var err error
	for _, job := range jobs {
		err = errors.Join(err, resource.Delete[model.Job](ctx, r.jobRequest(runID, job.DatabaseID)))
	}
	return err
}

func (r workflowReader) loadCompletedRun(ctx context.Context, runID int64) (*model.WorkflowRun, error) {
	payload, err := r.opts.cacheStore().GetCompletedRunPayload(ctx, r.scope, r.repo, runID)
	if err != nil || payload == nil {
		return nil, err
	}
	var run model.WorkflowRun
	if err := json.Unmarshal(payload, &run); err != nil {
		return nil, fmt.Errorf("decode cached completed run %d: %w", runID, err)
	}
	if run.DatabaseID != runID {
		return nil, fmt.Errorf("cached workflow run has ID %d for requested run %d", run.DatabaseID, runID)
	}
	if !runSettled(&run) {
		logger.Warnf("github cache: completed run %d has unfinished jobs, refetching", runID)
		return nil, nil
	}
	// Older cached payloads may contain tails from a previous request.
	for i := range run.Jobs {
		job := &run.Jobs[i]
		job.Logs, job.LogHeadings = "", nil
		for j := range job.Steps {
			job.Steps[j].Logs, job.Steps[j].LogHeadings = "", nil
		}
	}
	return &run, nil
}

func (r workflowReader) persistRun(ctx context.Context, run *model.WorkflowRun, observedAt time.Time) error {
	row := cache.WorkflowRunCache{ReadScope: r.scope, Repo: r.repo, RunID: run.DatabaseID, FetchedAt: observedAt}
	if runSettled(run) {
		payload, err := json.Marshal(run)
		if err != nil {
			return fmt.Errorf("encode completed run %d: %w", run.DatabaseID, err)
		}
		row.Status, row.Conclusion, row.Payload = run.Status, run.Conclusion, payload
	}
	return r.opts.cacheStore().SaveWorkflowRun(ctx, row)
}

func workflowAccessDenied(err error) bool {
	status, ok := errors.AsType[*restStatusError](err)
	return ok && !status.rateLimited &&
		(status.status == http.StatusUnauthorized || status.status == http.StatusForbidden || status.status == http.StatusNotFound)
}

func runSettled(run *model.WorkflowRun) bool {
	return run.Stale == "" && run.Status == "completed" &&
		!slices.ContainsFunc(run.Jobs, func(job model.Job) bool { return job.Status != "completed" })
}

func contradictedByChecks(run *model.WorkflowRun, checks model.StatusChecks) bool {
	for _, check := range checks {
		if runID, err := ExtractRunID(check.DetailsURL); err != nil || runID != run.DatabaseID {
			continue
		}
		if check.Status != "COMPLETED" && run.Status == "completed" {
			return true
		}
		jobID, err := ExtractJobID(check.DetailsURL)
		if err != nil {
			continue
		}
		index := slices.IndexFunc(run.Jobs, func(job model.Job) bool { return job.DatabaseID == jobID })
		if index < 0 || (check.Status == "COMPLETED") != (run.Jobs[index].Status == "completed") {
			return true
		}
	}
	return false
}
