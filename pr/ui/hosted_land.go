// Hosted landing: a hosted run's commits are already on a branch of the organization's repository,
// so landing opens a pull request from it through the GitHub App or git connection that brings it.
package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	commonsgit "github.com/flanksource/commons-db/git"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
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
// commits on, on its repository's forge, titled as the user asks (the todo's title by
// default) and described from the branch's commits, so no model runs on serve. A run that
// continued on a branch whose pull request is open lands as that pull request, which already
// carries its commits, and so leaves nothing out of it. Files the user leaves out of a new PR are
// put back by a commit on the branch, which is taken off again if the PR isn't opened. A hosted
// run lands no other way.
func (s *Server) landHostedRun(ctx context.Context, provider land.Provider, source todoSource, todo *types.TODO, opts land.Options) (*native.RunLanding, error) {
	if opts.Via != native.LandingPR {
		return nil, hostedLandingRefusal("a hosted run lands as a pull request; land it with via pr")
	}
	plan, err := s.planHostedLanding(ctx, provider, source, todo, opts.Base)
	if err != nil {
		return nil, err
	}
	run := plan.Run
	if landed := run.Landing; landed != nil {
		return nil, fmt.Errorf("%w: run %s landed via %s on %s at %s", native.ErrAlreadyLanded,
			run.PromptRunID, landed.Via, landed.TargetBranch, landed.LandedSHA)
	}
	if plan.Open != nil && len(opts.LeaveOut) > 0 {
		return nil, hostedLandingRefusal(fmt.Sprintf("pull request #%d from %s is open and already carries the run's commits, so files come out of it through removing them from the pull request, not by leaving them out of a landing",
			plan.Open.Number, plan.Branch))
	}
	repo, sources := source.Hosted.Repo, s.workspaces.Sources
	tip := plan.Tip
	if len(opts.LeaveOut) > 0 {
		if tip, err = sources.LeaveOut(ctx, repo, plan.Branch, plan.Start, plan.Tip, opts.LeaveOut); err != nil {
			return nil, err
		}
	}
	subjects, err := sources.CommitSubjects(ctx, repo, plan.Start, tip)
	if err == nil && len(subjects) == 0 {
		err = fmt.Errorf("%w: run %s has nothing past where its branch left %s", land.ErrNoCommits, run.PromptRunID, plan.Base)
	}
	pr := plan.Open
	if err == nil && pr == nil {
		title := strings.TrimSpace(opts.Title)
		if title == "" {
			title = todo.Title
		}
		pr, err = plan.PRs.CreatePR(ctx, model.CreatePRInput{
			Title: title, Body: hostedLandingBody(todo, subjects, opts.LeaveOut), Head: plan.Branch, Base: plan.Base, Draft: opts.Draft,
		})
	}
	if err != nil {
		if tip != plan.Tip {
			err = errors.Join(err, sources.ResetRunBranch(context.WithoutCancel(ctx), repo, plan.Branch, tip, plan.Tip))
		}
		return nil, err
	}
	number := pr.Number
	recorded, err := provider.Repository().RecordLanding(ctx, plan.IssueID, native.RunLanding{
		PromptRunID: run.PromptRunID, Via: native.LandingPR, TargetBranch: pr.Base, LandedSHA: tip,
		PRNumber: &number, PRURL: pr.URL, CommitCount: len(subjects),
	}, "gavel")
	if err != nil {
		return nil, fmt.Errorf("run %s landed as %s but recording it failed: %w", run.PromptRunID, pr.URL, err)
	}
	return recorded, nil
}

// hostedLandingPlan is how todo's newest run lands as a pull request, or landed as one: Branch,
// the run branch carrying its commits, is at Tip; Open is the pull request open from it, if any;
// Base is the branch that pull request goes to; and Start is where Branch left Base, so the pull
// request carries every run on the branch, not only this one. PRs is where the pull request is.
type hostedLandingPlan struct {
	IssueID uuid.UUID
	Run     *native.RunWorktree
	PRs     hostedPRs
	Branch  string
	Tip     string
	Open    *model.CreatePRResult
	Base    string
	Start   string
}

