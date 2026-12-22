// Gives runs their organization's shared caches: a volume of them at CacheMount, which gavel-proxy
// serves to the Substrate actor each run registers with it.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/google/uuid"
)

// CacheProxy is gavel-proxy, which serves runs' cache volumes.
type CacheProxy interface {
	// Sync gives gavel-proxy org's limits, without which it serves org no volume.
	Sync(ctx context.Context, org uuid.UUID) error
	// RegisterActor gives gavel-proxy the cache grant of the actor grant names, without which the
	// actor can't start.
	RegisterActor(ctx context.Context, grant proxygrant.WorkspaceGrant) error
}

// cacheEnv points a run's tools at their stores of the cache volume. pnpm 11 reads pnpm_config_*,
// older releases npm_config_*.
var cacheEnv = map[string]string{
	"GOMODCACHE":                              CacheMount + "/go-mod",
	"GOCACHE":                                 CacheMount + "/go-build",
	"GOLANGCI_LINT_CACHE":                     CacheMount + "/golangci-lint",
	"pnpm_config_store_dir":                   CacheMount + "/pnpm",
	"npm_config_store_dir":                    CacheMount + "/pnpm",
	"pnpm_config_package_import_method":       "copy",
	"npm_config_package_import_method":        "copy",
	"pnpm_config_enable_global_virtual_store": "false",
	"npm_config_enable_global_virtual_store":  "false",
}

// withCache gives recorded, run id of spec in org that is about to start, its organization's
// caches. A run that can't have them goes without, which its events say, with why. A sticky
// sandbox keeps its own.
func (d *Dispatcher) withCache(ctx context.Context, id, org uuid.UUID, spec RunSpec, recorded *recordedRun) {
	if d.Cache == nil || d.Templates == nil || recorded.sandbox != nil {
		return
	}
	if err := d.mountCache(ctx, id, org, spec, recorded); err != nil {
		if err := d.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message) VALUES (?, 'gavel', 'cache', ?)`,
			id, "running without the shared cache: "+err.Error()).Error; err != nil {
			logger.Warnf("record that sandbox run %s has no cache: %v", id, err)
		}
	}
}

// mountCache moves recorded to its organization's template with the cache, once gavel-proxy can
// serve it. It leaves recorded as it is when it fails.
func (d *Dispatcher) mountCache(ctx context.Context, id, org uuid.UUID, spec RunSpec, recorded *recordedRun) error {
	grant, err := d.cacheGrant(ctx, id, org, spec)
	if err != nil {
		return err
	}
	if err := d.Cache.Sync(ctx, org); err != nil {
		return err
	}
	template, err := d.Templates.ResolveWithCache(ctx, org)
	if err != nil {
		return err
	}
	if template.Size != recorded.template.Size {
		return errors.New("the organization's sandbox size changed while the run waited, and it was admitted at the size before")
	}
	if err := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET template = ? WHERE id = ?`),
		template.Name, id, "cache", "mounting the organization's caches at "+CacheMount).Error; err != nil {
		return fmt.Errorf("record the run's template: %w", err)
	}
	recorded.template = template
	if recorded.env == nil {
		recorded.env = make(map[string]string)
	}
	maps.Copy(recorded.env, cacheEnv)
	recorded.beforeEnvironment = func(ctx context.Context, actorUID string) error {
		grant.Actor = &proxygrant.WorkspaceActor{UID: actorUID}
		return d.Cache.RegisterActor(ctx, grant)
	}
	return nil
}

// cacheGrant is the grant of run id of spec in org to its organization's caches, for an actor it
// doesn't name yet.
func (d *Dispatcher) cacheGrant(ctx context.Context, id, org uuid.UUID, spec RunSpec) (proxygrant.WorkspaceGrant, error) {
	var repo struct{ Name, DefaultBranch string }
	result := d.DB.WithContext(ctx).Raw(`SELECT COALESCE(`+GrantRepoName+`, '') AS name, r.default_branch
		FROM repos r JOIN orgs o ON o.id = r.org_id WHERE r.id = ? AND r.org_id = ?`, spec.RepoID, org).Scan(&repo)
	if result.Error != nil {
		return proxygrant.WorkspaceGrant{}, fmt.Errorf("read the run's repository: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return proxygrant.WorkspaceGrant{}, fmt.Errorf("%w: organization %s has no repository %s", ErrRepoNotFound, org, spec.RepoID)
	}
	if !proxygrant.IsRepositoryName(repo.Name) {
		return proxygrant.WorkspaceGrant{}, fmt.Errorf("gavel-proxy serves repositories named <owner>/<repo>, not %q", repo.Name)
	}
	token, err := SignSourceToken(RunTokenOptions{Key: d.TokenKey, Run: id, Org: org, Expires: time.Now().Add(d.RunLifetime())})
	if err != nil {
		return proxygrant.WorkspaceGrant{}, err
	}
	return proxygrant.WorkspaceGrant{
		Org: org.String(), Repo: repo.Name, Run: id.String(), RunToken: token, Profile: proxygrant.ProfileCache,
		Publish: proxygrant.PublishStores(proxygrant.Publication{Kind: spec.Kind, Ref: spec.Ref}, repo.DefaultBranch),
	}, nil
}
