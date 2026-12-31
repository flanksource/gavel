package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/gavel/projects"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/native"
	todoruntime "github.com/flanksource/gavel/todos/runtime"
	"github.com/flanksource/gavel/todos/types"
)

type todoCounts struct {
	Total      int `json:"total"`
	Open       int `json:"open"`
	Draft      int `json:"draft"`
	Pending    int `json:"pending"`
	InProgress int `json:"inProgress"`
	Review     int `json:"review"`
	Ask        int `json:"ask"`
	Failed     int `json:"failed"`
	Verified   int `json:"verified"`
	Completed  int `json:"completed"`
	Skipped    int `json:"skipped"`
}

type todoListResponse struct {
	Dir    string        `json:"dir,omitempty"`
	Counts todoCounts    `json:"counts"`
	Items  []todoSummary `json:"items"`
}

type todoSummary struct {
	SessionSummary *types.SessionSummary `json:"sessionSummary,omitempty"`
	// RunTotals sums every run; absent on a todo that never ran.
	RunTotals   *types.RunTotals `json:"runTotals,omitempty"`
	PR          *types.PR        `json:"pr,omitempty"`
	Ref         string           `json:"ref"`
	ID          string           `json:"id,omitempty"`
	ShortID     string           `json:"shortId,omitempty"`
	Version     int64            `json:"version,omitempty"`
	WorkspaceID string           `json:"workspaceId,omitempty"`
	// Dir is the todo's workspace, as the projects list names it: set on the flat
	// list of every workspace's todos, which the dashboard groups by it.
	Dir            string       `json:"dir,omitempty"`
	ParentID       string       `json:"parentId,omitempty"`
	ExecutionState string       `json:"executionState,omitempty"`
	Title          string       `json:"title"`
	Status         types.Status `json:"status"`
	// ArchivedAt is set on an archived todo, which the dashboard hides unless
	// its Show archived switch is on.
	ArchivedAt *time.Time     `json:"archivedAt,omitempty"`
	Priority   types.Priority `json:"priority"`
	CWD        string         `json:"cwd,omitempty"`
	CreatedBy  string         `json:"createdBy,omitempty"`
	Visibility string         `json:"visibility,omitempty"`
	Labels     []string       `json:"labels,omitempty"`
	Attempts   int            `json:"attempts,omitempty"`
	Created    *time.Time     `json:"created,omitempty"`
	LastRun    *time.Time     `json:"lastRun,omitempty"`
	SessionID  string         `json:"sessionId,omitempty"`
	// LookupSessionID is set only when a global detail request used a Captain
	// session UUID instead of an issue reference. The client uses it to open the
	// exact historical session without replacing the Todo's active SessionID.
	LookupSessionID string                `json:"lookupSessionId,omitempty"`
	Body            string                `json:"body,omitempty"`
	Implementation  string                `json:"implementation,omitempty"`
	Events          []types.ProviderEvent `json:"events,omitempty"`
	// Criteria are the todo's acceptance criteria, parsed from its
	// "## Acceptance Criteria" section; populated on detail responses so the
	// dashboard can render and edit them structurally.
	Criteria []types.AcceptanceCriterion `json:"criteria,omitempty"`
	// VerificationMarkdown is the raw fixture source stored separately from the
	// issue body; populated on detail responses for the Verification editor.
	VerificationMarkdown string `json:"verificationMarkdown,omitempty"`
	// VerificationFormat is "yaml" when VerificationMarkdown is a lone
	// `yaml fixture` fence (VerificationYAML holds its document), "markdown" for
	// any other fixture, and empty when the todo has none.
	VerificationFormat string `json:"verificationFormat,omitempty"`
	VerificationYAML   string `json:"verificationYaml,omitempty"`
	// Diff is the git diff footprint of the todo's latest recorded run
	// (Setup..Head on its worktree branch); nil when no run recorded commits.
	Diff *todoDiffStat `json:"diff,omitempty"`
	// ExternalIssue is the tracker issue this todo was pushed to; nil when it
	// has never been pushed. Populated on list responses too, so the dashboard
	// can filter linked from unlinked work without a second request.
	ExternalIssue *types.ExternalIssue `json:"externalIssue,omitempty"`
	// HasPlan/HasVerification are lightweight availability flags for the list
	// row's indicators — unlike PlanPath/VerificationMarkdown they're populated
	// on both list and detail responses since they cost no extra parsing.
	HasPlan         bool `json:"hasPlan,omitempty"`
	HasVerification bool `json:"hasVerification,omitempty"`
	// Phases is the latest run per lifecycle phase (plan/triage/run/verify).
	// Populated on list responses too: the provider reads the whole workspace's
	// phases in one query, so the dashboard's phase columns cost nothing per
	// row and need no follow-up request.
	Phases types.PhaseRuns `json:"phases,omitempty"`
	// Lifecycle is the todo's step state as the lifecycle definition sees it:
	// which steps apply, which one comes next, and why. It is populated on detail
	// responses only, and computed server-side — the definition is data the
	// browser has no copy of, so a client re-deriving it would be guessing.
	Lifecycle *todoLifecycleState `json:"lifecycle,omitempty"`
	// Envelope-driven fields from the last agent run: the native plan file the
	// agent reported (rendered by the Plan tab / review mode), its status, and the
	// final comment. The step an answer resumes is not among them: Phases marks it, and `runMode` is a key the run
	// endpoint rejects on input, so it is not one a response may hand out.
	PlanPath       string           `json:"planPath,omitempty"`
	PlanStatus     types.PlanStatus `json:"planStatus,omitempty"`
	LastRunSummary string           `json:"lastRunSummary,omitempty"`
	// AnsweredFromCaptain marks a todo whose latest ask was answered from
	// Captain's session page: the transcript still ends on the question while
	// Captain's turn continues, and /api/todos/answer refuses a second answer.
	AnsweredFromCaptain bool `json:"answeredFromCaptain,omitempty"`
}

