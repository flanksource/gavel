package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

const (
	maxCommentsPerTodoSend = 100
	maxCommentTodoRequest  = 64 * 1024 // bytes
	todoLinkedEvent        = "todo-linked"
)

// commentTodoRequest sends comment threads to a new todo (Title) or an
// existing one (TodoID). RequestID identifies retries of the same send, and
// ResendVersion is the thread version a deliberate second send was made from.
type commentTodoRequest struct {
	IDs           []string `json:"ids"`
	Title         string   `json:"title,omitempty"`
	TodoID        string   `json:"todoId,omitempty"`
	RequestID     string   `json:"requestId,omitempty"`
	ResendVersion int64    `json:"resendVersion,omitempty"`
}

func (r commentTodoRequest) validate() error {
	newTodo := strings.TrimSpace(r.Title) != ""
	existingTodo := r.TodoID != ""
	if len(r.IDs) == 0 || newTodo == existingTodo {
		return errors.New("select comments and supply either a title or an existing todo")
	}
	if len(r.IDs) > maxCommentsPerTodoSend || (r.ResendVersion != 0 && len(r.IDs) != 1) {
		return fmt.Errorf("send up to %d comments or resend one at a time", maxCommentsPerTodoSend)
	}
	return nil
}

// commentTodoResult names the todo and each sent thread's version afterwards.
type commentTodoResult struct {
	TodoID   string           `json:"todoId"`
	Versions map[string]int64 `json:"versions"`
}

func (s *Server) handleCommentTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	r.Body = http.MaxBytesReader(w, r.Body, maxCommentTodoRequest)
	var req commentTodoRequest
	if err := decodeTodoRequest(r, &req); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if err := req.validate(); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	result, err := s.sendCommentTodo(withEntityServer(r.Context(), s), req, requestOrigin(r))
	switch {
	case errors.Is(err, comments.ErrConflict):
		writeTodoError(w, http.StatusConflict, errors.New("a comment changed or was already sent; refresh the selection"))
	case errors.Is(err, comments.ErrForbidden), errors.Is(err, comments.ErrNotFound):
		writeTodoError(w, http.StatusNotFound, errors.New("comment unavailable"))
	case err != nil:
		writeTodoError(w, http.StatusBadRequest, err)
	default:
		writeTodoJSON(w, http.StatusOK, result)
	}
}

// sendCommentTodo writes the todo and every thread's link in one transaction.
func (s *Server) sendCommentTodo(ctx context.Context, req commentTodoRequest, origin string) (commentTodoResult, error) {
	var result commentTodoResult
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return result, err
	}
	if scope.OrgID != s.orgID() || (s.hosted && scope.UserID == nil) {
		return result, comments.ErrForbidden
	}
	threads, err := s.commentsToSend(ctx, req.IDs)
	if err != nil {
		return result, err
	}
	project, err := commentProject(ctx, threads[0].Target.ScopeURI)
	if err != nil {
		return result, err
	}
	provider, source, err := s.todoProviderContext(ctx, todoSource{Dir: project.Dir})
	if err != nil {
		return result, err
	}
	p, ok := provider.(*todoruntime.Provider)
	if !ok {
		return result, errors.New("sending comments requires native todos")
	}
	principal, err := (CommentAccess{}).Principal(ctx)
	if err != nil {
		return result, err
	}

	err = p.Captain().Gorm().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Rebind the provider, including Captain's root session, to tx.
		options := todoruntime.WorkspaceOptions{RootPath: source.Dir, SandboxedRuns: s.hosted}
		provider, err := todoruntime.Resolved(ctx, tx, options, p.Workspace())
		if err != nil {
			return err
		}
		send := commentTodoSend{
			req: req, origin: origin, threads: threads, principal: principal,
			tx: tx, todos: provider, workspace: p.Workspace().ID,
		}
		result, err = send.run(ctx)
		return err
	})
	return result, err
}

