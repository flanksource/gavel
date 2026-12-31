// Pull requests a branch is the head of: opening one, and finding the one already open.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

type repoInfo struct {
	DefaultBranch string `json:"default_branch"`
}

// DefaultBranch returns the repo's default branch (e.g. "main") via REST.
func DefaultBranch(opts Options) (string, error) {
	token, err := opts.token()
	if err != nil {
		return "", err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return "", err
	}
	repo, err = repoAPIPath(repo)
	if err != nil {
		return "", err
	}

	request := resource.Request{Name: "default-branches", Scope: opts.readScope(token), ID: repo, TTL: 30 * time.Second}
	return resource.Read(opts.context(), request, func(ctx resource.LoadContext) (string, error) {
		resp, err := restGet(ctx, token, "/repos/"+repo, "")
		if err != nil {
			return "", fmt.Errorf("fetch repo %s: %w", repo, err)
		}
		var info repoInfo
		if err := json.Unmarshal(resp, &info); err != nil {
			return "", fmt.Errorf("parse repo response: %w", err)
		}
		if info.DefaultBranch == "" {
			return "", fmt.Errorf("repo %s: empty default_branch in response", repo)
		}
		return info.DefaultBranch, nil
	})
}

// CreatePR opens a pull request against the resolved repo. Base defaults to
// the repo's default branch when empty.
func CreatePR(opts Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
	if strings.TrimSpace(in.Title) == "" {
		return nil, fmt.Errorf("CreatePR: Title is required")
	}
	if strings.TrimSpace(in.Head) == "" {
		return nil, fmt.Errorf("CreatePR: Head branch is required")
	}

	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, err
	}

	base := in.Base
	if base == "" {
		base, err = DefaultBranch(opts)
		if err != nil {
			return nil, fmt.Errorf("resolve default branch: %w", err)
		}
	}

	payload := map[string]any{
		"title": in.Title,
		"head":  in.Head,
		"base":  base,
		"body":  in.Body,
		"draft": in.Draft,
	}

	client := newClient(token).Header("Content-Type", "application/json")
	resp, err := client.R(context.Background()).Post(
		fmt.Sprintf("%s/repos/%s/pulls", githubAPIBase(), repo), payload,
	)
	if err != nil {
		return nil, fmt.Errorf("create PR on %s: %w", repo, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read create-PR response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("create PR on %s: HTTP %d: %s", repo, resp.StatusCode, string(body))
	}

	var out model.CreatePRResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("parse create-PR response: %w", err)
	}
	out.Base = base
	return &out, nil
}

type openPRRead struct {
	PR   *model.CreatePRResult
	Base string
}

// OpenPRFrom is the open pull request whose head is branch of the resolved repo, or nil when none
// is. GitHub keeps one open PR per head and base, and a run's branch lands to one base.
func OpenPRFrom(opts Options, branch string) (*model.CreatePRResult, error) {
	if strings.TrimSpace(branch) == "" {
		return nil, fmt.Errorf("head branch is required")
	}
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, err
	}
	owner, _, _ := strings.Cut(repo, "/")
	path, err := repoAPIPath(repo)
	if err != nil {
		return nil, err
	}
	query := url.Values{"head": {owner + ":" + branch}, "state": {"open"}}
	request := resource.Request{Name: "open-pull-requests", Scope: opts.readScope(token), ID: path + ":" + branch, TTL: 5 * time.Second, Force: true}
	result, err := resource.Read(opts.context(), request, func(ctx resource.LoadContext) (openPRRead, error) {
		return readOpenPR(ctx, token, "/repos/"+path+"/pulls?"+query.Encode())
	})
	if err != nil {
		return nil, fmt.Errorf("list the open PRs from %s on %s: %w", branch, repo, err)
	}
	if result.PR != nil {
		result.PR.Base = result.Base
	}
	return result.PR, nil
}

func readOpenPR(ctx resource.LoadContext, token, path string) (openPRRead, error) {
	body, err := restGet(ctx, token, path, "")
	if err != nil {
		return openPRRead{}, err
	}
	var pulls []struct {
		model.CreatePRResult
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
	}
	if err := json.Unmarshal(body, &pulls); err != nil {
		return openPRRead{}, fmt.Errorf("parse open pull requests: %w", err)
	}
	if pulls == nil {
		return openPRRead{}, fmt.Errorf("open pull requests response must be an array")
	}
	if len(pulls) == 0 {
		return openPRRead{}, nil
	}
	return openPRRead{PR: &pulls[0].CreatePRResult, Base: pulls[0].Base.Ref}, nil
}
