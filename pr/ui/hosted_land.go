// Hosted landing: a hosted run's commits are already on a branch of the organization's GitHub
// repository, so landing opens a pull request from it through the organization's GitHub App.
package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/todos/land"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

// hostedLandingRefusal is a landing a hosted run can't make.
type hostedLandingRefusal string

func (r hostedLandingRefusal) Error() string { return string(r) }

// landHostedRun lands todo's newest run step as a pull request from the branch serve put its
// commits on, through the organization's GitHub App, titled as the user asks (the todo's title by
// default) and described from the branch's commits, so no model runs on serve. A run that
// continued on a branch whose pull request is open lands as that pull request, which already
// carries its commits. Files the user leaves out are put back by a commit on the branch, which is
// taken off again if the PR isn't opened. A hosted run lands no other way.
func (s *Server) landHostedRun(ctx context.Context, provider land.Provider, source todoSource, todo *types.TODO, opts land.Options) (*native.RunLanding, error) {
	if opts.Via != native.LandingPR {
		return nil, hostedLandingRefusal("a hosted run lands as a pull request; land it with via pr")
	}
	repo := source.Hosted.Repo
	if repo.Source != "github" {
		return nil, hostedLandingRefusal(fmt.Sprintf("repository %s was pushed to gavel, not linked from GitHub, so its runs can't land as pull requests", repo.Name))
	}
	account, err := s.todoGitHub(ctx, source, todo)
	if err != nil {
		return nil, err
	}
	issueID, err := uuid.Parse(todo.ID)
	if err != nil {
		return nil, fmt.Errorf("native TODO has invalid ID %q: %w", todo.ID, err)
	}
	run, err := provider.Repository().LatestRunWorktree(ctx, provider.Captain(), issueID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", land.ErrNoRunWorkspace, err)
	}
	if landed := run.Landing; landed != nil {
		return nil, fmt.Errorf("%w: run %s landed via %s on %s at %s", native.ErrAlreadyLanded,
			run.PromptRunID, landed.Via, landed.TargetBranch, landed.LandedSHA)
	}
	wt := run.Worktree
	sources := s.workspaces.Sources
	branch, err := sources.RunBranchAt(ctx, repo, issueID, wt.Head)
	if err != nil {
		return nil, fmt.Errorf("land run %s: %w", run.PromptRunID, err)
	}
	// A run that continued on a branch already landed has its commits on that branch's PR.
	open, err := github.OpenPRFrom(account, branch)
	if err != nil {
		return nil, fmt.Errorf("land run %s: %w", run.PromptRunID, err)
	}
	base, err := hostedLandingBase(account, source, open, opts.Base)
	if err != nil {
		return nil, err
	}
	// The PR carries every run on the branch, not only this one.
	start, err := sources.ForkPoint(ctx, repo, base, wt.Head)
	if err != nil {
		return nil, fmt.Errorf("land run %s: %w", run.PromptRunID, err)
	}
	tip := wt.Head
	if len(opts.LeaveOut) > 0 {
		if tip, err = sources.LeaveOut(ctx, repo, branch, start, wt.Head, opts.LeaveOut); err != nil {
			return nil, err
		}
	}
	subjects, err := sources.CommitSubjects(ctx, repo, start, tip)
	if err == nil && len(subjects) == 0 {
		err = fmt.Errorf("%w: run %s has nothing past where its branch left %s", land.ErrNoCommits, run.PromptRunID, base)
	}
	pr := open
	if err == nil && pr == nil {
		title := strings.TrimSpace(opts.Title)
		if title == "" {
			title = todo.Title
		}
		pr, err = github.CreatePR(account, model.CreatePRInput{
			Title: title, Body: hostedLandingBody(todo, subjects, opts.LeaveOut), Head: branch, Base: base, Draft: opts.Draft,
		})
	}
	if err != nil {
		if tip != wt.Head {
			err = errors.Join(err, sources.ResetRunBranch(context.WithoutCancel(ctx), repo, branch, tip, wt.Head))
		}
		return nil, err
	}
	number := pr.Number
	recorded, err := provider.Repository().RecordLanding(ctx, issueID, native.RunLanding{
		PromptRunID: run.PromptRunID, Via: native.LandingPR, TargetBranch: pr.Base, LandedSHA: tip,
		PRNumber: &number, PRURL: pr.URL, CommitCount: len(subjects),
	}, "gavel")
	if err != nil {
		return nil, fmt.Errorf("run %s landed as %s but recording it failed: %w", run.PromptRunID, pr.URL, err)
	}
	return recorded, nil
}

// hostedLandingBase is the branch a landing's pull request goes to: the open PR's, else the one
// the user asks for, else the repository's .gavel.yaml PR base, else its default branch.
func hostedLandingBase(account github.Options, source todoSource, open *model.CreatePRResult, asked string) (string, error) {
	if open != nil {
		return open.Base, nil
	}
	if base := strings.TrimSpace(asked); base != "" {
		return base, nil
	}
	cfg, err := verify.LoadRepositoryGavelConfig(source.Dir)
	if err != nil {
		return "", fmt.Errorf("load the PR configuration of %s: %w", source.Hosted.Repo.Name, err)
	}
	if base := strings.TrimSpace(cfg.PR.Base); base != "" {
		return base, nil
	}
	base, err := github.DefaultBranch(account)
	if err != nil {
		return "", fmt.Errorf("resolve the default branch of %s: %w", source.Hosted.Repo.Name, err)
	}
	return base, nil
}

// hostedLandingBody describes a landing's pull request: the todo it carries, its commits and
// the files the user left out of it.
func hostedLandingBody(todo *types.TODO, subjects, leftOut []string) string {
	var body strings.Builder
	fmt.Fprintf(&body, "Lands todo %s: %s\n\n## Commits\n\n", todo.DisplayID(), todo.Title)
	for _, subject := range subjects {
		fmt.Fprintf(&body, "- %s\n", subject)
	}
	if len(leftOut) > 0 {
		body.WriteString("\n## Left out\n\n")
		for _, path := range leftOut {
			fmt.Fprintf(&body, "- %s\n", path)
		}
	}
	return body.String()
}
