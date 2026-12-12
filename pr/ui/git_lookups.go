package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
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
	repo, err := lookupRepo(r.Context(), r.URL.Query().Get("repo"))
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
	repo, err := lookupRepo(r.Context(), r.URL.Query().Get("repo"))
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

// errLookupRepo marks a repo the git lookups refuse to read.
var errLookupRepo = errors.New("git lookup repo")

// lookupRepo resolves repo to the registered project checkout that owns it:
// the checkout itself, or a worktree git lists for it. It returns the
// project's checkout, where every git command then runs.
func lookupRepo(ctx context.Context, repo string) (string, error) {
	if repo == "" || !filepath.IsAbs(repo) {
		return "", fmt.Errorf("%w: repo must be an absolute directory, got %q", errLookupRepo, repo)
	}
	want := canonicalDir(repo)
	project, err := projectForDir(ctx, repo)
	if errors.Is(err, projects.ErrNotFound) {
		return "", fmt.Errorf("%w: %s is not a registered project checkout or one of its worktrees", errLookupRepo, repo)
	}
	if err != nil {
		return "", err
	}
	checkout := project.ResolvedDir()
	if canonicalDir(checkout) == want {
		return checkout, nil
	}
	worktrees, err := gavelgit.ListWorktrees(checkout)
	if err != nil {
		return "", err
	}
	for _, wt := range worktrees {
		if canonicalDir(wt.Path) == want {
			return checkout, nil
		}
	}
	return "", fmt.Errorf("%w: %s is inside project %s but is neither its checkout nor one of its worktrees", errLookupRepo, repo, project.Name)
}

func respondLookupError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, errLookupRepo) {
		status = http.StatusBadRequest
	}
	respondError(w, status, err.Error())
}
