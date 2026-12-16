// Package csicontroller is serve's CSI controller for gavel-proxy's driver, workspace.gavel.dev:
// Substrate calls it to create, publish and delete each actor's workspace and cache volumes, which
// it answers from the registry of what each actor's volumes serve, signing a workspace grant the
// node plugin materializes the volume from. It also serves the node plugin's source and volume
// status endpoints.
package csicontroller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ErrUnknownActor is an actor UID no workspace was registered under.
var ErrUnknownActor = errors.New("no workspace is registered for actor")

// Registry records what each actor's workspace volumes serve, and the volumes Substrate created.
type Registry struct {
	DB *gorm.DB
}

// Register records spec under actorUID, before the actor first resumes. Registering the same spec
// again is a no-op; another spec under the same UID is refused.
func (r Registry) Register(ctx context.Context, actorUID string, spec sandbox.WorkspaceSpec) error {
	uid, err := uuid.Parse(actorUID)
	if err != nil {
		return fmt.Errorf("register the workspace of actor %q: its UID isn't a UUID", actorUID)
	}
	if err := spec.Validate(); err != nil {
		return fmt.Errorf("register the workspace of actor %s: %w", uid, err)
	}
	links, err := json.Marshal(nonNil(spec.Links))
	if err != nil {
		return fmt.Errorf("register the workspace of actor %s: %w", uid, err)
	}
	var ref *string
	if spec.Ref != "" {
		ref = &spec.Ref
	}
	result := r.DB.WithContext(ctx).Exec(`INSERT INTO workspace_actors (actor_uid, org_id, repo_id, ref, run_id, links, shared, interactive)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (actor_uid) DO NOTHING`, uid, spec.Org, spec.RepoID, ref, spec.Run, string(links), spec.Shared, spec.Interactive)
	if result.Error != nil {
		return fmt.Errorf("register the workspace of actor %s: %w", uid, result.Error)
	}
	if result.RowsAffected == 1 {
		return nil
	}
	registered, err := r.Actor(ctx, uid)
	if err != nil {
		return err
	}
	if !sameSpec(registered.WorkspaceSpec, spec) {
		return fmt.Errorf("actor %s already has another workspace registered: repository %s, ref %q", uid, registered.RepoID, registered.Ref)
	}
	return nil
}

// Registration is an actor's registered workspace, with the repository's name as a workspace grant
// names it and its default branch.
type Registration struct {
	sandbox.WorkspaceSpec
	ActorUID      uuid.UUID
	Repo          string
	DefaultBranch string
}

// Actor is the workspace registered under uid, or ErrUnknownActor.
func (r Registry) Actor(ctx context.Context, uid uuid.UUID) (Registration, error) {
	var row struct {
		OrgID, RepoID       uuid.UUID
		Ref                 *string
		RunID               *uuid.UUID
		Links               string
		Shared, Interactive bool
		Repo                string
		DefaultBranch       string
	}
	result := r.DB.WithContext(ctx).Raw(`SELECT a.org_id, a.repo_id, a.ref, a.run_id, a.links::text AS links, a.shared,a.interactive,
			`+grantRepoName+` AS repo, r.default_branch
		FROM workspace_actors a JOIN repos r ON r.id = a.repo_id AND r.org_id = a.org_id JOIN orgs o ON o.id = a.org_id
		WHERE a.actor_uid = ?`, uid).Scan(&row)
	if result.Error != nil {
		return Registration{}, fmt.Errorf("read the workspace of actor %s: %w", uid, result.Error)
	}
	if result.RowsAffected == 0 {
		return Registration{}, fmt.Errorf("%w %s", ErrUnknownActor, uid)
	}
	reg := Registration{ActorUID: uid, Repo: row.Repo, DefaultBranch: row.DefaultBranch, WorkspaceSpec: sandbox.WorkspaceSpec{
		Org: row.OrgID, RepoID: row.RepoID, Run: row.RunID, Shared: row.Shared, Interactive: row.Interactive,
	}}
	if row.Ref != nil {
		reg.Ref = *row.Ref
	}
	if err := json.Unmarshal([]byte(row.Links), &reg.Links); err != nil {
		return Registration{}, fmt.Errorf("read the links of actor %s's workspace: %w", uid, err)
	}
	return reg, nil
}

// grantRepoName is a repository's name as workspace and proxy grants name it, over repos r and
// orgs o: <org slug>/<name> for a pushed repository, <owner>/<repo> for GitHub's, lowercase.
const grantRepoName = `COALESCE(lower(CASE WHEN r.source = 'push' THEN o.slug || '/' || r.name ELSE r.name END), '')`

func sameSpec(a, b sandbox.WorkspaceSpec) bool {
	encodedA, errA := json.Marshal(normalized(a))
	encodedB, errB := json.Marshal(normalized(b))
	return errA == nil && errB == nil && string(encodedA) == string(encodedB)
}

func normalized(spec sandbox.WorkspaceSpec) sandbox.WorkspaceSpec {
	spec.Links = nonNil(spec.Links)
	return spec
}

func nonNil(links []sandbox.WorkspaceLink) []sandbox.WorkspaceLink {
	if links == nil {
		return []sandbox.WorkspaceLink{}
	}
	return links
}
