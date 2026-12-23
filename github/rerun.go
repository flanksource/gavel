package github

import (
	"fmt"
	"io"
	"net/http"

	"github.com/flanksource/gavel/pr/model"
)

// RerunJobs starts a new attempt of a finished workflow run: the job in.JobID names, every job
// when in.All, else the failed ones. GitHub also reruns the jobs that depend on them.
func RerunJobs(opts Options, in model.RerunInput) error {
	if in.RunID <= 0 || in.JobID < 0 {
		return fmt.Errorf("invalid workflow run %d or job %d", in.RunID, in.JobID)
	}
	token, err := opts.token()
	if err != nil {
		return err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return err
	}
	what, path := fmt.Sprintf("the failed jobs of run %d", in.RunID), fmt.Sprintf("runs/%d/rerun-failed-jobs", in.RunID)
	switch {
	case in.JobID != 0:
		what, path = fmt.Sprintf("job %d", in.JobID), fmt.Sprintf("jobs/%d/rerun", in.JobID)
	case in.All:
		what, path = fmt.Sprintf("run %d", in.RunID), fmt.Sprintf("runs/%d/rerun", in.RunID)
	}
	resp, err := newClient(token).Header("Content-Type", "application/json").R(opts.context()).
		Post(fmt.Sprintf("%s/repos/%s/actions/%s", githubAPIBase(), repo, path), map[string]any{})
	if err != nil {
		return fmt.Errorf("rerun %s on %s: %w", what, repo, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("rerun %s on %s: read response: %w", what, repo, err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	hint := ""
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound {
		hint = " (the token needs write access to Actions, and GitHub reruns only finished runs up to 30 days old)"
	}
	return fmt.Errorf("rerun %s on %s: HTTP %d: %s%s", what, repo, resp.StatusCode, body, hint)
}
