package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/gavel/prwatch"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/types"
)

type todoPRVerificationPayload struct {
	Conflicts  bool     `json:"conflicts,omitempty"`
	PRNumber   int      `json:"prNumber,omitempty"`
	Repo       string   `json:"repo,omitempty"`
	CommentIDs []int64  `json:"commentIds,omitempty"`
	Actions    []string `json:"actions,omitempty"`
}

type TodoCreatePayload struct {
	Dir      string         `json:"dir,omitempty"`
	Title    string         `json:"title" jsonschema:"required,minLength=1"`
	Body     string         `json:"body,omitempty"`
	Priority types.Priority `json:"priority,omitempty"`
	Status   types.Status   `json:"status,omitempty"`
	PR       *types.PR      `json:"pr,omitempty"`
	// Visibility is private (the default: only the creator sees it) or public
	// (the whole organization sees it). Local mode shows every todo.
	Visibility string `json:"visibility,omitempty"`
	// Criteria, when set, are folded into the body as a "## Acceptance Criteria"
	// checklist on create — used by the dashboard's "create todo from PR" flow to
	// seed a todo with the PR's failing tests and lint violations as criteria.
	Criteria []types.AcceptanceCriterion `json:"criteria,omitempty"`
	// PRVerification generates a pull_request fixture for the selected signals.
	PRVerification *todoPRVerificationPayload `json:"prVerification,omitempty"`
	// Labels tags the new todo. Presentation for each label is resolved from the
	// label definitions, not stored here.
	Labels []string `json:"labels,omitempty"`
	// Parent is the ref of the top-level todo the new one is a child of. It is
	// the only lineage a request carries: the server's own environment describes
	// whoever started `gavel serve`, never the caller, so no origin is derived.
	Parent string `json:"parent,omitempty"`
}

type todoNewPayload struct {
	TodoCreatePayload
	AutoSave *bool     `json:"autoSave,omitempty"`
	Step     string    `json:"step,omitempty" jsonschema_description:"Lifecycle step to start on the saved TODO; must be one GET /api/todos/new/steps lists for its status. Omitted starts nothing"`
	Spec     *api.Spec `json:"spec,omitempty"`
	Presets  []string  `json:"presets,omitempty"`
}

type todoAttachmentSummary struct {
	Field       string `json:"field,omitempty"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType,omitempty"`
	Size        int64  `json:"size"`
	ID          string `json:"id,omitempty"`
	URL         string `json:"url,omitempty"`
	IsImage     bool   `json:"isImage,omitempty"`
}

type todoNewResponse struct {
	Todo        todoSummary             `json:"todo"`
	AutoSave    bool                    `json:"autoSave"`
	Attachments []todoAttachmentSummary `json:"attachments,omitempty"`
	Run         *todoNewRunResponse     `json:"run,omitempty"`
}

// todoTransferPayload moves the todo at Ref from one native workspace to another.
type todoTransferPayload struct {
	Ref     string `json:"ref"`
	FromDir string `json:"fromDir,omitempty"`
	ToDir   string `json:"toDir"`
}

type todoTransferResponse struct {
	Dir  string      `json:"dir"`
	Todo todoSummary `json:"todo"`
}

func (s *Server) handleTodoCreate(w http.ResponseWriter, r *http.Request) {
	var payload TodoCreatePayload
	if err := decodeTodoRequest(r, &payload); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if payload.Status != "" {
		if err := types.ValidateAssignableStatus(payload.Status); err != nil {
			writeTodoError(w, http.StatusBadRequest, err)
			return
		}
	}
	if payload.Priority != "" {
		if err := types.ValidatePriority(payload.Priority); err != nil {
			writeTodoError(w, http.StatusBadRequest, err)
			return
		}
	}
	source := todoSourceFromRequest(r)
	if payload.Dir != "" {
		source.Dir = payload.Dir
	}
	provider, source, err := s.todoProviderContext(r.Context(), source)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if err := payload.PR.Validate(); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	body, err := bodyWithCreateSections(payload)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	todo, err := provider.Create(r.Context(), todos.CreateRequest{
		Title:    payload.Title,
		Body:     body,
		Priority: payload.Priority, Status: payload.Status,
		Labels: payload.Labels, Parent: payload.Parent, PR: payload.PR,
		Visibility: payload.Visibility,
	})
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	sum, err := todoDetail(r.Context(), provider, source.Dir, todo)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sum) //nolint:errcheck
}

// bodyWithCriteria folds an "## Acceptance Criteria" checklist into the todo body
// when criteria are supplied (e.g. a todo created from a PR's failing tests and
// lint violations), so they round-trip through the provider's parse as the todo's
// acceptance criteria. An empty list leaves the body untouched.
func bodyWithCriteria(body string, criteria []types.AcceptanceCriterion) string {
	if len(criteria) == 0 {
		return body
	}
	return todos.UpsertCriteriaSection(body, criteria)
}

