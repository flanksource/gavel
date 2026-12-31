// Resolves the PR client of a repository reference or checkout: a sandbox job's, a git connection's
// for Azure DevOps and GitLab, else GitHub's; and checks a PR can be opened through it.
package provider

import (
	"cmp"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/pr/blame"
	"github.com/flanksource/gavel/pr/model"
)

type Options struct {
	WorkDir, Repo, Token string
	// Remote is the git remote pushes target and an empty Repo resolves; empty is origin.
	Remote  string
	Context context.Context
	// TokenSource, when set, is the GitHub client's only credential, as a hosted
	// organization's App installation is.
	TokenSource func() (string, error)
	// Cache keeps the GitHub client's responses: a hosted organization's own, so no
	// other organization is served them. Nil is the shared cache.
	Cache *cache.Store
}

type Client interface {
	Kind() string
	Preflight(context.Context) error
	DefaultBranch(context.Context) (string, error)
	OpenPRs(context.Context) ([]model.PRInfo, error)
	CreatePR(context.Context, model.CreatePRInput) (*model.CreatePRResult, error)
	Status(context.Context, int, model.StatusOptions) (*model.StatusSnapshot, error)
	ResolveThread(context.Context, int, string) error
	MergePR(context.Context, int, model.MergeInput) error
	// ClosePR closes PR number without merging it, leaving comment on it first when set, so a
	// comment that cannot be posted leaves the PR open.
	ClosePR(ctx context.Context, number int, comment string) error
	// ReopenPR reopens closed PR number, then leaves comment on the open PR when set.
	ReopenPR(ctx context.Context, number int, comment string) error
	// ApprovePR approves PR number as the client's identity, with body as the review comment.
	ApprovePR(ctx context.Context, number int, body string) error
	// SetDraft converts PR number to a draft, or marks it ready for review when draft is false.
	SetDraft(ctx context.Context, number int, draft bool) error
	// DisableAutoMerge stops PR number from merging on its own once its requirements pass.
	DisableAutoMerge(ctx context.Context, number int) error
	// UpdateBranch rebases PR number's head branch onto its base, refusing a head that moved
	// from headSHA when it is set.
	UpdateBranch(ctx context.Context, number int, headSHA string) error
	// RerunJobs starts jobs of a finished workflow run again.
	RerunJobs(ctx context.Context, in model.RerunInput) error
	RecommendReviewers(blame.Request) (*blame.Recommendations, error)
}

// Resolve is the PR client for opts' repository. Inside a sandbox job, it is the job's: serve
// answers for the job's PR.
func Resolve(opts Options) (Client, error) {
	if api := inJob(); api != nil {
		return jobClient{api: api}, nil
	}
	repo := opts.Repo
	if repo == "" {
		remote, err := RemoteURL(opts.WorkDir, opts.Remote)
		if err != nil {
			return nil, err
		}
		repo = remote
	}
	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}
	kind, err := ConnectionKind(ctx, repo)
	if err != nil {
		return nil, err
	}
	if kind != "" {
		remote, err := LocalRemote(ctx, kind, repo)
		if err != nil {
			return nil, err
		}
		return NewConnectionClient(remote, ""), nil
	}
	if host, _, ok := repoLocation(repo); ok && !strings.EqualFold(host, "github.com") {
		return nil, fmt.Errorf("repository %s is on %s, which is neither github.com, gitlab.com, Azure DevOps nor a host a gitlab connection names", git.Redact(repo), host)
	}
	repo = strings.TrimPrefix(repo, "git@github.com:")
	repo = strings.TrimSuffix(repo, ".git")
	if strings.Contains(repo, ":") || strings.Contains(repo, "github.com/") {
		parsed, err := github.ParseRepoURL(repo)
		if err != nil {
			return nil, err
		}
		repo = parsed
	}
	if len(strings.Split(repo, "/")) != 2 {
		return nil, fmt.Errorf("unsupported PR repository %q", repo)
	}
	return gitHubClient{opts: github.Options{Context: opts.Context, WorkDir: opts.WorkDir, Repo: repo, Token: opts.Token, TokenSource: opts.TokenSource, Cache: opts.Cache}}, nil
}

func IsAzure(ref string) bool {
	return strings.Contains(ref, "dev.azure.com") || strings.Contains(ref, "visualstudio.com")
}

// RemoteURL is the fetch URL of remote (empty is origin) in the repository at dir.
func RemoteURL(dir, remote string) (string, error) {
	remote = cmp.Or(remote, "origin")
	cmd := exec.Command("git", "remote", "get-url", "--end-of-options", remote)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git remote get-url %s: %w", remote, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func PreflightCreate(ctx context.Context, opts Options) error {
	client, err := Resolve(opts)
	if err != nil {
		return err
	}
	if opts.Repo != "" {
		origin, err := RemoteURL(opts.WorkDir, opts.Remote)
		if err != nil {
			return err
		}
		originClient, err := Resolve(Options{Repo: origin, WorkDir: opts.WorkDir, Token: opts.Token, Context: ctx})
		if err != nil {
			return err
		}
		if client.Kind() != originClient.Kind() {
			return fmt.Errorf("PR repository does not match remote %q; pushes target it", cmp.Or(opts.Remote, "origin"))
		}
		if connection, ok := client.(connectionClient); ok {
			if !sameRepository(connection.remote.URL, originClient.(connectionClient).remote.URL) {
				return fmt.Errorf("%s PR repository does not match remote %q; pushes target it", Name(client), cmp.Or(opts.Remote, "origin"))
			}
		} else if client.(gitHubClient).opts.Repo != originClient.(gitHubClient).opts.Repo {
			return fmt.Errorf("GitHub PR repository does not match remote %q; pushes target it", cmp.Or(opts.Remote, "origin"))
		}
	}
	return client.Preflight(ctx)
}

func CreatePR(ctx context.Context, opts Options, input model.CreatePRInput) (*model.CreatePRResult, error) {
	client, err := Resolve(opts)
	if err != nil {
		return nil, err
	}
	return client.CreatePR(ctx, input)
}
