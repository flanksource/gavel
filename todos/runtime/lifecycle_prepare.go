package runtime

import (
	"context"
	"fmt"
	"strings"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/flanksource/gavel/todos/native"
	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
)

// runOrigin is the origin every gavel todo run is admitted under.
const runOrigin = "gavel.todos"

// promptNameOrDefault resolves the prompt name a run is dispatched under,
// defaulting to the one that shares the behaviour class's name.
func promptNameOrDefault(name string, mode types.RunMode) string {
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		return trimmed
	}
	return string(mode)
}

// takeOver resumes in place the todo's active run that launch takes over, which a serve before this
// one started and detached from and which still runs where it was started.
func (p *Provider) takeOver(ctx context.Context, todo *types.TODO, launch *launchPlan) (todos.RunAdmission, error) {
	id := launch.preparation.TakeOver
	active := launch.issue.ActivePromptRunID
	if active == nil || *active != id {
		current := "none"
		if active != nil {
			current = active.String()
		}
		return todos.RunAdmission{}, fmt.Errorf("take over prompt run %s: the todo's active run is %s", id, current)
	}
	run, err := p.captain.GetPromptRun(ctx, id)
	if err != nil {
		return todos.RunAdmission{}, fmt.Errorf("take over prompt run %s: %w", id, err)
	}
	if terminalPromptRun(run.State) {
		return todos.RunAdmission{}, fmt.Errorf("take over prompt run %s: it is %s", id, run.State)
	}
	return p.resumeInPlace(ctx, todo, launch, run)
}

// launchPlan is one dispatch cleared against the issue as it stands: which
// step it runs, the deterministic identity it is admitted under, and who
// drives it.
type launchPlan struct {
	issue       *native.Issue
	step        native.StepKind
	mode        types.RunMode
	promptName  string
	identity    lifecycle.Identity
	ordinal     int
	owner       native.RunOwner
	cwd         string
	preparation todos.RunPreparation
}

// PrepareRun clears a dispatch before anything is started and returns the
// Recording Captain admits it with. It writes no captain_* row: Captain creates
// the session tree and the run inside promptrun.Run, and Record.Link attaches
// that exact run to the issue in the same transaction. The issue version is
// part of the deterministic admission identity, so an exact retry resolves the
// same launch while a later attempt receives a new identity.
func (p *Provider) PrepareRun(ctx context.Context, todo *types.TODO, preparation todos.RunPreparation) (todos.RunAdmission, error) {
	launch, err := p.planLaunch(ctx, todo, preparation)
	if err != nil {
		return todos.RunAdmission{}, err
	}
	if preparation.TakeOver != uuid.Nil {
		return p.takeOver(ctx, todo, launch)
	}
	if preparation.Resume && launch.issue.ActivePromptRunID != nil {
		previousRun, err := p.captain.GetPromptRun(ctx, *launch.issue.ActivePromptRunID)
		if err != nil {
			return todos.RunAdmission{}, err
		}
		if err := checkResumeProvider(previousRun, preparation.Requested); err != nil {
			return todos.RunAdmission{}, err
		}
		if !terminalPromptRun(previousRun.State) {
			return p.resumeInPlace(ctx, todo, launch, previousRun)
		}
		// A terminal operation gets a new prompt run, but continuation keeps the
		// authoritative Captain/provider session identity.
		return p.admitLaunch(ctx, launch, promptrun.Placement{SessionID: previousRun.SessionID})
	}
	sessions, err := p.launchSessions(ctx, launch)
	if err != nil {
		return todos.RunAdmission{}, err
	}
	return p.admitLaunch(ctx, launch, promptrun.Placement{Sessions: sessions})
}

// checkResumeProvider refuses a resume whose run resolved a provider family
// other than the one holding the conversation it continues: the previous
// provider session id is meaningless to any other family's agent.
func checkResumeProvider(previousRun *captaindb.PromptRun, requested captaindb.PromptRunRuntimeSelection) error {
	prior := previousRun.Runtime.Resolved
	same, err := todos.SameProviderFamily(prior.Provider, requested.Provider)
	if err != nil {
		return fmt.Errorf("resume Captain prompt run %s: %w", previousRun.ID, err)
	}
	if !same {
		return fmt.Errorf("%w: Captain prompt run %s ran %s/%s; a %s/%s run cannot resume it",
			todos.ErrRunResumeProviderMismatch, previousRun.ID, prior.Provider, prior.Model, requested.Provider, requested.Model)
	}
	return nil
}

