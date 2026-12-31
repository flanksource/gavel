package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

// FetchJob resolves the exact job without loading its run or the jobs in a newer attempt.
func FetchJob(opts Options, runID, jobID int64) (*model.Job, error) {
	if runID <= 0 || jobID <= 0 {
		return nil, fmt.Errorf("invalid workflow run %d or job %d", runID, jobID)
	}
	reader, err := newWorkflowReader(opts)
	if err != nil {
		return nil, err
	}
	job, err := reader.readJob(opts.context(), runID, jobID)
	if err != nil {
		return nil, err
	}
	if err := opts.context().Err(); err != nil {
		return nil, err
	}
	return &job, nil
}

func (r workflowReader) jobRequest(runID, jobID int64) resource.Request {
	return r.request("workflow-jobs", fmt.Sprintf("%d/%d", runID, jobID))
}

func (r workflowReader) readJob(ctx context.Context, runID, jobID int64) (model.Job, error) {
	req := r.jobRequest(runID, jobID)
	cached, found, err := resource.Peek[model.Job](ctx, req)
	if err != nil {
		return model.Job{}, err
	}
	req.Force, req.MaxAge = found && cached.Status != "completed", sharedAge(ctx)
	job, err := resource.Read(ctx, req, func(ctx resource.LoadContext) (model.Job, error) {
		body, err := restGet(ctx, r.token, fmt.Sprintf("/repos/%s/actions/jobs/%d", r.repo, jobID), "")
		if err != nil {
			return model.Job{}, err
		}
		var job restJob
		if err := json.Unmarshal(body, &job); err != nil {
			return model.Job{}, fmt.Errorf("parse job response: %w", err)
		}
		if job.ID != jobID || job.RunID != runID {
			return model.Job{}, fmt.Errorf("job %d belongs to run %d, expected job %d in run %d", job.ID, job.RunID, jobID, runID)
		}
		return job.toJob(), nil
	})
	if workflowAccessDenied(err) && ctx.Err() == nil {
		err = errors.Join(err, resource.Delete[model.Job](ctx, req))
	}
	return job, err
}

func (r workflowReader) seedJobs(ctx context.Context, runID int64, jobs []model.Job) error {
	for _, job := range jobs {
		req := r.jobRequest(runID, job.DatabaseID)
		if err := resource.Seed(ctx, req, job, func(cached model.Job) bool {
			return cached.Status != "completed"
		}); err != nil {
			return fmt.Errorf("seed workflow job %d: %w", job.DatabaseID, err)
		}
	}
	return nil
}

type restRun struct {
	ID         int64  `json:"id"`
	Attempt    int    `json:"run_attempt"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HTMLURL    string `json:"html_url"`
	HeadSHA    string `json:"head_sha"`
	WorkflowID int64  `json:"workflow_id"`
	Path       string `json:"path"`
}

func (r workflowReader) fetchRun(ctx resource.LoadContext, runID int64) (model.WorkflowRun, error) {
	path := fmt.Sprintf("/repos/%s/actions/runs/%d", r.repo, runID)
	body, err := restRevalidate(ctx, r.request("workflow-validators", strconv.FormatInt(runID, 10)), r.token, path)
	if err != nil {
		return model.WorkflowRun{}, err
	}
	var run restRun
	if err := json.Unmarshal(body, &run); err != nil {
		return model.WorkflowRun{}, fmt.Errorf("parse run response: %w", err)
	}
	if run.ID != runID {
		return model.WorkflowRun{}, fmt.Errorf("GitHub returned workflow run %d for requested run %d", run.ID, runID)
	}
	return model.WorkflowRun{
		DatabaseID:   run.ID,
		Attempt:      run.Attempt,
		Name:         run.Name,
		Status:       run.Status,
		Conclusion:   run.Conclusion,
		URL:          run.HTMLURL,
		HeadSHA:      run.HeadSHA,
		WorkflowID:   run.WorkflowID,
		WorkflowPath: run.Path,
	}, nil
}

func (r workflowReader) fetchRunAttemptJobs(ctx resource.LoadContext, runID int64, attempt int) ([]model.Job, error) {
	path := fmt.Sprintf("/repos/%s/actions/runs/%d", r.repo, runID)
	if attempt > 0 {
		path += fmt.Sprintf("/attempts/%d", attempt)
	}
	var jobs []model.Job
	var totalCount int
	seen := make(map[int64]struct{})
	for page := 1; ; page++ {
		url := fmt.Sprintf("%s/jobs?per_page=100&page=%d", path, page)
		body, err := restRevalidate(ctx, r.request("workflow-validators", fmt.Sprintf("%d/%d/jobs/%d", runID, attempt, page)), r.token, url)
		if err != nil {
			return nil, err
		}
		var payload restJobsResponse
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, fmt.Errorf("parse jobs response page %d: %w", page, err)
		}
		if payload.TotalCount == nil || *payload.TotalCount < 0 || payload.Jobs == nil {
			return nil, fmt.Errorf("workflow run %d returned an invalid jobs response on page %d", runID, page)
		}
		if *payload.TotalCount < totalCount {
			return nil, fmt.Errorf("workflow run %d jobs count fell from %d to %d on page %d", runID, totalCount, *payload.TotalCount, page)
		}
		totalCount = *payload.TotalCount
		for _, job := range payload.Jobs {
			if job.RunID != runID || job.ID <= 0 {
				return nil, fmt.Errorf("workflow run %d returned invalid job %d from run %d", runID, job.ID, job.RunID)
			}
			if _, duplicate := seen[job.ID]; duplicate {
				return nil, fmt.Errorf("workflow run %d returned job %d more than once", runID, job.ID)
			}
			seen[job.ID] = struct{}{}
			jobs = append(jobs, job.toJob())
		}
		if len(jobs) == totalCount {
			return jobs, nil
		}
		if len(jobs) > totalCount || len(payload.Jobs) == 0 {
			return nil, fmt.Errorf("workflow run %d returned %d jobs, expected %d after page %d", runID, len(jobs), totalCount, page)
		}
	}
}

type restJobsResponse struct {
	Jobs       []restJob `json:"jobs"`
	TotalCount *int      `json:"total_count"`
}

type restJob struct {
	ID          int64      `json:"id"`
	RunID       int64      `json:"run_id"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	Conclusion  string     `json:"conclusion"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt time.Time  `json:"completed_at"`
	HTMLURL     string     `json:"html_url"`
	Steps       []restStep `json:"steps"`
}

func (j restJob) toJob() model.Job {
	steps := make([]model.Step, len(j.Steps))
	for i, s := range j.Steps {
		steps[i] = model.Step{Name: s.Name, Status: s.Status, Conclusion: s.Conclusion, Number: s.Number}
	}
	return model.Job{
		DatabaseID:  j.ID,
		Name:        j.Name,
		Status:      j.Status,
		Conclusion:  j.Conclusion,
		StartedAt:   j.StartedAt,
		CompletedAt: j.CompletedAt,
		URL:         j.HTMLURL,
		Steps:       steps,
	}
}

type restStep struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Number     int    `json:"number"`
}
