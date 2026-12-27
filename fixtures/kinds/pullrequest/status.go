package pullrequest

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/flanksource/gavel/forge"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/readiness"
	"github.com/flanksource/gavel/report"
	"github.com/flanksource/gavel/testrunner/parsers"
)

func (r *request) status(ctx context.Context) (readiness.Status, error) {
	snapshot, err := r.snapshot(ctx)
	if err != nil {
		return readiness.Status{}, err
	}
	p := snapshot.PR
	if r.HeadSHA == "" {
		r.HeadSHA = p.HeadRefOID
	}
	in := readiness.Input{Snapshot: snapshot, Expected: r.HeadSHA, Policy: r.Readiness, Threads: r.Threads}
	base, err := forge.ParsePullRequestURL(r.URL)
	if err != nil {
		repo, _, err := github.ParsePRURL(r.URL)
		if err != nil {
			return readiness.Status{}, err
		}
		base.Repo = "https://github.com/" + repo
		opts := github.Options{Context: ctx, WorkDir: r.dir, Repo: repo}
		if err := populateEvidence(&in, opts); err != nil {
			return readiness.Status{}, err
		}
	}
	result := readiness.Evaluate(in)
	result.Base.Repository = base.Repo
	mergeBase, err := gitText(ctx, r.dir, "merge-base", "--", p.BaseRefOID, p.HeadRefOID)
	if err != nil {
		result.Base.Unavailable = err.Error()
	} else {
		result.Base.MergeBase = mergeBase
	}
	if result.Conflicts.Present {
		files, err := github.MergeTreeConflicts(r.dir, p.BaseRefOID, p.HeadRefOID)
		if err != nil {
			result.Conflicts.Unavailable = err.Error()
		} else {
			for _, file := range files {
				result.Conflicts.Files = append(result.Conflicts.Files, file.Path)
			}
		}
	}
	return result, nil
}

func populateEvidence(in *readiness.Input, opts github.Options) error {
	snapshot := in.Snapshot
	artifacts := github.FindGavelArtifacts(snapshot.PR.Comments)
	for i, check := range snapshot.PR.StatusCheckRollup {
		if !strings.Contains(check.DetailsURL, "/actions/runs/") {
			continue
		}
		parse := github.ParseRunURL
		isArtifact := strings.Contains(check.DetailsURL, "/artifacts/")
		if isArtifact {
			parse = github.ParseArtifactURL
		}
		repo, id, artifactID, err := parse(check.DetailsURL)
		if err != nil {
			return err
		}
		if !strings.EqualFold(repo, opts.Repo) {
			return fmt.Errorf("check %s belongs to another repository", check.Name)
		}
		snapshot.PR.StatusCheckRollup[i].RunID = id
		if isArtifact && strings.HasPrefix(check.Name, "Gavel / ") &&
			!slices.ContainsFunc(artifacts, func(a github.GavelArtifact) bool { return a.ArtifactID == artifactID }) {
			artifacts = append(artifacts, github.GavelArtifact{StickyID: check.Name, RunID: id, ArtifactID: artifactID, ArtifactURL: check.DetailsURL})
		}
	}
	active := readiness.CurrentRuns(snapshot)
	for _, a := range artifacts {
		repo, _, _, err := github.ParseArtifactURL(a.ArtifactURL)
		if err != nil {
			return err
		}
		run := snapshot.Runs[a.RunID]
		if !strings.EqualFold(repo, opts.Repo) || !active[a.RunID] || run.Stale != "" || !strings.EqualFold(run.Status, "completed") {
			in.Evidence.Stale = append(in.Evidence.Stale, a.StickyID)
			continue
		}
		if provider.InJob() {
			return fmt.Errorf("run API does not expose artifact %s", a.StickyID)
		}
		if err := a.VerifyRun(opts, run.HeadSHA); err != nil {
			return fmt.Errorf("verify %s: %w", a.StickyID, err)
		}
		data, err := github.DownloadArtifact(opts, a.ArtifactID)
		if err != nil {
			return fmt.Errorf("download %s: %w", a.StickyID, err)
		}
		if err := readArtifact(&in.Evidence, data); err != nil {
			return fmt.Errorf("read %s: %w", a.StickyID, err)
		}
	}
	return nil
}

func readArtifact(e *readiness.Evidence, data []byte) error {
	var f report.ResultFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	if f.IsCrash() {
		return fmt.Errorf("artifact run failed: %s", f.Error)
	}
	if f.Error != "" {
		e.Errors = append(e.Errors, f.Error)
	}
	if f.Tests == nil && f.Lint == nil && f.Bench == nil {
		return fmt.Errorf("missing Gavel results")
	}
	before := e.Tests.Failed + e.Lint.Failed
	for _, t := range f.Tests {
		countTests(&e.Tests, t)
	}
	for _, l := range f.Lint {
		if l == nil || l.Skipped {
			continue
		}
		e.Lint.Linters++
		e.Lint.Violations += len(l.Violations)
		if l.Error != "" || l.Test().Sum().Failed > 0 {
			e.Lint.Failed++
		}
	}
	if code := f.ExitCodeValue(); code != nil && *code != 0 && f.Error == "" && before == e.Tests.Failed+e.Lint.Failed {
		e.Errors = append(e.Errors, fmt.Sprintf("artifact reports nonzero exit code %d", *code))
	}
	return nil
}

func countTests(tests *readiness.Tests, t parsers.Test) {
	for _, child := range t.Children {
		countTests(tests, child)
	}
	if len(t.Children) > 0 || t.IsFolder() {
		return
	}
	tests.Total++
	switch {
	case t.Failed:
		tests.Failed++
		tests.Failures = append(tests.Failures, t.Name)
	case t.Skipped || t.Pending:
		tests.Skipped++
	case t.Passed:
		tests.Passed++
	default:
		tests.Failed++
		tests.Failures = append(tests.Failures, t.Name)
	}
}
