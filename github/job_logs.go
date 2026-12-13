package github

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/tenant"
)

// FetchJobLogs loads the job's log and attaches rendered excerpts and headings.
// Only logs for terminal jobs are published in the job-logs collection.
func FetchJobLogs(opts Options, job *model.Job, tailLines int) error {
	if job == nil || job.DatabaseID <= 0 {
		return errors.New("job logs require a positive job ID")
	}
	token, err := opts.token()
	if err != nil {
		return fmt.Errorf("cannot fetch logs: %w", err)
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return fmt.Errorf("cannot resolve repo for logs: %w", err)
	}
	repo, err = repoAPIPath(repo)
	if err != nil {
		return err
	}
	ctx, err := opts.actionsBlobContext()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", strings.ToLower(repo), job.DatabaseID)
	var parsed actionsLog
	consume := func(src io.Reader) (int64, error) {
		log, size, err := parseActionsLog(ctx, src, job.Steps, tailLines)
		parsed = log
		return size, err
	}
	if job.Conclusion == "" {
		if err := tenant.CheckMembership(ctx); err != nil {
			return err
		}
		err = readREST(ctx, token, path, "", consume)
	} else {
		provider, providerErr := opts.Cache.JobLogProvider(ctx)
		if providerErr != nil {
			return fmt.Errorf("open GitHub job log provider: %w", providerErr)
		}
		err = readActionsBlob(ctx, opts, actionsBlobRead{
			name: "job-logs", token: token, path: path, provider: provider,
			consume: func(f *os.File) error {
				_, err := consume(f)
				return err
			},
		})
	}
	if err != nil {
		return err
	}
	parsed.attach(job)
	return nil
}