// commentsToSend reads the selected threads once each, and checks that they
// can be sent together.
func (s *Server) commentsToSend(ctx context.Context, ids []string) ([]comments.Comment, error) {
	service, err := OpenComments(ctx)
	if err != nil {
		return nil, err
	}
	view, err := s.commentReadView(ctx)
	if err != nil {
		return nil, err
	}
	var threads []comments.Comment
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		c, err := service.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		c = view(CommentRow{Comment: c}).Comment
		run, err := agents.AgentRunOf(c)
		if err != nil {
			return nil, err
		}
		delivering := run != nil && (run.State == "queued" || run.State == "sent")
		if c.Phase != comments.Active || delivering {
			return nil, errors.New("choose active comments without an ongoing agent delivery")
		}
		threads = append(threads, c)
	}
	for _, c := range threads[1:] {
		if c.Target.ScopeURI != threads[0].Target.ScopeURI {
			return nil, errors.New("select comments from one project")
		}
		if c.TodoID != threads[0].TodoID {
			return nil, comments.ErrConflict
		}
	}
	return threads, nil
}

// commentTodoSend is one send, bound to its transaction.
type commentTodoSend struct {
	req       commentTodoRequest
	origin    string
	threads   []comments.Comment
	principal comments.Principal
	tx        *gorm.DB
	todos     *todoruntime.Provider
	workspace uuid.UUID
}

func (s commentTodoSend) run(ctx context.Context) (commentTodoResult, error) {
	if s.threads[0].TodoID != "" {
		linked, err := s.linkedTodo(ctx)
		if err != nil {
			return commentTodoResult{}, err
		}
		if s.req.ResendVersion != s.threads[0].Version {
			return s.replay(ctx, linked)
		}
	}

	write := s.appendToTodo
	if s.req.TodoID == "" {
		write = s.createTodo
	}
	todo, err := write(ctx)
	if err != nil {
		return commentTodoResult{}, err
	}
	versions, err := s.linkThreads(ctx, todo)
	return commentTodoResult{TodoID: todo.String(), Versions: versions}, err
}

// linkedTodo is the todo the threads were already sent to. One the caller
// can't see is a conflict, so nobody moves a thread off another's private todo.
func (s commentTodoSend) linkedTodo(ctx context.Context) (*native.Issue, error) {
	id, err := uuid.Parse(s.threads[0].TodoID)
	if err != nil {
		return nil, err
	}
	issue, err := s.todos.Repository().GetIssue(ctx, id)
	if errors.Is(err, native.ErrNotFound) {
		return nil, comments.ErrConflict
	}
	return issue, err
}

// replay returns the result of a send that already committed, for a retry of
// the same request by the same person. Anything else is a conflict.
func (s commentTodoSend) replay(ctx context.Context, linked *native.Issue) (commentTodoResult, error) {
	result := commentTodoResult{TodoID: linked.ID.String(), Versions: map[string]int64{}}
	sameTodo := strings.EqualFold(s.req.TodoID, result.TodoID)
	if s.req.TodoID == "" {
		sameTodo = linked.Title == strings.TrimSpace(s.req.Title)
	}
	if !sameTodo || linked.WorkspaceID != s.workspace || linked.ArchivedAt != nil || !unfinished(linked) {
		return commentTodoResult{}, comments.ErrConflict
	}

	ids := make([]string, len(s.threads))
	for i, thread := range s.threads {
		ids[i] = thread.ID
		result.Versions[thread.ID] = thread.Version
	}
	// The latest event of every thread must be this request's link.
	var matches int
	err := s.tx.WithContext(ctx).Raw(`
		SELECT count(*) FROM (
			SELECT DISTINCT ON (comment_id) payload
			FROM comment_events
			WHERE tenant_id = ? AND comment_id IN ?
			ORDER BY comment_id, sequence DESC
		) latest
		WHERE payload->>'kind' = ?
			AND payload->'actor'->>'kind' = ?
			AND payload->'actor'->>'id' = ?
			AND payload->>'data' = ?`,
		s.principal.TenantID, ids,
		todoLinkedEvent, s.principal.Actor.Kind, s.principal.Actor.ID, s.req.RequestID,
	).Scan(&matches).Error
	if err != nil {
		return commentTodoResult{}, err
	}
	if matches != len(s.threads) {
		return commentTodoResult{}, comments.ErrConflict
	}
	return result, nil
}

