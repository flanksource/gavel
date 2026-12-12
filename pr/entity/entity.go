// Package entity declares pull requests as a clicky entity: one declaration generates `gavel pr`'s
// list, get and action commands, their /api/v1 routes and OpenAPI, and the MCP and chat tools.
//
// Every operation takes its PR explicitly — a number, owner/repo#n or URL as the id, or with no id
// the PR of the branch a registered worktree has checked out — and reads nothing from cobra globals,
// so concurrent calls for different worktrees never share state. A bare CLI call with neither
// acts on the PR of the branch checked out where it runs, as `gavel pr status` always has.
package entity

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/entity"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/projects"
)

// Deps are what the entity resolves PRs and worktrees through; each is optional.
type Deps struct {
	// Resolve is the PR client of a repository reference or checkout: provider.Resolve unless set.
	Resolve func(provider.Options) (provider.Client, error)
	// Checkout refuses a worktree option that is not a registered project's checkout or one of
	// its worktrees: projects.RegisteredCheckout unless set.
	Checkout func(ctx context.Context, dir string) (string, error)
}

func (d Deps) withDefaults() Deps {
	if d.Resolve == nil {
		d.Resolve = provider.Resolve
	}
	if d.Checkout == nil {
		d.Checkout = projects.RegisteredCheckout
	}
	return d
}

// Register declares the pr entity. Call it once per process, before clicky.GenerateCLI.
func Register(deps Deps) {
	deps = deps.withDefaults()
	builder := clicky.NewEntity[Summary, ListOptions, *model.StatusSnapshot]("pr").
		ListPagedWithContext(deps.list).
		GetWithContext(deps.get)
	for _, action := range deps.actions() {
		builder = builder.WithAction(action)
	}
	builder.Register()
}

// Selector is how an operation names its PR besides its id: the repository a bare number belongs
// to, or the worktree whose checked-out branch's PR it acts on when there is no id.
type Selector struct {
	Repo string `flag:"repo" short:"R" help:"GitHub owner/repo or hosted Azure DevOps repository URL a bare PR number belongs to"`
	// TODO(pr-entity): a worktree picker on this option needs clicky lookups on action options
	// (entity.Use binds only a registered NamedFilter onto an entity's list filters) and a
	// registered "worktree" NamedFilter from git/entity.
	Worktree string `flag:"worktree" help:"Absolute path of a registered project's checkout or worktree; with no PR id, the PR of the branch it has checked out"`
	// ExpectedBranch refuses the operation once the worktree has another branch checked out.
	ExpectedBranch string `flag:"expected-branch" help:"Refuse unless the worktree has this branch checked out"`
}

// target is the PR an operation acts on and the client it goes through.
type target struct {
	provider.Target
	client provider.Client
	// dir is the checkout the PR was resolved from: the worktree option, or the CLI's working
	// directory. Empty when the id alone named the PR.
	dir string
}

// resolve turns an operation's id and selector into its PR.
func (d Deps) resolve(ctx context.Context, id string, sel Selector) (target, error) {
	parsed, err := provider.ParseTarget(id)
	if err != nil {
		return target{}, rejected(err)
	}
	dir, explicit, err := d.checkoutDir(ctx, sel)
	if err != nil {
		return target{}, err
	}
	repo := cmp.Or(parsed.Repo, sel.Repo)
	if dir == "" && (repo == "" || parsed.PR == 0 && parsed.RunID == 0) {
		return target{}, rejected(errors.New("name the PR — its URL, owner/repo#number, or a number with repo — or a worktree whose branch has one"))
	}
	client, err := d.Resolve(provider.Options{Repo: repo, WorkDir: dir, Context: ctx})
	if err != nil {
		return target{}, err
	}
	t := target{Target: parsed, client: client, dir: dir}
	t.Repo = repo
	if t.PR == 0 && t.RunID == 0 {
		if t.PR, err = provider.BranchPR(ctx, client, provider.BranchPROptions{Dir: dir, FallbackToRecent: !explicit}); err != nil {
			return target{}, err
		}
	}
	return t, nil
}

// checkoutDir is the checkout an operation resolves its PR from: the worktree option, refused
// unless it is a registered project's; else on the CLI the directory the call runs in. explicit
// reports that the caller named it. The checkout must have the selector's expected branch, if
// any, checked out.
func (d Deps) checkoutDir(ctx context.Context, sel Selector) (dir string, explicit bool, err error) {
	dir, explicit, err = d.selectedDir(ctx, strings.TrimSpace(sel.Worktree))
	if err != nil || sel.ExpectedBranch == "" {
		return dir, explicit, err
	}
	if dir == "" {
		return "", false, rejected(errors.New("expected-branch needs a worktree to check the branch in"))
	}
	if err := gavelgit.RequireBranch(dir, sel.ExpectedBranch); err != nil {
		return "", false, entity.NewStatusError(http.StatusConflict, "branch_changed", err.Error())
	}
	return dir, explicit, nil
}

func (d Deps) selectedDir(ctx context.Context, worktree string) (dir string, explicit bool, err error) {
	if worktree != "" {
		if _, err := d.Checkout(ctx, worktree); err != nil {
			if errors.Is(err, projects.ErrUnregisteredCheckout) {
				return "", false, rejected(err)
			}
			return "", false, err
		}
		return filepath.Clean(worktree), true, nil
	}
	if entity.OperationSurfaceFromContext(ctx) != "cli" {
		return "", false, nil
	}
	if dir := clicky.WorkingDirFromContext(ctx); dir != "" {
		return dir, false, nil
	}
	return "", false, errors.New("the CLI call carries no working directory to resolve the PR from")
}

var fullSHA = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

// revision resolves ref (HEAD, a branch, a SHA) in the target's checkout. A target resolved from
// its id alone has no checkout, so only a full commit SHA names a revision there.
func (t target) revision(ctx context.Context, ref string) (string, error) {
	if ref = strings.TrimSpace(ref); ref == "" {
		return "", nil
	}
	if t.dir == "" && !fullSHA.MatchString(ref) {
		return "", rejected(fmt.Errorf("head-sha %q needs a worktree to resolve it in; pass a full commit SHA", ref))
	}
	return provider.Revision(ctx, t.dir, ref)
}

// pr is the target's PR as its provider reports it now, refusing an Actions run target.
func (t target) pr(ctx context.Context) (*model.PRInfo, error) {
	if t.RunID != 0 {
		return nil, rejected(errors.New("an Actions run or job URL names no PR; name the PR"))
	}
	snapshot, err := t.client.Status(ctx, t.PR, model.StatusOptions{})
	if err != nil {
		return nil, err
	}
	if snapshot == nil || snapshot.PR == nil {
		return nil, fmt.Errorf("%s returned no PR #%d", provider.Name(t.client), t.PR)
	}
	return snapshot.PR, nil
}

// get is the PR's status snapshot: its checks and pipeline runs, reviews and review threads.
func (d Deps) get(ctx context.Context, id string) (*model.StatusSnapshot, error) {
	t, err := d.resolve(ctx, id, Selector{})
	if err != nil {
		return nil, err
	}
	if t.RunID != 0 {
		return nil, rejected(errors.New("an Actions run or job URL names no PR; use `pr status` for it"))
	}
	return t.client.Status(ctx, t.PR, model.StatusOptions{Threads: true})
}

// rejected marks an error as the caller's mistake, so HTTP answers 400 rather than 500.
func rejected(err error) error {
	var already *entity.StatusError
	if errors.As(err, &already) {
		return err
	}
	return entity.NewStatusError(http.StatusBadRequest, "invalid_request", err.Error())
}