// planLaunch resolves the step and identity a dispatch runs under, settling an
// orphaned incumbent and refusing a live one unless the caller confirmed it.
func (p *Provider) planLaunch(ctx context.Context, todo *types.TODO, preparation todos.RunPreparation) (*launchPlan, error) {
	issueID, err := p.todoID(todo)
	if err != nil {
		return nil, err
	}
	launch := &launchPlan{mode: preparation.Mode, preparation: preparation}
	if launch.mode == "" {
		launch.mode = types.ModeRun
	}
	launch.promptName = promptNameOrDefault(preparation.Prompt, launch.mode)
	// The prompt name is the step the run is dispatched as and seeds its identity.
	if launch.step, err = stepFor(launch.promptName); err != nil {
		return nil, err
	}
	issue, err := p.repository.GetIssue(ctx, issueID)
	if err != nil {
		return nil, err
	}
	if issue.WorkspaceID != p.workspace.ID {
		return nil, fmt.Errorf("%w: TODO %s belongs to workspace %s, provider owns %s", native.ErrCrossWorkspace, issue.ID, issue.WorkspaceID, p.workspace.ID)
	}
	if launch.owner, err = native.LocalOwner(); err != nil {
		return nil, err
	}
	seed := lifecycle.Seed(issue.ID, launch.promptName, todo.Version)
	// An unfinished run whose dispatcher is gone would block this TODO forever,
	// so settle it before choosing any identity: reclaiming it changes which run
	// is active, and a live incumbent changes what identity this run needs. The
	// seed's own run id goes along so a contender replaying this exact dispatch
	// is recognised as such rather than as a second run.
	ownIdentity, err := p.resolveActiveRunConflict(ctx, issue, preparation, lifecycle.IdentityFor(seed).PromptRunID)
	if err != nil {
		return nil, err
	}
	if launch.issue, err = p.repository.GetIssue(ctx, issueID); err != nil {
		return nil, err
	}
	if launch.ordinal, err = p.nextPromptOrdinal(ctx, issue.ID, launch.step); err != nil {
		return nil, err
	}
	if ownIdentity {
		// The seed is deterministic per (issue, step, issue version), which makes an
		// ordinary redispatch idempotent — and would resolve this dispatch onto the
		// run already using that identity. The ordinal discriminates it, and keeps
		// a retry of this same dispatch idempotent in turn.
		seed = fmt.Sprintf("%s:attempt:%d", seed, launch.ordinal)
	}
	launch.identity = lifecycle.IdentityFor(seed)
	launch.cwd = firstNonBlank(todo.CWD, p.workDir)
	return launch, p.checkLaunchVersion(ctx, todo, launch)
}

// checkLaunchVersion refuses a dispatch made against a stale issue. A contender
// may read after the winning admission has already advanced the issue version;
// that exact deterministic launch is recognised as an owned dispatch instead of
// being misclassified as an unrelated stale mutation.
func (p *Provider) checkLaunchVersion(ctx context.Context, todo *types.TODO, launch *launchPlan) error {
	issue := launch.issue
	if todo.Version == issue.Version {
		return nil
	}
	if issue.ActivePromptRunID != nil && *issue.ActivePromptRunID == launch.identity.PromptRunID {
		links, err := p.repository.ListPromptRuns(ctx, issue.ID)
		if err != nil {
			return err
		}
		for _, link := range links {
			if link.PromptRunID == launch.identity.PromptRunID && link.StepKind == launch.step {
				return fmt.Errorf("%w: Captain prompt run %s for issue %s already has an external dispatcher",
					todos.ErrRunDispatchAlreadyClaimed, launch.identity.PromptRunID, issue.ID)
			}
		}
	}
	return fmt.Errorf("%w: issue %s expected version %d, current version %d", native.ErrVersionConflict, issue.ID, todo.Version, issue.Version)
}

// launchSessions is the session tree a fresh run is admitted on: the TODO's
// root and this dispatch's operation session under it.
func (p *Provider) launchSessions(ctx context.Context, launch *launchPlan) ([]captaindb.CreateSessionInput, error) {
	issue := launch.issue
	root, err := p.todoRootSessionInputForIssue(ctx, issue)
	if err != nil {
		return nil, err
	}
	operation := p.todoOperationSessionInput(issue, todoOperationSessionOptions{
		ID: launch.identity.SessionID, Operation: string(launch.step), Provider: launch.executorName(),
		CWD: launch.cwd, Prompt: launch.promptMarkdown(),
	})
	return []captaindb.CreateSessionInput{root, operation}, nil
}

func (launch *launchPlan) executorName() string {
	return firstNonBlank(launch.preparation.ExecutorName, "unknown")
}

// promptMarkdown is the prompt the run is filed with: the rendered prompt, or
// the issue body for a step that renders none.
func (launch *launchPlan) promptMarkdown() string {
	prompt := launch.preparation.PromptMarkdown
	if strings.TrimSpace(prompt) == "" && launch.mode != types.ModeVerify {
		return launch.issue.Body
	}
	return prompt
}