// planHostedLanding plans the landing of todo's newest run onto base, or onto the base of the pull
// request already open from the run's branch. Only those who may change todo plan it.
func (s *Server) planHostedLanding(ctx context.Context, provider land.Provider, source todoSource, todo *types.TODO, base string) (hostedLandingPlan, error) {
	repo := source.Hosted.Repo
	prs, err := s.hostedPRsOf(ctx, source, todo)
	if err != nil {
		return hostedLandingPlan{}, err
	}
	issueID, err := uuid.Parse(todo.ID)
	if err != nil {
		return hostedLandingPlan{}, fmt.Errorf("native TODO has invalid ID %q: %w", todo.ID, err)
	}
	run, err := provider.Repository().LatestRunWorktree(ctx, provider.Captain(), issueID)
	if err != nil {
		return hostedLandingPlan{}, fmt.Errorf("%w: %w", land.ErrNoRunWorkspace, err)
	}
	sources := s.workspaces.Sources
	branch, tip, err := sources.RunBranchCarrying(ctx, repo, issueID, run.Worktree.Head)
	if err != nil {
		return hostedLandingPlan{}, fmt.Errorf("land run %s: %w", run.PromptRunID, err)
	}
	// A run that continued on a branch already landed has its commits on that branch's PR.
	open, err := prs.OpenFrom(ctx, branch)
	if err != nil {
		return hostedLandingPlan{}, fmt.Errorf("land run %s: %w", run.PromptRunID, err)
	}
	if base, err = hostedLandingBase(ctx, prs, source, open, base); err != nil {
		return hostedLandingPlan{}, err
	}
	start, err := sources.ForkPoint(ctx, repo, base, tip)
	if err != nil {
		return hostedLandingPlan{}, fmt.Errorf("land run %s: %w", run.PromptRunID, err)
	}
	return hostedLandingPlan{
		IssueID: issueID, Run: run, PRs: prs, Branch: branch, Tip: tip, Open: open, Base: base, Start: start,
	}, nil
}

// hostedPRs is the pull requests of a hosted run's repository, on the forge that keeps them.
type hostedPRs interface {
	// OpenFrom is the pull request open from branch, or nil when none is.
	OpenFrom(ctx context.Context, branch string) (*model.CreatePRResult, error)
	DefaultBranch(ctx context.Context) (string, error)
	CreatePR(ctx context.Context, input model.CreatePRInput) (*model.CreatePRResult, error)
}

// hostedPRsOf reaches the pull requests of todo's hosted repository: a GitHub one's through the
// organization's GitHub App, those of one a git connection brings through that connection, which
// knows the default branch the repository's sync recorded. A repository pushed to gavel has no
// pull requests. Only those who may change todo reach them.
func (s *Server) hostedPRsOf(ctx context.Context, source todoSource, todo *types.TODO) (hostedPRs, error) {
	repo := source.Hosted.Repo
	if repo.InstallationID != 0 || (repo.Source == "github" && repo.ConnectionID == nil) {
		account, err := s.todoGitHub(ctx, source, todo)
		if err != nil {
			return nil, err
		}
		return appPRs{account: account}, nil
	}
	if repo.ConnectionID == nil || s.workspaces.Sources == nil || s.workspaces.Sources.Connection == nil {
		return nil, hostedLandingRefusal(fmt.Sprintf("repository %s was pushed to gavel, not linked from GitHub or a git connection, so its runs can't land as pull requests", repo.Name))
	}
	if err := requireTodoChangeable(ctx, todo); err != nil {
		return nil, err
	}
	remote, err := s.workspaces.Sources.Connection(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("reach repository %s through its connection: %w", repo.Name, err)
	}
	return connectionPRs{Client: provider.NewConnectionClient(remote, repo.DefaultBranch), remote: remote}, nil
}

// appPRs is a GitHub repository's pull requests, through the organization's GitHub App.
type appPRs struct{ account github.Options }

func (a appPRs) OpenFrom(_ context.Context, branch string) (*model.CreatePRResult, error) {
	return github.OpenPRFrom(a.account, branch)
}

func (a appPRs) DefaultBranch(context.Context) (string, error) {
	return github.DefaultBranch(a.account)
}

func (a appPRs) CreatePR(_ context.Context, input model.CreatePRInput) (*model.CreatePRResult, error) {
	return github.CreatePR(a.account, input)
}

// connectionPRs is the pull requests of remote, a repository a git connection brings, through
// that connection.
type connectionPRs struct {
	provider.Client
	remote *commonsgit.Repository
}

func (c connectionPRs) OpenFrom(ctx context.Context, branch string) (*model.CreatePRResult, error) {
	return provider.OpenPRFrom(ctx, c.remote, branch)
}

// hostedLandingPlanResponse is a landing plan as the land dialog shows it: the files the pull
// request from Branch carries, Start..Head, and the pull request already open from it, if any.
type hostedLandingPlanResponse struct {
	Branch      string                `json:"branch"`
	Base        string                `json:"base"`
	Start       string                `json:"start"`
	Head        string                `json:"head"`
	Files       []gavelgit.CommitFile `json:"files"`
	PullRequest *hostedPullRequest    `json:"pullRequest"`
}

// hostedPullRequest is the pull request open from a run's branch.
type hostedPullRequest struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
}