// todoDiffStat is the JSON shape of a todo's aggregated git diff footprint,
// mirroring git.DiffStat for the dashboard.
type todoDiffStat struct {
	Commits int `json:"commits"`
	Files   int `json:"files"`
	Adds    int `json:"adds"`
	Dels    int `json:"dels"`
}

// diffStatFor builds the JSON diff stat for a todo id from the workspace's
// computed map, returning nil when the todo has no linked commits so the field
// is omitted rather than serialized as an all-zero object.
func diffStatFor(stats map[string]gavelgit.DiffStat, id string) *todoDiffStat {
	d, ok := stats[strings.TrimSpace(id)]
	if !ok || (d.Commits == 0 && d.Files == 0) {
		return nil
	}
	return &todoDiffStat{Commits: d.Commits, Files: d.Files, Adds: d.Adds, Dels: d.Dels}
}

func summarizeTodo(todo *types.TODO, detail bool) todoSummary {
	if todo == nil {
		return todoSummary{}
	}
	title := todo.Title
	if title == "" {
		title = todo.Filename()
	}
	out := todoSummary{
		PR:             todo.PR,
		Ref:            todos.TODOReference(todo),
		ID:             todo.ID,
		ShortID:        todo.DisplayID(),
		Version:        todo.Version,
		WorkspaceID:    todo.WorkspaceID,
		ParentID:       todo.ParentID,
		ExecutionState: todo.ExecutionState,
		Title:          title,
		Status:         todo.Status,
		ArchivedAt:     todo.ArchivedAt,
		Priority:       todo.Priority,
		CWD:            todo.CWD,
		CreatedBy:      todo.CreatedBy,
		Visibility:     todo.Visibility,
		Labels:         todo.Labels,
		Attempts:       todo.Attempts,
		Created:        todo.Created,
		LastRun:        todo.LastRun,
		ExternalIssue:  todo.ExternalIssue,
		Phases:         todo.PhaseRuns,
		SessionSummary: todo.SessionSummary,
		RunTotals:      todo.RunTotals,
	}
	if todo.LLM != nil {
		out.SessionID = todo.LLM.SessionId
	}
	if out.Ref == "" {
		out.Ref = todo.FilePath
	}
	out.HasPlan = todos.HasPlan(todo)
	out.HasVerification = strings.TrimSpace(todo.VerificationMarkdown) != ""
	if detail {
		out.Body = strings.TrimSpace(todo.MarkdownBody)
		out.Implementation = strings.TrimSpace(todo.Implementation)
		out.Events = todo.ProviderEvents
		out.Criteria = todo.AcceptanceCriteria
		out.VerificationMarkdown = strings.TrimSpace(todo.VerificationMarkdown)
		if document, ok := todos.UnwrapVerificationYAML(out.VerificationMarkdown); ok {
			out.VerificationFormat, out.VerificationYAML = string(todos.VerificationFormatYAML), document
		} else if out.VerificationMarkdown != "" {
			out.VerificationFormat = string(todos.VerificationFormatMarkdown)
		}
		if out.Body == "" {
			out.Body = out.Implementation
		}
		out.PlanPath = todo.PlanPath
		out.PlanStatus = todo.PlanStatus
		out.LastRunSummary = todo.LastRunSummary
		out.AnsweredFromCaptain = answeredFromCaptain(todo)
	}
	return out
}

