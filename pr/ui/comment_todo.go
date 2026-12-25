package ui

import (
	"context"
	"encoding/json"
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
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type commentTodoRequest struct {
	IDs           []string `json:"ids"`
	Title         string   `json:"title,omitempty"`
	TodoID        string   `json:"todoId,omitempty"`
	RequestID     string   `json:"requestId,omitempty"`
	ResendVersion int64    `json:"resendVersion,omitempty"`
}

func (s *Server) handleCommentTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req commentTodoRequest
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := decodeTodoRequest(r, &req); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if len(req.IDs) == 0 || (strings.TrimSpace(req.Title) == "") == (req.TodoID == "") {
		writeTodoError(w, http.StatusBadRequest, errors.New("select comments and supply either a title or an existing todo"))
		return
	}
	if len(req.IDs) > 100 || (req.ResendVersion != 0 && len(req.IDs) != 1) {
		writeTodoError(w, http.StatusBadRequest, errors.New("send up to 100 comments or resend one at a time"))
		return
	}
	versions := make(map[string]int64)
	id, err := s.sendCommentTodo(withEntityServer(r.Context(), s), req, requestOrigin(r), versions)
	switch {
	case errors.Is(err, comments.ErrConflict):
		writeTodoError(w, http.StatusConflict, errors.New("a comment changed or was already sent; refresh the selection"))
	case errors.Is(err, comments.ErrForbidden), errors.Is(err, comments.ErrNotFound):
		writeTodoError(w, http.StatusNotFound, errors.New("comment unavailable"))
	case err != nil:
		writeTodoError(w, http.StatusBadRequest, err)
	default:
		writeTodoJSON(w, http.StatusOK, map[string]any{"todoId": id, "versions": versions})
	}
}

func (s *Server) sendCommentTodo(ctx context.Context, req commentTodoRequest, origin string, versions map[string]int64) (string, error) {
	scope := tenant.FromContext(ctx)
	if scope.OrgID != s.orgID() || (s.hosted && scope.UserID == nil) {
		return "", comments.ErrForbidden
	}
	service, err := OpenComments(ctx)
	if err != nil {
		return "", err
	}
	view, err := s.commentReadView(ctx)
	if err != nil {
		return "", err
	}
	var destination uuid.UUID
	if req.TodoID != "" {
		destination, err = uuid.Parse(req.TodoID)
		if err != nil {
			return "", native.ErrInvalidInput
		}
		req.TodoID = destination.String()
	}
	var threads []comments.Comment
	var pr *types.PR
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
		c = view(CommentRow{Comment: c}).Comment
		run, err := agents.AgentRunOf(c)
		if err != nil {
			return "", err
		}
		if c.Phase != comments.Active || (run != nil && (run.State == "queued" || run.State == "sent")) {
			return "", errors.New("choose active comments without an ongoing agent delivery")
		}
		if len(threads) == 0 {
			pr, _ = types.PRFromURL(c.Target.URI)
		} else {
			if c.Target.URI != threads[0].Target.URI {
				pr = nil
			}
			if c.Target.ScopeURI != threads[0].Target.ScopeURI {
				return "", errors.New("select comments from one project")
			}
			if c.TodoID != threads[0].TodoID {
				return "", comments.ErrConflict
			}
		}
		versions[c.ID] = c.Version
		threads = append(threads, c)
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
		if linked := threads[0].TodoID; linked != "" {
			linkedID, err := uuid.Parse(linked)
			if err != nil {
				return comments.ErrConflict
			}
			issue, err := provider.Repository().GetIssue(ctx, linkedID)
			if errors.Is(err, native.ErrNotFound) {
				return comments.ErrConflict
			}
			if err != nil {
				return err
			}
			if req.ResendVersion != threads[0].Version {
				// Only the original sender can replay the same handoff. The event
				// carries an opaque request ID, never the private title or body.
				if issue.WorkspaceID != p.Workspace().ID || issue.ArchivedAt != nil ||
					(id != "" && id != linked) || (id == "" && issue.Title != strings.TrimSpace(req.Title)) ||
					(issue.Status != native.StatusOpen && issue.Status != native.StatusDraft) {
					return comments.ErrConflict
				}
				var matches int64
				if err := tx.Raw(`SELECT count(*) FROM (
					SELECT DISTINCT ON (comment_id) payload FROM comment_events
					WHERE tenant_id = ? AND comment_id IN ?
					ORDER BY comment_id, sequence DESC
				) latest WHERE payload->>'kind' = 'todo-linked' AND payload->'actor'->>'kind' = ?
					AND payload->'actor'->>'id' = ? AND payload->>'data' = ?`,
					principal.TenantID, req.IDs, principal.Actor.Kind, principal.Actor.ID, req.RequestID).Scan(&matches).Error; err != nil {
					return err
				}
				if matches != int64(len(threads)) {
					return comments.ErrConflict
				}
				id = linked
				return nil
			}
		}
		if id == "" {
			body, err := agents.TodoMarkdown(threads, origin, "")
			if err != nil {
				return err
			}
			todo, err := provider.Create(ctx, todos.CreateRequest{Title: req.Title, Body: body, PR: pr})
			if err != nil {
				return err
			}
			id = todo.ID
		} else {
			issue, err := provider.Repository().GetIssue(ctx, destination)
			if err != nil {
				return err
			}
			if issue.ArchivedAt != nil || issue.WorkspaceID != p.Workspace().ID {
				return native.ErrNotFound
			}
			if issue.Status != native.StatusOpen && issue.Status != native.StatusDraft {
				return errors.New("choose an unfinished todo or reopen the destination first")
			}
			updated, err := agents.TodoMarkdown(threads, origin, issue.Body)
			if err != nil {
				return err
			}
			if _, err = provider.Repository().UpdateIssue(ctx, issue.ID, issue.Version, native.IssuePatch{Body: &updated, Actor: principal.Actor.ID}); err != nil {
				return err
			}
		}
		store, err := postgres.New(tx)
		if err != nil {
			return err
		}
		data, err := json.Marshal(req.RequestID)
		if err != nil {
			return err
		}
		for _, thread := range threads {
			_, err := store.Mutate(ctx, principal.TenantID, thread.ID, thread.Version, func(c comments.Comment) (comments.Change, error) {
				c.TodoID = id
				c.Version++
				return comments.Change{Comment: c, Event: comments.Event{CommentID: c.ID, Kind: "todo-linked", Actor: principal.Actor, At: time.Now().UTC(), Data: data}}, nil
			})
			if err != nil {
				return err
			}
			versions[thread.ID]++
			// Linking isn't a new message. Advance only readers who were caught up.
			if err := tx.Exec(`UPDATE comment_reads SET version = version + 1 WHERE tenant_id = ? AND comment_id = ? AND version = ?`, principal.TenantID, thread.ID, thread.Version).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}
