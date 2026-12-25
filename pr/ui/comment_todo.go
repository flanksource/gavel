package ui

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/agents"
	"github.com/flanksource/gavel/comments/postgres"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type commentTodoRequest struct {
	IDs    []string `json:"ids"`
	Title  string   `json:"title,omitempty"`
	TodoID string   `json:"todoId,omitempty"`
}

func (s *Server) handleCommentTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req commentTodoRequest
	if err := decodeTodoRequest(r, &req); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if len(req.IDs) == 0 || (strings.TrimSpace(req.Title) == "") == (req.TodoID == "") {
		writeTodoError(w, http.StatusBadRequest, errors.New("select comments and supply either a title or an existing todo"))
		return
	}
	id, err := s.sendCommentTodo(withEntityServer(r.Context(), s), req, requestOrigin(r))
	switch {
	case errors.Is(err, comments.ErrConflict):
		writeTodoError(w, http.StatusConflict, errors.New("a comment changed or was already sent; refresh the selection"))
	case errors.Is(err, comments.ErrForbidden), errors.Is(err, comments.ErrNotFound):
		writeTodoError(w, http.StatusNotFound, errors.New("comment unavailable"))
	case err != nil:
		writeTodoError(w, http.StatusBadRequest, err)
	default:
		writeTodoJSON(w, http.StatusOK, map[string]string{"todoId": id})
	}
}

func (s *Server) sendCommentTodo(ctx context.Context, req commentTodoRequest, origin string) (string, error) {
	scope := tenant.FromContext(ctx)
	if scope.OrgID != s.orgID() || (s.hosted && scope.UserID == nil) {
		return "", comments.ErrForbidden
	}
	service, err := OpenComments(ctx)
	if err != nil {
		return "", err
	}
	var threads []comments.Comment
	seen := map[string]bool{}
	for _, id := range req.IDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		c, err := service.Get(ctx, id)
		if err != nil {
			return "", err
		}
		if len(threads) > 0 {
			if c.Target.ScopeURI != threads[0].Target.ScopeURI {
				return "", errors.New("select comments from one project")
			}
			if c.TodoID != threads[0].TodoID {
				return "", comments.ErrConflict
			}
		}
		threads = append(threads, c)
	}
	if linked := threads[0].TodoID; linked != "" {
		if req.TodoID != "" && req.TodoID != linked {
			return "", comments.ErrConflict
		}
		return linked, nil
	}
	project, err := commentProject(ctx, threads[0].Target.ScopeURI)
	if err != nil {
		return "", err
	}
	provider, source, err := s.todoProviderContext(ctx, todoSource{Dir: project.Dir})
	if err != nil {
		return "", err
	}
	p, ok := provider.(*todoruntime.Provider)
	if !ok {
		return "", errors.New("sending comments requires native todos")
	}
	body, err := agents.TodoMarkdown(threads, origin)
	if err != nil {
		return "", err
	}
	principal, err := (CommentAccess{}).Principal(ctx)
	if err != nil {
		return "", err
	}
	// Bind both stores (including Captain's root session) to one transaction.
	// Each version check protects the snapshot above from edits and competing sends.
	id := req.TodoID
	err = p.Captain().Gorm().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		provider, err := todoruntime.Resolved(ctx, tx, todoruntime.WorkspaceOptions{RootPath: source.Dir, SandboxedRuns: s.hosted}, p.Workspace())
		if err != nil {
			return err
		}
		if id == "" {
			todo, err := provider.Create(ctx, todos.CreateRequest{Title: req.Title, Body: body})
			if err != nil {
				return err
			}
			id = todo.ID
		} else {
			issueID, err := uuid.Parse(id)
			if err != nil {
				return native.ErrInvalidInput
			}
			issue, err := provider.Repository().GetIssue(ctx, issueID)
			if err != nil {
				return err
			}
			if issue.ArchivedAt != nil || issue.WorkspaceID != p.Workspace().ID {
				return native.ErrNotFound
			}
			id = issue.ID.String()
			updated := body
			if issue.Body != "" {
				updated = issue.Body + "\n\n" + body
			}
			if _, err = provider.Repository().UpdateIssue(ctx, issue.ID, issue.Version, native.IssuePatch{Body: &updated, Actor: principal.Actor.ID}); err != nil {
				return err
			}
		}
		store, err := postgres.New(tx)
		if err != nil {
			return err
		}
		for _, thread := range threads {
			_, err := store.Mutate(ctx, principal.TenantID, thread.ID, thread.Version, func(c comments.Comment) (comments.Change, error) {
				c.TodoID = id
				c.Version++
				c.UpdatedAt = time.Now().UTC()
				return comments.Change{Comment: c, Event: comments.Event{CommentID: c.ID, Kind: "todo-linked", Actor: principal.Actor, At: c.UpdatedAt}}, nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}