// summarizeTodos counts top-level todos that are not archived: a child is listed
// on its parent and an archived todo is hidden, so neither is in the listing the
// counts describe, matching the runtime's SQL aggregate.
func summarizeTodos(items types.TODOS) todoCounts {
	var counts todoCounts
	for _, item := range items {
		if item.ParentID == "" && item.ArchivedAt == nil {
			addTodoStatus(&counts, item.Status, 1)
		}
	}
	return counts
}

// addTodoStatus folds n todos of one status into counts. It is the single
// status→bucket mapping: summarizeTodos walks materialized todos one at a time,
// countProjectsTodos folds the runtime's SQL aggregate, and neither owns a
// private copy of the switch.
func addTodoStatus(counts *todoCounts, status types.Status, n int) {
	counts.Total += n
	switch status {
	case types.StatusCompleted:
		counts.Completed += n
	case types.StatusDraft:
		counts.Open += n
		counts.Draft += n
	case types.StatusInProgress:
		counts.Open += n
		counts.InProgress += n
	case types.StatusReview:
		counts.Open += n
		counts.Review += n
	case types.StatusAsk:
		counts.Open += n
		counts.Ask += n
	case types.StatusFailed:
		counts.Open += n
		counts.Failed += n
	case types.StatusVerified:
		counts.Open += n
		counts.Verified += n
	case types.StatusSkipped:
		counts.Open += n
		counts.Skipped += n
	default:
		counts.Open += n
		counts.Pending += n
	}
}

// todoCountsResult is one project's TODO counts, or why they could not be
// loaded.
type todoCountsResult struct {
	Counts todoCounts
	Err    error
}

// countProjectsTodos reads every project's TODO counts through
// todoruntime.CountProjects: a fixed number of queries however many projects
// are configured, and no workspace is created by reading it. A project with no
// directory has no workspace and counts zero without touching the database. A
// failure that prevents counting at all is reported on every project that
// needed counting, so the list still renders.
func countProjectsTodos(ctx context.Context, projects []projects.Project) []todoCountsResult {
	out := make([]todoCountsResult, len(projects))
	var options []todoruntime.WorkspaceOptions
	var indexes []int
	for i, project := range projects {
		if project.ResolvedDir() != "" {
			options = append(options, project.WorkspaceOptions())
			indexes = append(indexes, i)
		}
	}
	if len(options) == 0 {
		return out
	}
	counted, err := todoruntime.CountProjects(ctx, options)
	for j, i := range indexes {
		switch {
		case err != nil:
			out[i].Err = err
		case counted[j].Err != nil:
			out[i].Err = counted[j].Err
		default:
			for status, n := range counted[j].Counts {
				addTodoStatus(&out[i].Counts, status, n)
			}
		}
	}
	return out
}

func writeTodoError(w http.ResponseWriter, status int, err error) {
	writeTodoErrorStatus(w, todoErrorStatus(status, err), err)
}

// todoErrorStatus is the status an error answers with, whatever fallback the
// handler passed for an error it cannot classify.
func todoErrorStatus(fallback int, err error) int {
	var configuration *lifecycle.ConfigurationError
	switch {
	case errors.As(err, &configuration):
		return http.StatusInternalServerError
	case errors.Is(err, projects.ErrNotFound), errors.Is(err, errNoHostedWorkspaces):
		return http.StatusNotFound
	case errors.Is(err, database.ErrUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(err, native.ErrAmbiguousReference), errors.Is(err, native.ErrVersionConflict), errors.Is(err, native.ErrAliasConflict),
		errors.Is(err, native.ErrIssueInHierarchy), errors.Is(err, native.ErrOpenChildren),
		errors.Is(err, native.ErrPRLinkExists):
		return http.StatusConflict
	case errors.Is(err, native.ErrNotFound), errors.Is(err, native.ErrPRLinkNotFound):
		return http.StatusNotFound
	case errors.Is(err, native.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, errAgentRunsNeedSubstrate):
		return http.StatusNotImplemented
	case errors.Is(err, sandbox.ErrBudgetUsedUp):
		return http.StatusTooManyRequests
	case errors.Is(err, sandbox.ErrPaymentPastDue):
		return http.StatusPaymentRequired
	case errors.Is(err, native.ErrInvalidInput), errors.Is(err, native.ErrInvalidParent):
		return http.StatusBadRequest
	}
	return fallback
}

func writeTodoErrorStatus(w http.ResponseWriter, status int, err error) {
	w.WriteHeader(status)
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	json.NewEncoder(w).Encode(map[string]string{"error": msg}) //nolint:errcheck
}
