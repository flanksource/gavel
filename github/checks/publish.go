package checks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

type Run struct {
	Config                         Config
	GitHub                         github.Options
	Writer                         git.PullRequestCheckWriter
	Name, SHA, ExternalID, Details string
	LogURL, HostedRun              string
	ID                             int64
	Baseline                       bool
}

func (r *Run) write(ctx context.Context, state git.CommitState, output Output, cancelled bool) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 25*time.Second)
	defer cancel()
	if err := r.Config.Validate(); err != nil {
		return err
	}
	repo, err := git.ParseRepoURL("https://github.com/"+r.GitHub.Repo, "github")
	if err != nil {
		return err
	}
	writer := r.Writer
	if writer == nil {
		client, err := github.GitClient(ctx, r.GitHub)
		if err != nil {
			return err
		}
		var ok bool
		writer, ok = client.Provider.(git.PullRequestCheckWriter)
		if !ok {
			return fmt.Errorf("provider cannot publish GitHub checks")
		}
	}
	result, err := writer.SetPullRequestCheck(ctx, repo, git.PullRequestCheckOptions{
		Kind: git.PullRequestCheckRun, HeadSHA: r.SHA, CheckRunID: r.ID,
		Status: git.CommitStatus{Context: r.Name, State: state, Description: output.Summary, TargetURL: r.Details},
		Run:    &git.CheckRunOptions{ExternalID: r.ExternalID, InProgress: state == git.CommitStatePending, Cancelled: cancelled, Title: output.Title, Annotations: output.Annotations},
	})
	if err != nil {
		return fmt.Errorf("publish %s on %s (requires checks: write): %w", r.Name, r.SHA, err)
	}
	r.ID = result.ID
	return nil
}

func (r *Run) Start(ctx context.Context) error {
	if r.Config.Enabled == "false" {
		return nil
	}
	if strings.TrimSpace(r.Name) == "" || r.ExternalID == "" || r.GitHub.Repo == "" || r.SHA == "" {
		return errors.New("check requires name, execution ID, repository and commit")
	}
	if err := r.Config.Validate(); err != nil {
		return err
	}
	return r.handle(r.write(ctx, git.CommitStatePending, Output{Summary: "Running…"}, false))
}
func (r *Run) handle(err error) error {
	if err != nil && r.Config.Enabled != "required" {
		logger.Warnf("GitHub check: %v", err)
		return nil
	}
	return err
}
func (r *Run) Finish(ctx context.Context, s *testui.Snapshot, runErr error) error {
	if r == nil || r.ID == 0 {
		return nil
	}
	var snapshot testui.Snapshot
	if s != nil {
		snapshot = *s
	}
	if runErr != nil && snapshot.Error == "" {
		snapshot.Error = runErr.Error()
	}
	if snapshot.Error == "" && len(snapshot.Tests) == 0 && len(snapshot.Lint) == 0 && snapshot.Bench == nil {
		snapshot.Error = "Execution produced no test or lint results"
	}
	output := Render(&snapshot, r.Config, r.Details)
	if r.LogURL != "" && r.LogURL != r.Details {
		output.Summary += " · [Workflow logs](" + r.LogURL + ")"
	}
	if r.HostedRun != "" {
		output.Summary += "\n\nHosted run " + md(clip(r.HostedRun, 128))
	}
	if r.Baseline {
		output.Summary += "\n\nCompared with baseline. Only new failures are reported."
	}
	state := git.CommitStateSuccess
	if output.Failed || runErr != nil {
		state = git.CommitStateFailure
	}
	cancelled := errors.Is(runErr, context.Canceled)
	if cancelled {
		output.Title = "Cancelled"
	}
	err := r.write(ctx, state, output, cancelled)
	if err == nil {
		r.ID = 0
	}
	return r.handle(err)
}
