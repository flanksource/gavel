package ui

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/models"
)

const (
	defaultProjectCommitLimit = 50
	maxProjectCommitLimit     = 500
)

// projectCommit is one commit of a checkout's history.
type projectCommit struct {
	Hash        string    `json:"hash"`
	Subject     string    `json:"subject"`
	Body        string    `json:"body,omitempty"`
	AuthorName  string    `json:"authorName"`
	AuthorEmail string    `json:"authorEmail"`
	AuthorDate  time.Time `json:"authorDate"`
}

// commitHeader is the commit's first line as written: the parser splits a
// conventional `type(scope): subject #ref` into fields, rejoined here.
func commitHeader(commit models.Commit) string {
	header := commit.Subject
	if commit.CommitType != models.CommitTypeUnknown || commit.Scope != models.ScopeTypeUnknown {
		prefix := string(commit.CommitType)
		if commit.Scope != models.ScopeTypeUnknown {
			prefix += "(" + string(commit.Scope) + ")"
		}
		header = prefix + ": " + header
	}
	if commit.Reference != "" {
		header += " #" + commit.Reference
	}
	return header
}

// projectCommitLimit reads ?limit=, defaulting to 50 and capped at 500.
func projectCommitLimit(raw string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultProjectCommitLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 || limit > maxProjectCommitLimit {
		return 0, fmt.Errorf("limit must be a whole number from 1 to %d, got %q", maxProjectCommitLimit, raw)
	}
	return limit, nil
}

// handleProjectCommits lists the newest commits of HEAD in the main checkout,
// or in the linked worktree ?worktree= names, newest first.
func (s *Server) handleProjectCommits(w http.ResponseWriter, r *http.Request) {
	project, err := getProject(r.Context(), r.PathValue("name"))
	if err != nil {
		respondError(w, statusForProjectErr(err), err.Error())
		return
	}
	limit, err := projectCommitLimit(r.URL.Query().Get("limit"))
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	workDir, ok := s.requestWorkDir(w, r, project)
	if !ok {
		return
	}
	commits, err := gavelgit.CommitsInRange(workDir, gavelgit.CommitRangeOptions{Spec: "HEAD", Max: limit})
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
	respondJSON(w, http.StatusOK, out)
}