func (s commentTodoSend) createTodo(ctx context.Context) (uuid.UUID, error) {
	body, err := agents.TodoMarkdown(s.threads, s.origin, "")
	if err != nil {
		return uuid.Nil, err
	}
	todo, err := s.todos.Create(ctx, todos.CreateRequest{Title: s.req.Title, Body: body, PR: sharedPR(s.threads)})
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(todo.ID)
}

func (s commentTodoSend) appendToTodo(ctx context.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(s.req.TodoID)
	if err != nil {
		return uuid.Nil, native.ErrInvalidInput
	}
	issue, err := s.todos.Repository().GetIssue(ctx, id)
	if err != nil {
		return uuid.Nil, err
	}
	if issue.ArchivedAt != nil || issue.WorkspaceID != s.workspace {
		return uuid.Nil, native.ErrNotFound
	}
	if !unfinished(issue) {
		return uuid.Nil, errors.New("choose an unfinished todo or reopen the destination first")
	}
	body, err := agents.TodoMarkdown(s.threads, s.origin, issue.Body)
	if err != nil {
		return uuid.Nil, err
	}
	patch := native.IssuePatch{Body: &body, Actor: s.principal.Actor.ID}
	_, err = s.todos.Repository().UpdateIssue(ctx, issue.ID, issue.Version, patch)
	return issue.ID, err
}

// linkThreads links every thread to todo and returns their new versions. A
// thread that changed since it was read is a conflict, which undoes the send.
func (s commentTodoSend) linkThreads(ctx context.Context, todo uuid.UUID) (map[string]int64, error) {
	store, err := postgres.New(s.tx)
	if err != nil {
		return nil, err
	}
	requestID, err := json.Marshal(s.req.RequestID)
	if err != nil {
		return nil, err
	}
	linkEvent := func(c comments.Comment) (comments.Change, error) {
		c.Version++
		return comments.Change{Comment: c, Event: comments.Event{
			CommentID: c.ID,
			Kind:      todoLinkedEvent,
			Actor:     s.principal.Actor,
			At:        time.Now().UTC(),
			Data:      requestID,
		}}, nil
	}
	versions := make(map[string]int64, len(s.threads))
	for _, thread := range s.threads {
		updated, err := store.Mutate(ctx, s.principal.TenantID, thread.ID, thread.Version, linkEvent)
		if err != nil {
			return nil, err
		}
		if err := store.LinkTodo(ctx, s.principal.TenantID, thread.ID, todo); err != nil {
			return nil, err
		}
		// Linking isn't a new message: keep readers who were caught up that way.
		err = s.tx.WithContext(ctx).Exec(`
			UPDATE comment_reads SET version = ?
			WHERE tenant_id = ? AND comment_id = ? AND version = ?`,
			updated.Version, s.principal.TenantID, thread.ID, thread.Version).Error
		if err != nil {
			return nil, err
		}
		versions[thread.ID] = updated.Version
	}
	return versions, nil
}

func unfinished(issue *native.Issue) bool {
	return issue.Status == native.StatusOpen || issue.Status == native.StatusDraft
}

// sharedPR is the pull request every thread is on, or nil.
func sharedPR(threads []comments.Comment) *types.PR {
	for _, c := range threads[1:] {
		if c.Target.URI != threads[0].Target.URI {
			return nil
		}
	}
	pr, err := types.PRFromURL(threads[0].Target.URI)
	if err != nil {
		return nil
	}
	return pr
}