func bodyWithCreateSections(payload TodoCreatePayload) (string, error) {
	body := bodyWithCriteria(payload.Body, payload.Criteria)
	verification := payload.PRVerification
	if verification == nil {
		return body, nil
	}
	var url string
	if payload.PR != nil {
		url = payload.PR.URL
	}
	return prwatch.UpsertPRStatusVerification(body, prwatch.PRStatusVerification{
		URL:        url,
		Conflicts:  verification.Conflicts,
		PRNumber:   verification.PRNumber,
		Repo:       verification.Repo,
		CommentIDs: verification.CommentIDs,
		Actions:    verification.Actions,
	})
}

func (s *Server) handleTodoNew(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	payload, err := s.parseTodoNewPayload(r)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	autoSave := false
	if payload.AutoSave != nil {
		autoSave = *payload.AutoSave
	}
	if payload.Status == "" {
		if autoSave {
			payload.Status = types.StatusPending
		} else {
			payload.Status = types.StatusDraft
		}
	}
	if payload.Status != "" {
		if err := types.ValidateAssignableStatus(payload.Status); err != nil {
			writeTodoError(w, http.StatusBadRequest, err)
			return
		}
	}
	if payload.Priority != "" {
		if err := types.ValidatePriority(payload.Priority); err != nil {
			writeTodoError(w, http.StatusBadRequest, err)
			return
		}
	}

	source := todoSourceFromRequest(r)
	if payload.Dir != "" {
		source.Dir = payload.Dir
	}
	provider, source, err := s.todoProviderContext(r.Context(), source)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if err := payload.PR.Validate(); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	creation, err := newTodoCreation(r, provider, source.Dir, payload)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	if creation.replay(r.Context(), w, autoSave) {
		return
	}
	runPayload := todoRunPayload{Step: payload.Step, Presets: payload.Presets}
	if payload.Spec != nil {
		runPayload.Spec = *payload.Spec
	}
	options, err := buildTodoRunOptions(runPayload, nil)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if payload.Step != "" {
		if err := validateTodoCreateStep(provider, source.Dir, payload.Status, payload.Step); err != nil {
			writeTodoError(w, http.StatusBadRequest, err)
			return
		}
	}
	attachments, err := s.persistMultipartAttachments(r.Context(), r.MultipartForm)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	payload.Body = todoBodyWithAttachments(payload.Body, attachments)
	body, err := bodyWithCreateSections(payload.TodoCreatePayload)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	todo, err := provider.Create(r.Context(), todos.CreateRequest{
		CreationKey: creation.key, CreationHash: creation.hash,
		Title:    payload.Title,
		Body:     body,
		Priority: payload.Priority, Status: payload.Status,
		Labels: payload.Labels, Parent: payload.Parent, PR: payload.PR,
		Visibility: payload.Visibility,
	})
	if err != nil {
		// A concurrent request may have won the unique creation key.
		if creation.replay(r.Context(), w, autoSave) {
			return
		}
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	sum, detailErr := todoDetail(r.Context(), provider, source.Dir, todo)
	response := todoNewResponse{
		Todo:        sum,
		AutoSave:    autoSave,
		Attachments: attachments,
	}
	if payload.Step != "" {
		if detailErr != nil {
			response.Run = &todoNewRunResponse{Status: "failed", Error: detailErr.Error()}
		} else {
			response.Run = s.startNewTodoStep(r, provider, source, todo, options)
		}
	}
	if err := creation.complete(r.Context(), todo.ID, response); err != nil {
		writeTodoErrorStatus(w, http.StatusInternalServerError, err)
		return
	}
	if detailErr != nil {
		writeTodoError(w, http.StatusInternalServerError, detailErr)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response) //nolint:errcheck
}

func (s *Server) handleTodoTransfer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var payload todoTransferPayload
	if err := decodeTodoRequest(r, &payload); err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(payload.Ref) == "" {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("ref is required"))
		return
	}
	if strings.TrimSpace(payload.ToDir) == "" {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("toDir is required"))
		return
	}
	requestedSource := todoSource{Dir: payload.FromDir}
	source, src, resolvedTodo, err := s.resolveTodoReference(r.Context(), requestedSource, payload.Ref)
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	// Transfer through the canonical native id after a legacy alias lookup.
	payload.Ref = resolvedTodo.ID
	target, dst, err := s.todoProviderContext(r.Context(), todoSource{Dir: payload.ToDir})
	if err != nil {
		writeTodoError(w, http.StatusBadRequest, err)
		return
	}
	// Refuse a no-op self-transfer, which would create a duplicate and then
	// delete the original in the same native workspace.
	if src.Dir == dst.Dir {
		writeTodoError(w, http.StatusBadRequest, fmt.Errorf("source and target are the same workspace"))
		return
	}
	created, err := todos.Transfer(r.Context(), source, target, payload.Ref)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	sum, err := todoDetail(r.Context(), target, dst.Dir, created)
	if err != nil {
		writeTodoError(w, http.StatusInternalServerError, err)
		return
	}
	json.NewEncoder(w).Encode(todoTransferResponse{ //nolint:errcheck
		Dir:  dst.Dir,
		Todo: sum,
	})
}
