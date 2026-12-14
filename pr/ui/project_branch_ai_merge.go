package ui

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/xdg"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/workspace"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/git/branchmerge"
)

type prepareBranchAIMergeRequest struct {
	Branch string `json:"branch"`
	Target string `json:"target"`
	Source string `json:"source"`
}

type preparedBranchAIMerge struct {
	Repo       string `json:"repo"`
	Worktree   string `json:"worktree"`
	Executable string `json:"executable"`
}

func (s *Server) handlePrepareBranchAIMerge(w http.ResponseWriter, r *http.Request) {
	var request prepareBranchAIMergeRequest
	if err := decodeStrict(r, &request); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.Source != "existing" && request.Source != "new" {
		respondError(w, http.StatusBadRequest, "source must be existing or new")
		return
	}
	if err := gavelgit.ValidateBranchName(request.Target); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("target: %v", err))
		return
	}
	ref, ok := resolveProjectBranch(w, r, request.Branch)
	if !ok {
		return
	}
	if request.Target == ref.branch {
		respondError(w, http.StatusBadRequest, "cannot merge a branch into itself")
		return
	}
	_, repo, err := ref.mergeTarget(request.Target)
	if err != nil {
		respondBranchError(w, err)
		return
	}
	executable, err := os.Executable()
	if err != nil {
		respondBranchError(w, err)
		return
	}
	worktree, err := ref.prepareAIMergeWorktree(r.Context(), request.Source)
	s.touchGit(ref.dir)
	if err != nil {
		respondBranchError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, preparedBranchAIMerge{Repo: repo, Worktree: worktree, Executable: executable})
}

func (ref projectBranchRef) prepareAIMergeWorktree(ctx context.Context, source string) (string, error) {
	wt, err := ref.branchWorktree()
	if err != nil {
		return "", err
	}
	if source == "existing" {
		if wt.Path == "" || wt.Primary || wt.Prunable {
			return "", fmt.Errorf("%w: %s has no usable linked worktree", branchmerge.ErrCheckoutNotReady, ref.branch)
		}
		if err := refuseDirtyWorktree(ctx, wt); err != nil {
			return "", err
		}
		return wt.Path, nil
	}
	if wt.Path != "" {
		return "", fmt.Errorf("%w: %s is already checked out at %s", branchmerge.ErrCheckoutNotReady, ref.branch, wt.Path)
	}
	cache, err := xdg.CacheDir()
	if err != nil {
		return "", fmt.Errorf("resolve the worktree cache directory: %w", err)
	}
	// The landing command removes this checkout on success. Keeping it on
	// failure leaves any rebase or edits available for recovery.
	ws, err := workspace.Prepare(dbcontext.NewContext(ctx), workspace.Options{
		Source: ref.dir, Kind: workspace.KindClean, BaseDir: filepath.Join(cache, "gavel", "branch-merge"),
		Branch: ref.branch, Existing: true,
	})
	if err != nil {
		return "", fmt.Errorf("check out %s in a new worktree: %w", ref.branch, err)
	}
	return ws.Dir, nil
}
