package ui

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/branchmerge"
	prcreate "github.com/flanksource/gavel/pr/create"
)

// maxCherryPickCandidates caps the commits offered for cherry-picking.
const maxCherryPickCandidates = 500

type projectBranchCherryPickRequest struct {
	Branch string `json:"branch"`
	// Target is the branch the commits land on: an origin branch the PR is
	// opened against when Remote, else a local branch checked out in one of the
	// project's checkouts.
	Target  string   `json:"target"`
	Remote  bool     `json:"remote"`
	Commits []string `json:"commits"`
	Draft   bool     `json:"draft,omitempty"`
}

type projectBranchCherryPickResponse struct {
	TargetBranch string `json:"targetBranch"`
	Commits      int    `json:"commits"`
	LandedSHA    string `json:"landedSha,omitempty"`
	Number       int    `json:"number,omitempty"`
	URL          string `json:"url,omitempty"`
	TopicBranch  string `json:"topicBranch,omitempty"`
}

type projectBranchCherryPickCandidates struct {
	Target  string          `json:"target"`
	Remote  bool            `json:"remote"`
	Targets []string        `json:"targets"`
	Commits []projectCommit `json:"commits"`
}

// cherryPickTargetRef is the ref a cherry-pick target names: the
// remote-tracking origin branch, or the local branch.
func cherryPickTargetRef(target string, remote bool) string {
	if remote {
		return "refs/remotes/origin/" + target
	}
	return "refs/heads/" + target
}

// cherryPickTarget validates target, defaulting it to the PR base for an
// origin target and to the project's base branch for a local one.
func (ref projectBranchRef) cherryPickTarget(target string, remote bool) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" && remote {
		base, err := prcreate.ResolveBase(ref.dir, "")
		if err != nil {
			return "", err
		}
		target = strings.TrimPrefix(base, "origin/")
	} else if target == "" {
		target = ref.base
	}
	if err := gavelgit.ValidateBranchName(target); err != nil {
		return "", fmt.Errorf("%w: target: %w", branchmerge.ErrInvalidOptions, err)
	}
	if !remote && target == ref.branch {
		return "", fmt.Errorf("%w: cannot cherry-pick %s onto itself", branchmerge.ErrInvalidOptions, target)
	}
	if exec.Command("git", "-C", ref.dir, "rev-parse", "--verify", "--quiet", cherryPickTargetRef(target, remote)+"^{commit}").Run() != nil {
		name := target
		if remote {
			name = "origin/" + target
		}
		return "", fmt.Errorf("%w: branch %s does not exist", branchmerge.ErrInvalidOptions, name)
	}
	return target, nil
}

// cherryPickTargets lists the branches commits can be cherry-picked onto:
// origin's branches, or the local branches some checkout has checked out.
func (ref projectBranchRef) cherryPickTargets(remote bool) ([]string, error) {
	if remote {
		out, err := exec.Command("git", "-C", ref.dir, "for-each-ref", "--format=%(refname:lstrip=3)", "refs/remotes/origin/").Output()
		if err != nil {
			return nil, fmt.Errorf("list origin branches of %s: %w", ref.dir, err)
		}
		return slices.DeleteFunc(strings.Fields(string(out)), func(name string) bool { return name == "HEAD" }), nil
	}
	worktrees, err := gavelgit.ListWorktrees(ref.dir)
	if err != nil {
		return nil, err
	}
	targets := []string{ref.base}
	for _, wt := range worktrees {
		if wt.Branch != "" && wt.Branch != ref.branch && !slices.Contains(targets, wt.Branch) {
			targets = append(targets, wt.Branch)
		}
	}
	slices.Sort(targets[1:])
	return targets, nil
}

