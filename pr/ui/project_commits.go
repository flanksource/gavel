package ui

import (
	"fmt"
	"net/http"
	"os/exec"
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
	// Refs decorate the commit as `git log --decorate` does.
	Refs []projectCommitRef `json:"refs,omitempty"`
}

type projectCommitRefKind string

const (
	refKindHead   projectCommitRefKind = "head"
	refKindBranch projectCommitRefKind = "branch"
	refKindRemote projectCommitRefKind = "remote"
	refKindTag    projectCommitRefKind = "tag"
	refKindOther  projectCommitRefKind = "other"
)

// projectCommitRef is one ref pointing at a commit: a detached HEAD, a local
// branch (Current when HEAD is on it), a remote-tracking branch or a tag.
type projectCommitRef struct {
	Name    string               `json:"name"`
	Kind    projectCommitRefKind `json:"kind"`
	Current bool                 `json:"current,omitempty"`
}

// parseDecorations reads one `%D` line of `git log --decorate=full`, e.g.
// "HEAD -> refs/heads/main, tag: refs/tags/v1, refs/remotes/origin/main".
func parseDecorations(line string) []projectCommitRef {
	var refs []projectCommitRef
	for _, item := range strings.Split(line, ", ") {
		item = strings.TrimSpace(item)
		current := false
		if branch, ok := strings.CutPrefix(item, "HEAD -> "); ok {
			item, current = branch, true
		}
		item = strings.TrimPrefix(item, "tag: ")
		switch {
		case item == "":
			continue
		case item == "HEAD":
			refs = append(refs, projectCommitRef{Name: "HEAD", Kind: refKindHead})
		case strings.HasPrefix(item, "refs/heads/"):
			refs = append(refs, projectCommitRef{Name: strings.TrimPrefix(item, "refs/heads/"), Kind: refKindBranch, Current: current})
		case strings.HasPrefix(item, "refs/remotes/"):
			refs = append(refs, projectCommitRef{Name: strings.TrimPrefix(item, "refs/remotes/"), Kind: refKindRemote})
		case strings.HasPrefix(item, "refs/tags/"):
			refs = append(refs, projectCommitRef{Name: strings.TrimPrefix(item, "refs/tags/"), Kind: refKindTag})
		default:
			refs = append(refs, projectCommitRef{Name: strings.TrimPrefix(item, "refs/"), Kind: refKindOther})
		}
	}
	return refs
}

func commitDecorations(dir string, opts gavelgit.CommitRangeOptions) (map[string][]projectCommitRef, error) {
	cmd := exec.Command("git", "log", "--decorate=full", "--format=%H%x1f%D", fmt.Sprintf("--max-count=%d", opts.Max), "--end-of-options", opts.Spec, "--")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log --decorate in %s: %w", dir, err)
	}
	refs := map[string][]projectCommitRef{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		hash, decorations, _ := strings.Cut(line, "\x1f")
		if parsed := parseDecorations(decorations); len(parsed) > 0 {
			refs[hash] = parsed
		}
	}
	return refs, nil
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

func (s *Server) projectCommitSource(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	query := r.URL.Query()
	if query.Has("branch") {
		if query.Has("worktree") {
			respondError(w, http.StatusBadRequest, "choose either branch or worktree")
			return "", "", false
		}
		ref, ok := resolveProjectBranch(w, r, query.Get("branch"))
		if !ok {
			return "", "", false
		}
		return ref.dir, "refs/heads/" + ref.base + ".." + ref.head, true
	}
	project, err := getProject(r.Context(), r.PathValue("name"))
	if err != nil {
		respondError(w, statusForProjectErr(err), err.Error())
		return "", "", false
	}
	dir, ok := s.requestWorkDir(w, r, project)
	return dir, "HEAD", ok
}

func (s *Server) handleProjectCommits(w http.ResponseWriter, r *http.Request) {
	limit, err := projectCommitLimit(r.URL.Query().Get("limit"))
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	workDir, spec, ok := s.projectCommitSource(w, r)
	if !ok {
		return
	}
	opts := gavelgit.CommitRangeOptions{Spec: spec, Max: limit}
	commits, err := gavelgit.CommitsInRange(workDir, opts)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	refs, err := commitDecorations(workDir, opts)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]projectCommit, 0, len(commits))
	for _, commit := range commits {
		out = append(out, projectCommit{
			Hash: commit.Hash, Subject: commitHeader(commit), Body: strings.TrimSpace(commit.Body),
			AuthorName: commit.Author.Name, AuthorEmail: commit.Author.Email, AuthorDate: commit.Author.Date,
			Refs: refs[commit.Hash],
		})
	}
	respondJSON(w, http.StatusOK, out)
}