// handleHostedLandingPlan answers how a hosted todo's newest run lands, or landed: the files its
// pull request carries and the pull request open from its branch.
func (s *Server) handleHostedLandingPlan(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if ref == "" {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("ref is required"))
		return
	}
	provider, source, todo, err := s.resolveTodoReferenceWith(r.Context(), s.todoProviderContext, todoSourceFromRequest(r), ref)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if source.Hosted == nil {
		writeTodoError(w, http.StatusBadRequest, hostedLandingRefusal("only a hosted run has a landing plan; a local one lands from its worktree"))
		return
	}
	backed, ok := provider.(land.Provider)
	if !ok {
		writeTodoError(w, http.StatusNotImplemented, land.ErrNotNative)
		return
	}
	plan, err := s.planHostedLanding(r.Context(), backed, source, todo, "")
	if err != nil {
		writeTodoError(w, todoLandStatus(err), err)
		return
	}
	files, err := hostedBranchFiles(r.Context(), s.workspaces.Sources.LocalGitDir(source.Hosted.Repo), plan.Start, plan.Tip)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, fmt.Errorf("list the files branch %s changed since %s: %w", plan.Branch, plan.Base, err))
		return
	}
	response := hostedLandingPlanResponse{
		Branch: plan.Branch, Base: plan.Base, Start: plan.Start, Head: plan.Tip, Files: files,
	}
	if response.Files == nil {
		response.Files = []gavelgit.CommitFile{}
	}
	if plan.Open != nil {
		response.PullRequest = &hostedPullRequest{Number: plan.Open.Number, URL: plan.Open.URL}
	}
	writeTodoJSON(w, http.StatusOK, response)
}

type hostedRemoveFilesPayload struct {
	Ref   string   `json:"ref"`
	Dir   string   `json:"dir,omitempty"`
	Paths []string `json:"paths"`
}

// handleHostedRemoveFiles takes files out of the pull request open from a hosted todo's run
// branch: a commit on the branch puts them back as they were where the branch left its base, and
// is pushed only over the tip the plan read. It answers the branch's new head.
func (s *Server) handleHostedRemoveFiles(w http.ResponseWriter, r *http.Request) {
	var payload hostedRemoveFilesPayload
	if err := decodeTodoRequest(r, &payload); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(payload.Ref) == "" {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("ref is required"))
		return
	}
	if len(payload.Paths) == 0 {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("paths is required: name the files to remove from the pull request"))
		return
	}
	provider, source, todo, err := s.resolveTodoReferenceWith(r.Context(), s.todoProviderContext, todoSource{Dir: payload.Dir}, payload.Ref)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if source.Hosted == nil {
		writeTodoError(w, http.StatusBadRequest, hostedLandingRefusal("only a hosted run's pull request has files removed through gavel"))
		return
	}
	backed, ok := provider.(land.Provider)
	if !ok {
		writeTodoError(w, http.StatusNotImplemented, land.ErrNotNative)
		return
	}
	plan, err := s.planHostedLanding(r.Context(), backed, source, todo, "")
	if err != nil {
		writeTodoError(w, todoLandStatus(err), err)
		return
	}
	if plan.Open == nil {
		writeTodoError(w, http.StatusBadRequest, hostedLandingRefusal(fmt.Sprintf("no pull request is open from %s, so there is none to remove files from: land the run first", plan.Branch)))
		return
	}
	head, err := s.workspaces.Sources.LeaveOut(r.Context(), source.Hosted.Repo, plan.Branch, plan.Start, plan.Tip, payload.Paths)
	if err != nil {
		writeTodoError(w, todoLandStatus(err), err)
		return
	}
	writeTodoJSON(w, http.StatusOK, map[string]string{"head": head})
}

// hostedLandingBase is the branch a landing's pull request goes to: the open PR's, else the one
// the user asks for, else the repository's .gavel.yaml PR base, else its default branch.
func hostedLandingBase(ctx context.Context, prs hostedPRs, source todoSource, open *model.CreatePRResult, asked string) (string, error) {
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
	base, err := prs.DefaultBranch(ctx)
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

// hostedBranchFiles are the files base..head changed in serve's repository at dir, as the land
// dialog lists them.
func hostedBranchFiles(ctx context.Context, dir, base, head string) ([]gavelgit.CommitFile, error) {
	changed, err := (&commonsgit.Bare{Dir: dir}).ChangedFiles(ctx, base, head)
	if err != nil {
		return nil, err
	}
	files := make([]gavelgit.CommitFile, 0, len(changed))
	for _, file := range changed {
		listed := gavelgit.CommitFile{Path: file.Path, Status: commitFileStatus(file.Status), Adds: file.Adds, Dels: file.Dels, Binary: file.Binary}
		if file.Status == commonsgit.FileRenamed {
			listed.PreviousPath = file.OldPath
		}
		files = append(files, listed)
	}
	return files, nil
}

// commitFileStatus names a change as gavel's commit file lists do.
func commitFileStatus(status commonsgit.FileStatus) string {
	switch status {
	case commonsgit.FileAdded:
		return "added"
	case commonsgit.FileDeleted:
		return "deleted"
	case commonsgit.FileRenamed:
		return "renamed"
	default:
		return "modified"
	}
}