// handleProjectBranchCherryPickCandidates lists a branch's commits not on the
// cherry-pick target, newest first, with the targets it could be picked onto.
func (s *Server) handleProjectBranchCherryPickCandidates(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	remote, err := strconv.ParseBool(strings.TrimSpace(query.Get("remote")))
	if err != nil && query.Get("remote") != "" {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("remote must be true or false, got %q", query.Get("remote")))
		return
	}
	ref, ok := resolveProjectBranch(w, r, query.Get("branch"))
	if !ok {
		return
	}
	target, err := ref.cherryPickTarget(query.Get("target"), remote)
	if err != nil {
		respondBranchError(w, err)
		return
	}
	targets, err := ref.cherryPickTargets(remote)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	commits, err := gavelgit.CommitsInRange(ref.dir, gavelgit.CommitRangeOptions{Spec: cherryPickTargetRef(target, remote) + ".." + ref.head, Max: maxCherryPickCandidates})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]projectCommit, 0, len(commits))
	for _, commit := range commits {
		out = append(out, projectCommit{
			Hash: commit.Hash, Subject: commitHeader(commit), Body: strings.TrimSpace(commit.Body),
			AuthorName: commit.Author.Name, AuthorEmail: commit.Author.Email, AuthorDate: commit.Author.Date,
		})
	}
	respondJSON(w, http.StatusOK, projectBranchCherryPickCandidates{Target: target, Remote: remote, Targets: targets, Commits: out})
}

// handleProjectBranchCherryPick cherry-picks chosen commits of a branch onto a
// target: onto an origin branch through a pull request, or straight onto a
// local branch in the checkout that has it. The source branch is kept.
func (s *Server) handleProjectBranchCherryPick(w http.ResponseWriter, r *http.Request) {
	var request projectBranchCherryPickRequest
	if err := decodeStrict(r, &request); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	ref, ok := resolveProjectBranch(w, r, request.Branch)
	if !ok {
		return
	}
	response, err := s.cherryPickProjectBranch(r.Context(), ref, request)
	s.touchGit(ref.dir)
	if err != nil {
		respondBranchError(w, err)
		return
	}
	s.notify()
	respondJSON(w, http.StatusOK, response)
}

func (s *Server) cherryPickProjectBranch(ctx context.Context, ref projectBranchRef, request projectBranchCherryPickRequest) (projectBranchCherryPickResponse, error) {
	target, err := ref.cherryPickTarget(request.Target, request.Remote)
	if err != nil {
		return projectBranchCherryPickResponse{}, err
	}
	commits, err := ref.chosenCommits(cherryPickTargetRef(target, request.Remote), request.Commits)
	if err != nil {
		return projectBranchCherryPickResponse{}, err
	}
	if request.Remote {
		result, err := prcreate.Create(ctx, ref.dir, prcreate.Input{SHAs: commits, Base: "origin/" + target, Draft: request.Draft, Deps: s.projectPRDeps()})
		if err != nil {
			return projectBranchCherryPickResponse{}, err
		}
		return projectBranchCherryPickResponse{TargetBranch: target, Commits: len(commits), Number: result.PR.Number, URL: result.PR.URL, TopicBranch: result.TopicBranch}, nil
	}
	if request.Draft {
		return projectBranchCherryPickResponse{}, fmt.Errorf("%w: draft only applies to an origin target", branchmerge.ErrInvalidOptions)
	}
	target, checkout, err := ref.mergeTarget(target)
	if err != nil {
		return projectBranchCherryPickResponse{}, err
	}
	merged, err := branchmerge.Merge(branchmerge.Options{Repo: checkout, Branch: ref.branch, Base: target, Mode: branchmerge.Incremental, Commits: commits, Autostash: true})
	if err != nil {
		return projectBranchCherryPickResponse{}, err
	}
	return projectBranchCherryPickResponse{TargetBranch: merged.TargetBranch, Commits: merged.Commits, LandedSHA: merged.LandedSHA}, nil
}

// chosenCommits resolves the chosen commits against the branch's commits not
// on targetRef, refusing any outside them, and returns them oldest first so
// they apply in history order whatever order they were chosen in.
func (ref projectBranchRef) chosenCommits(targetRef string, chosen []string) ([]string, error) {
	if len(chosen) == 0 {
		return nil, fmt.Errorf("%w: choose at least one commit to cherry-pick", branchmerge.ErrInvalidOptions)
	}
	available, err := branchmerge.RangeCommits(ref.dir, targetRef, ref.head)
	if err != nil {
		return nil, err
	}
	picked := map[string]bool{}
	for _, sha := range chosen {
		sha = strings.TrimSpace(sha)
		if !slices.Contains(available, sha) {
			return nil, fmt.Errorf("%w: commit %q is not one of %s's commits missing from %s", branchmerge.ErrInvalidOptions, sha, ref.branch, targetRef)
		}
		picked[sha] = true
	}
	return slices.DeleteFunc(available, func(sha string) bool { return !picked[sha] }), nil
}
