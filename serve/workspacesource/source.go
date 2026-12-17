package workspacesource

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
)

// source is the git directory and revision grant checks out: its run's snapshot, its run token
// verified, or its ref of its repository, resolved through the organization's repository source.
func (e *Endpoints) source(r *http.Request, grant proxygrant.WorkspaceGrant) (string, string, error) {
	org := uuid.MustParse(grant.Org)
	repo, err := e.repo(r, org, grant.Repo)
	if err != nil {
		return "", "", err
	}
	rev := grant.Ref
	if grant.Run != "" {
		if rev, err = e.runCommit(r, org, repo, grant); err != nil {
			return "", "", err
		}
	}
	gitDir, err := e.Sources.GitDir(r.Context(), repo)
	if err != nil {
		return "", "", fmt.Errorf("read repository %s: %w", grant.Repo, err)
	}
	return gitDir, rev, nil
}

const grantRepoName = `lower(CASE WHEN r.source = 'push' THEN o.slug || '/' || r.name ELSE r.name END)`

// repo is org's repository named as grants name it.
func (e *Endpoints) repo(r *http.Request, org uuid.UUID, name string) (sandbox.Repo, error) {
	var repos []sandbox.Repo
	if err := e.DB.WithContext(r.Context()).Raw(`SELECT r.id, r.org_id AS org, r.source, r.name,
			COALESCE(r.github_repo_id, 0) AS git_hub_repo_id, COALESCE(r.installation_id, 0) AS installation_id
		FROM repos r JOIN orgs o ON o.id = r.org_id WHERE r.org_id = ? AND `+grantRepoName+` = ? LIMIT 2`, org, name).Scan(&repos).Error; err != nil {
		return sandbox.Repo{}, fmt.Errorf("find repository %s of organization %s: %w", name, org, err)
	}
	switch len(repos) {
	case 0:
		return sandbox.Repo{}, sourceError{http.StatusNotFound, fmt.Errorf("organization %s has no repository %s", org, name)}
	case 1:
		return repos[0], nil
	default:
		return sandbox.Repo{}, sourceError{http.StatusConflict, fmt.Errorf("organization %s has more than one repository named %s", org, name)}
	}
}

// runCommit is the commit grant's run checks out, once its run token is verified for that run of
// org's repo.
func (e *Endpoints) runCommit(r *http.Request, org uuid.UUID, repo sandbox.Repo, grant proxygrant.WorkspaceGrant) (string, error) {
	token, err := sandbox.VerifyRunToken(sandbox.VerifyRunTokenOptions{Key: e.TokenKey, Token: grant.RunToken, Now: time.Now()})
	if err != nil {
		return "", sourceError{http.StatusUnauthorized, err}
	}
	if token.Run.String() != grant.Run || token.Org != org {
		return "", sourceError{http.StatusForbidden, fmt.Errorf("the grant's run token is for run %s of organization %s, not run %s of %s", token.Run, token.Org, grant.Run, org)}
	}
	if !token.Scope.Allows(sandbox.SourceScope) {
		return "", sourceError{http.StatusForbidden, fmt.Errorf("the grant's run token has scope %s, which doesn't allow the run's source", token.Scope)}
	}
	run, err := sandbox.LoadRun(r.Context(), e.DB, token.Run)
	if errors.Is(err, sandbox.ErrRunNotFound) {
		return "", sourceError{http.StatusNotFound, err}
	}
	if err != nil {
		return "", err
	}
	if run.Org != org || run.Spec.RepoID != repo.ID {
		return "", sourceError{http.StatusForbidden, fmt.Errorf("run %s is not of repository %s", run.ID, grant.Repo)}
	}
	if run.Spec.SHA != "" {
		return run.Spec.SHA, nil
	}
	if run.Spec.Ref == "" {
		return "", sourceError{http.StatusNotFound, fmt.Errorf("run %s names no commit", run.ID)}
	}
	return run.Spec.Ref, nil
}
