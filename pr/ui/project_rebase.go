package ui

import (
	"net/http"
	"os"

	"github.com/flanksource/gavel/git/branchrebase"
)

type projectRebaseRequest struct {
	Worktree     string `json:"worktree"`
	Branch       string `json:"branch"`
	Target       string `json:"target"`
	ExpectedHead string `json:"expectedHead"`
	Operation    string `json:"operation"`
	// Strategy, RebaseMerges and NoFastForward shape a new operation; see
	// branchrebase.Options.
	Strategy      branchrebase.Strategy `json:"strategy,omitempty"`
	RebaseMerges  bool                  `json:"rebaseMerges,omitempty"`
	NoFastForward bool                  `json:"noFastForward,omitempty"`
}

func (s *Server) rebaseWorktree(w http.ResponseWriter, r *http.Request, path string) (string, bool) {
	project, err := s.visibleProject(r.Context(), r.PathValue("name"))
	if err != nil {
		respondError(w, statusForProjectErr(err), err.Error())
		return "", false
	}
	dir, err := projectWorkDir(s.requestContext(r), project, path)
	if err != nil {
		respondError(w, workDirErrorStatus(err), err.Error())
		return "", false
	}
	return dir, true
}

func (s *Server) handleProjectRebaseContext(w http.ResponseWriter, r *http.Request) {
	dir, ok := s.rebaseWorktree(w, r, r.URL.Query().Get("worktree"))
	if !ok {
		return
	}
	result, err := branchrebase.Inspect(r.Context(), dir)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	executable, err := os.Executable()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, struct {
		branchrebase.Context
		Executable string `json:"executable"`
	}{Context: result, Executable: executable})
}

func (s *Server) handleProjectRebase(w http.ResponseWriter, r *http.Request) {
	s.projectRebaseAction(w, r, "start")
}

func (s *Server) handleProjectRebaseAbort(w http.ResponseWriter, r *http.Request) {
	s.projectRebaseAction(w, r, "abort")
}

func (s *Server) handleProjectRebaseContinue(w http.ResponseWriter, r *http.Request) {
	s.projectRebaseAction(w, r, "continue")
}

// handleProjectRebaseConflict returns one conflicted path of a paused
// operation: the working file with its markers beside the base and both sides.
func (s *Server) handleProjectRebaseConflict(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	dir, ok := s.rebaseWorktree(w, r, query.Get("worktree"))
	if !ok {
		return
	}
	file, err := branchrebase.ReadConflict(r.Context(), branchrebase.ConflictRequest{Worktree: dir, Operation: query.Get("operation"), Path: query.Get("path")})
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, file)
}

// handleProjectRebaseResolve saves the edited resolution of one conflicted
// path (or deletes it) and stages it.
func (s *Server) handleProjectRebaseResolve(w http.ResponseWriter, r *http.Request) {
	var request branchrebase.ResolveRequest
	if err := decodeStrict(r, &request); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	dir, ok := s.rebaseWorktree(w, r, request.Worktree)
	if !ok {
		return
	}
	request.Worktree = dir
	op, err := branchrebase.Resolve(r.Context(), request)
	s.touchGit(dir)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, op)
}

func (s *Server) projectRebaseAction(w http.ResponseWriter, r *http.Request, action string) {
	var request projectRebaseRequest
	if err := decodeStrict(r, &request); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	dir, ok := s.rebaseWorktree(w, r, request.Worktree)
	if !ok {
		return
	}
	result, err := branchrebase.Run(r.Context(), branchrebase.Options{
		Action: action, Worktree: dir, Branch: request.Branch, Target: request.Target, ExpectedHead: request.ExpectedHead, Operation: request.Operation,
		Strategy: request.Strategy, RebaseMerges: request.RebaseMerges, NoFastForward: request.NoFastForward,
	})
	s.touchGit(dir)
	if err != nil {
		respondJSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "operation": result})
		return
	}
	respondJSON(w, http.StatusOK, result)
}
