package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/internal/httpx"
)

// RerunFailedJobs asks GitHub Actions to re-run the failed jobs of a workflow
// run and the jobs that depend on them — "Re-run failed jobs" on github.com.
// GitHub answers 201 once the re-run is queued; any other status is returned
// as an error with GitHub's message, e.g. when the run is still in progress or
// the token lacks the actions:write permission.
func RerunFailedJobs(ctx context.Context, opts Options, repo string, runID int64) (err error) {
	if strings.Count(repo, "/") != 1 {
		return fmt.Errorf("RerunFailedJobs: repo must be owner/name, got %q", repo)
	}
	if runID <= 0 {
		return fmt.Errorf("RerunFailedJobs: run ID must be positive, got %d", runID)
	}
	token, err := opts.token()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/repos/%s/actions/runs/%d/rerun-failed-jobs", repo, runID)
	start := time.Now()
	entry := activity.Entry{Method: http.MethodPost, URL: path, Kind: activity.KindREST}
	defer func() {
		entry.Duration = time.Since(start)
		if err != nil {
			entry.Error = err.Error()
		}
		activity.Shared().Record(entry)
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, githubAPIBase()+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := httpx.Shared.Do(req)
	if err != nil {
		return fmt.Errorf("re-run failed jobs of run %d: %w", runID, err)
	}
	defer resp.Body.Close()
	entry.StatusCode = resp.StatusCode
	if resp.StatusCode == http.StatusCreated {
		return nil
	}
	message, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if readErr != nil {
		return fmt.Errorf("re-run failed jobs of run %d: HTTP %d (reading body: %w)", runID, resp.StatusCode, readErr)
	}
	return fmt.Errorf("re-run failed jobs of run %d: HTTP %d: %s", runID, resp.StatusCode, strings.TrimSpace(string(message)))
}
