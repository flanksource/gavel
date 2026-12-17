package provider

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/azuredevops"
	"github.com/flanksource/gavel/forge"
	"github.com/flanksource/gavel/github"
)

// Target is what a PR reference names: a PR, or a GitHub Actions run or job (RunID set). An empty
// Repo is the checkout's origin, and PR 0 with no RunID the PR of the checkout's branch.
type Target struct {
	Repo  string
	PR    int
	RunID int64
	JobID int64
}

// ParseTarget parses every PR reference gavel accepts: "" (the checkout's branch PR), a number,
// "#12", "owner/repo#12", a GitHub, Azure DevOps or GitLab PR URL, or a GitHub Actions run or
// job URL.
func ParseTarget(ref string) (Target, error) {
	ref = strings.TrimSpace(ref)
	switch {
	case ref == "":
		return Target{}, nil
	case IsAzure(ref):
		repo, number, err := azuredevops.ParsePRURL(ref)
		if err != nil {
			return Target{}, err
		}
		return Target{Repo: repo.URL(), PR: number}, nil
	case strings.Contains(ref, "/actions/runs/"):
		repo, runID, jobID, err := github.ParseRunURL(ref)
		if err != nil {
			return Target{}, err
		}
		return Target{Repo: repo, RunID: runID, JobID: jobID}, nil
	}
	if pr, err := forge.ParsePullRequestURL(ref); err == nil && pr.Provider == models.ConnectionTypeGitlab {
		return Target{Repo: pr.Repo, PR: pr.Number}, nil
	}
	repo, number, err := ParseRef(ref)
	return Target{Repo: repo, PR: number}, err
}

// ParseRef parses a GitHub PR reference: a bare number, "#12", "owner/repo#12", or a PR URL. An
// empty repo means the working directory's origin.
func ParseRef(ref string) (repo string, number int, err error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", 0, fmt.Errorf("empty PR reference")
	}
	if isURL(trimmed) {
		repo, number, err = github.ParsePRURL(trimmed)
		if err != nil {
			return "", 0, fmt.Errorf("invalid PR URL %q: %w", ref, err)
		}
		return repo, number, nil
	}
	numberPart := strings.TrimPrefix(trimmed, "#")
	if idx := strings.Index(trimmed, "#"); idx > 0 {
		if repo, err = repoOf(trimmed[:idx]); err != nil {
			return "", 0, err
		}
		numberPart = trimmed[idx+1:]
	}
	number, err = strconv.Atoi(numberPart)
	if err != nil || number <= 0 {
		return "", 0, fmt.Errorf("expected a PR number, #number, owner/repo#number, or PR URL, got %q", ref)
	}
	return repo, number, nil
}

// repoOf is the owner/repo a reference's repository part names: a repository URL, or owner/repo.
func repoOf(part string) (string, error) {
	if isURL(part) {
		return github.ParseRepoURL(part)
	}
	if len(strings.Split(part, "/")) != 2 {
		return "", fmt.Errorf("expected owner/repo before #, got %q", part)
	}
	return part, nil
}

func isURL(ref string) bool {
	return strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "github.com/")
}
