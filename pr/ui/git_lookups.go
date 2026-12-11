package ui

import (
	"errors"
	"net/http"
	"strings"

	"github.com/flanksource/clicky/schemaform"
	"github.com/flanksource/gavel/fixtures/kinds/lookup"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/projects"
)

// Git lookups answer `x-clicky-lookup` pickers (a prompt's worktree and
// branch fields) in clicky's lookup wire shape, scoped by `repo`: the main
// checkout of a registered project or one of its worktrees. Any other path is
// refused before git runs, so the lookup cannot probe arbitrary directories.
const (
	gitWorktreesLookupFilter = "path"
	gitBranchesLookupFilter  = "name"
)

func (s *Server) handleGitWorktreesLookup(w http.ResponseWriter, r *http.Request) {
	repo, err := projects.RegisteredCheckout(r.Context(), r.URL.Query().Get("repo"))
	if err != nil {
		respondLookupError(w, err)
		return
	}
	worktrees, err := gavelgit.ListWorktrees(repo)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	query := strings.ToLower(r.URL.Query().Get("__lookup_q"))
	var options []schemaform.Option
	for _, wt := range worktrees {
		if wt.Prunable || !strings.Contains(strings.ToLower(wt.Path+" "+wt.Branch), query) {
			continue
		}
		option := schemaform.Option{Value: wt.Path, Label: wt.Path, Description: worktreeDescription(wt)}
		if wt.Primary {
			option.Badges = []schemaform.Badge{{Label: "main checkout"}}
		}
		options = append(options, option)
	}
	respondJSON(w, http.StatusOK, lookup.Response(gitWorktreesLookupFilter, lookup.Result{LookupResult: schemaform.LookupResult{Options: options}, Label: "Worktree"}))
}

func (s *Server) handleGitBranchesLookup(w http.ResponseWriter, r *http.Request) {
	repo, err := projects.RegisteredCheckout(r.Context(), r.URL.Query().Get("repo"))
	if err != nil {
		respondLookupError(w, err)
		return
	}
	branches, err := gavelgit.ListBranches(repo)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	query := strings.ToLower(r.URL.Query().Get("__lookup_q"))
	var options []schemaform.Option
	for _, branch := range branches {
		if !strings.Contains(strings.ToLower(branch.Name), query) {
			continue
		}
		option := schemaform.Option{Value: branch.Name, Label: branch.Name}
		if branch.Worktree != "" {
			option.Description = "checked out in " + branch.Worktree
			option.Badges = []schemaform.Badge{{Label: "checked out"}}
		}
		options = append(options, option)
	}
	respondJSON(w, http.StatusOK, lookup.Response(gitBranchesLookupFilter, lookup.Result{LookupResult: schemaform.LookupResult{Options: options}, Label: "Branch"}))
}

func worktreeDescription(wt gavelgit.Worktree) string {
	if wt.Detached {
		return "detached at " + wt.Head
	}
	return wt.Branch
}

func respondLookupError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, projects.ErrUnregisteredCheckout) {
		status = http.StatusBadRequest
	}
	respondError(w, status, err.Error())
}
