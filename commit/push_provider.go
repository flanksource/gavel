// The PR client a push from a checkout whose origin a git connection reaches opens or finds its PR
// with: Azure DevOps, which sets auto-complete on the head pushed, or GitLab, which refuses
// auto-merge; a GitHub origin keeps the default deps.
package commit

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
)

func validatePushProvider(ctx context.Context, opts Options) error {
	client, err := provider.Resolve(provider.Options{WorkDir: opts.WorkDir, Repo: opts.target.repo})
	if err != nil {
		return err
	}
	if client.Kind() == "github" {
		return nil
	}
	if opts.AutoMerge && client.Kind() != "azuredevops" {
		return fmt.Errorf("--auto-merge is not supported for %s", provider.Name(client))
	}
	return client.Preflight(ctx)
}

func providerPushDeps(ctx context.Context, opts Options) (pushDeps, error) {
	deps := defaultPushDeps(ctx, opts)
	if opts.PushBranch != "" && !opts.AutoMerge {
		return deps, nil
	}
	client, err := provider.Resolve(provider.Options{WorkDir: opts.WorkDir, Repo: opts.target.repo})
	if err != nil {
		return deps, err
	}
	if client.Kind() == "github" {
		return deps, nil
	}
	if opts.AutoMerge && client.Kind() != "azuredevops" {
		return deps, fmt.Errorf("--auto-merge is not supported for %s", provider.Name(client))
	}
	deps.markdownPlatform = api.MarkdownPlatformAzureDevOps
	if err := client.Preflight(ctx); err != nil {
		return deps, err
	}
	deps.searchPRs = func(github.Options, github.PRSearchOptions) (github.PRSearchResults, *github.RateLimit, error) {
		prs, err := client.OpenPRs(ctx)
		if err != nil {
			return nil, nil, err
		}
		out := make(github.PRSearchResults, 0, len(prs))
		for _, pr := range prs {
			out = append(out, github.PRListItem{Number: pr.Number, Title: pr.Title, Source: pr.HeadRefName, Target: pr.BaseRefName, URL: pr.URL, State: pr.State})
		}
		return out, nil, nil
	}
	deps.defaultBranch = func(github.Options) (string, error) { return client.DefaultBranch(ctx) }
	deps.createPR = func(_ github.Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
		return client.CreatePR(ctx, in)
	}
	deps.enableAutoMerge = func(_ github.Options, pr *model.CreatePRResult, method string) error {
		head, err := gitRevList(opts.WorkDir, "HEAD", "-1")
		if err != nil {
			return fmt.Errorf("read the head pushed to PR #%d: %w", pr.Number, err)
		}
		return client.MergePR(ctx, pr.Number, model.MergeInput{Method: method, HeadSHA: head[0], Auto: true})
	}
	return deps, nil
}
