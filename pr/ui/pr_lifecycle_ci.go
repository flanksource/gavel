package ui

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/github"
	prlifecycle "github.com/flanksource/gavel/pr/lifecycle"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/prwatch"
)

func lifecycleArtifacts(number int, activities []git.PullRequestActivity) ([]github.GavelArtifact, error) {
	// The GitHub provider labels both issue and review comments as PullRequestComment.
	prefix := fmt.Sprintf("/issues/%d/comments:", number)
	comments := make([]model.PRComment, 0, len(activities))
	for _, activity := range activities {
		rawID, issueComment := strings.CutPrefix(activity.ID, prefix)
		if activity.Kind != git.PullRequestComment || !issueComment {
			continue
		}
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("PR comment ID %q: %w", activity.ID, err)
		}
		comments = append(comments, model.PRComment{
			ID: id, Author: activity.Author, Body: activity.Body, URL: activity.URL, CreatedAt: activity.CreatedAt, IsIssueComment: true,
		})
	}
	return github.FindGavelArtifacts(comments), nil
}

func (s *Server) prLifecycleFailures(host prlifecycle.Host, snapshot prlifecycle.Snapshot) ([]prlifecycle.Failure, error) {
	artifacts, err := lifecycleArtifacts(host.Number, snapshot.Activity)
	if err != nil {
		return nil, err
	}
	options := s.ghOpts
	options.Repo = host.Repo.FullName()
	pr, err := github.FetchPR(options, host.Number)
	if err != nil {
		return nil, err
	}
	if pr.HeadRefOID != snapshot.PR.HeadSHA {
		return nil, fmt.Errorf("PR #%d changed during check discovery", host.Number)
	}
	if ids := headRunIDs(pr); len(ids) > 0 {
		runs, _, err := fetchHeadRuns(options, ids, github.RunLogOptions{Checks: pr.StatusCheckRollup})
		if err != nil {
			return nil, err
		}
		artifacts, err = prwatch.ResolveArtifacts(options, pr, runs)
		if err != nil {
			return nil, err
		}
	}
	result := []prlifecycle.Failure{}
	for _, artifact := range artifacts {
		run, err := github.FetchRunJobs(options, artifact.RunID, github.RunLogOptions{})
		if err != nil {
			return nil, fmt.Errorf("PR CI run %d: %w", artifact.RunID, err)
		}
		// A sticky comment can still link an earlier attempt's artifact after a rerun at the
		// same head passed: that run's failures are gone.
		if run.HeadSHA != snapshot.PR.HeadSHA || strings.EqualFold(run.Conclusion, "success") {
			continue
		}
		var completedAt time.Time
		for _, job := range run.Jobs {
			if job.CompletedAt.After(completedAt) {
				completedAt = job.CompletedAt
			}
		}
		data, err := github.DownloadArtifact(options, artifact.ArtifactID)
		if err != nil {
			return nil, fmt.Errorf("PR CI artifact %d: %w", artifact.ArtifactID, err)
		}
		summary := prwatch.ComputeGavelSummary(data, artifact)
		if summary.Error != "" {
			return nil, fmt.Errorf("PR CI artifact %d: %s", artifact.ArtifactID, summary.Error)
		}
		failures, err := lifecycleFailures(summary, run.HeadSHA, completedAt)
		if err != nil {
			return nil, err
		}
		result = append(result, failures...)
	}
	return result, nil
}

func lifecycleFailures(summary *GavelResultsSummary, head string, at time.Time) ([]prlifecycle.Failure, error) {
	encoded, err := json.Marshal(summary)
	if err != nil {
		return nil, err
	}
	var result []prlifecycle.Failure
	for _, classified := range []struct {
		kind   string
		failed bool
	}{{"test", summary.TestsFailed > 0}, {"lint", summary.LintViolations > 0}} {
		if classified.failed {
			result = append(result, prlifecycle.Failure{Kind: classified.kind, RunID: strconv.FormatInt(summary.RunID, 10) + ":" + strconv.FormatInt(summary.ArtifactID, 10), HeadSHA: head, Summary: string(encoded), URL: summary.ArtifactURL, At: at})
		}
	}
	return result, nil
}
