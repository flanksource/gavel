package todos

import (
	"context"
	"errors"
	"fmt"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/todos/labels"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

const ProviderDB = "db"

var (
	// ErrRunDispatchAlreadyClaimed means another caller already won the durable
	// admission for this exact Captain prompt run. The caller must not dispatch a
	// second external agent for the idempotently resolved database record.
	ErrRunDispatchAlreadyClaimed = errors.New("native TODO run dispatch already claimed")

	// ErrRunResumeModeMismatch means a caller tried to resume one nonterminal
	// Captain operation using a different Gavel step kind.
	ErrRunResumeModeMismatch = errors.New("native TODO run resume mode mismatch")

	// ErrRunResumeProviderMismatch means a caller tried to resume a conversation
	// on a provider family other than the one that holds it: a provider session
	// id is meaningless to any other family's agent.
	ErrRunResumeProviderMismatch = errors.New("native TODO run resume provider mismatch")
)

// ErrRunOwnedElsewhere reports that a TODO already has a live run, driven by a
// process that is still running. It is not a failure of the new dispatch so
// much as a decision for the caller: run alongside the incumbent, or don't.
// The dispatcher is named because "still running" is only meaningful with the
// process that is doing the running.
type ErrRunOwnedElsewhere struct {
	IssueID     uuid.UUID
	PromptRunID uuid.UUID
	StepKind    string
	Owner       string
	Since       time.Duration
}

func (e *ErrRunOwnedElsewhere) Error() string {
	return fmt.Sprintf(
		"todo %s already has an active %s run %s, driven by %s for %s — rerun with --force to run alongside it",
		e.IssueID, e.StepKind, e.PromptRunID, e.Owner, e.Since.Round(time.Second),
	)
}

// Provider is the persistence boundary for TODO storage.
type Provider interface {
	List(ctx context.Context, filters DiscoveryFilters) (types.TODOS, error)
	// CountByStatus reports how many TODOs resolve to each status without
	// materializing them. Callers that only need counts must use this rather
	// than bucketing List, which decodes every body to read one field.
	CountByStatus(ctx context.Context) (map[types.Status]int, error)
	Get(ctx context.Context, ref string) (*types.TODO, error)
	Create(ctx context.Context, req CreateRequest) (*types.TODO, error)
	Delete(ctx context.Context, todo *types.TODO) error
	// Edit updates a TODO's content fields in place.
	Edit(ctx context.Context, todo *types.TODO, edit EditRequest) error
	// Comment appends a comment to a TODO's history: free-form, or anchored to
	// one diff line of a run's branch.
	Comment(ctx context.Context, todo *types.TODO, comment CommentRequest) error
	UpdateState(ctx context.Context, todo *types.TODO, updates StateUpdate) error
	UpdateLatestFailure(ctx context.Context, todo *types.TODO, result *types.TestResultInfo) error
	SaveAttempt(ctx context.Context, todo *types.TODO, result *ExecutionResult) error
}

// CommentRequest is one comment appended to a TODO. Anchor pins it to one diff
// line of a run's branch; nil is a free-form comment.
type CommentRequest struct {
	Body   string
	Anchor *types.LineCommentAnchor
}

// CommentResolutionProvider resolves or reopens a comment already recorded on
// a TODO's history. The comment must be a comment of that TODO.
type CommentResolutionProvider interface {
	ResolveComment(ctx context.Context, todo *types.TODO, resolution types.CommentResolution) error
}

// RunPreparation is what a dispatch asks of the durable runtime before an
// external agent is started: which step it runs, who runs it, and whether it
// continues or runs alongside a live run.
type RunPreparation struct {
	Mode types.RunMode
	// Prompt is the name of the prompt being dispatched. Several prompts share a
	// Mode, so it — not Mode — distinguishes two runs of the same behaviour class
	// against one issue version. Empty means the prompt matching Mode.
	Prompt       string
	ExecutorName string
	Resume       bool
	// Concurrent dispatches alongside a run that is still live and owned by a
	// running process, instead of refusing. The caller has confirmed it (the
	// --force flag, or the dashboard's confirmation), so the two runs get
	// distinct Captain identities and each reports its own outcome.
	Concurrent bool
	// TakeOver is the todo's active run, which a serve before this one started and detached from,
	// to resume in place under this process whatever its former driver's heartbeat says; nil
	// dispatches as usual.
	TakeOver  uuid.UUID
	Requested captaindb.PromptRunRuntimeSelection
	// PromptMarkdown is the rendered user prompt the run is given: the prompt
	// Captain files on the run, and the answer a resumed ask records.
	PromptMarkdown string
}

// RunPreparationResult is the durable Captain identity a dispatch runs under.
// SessionID is Captain's admission session UUID, not the provider-specific
// session identity reported after launch.
type RunPreparationResult struct {
	SessionID string
	// PromptRunID is the run this execution owns. With concurrent runs allowed
	// on one TODO, the issue's active-run pointer is no longer enough to tell
	// an executor's callbacks which run they are reporting on.
	PromptRunID uuid.UUID
}

// RunAdmission is a dispatch the runtime has cleared: the identity it runs
// under, and the Recording Captain admits it with. Captain writes every
// captain_* row — the sessions, the run and its lifecycle — while Record.Link
// writes only the runtime's own rows, inside the admission transaction.
type RunAdmission struct {
	RunPreparationResult
	Record *promptrun.Recording
}

// RunLifecycleProvider is implemented by the native PostgreSQL runtime. Native
// execution state is owned by Captain and projected into issues.
type RunLifecycleProvider interface {
	// PrepareRun decides whether and how a run may be dispatched — live-run
	// ownership, resume, concurrency — and returns the Recording Captain admits
	// it with. It writes no captain_* row.
	PrepareRun(ctx context.Context, todo *types.TODO, preparation RunPreparation) (RunAdmission, error)
	// RunAdmitted is told once Captain committed the admission: this process
	// now drives the run, and the todo is re-read as the admission left it.
	RunAdmitted(ctx context.Context, todo *types.TODO, admission RunPreparationResult) error
}

// GlobalReferenceProvider resolves a native UUID or imported alias without a
// caller first listing every workspace. Ambiguous cross-workspace aliases must
// be reported rather than guessed.
type GlobalReferenceProvider interface {
	GetGlobal(ctx context.Context, ref string) (*types.TODO, error)
}

// GlobalSessionReferenceProvider resolves a Captain session UUID to the native
// TODO that owns its linked prompt run. The returned session ID is the
// canonical provider identity when Captain knows one, otherwise the native
// Captain session UUID. Keeping it separate from GlobalReferenceProvider makes
// ordinary issue aliases authoritative when the same UUID-shaped token could
// identify both records.
type GlobalSessionReferenceProvider interface {
	GetGlobalBySession(ctx context.Context, ref string) (*types.TODO, string, error)
}

// TransferProvider preserves native identity/history when moving an issue
// between database workspaces.
type TransferProvider interface {
	MoveTo(ctx context.Context, todo *types.TODO, target Provider) (*types.TODO, error)
}

// TodoAlias is one workspace-scoped reference that resolves to a TODO. Kind
// names the system the reference belongs to, e.g. "github" for an issue pushed
// to a GitHub tracker.
type TodoAlias struct {
	Alias string `json:"alias"`
	Kind  string `json:"kind,omitempty"`
}

// AliasProvider exposes a TODO's external references and appends new ones.
// AddAlias must preserve the aliases already recorded — the underlying storage
// replaces the whole set, so implementations read before they write.
type AliasProvider interface {
	Aliases(ctx context.Context, todo *types.TODO) ([]TodoAlias, error)
	AddAlias(ctx context.Context, todo *types.TODO, alias TodoAlias) error
}

// PlanReviewProvider persists review decisions against Captain's durable plan
// revisions while keeping Gavel's issue link/version in the same operation.
type PlanReviewProvider interface {
	ApprovePlan(ctx context.Context, todo *types.TODO, actor, comment string) (*types.TODO, error)
	RejectPlan(ctx context.Context, todo *types.TODO, actor, comment string) (*types.TODO, error)
	RequestPlanRevision(ctx context.Context, todo *types.TODO, actor, feedback string) (*types.TODO, error)
}

// PlanRecoveryProvider backfills the durable Captain plan selected by a TODO
// from its most recent plan-step session without changing that run's outcome.
type PlanRecoveryProvider interface {
	RecoverPlan(ctx context.Context, todo *types.TODO) (*types.TODO, error)
}

// PlanContentProvider resolves the durable Captain plan content that should be
// fed to an agent. Plan mode receives the latest selected revision so it can
// revise it; run mode receives only the explicitly approved revision.
type PlanContentProvider interface {
	PlanMarkdown(ctx context.Context, todo *types.TODO, mode types.RunMode) (string, error)
}

// PlanState is a todo's selected plan as the lifecycle sees it: whether one
// exists, whether a revision of it is approved for implementation, and the
// latest revision's content.
type PlanState struct {
	Exists   bool
	Approved bool
	Revision int
	Path     string
	Content  string
}

// PlanStateProvider exposes the selected plan's state without an agent's mode
// deciding which revision is visible — the lifecycle's predicates decide that.
type PlanStateProvider interface {
	PlanState(ctx context.Context, todo *types.TODO) (PlanState, error)
}

// StepRunRecord is one recorded run of a lifecycle step: the step it was
// dispatched as, the prompt run's own state, and the status its outcome landed.
type StepRunRecord struct {
	Step        string
	PromptRunID string
	// State is the prompt run's state: pending, running, waiting, succeeded,
	// failed or cancelled. It is NOT the todo's status.
	State string
	// Outcome is the status the lifecycle chose when the run finished: empty
	// while it runs, or when the step kept the status it found.
	Outcome    string
	StartedAt  *time.Time
	FinishedAt *time.Time
}

// RunHistoryProvider lists every recorded step run of a todo, oldest first —
// the `runs` the lifecycle's predicates read, and the source of `last.<step>`.
//
// A run step that verified its own work is listed twice: as the run, and as a
// `verify` entry with the same timestamps, so `last.verify` reflects the newest
// verdict wherever it came from. That is the rule the phase index applies, and
// the two must agree about whether a todo has been verified since it ran.
type RunHistoryProvider interface {
	RunHistory(ctx context.Context, todo *types.TODO) ([]StepRunRecord, error)
}

// Event is one entry appended to a todo's history by the lifecycle: the step
// that ran and the status its outcome chose.
type Event struct {
	Kind    string
	Body    string
	Payload any
}

// EventProvider appends lifecycle events to a todo's durable history.
type EventProvider interface {
	AppendEvent(ctx context.Context, todo *types.TODO, event Event) error
}

// Link is one issue-to-issue relationship seen from the queried TODO. The
// target's identity and status travel with it so callers render a link without
// a second lookup.
type Link struct {
	Relation      types.RelationKind `json:"relation"`
	TargetID      string             `json:"target_id"`
	TargetShortID string             `json:"target_short_id,omitempty"`
	TargetTitle   string             `json:"target_title,omitempty"`
	TargetStatus  types.Status       `json:"target_status,omitempty"`
	// TargetPrivate marks a target that is another member's private todo: only its short ID
	// and TargetOwner, its creator's name, are given, never its title or status.
	TargetPrivate bool      `json:"target_private,omitempty"`
	TargetOwner   string    `json:"target_owner,omitempty"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
}

// RelationshipProvider exposes issue-to-issue links: depends_on for blocking
// work, related_to for overlapping scope and duplicates for the same work. Links
// reports all three,
// plus the derived read-only blocks relation for incoming dependencies.
type RelationshipProvider interface {
	Link(ctx context.Context, todo *types.TODO, targetRef string, relation types.RelationKind) (*Link, error)
	Unlink(ctx context.Context, todo *types.TODO, targetRef string, relation types.RelationKind) error
	Links(ctx context.Context, todo *types.TODO) ([]Link, error)
}

// PRLink is one pull request linked to a TODO. The TODO's own PR (todo.PR, the
// primary PR verification, merge and land act on) is always among them as an
// implements link.
type PRLink struct {
	types.PRRef
	Relation  types.PRRelation   `json:"relation"`
	Source    types.PRLinkSource `json:"source"`
	CreatedAt time.Time          `json:"createdAt"`
}

// PRLinkRequest links the PR at URL to a TODO.
type PRLinkRequest struct {
	URL      string
	Relation types.PRRelation
	Source   types.PRLinkSource
}

// PRLinkedTODO is a TODO found through a PR, summarised for a PR page.
type PRLinkedTODO struct {
	ID       string             `json:"id"`
	ShortID  string             `json:"shortId"`
	Title    string             `json:"title"`
	Status   types.Status       `json:"status"`
	Priority types.Priority     `json:"priority"`
	Relation types.PRRelation   `json:"relation"`
	Source   types.PRLinkSource `json:"source"`
	// SessionID is the agent session of the TODO's latest run; empty when it
	// has never run.
	SessionID string `json:"sessionId,omitempty"`
	// Runtime is the agent the TODO's latest run used; nil when it has never run.
	Runtime *PRLinkedRuntime `json:"runtime,omitempty"`
}

// PRLinkedRuntime is the provider, model and effort of a linked TODO's latest run.
type PRLinkedRuntime struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Effort   string `json:"effort,omitempty"`
}

// PRLinkProvider exposes TODO-to-PR links. A URL that is not a hosted GitHub or
// Azure DevOps PR is rejected rather than stored. UnlinkPR on the TODO's primary
// PR also clears todo.PR, since the primary PR is defined as an implements link.
type PRLinkProvider interface {
	LinkPR(ctx context.Context, todo *types.TODO, request PRLinkRequest) (*PRLink, error)
	UnlinkPR(ctx context.Context, todo *types.TODO, url string) error
	PRLinks(ctx context.Context, todo *types.TODO) ([]PRLink, error)
	TodosForPR(ctx context.Context, url string) ([]PRLinkedTODO, error)
}

// GlobalPRLinkProvider lists the TODOs that link a PR across every workspace,
// for callers that know the PR but not which workspace tracks it.
type GlobalPRLinkProvider interface {
	TodosForPR(ctx context.Context, url string) ([]PRLinkedTODO, error)
}

// PlanRevisionProvider appends a human-edited immutable Captain revision and
// keeps it selected on the native issue. Implementations must not rewrite an
// agent-owned plan file.
type PlanRevisionProvider interface {
	SavePlanRevision(ctx context.Context, todo *types.TODO, markdown, actor string) (*types.TODO, error)
}

// LabelDefinitionProvider exposes the editable label taxonomy — the colour,
// glyph and description a raw label string renders as. A definition is global
// (every workspace) or workspace-scoped; a workspace row shadows the global one
// of the same name, which shadows the built-in default. Labels themselves stay
// plain strings on the TODO: this is presentation, not content.
type LabelDefinitionProvider interface {
	LabelDefinitions(ctx context.Context) (labels.Definitions, error)
	SetLabelDefinition(ctx context.Context, definition labels.Definition, global bool) (labels.Definition, error)
	// DeleteLabelDefinition retires a label. Removing it from this workspace
	// also strips it from every TODO here; removing the global definition drops
	// only the shared presentation, since that scope spans every project.
	DeleteLabelDefinition(ctx context.Context, name string, global bool) (labels.Removal, error)
	LabelCounts(ctx context.Context) (map[string]int, error)
}

// ParentProvider attaches a TODO to a parent, or detaches it when parentRef is
// empty. The hierarchy is a single level: the parent must be a top-level TODO in
// the same workspace, and a TODO that has children cannot become a child.
type ParentProvider interface {
	SetParent(ctx context.Context, todo *types.TODO, parentRef string) error
}

type CreateRequest struct {
	Title        string
	Body         string
	Verification string
	Plan         *CreatePlanRequest
	Priority     types.Priority
	Status       types.Status
	Path         types.StringOrSlice
	Labels       []string
	Metadata     map[string]any
	// Parent is the ref of the top-level TODO the new one is a child of.
	Parent string
	// NoParent keeps the new TODO top-level even when Origin names a TODO in
	// this workspace. The origin is still recorded.
	NoParent bool
	// Origin is the run the TODO is being created inside. With neither Parent
	// nor NoParent set, an origin TODO in this workspace makes the new TODO a
	// child of that TODO's top-level TODO.
	Origin *CreateOrigin
	PR     *types.PR
	// Visibility is private (the default) or public.
	Visibility string
}

// CreateOrigin is the run a TODO was created inside: the TODO that run was
// working on and the agent session doing the work. The provider never reads the
// environment; callers build this from it (see ops.OriginFromEnv).
type CreateOrigin struct {
	IssueID   string
	SessionID string
}

type CreatePlanRequest struct {
	Markdown string
	Approved bool
}

// EditRequest is a partial update to a TODO's content. A nil field is left
// unchanged, mirroring StateUpdate's pointer semantics.
type EditRequest struct {
	Title        *string
	Body         *string
	Verification *string
	Path         *types.StringOrSlice
	// Labels replaces the TODO's whole label set. A nil pointer leaves them
	// unchanged; a non-nil empty slice clears every label. The two are different
	// requests, which a bare slice cannot express — a plain []string made
	// "remove the last label" indistinguishable from "don't touch labels".
	Labels     *[]string
	Metadata   map[string]any
	PR         **types.PR
	Visibility *string
	// Archived false unarchives the TODO. Archiving goes through Archive, which
	// settles open children first; Edit refuses an archive with open children.
	Archived *bool
}

// IsEmpty reports whether the edit would change nothing.
func (e EditRequest) IsEmpty() bool {
	return e.Title == nil && e.Body == nil && e.Verification == nil && e.Path == nil && e.Labels == nil && e.PR == nil && e.Visibility == nil && e.Archived == nil && len(e.Metadata) == 0
}

func TODOReference(todo *types.TODO) string {
	if todo == nil {
		return ""
	}
	if todo.FilePath != "" {
		return todo.FilePath
	}
	return todo.ID
}
