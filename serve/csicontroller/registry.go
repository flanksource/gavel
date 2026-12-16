package csicontroller

import (
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
)

// Registration is an actor's registered workspace, with the repository's name as a workspace grant
// names it and its default branch.
type Registration struct {
	sandbox.WorkspaceSpec
	ActorUID      uuid.UUID
	Repo          string
	DefaultBranch string
}

// grantRepoName is a repository's name as workspace and proxy grants name it, over repos r and
// orgs o: <org slug>/<name> for a pushed repository, <owner>/<repo> for GitHub's, lowercase.
const grantRepoName = `COALESCE(lower(CASE WHEN r.source = 'push' THEN o.slug || '/' || r.name ELSE r.name END), '')`
