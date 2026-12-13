package proxygrant

import (
	"context"
	"database/sql"
	"fmt"
	"math"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/budget"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type store struct {
	db      *gorm.DB
	members *api.Members
	issuer  string
}

type policy struct {
	Version               int64
	ConcurrentJobs        int
	ConcurrentWarms       int
	JobTimeoutSeconds     int
	MaxTemplates          int
	MaxTemplateAgeSeconds int
	AllowCachePublish     bool
}

func (s store) entitlement(ctx context.Context, req request) (entitlement, error) {
	var owner struct {
		ID          uuid.UUID
		ClerkUserID string
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT u.id, u.clerk_user_id FROM user_ssh_keys k JOIN users u ON u.id = k.user_id
		WHERE k.fingerprint = ? AND u.issuer = ?`, req.SSHFingerprint, s.issuer).Scan(&owner).Error; err != nil {
		return entitlement{}, fmt.Errorf("read registered SSH key owner: %w", err)
	}
	if owner.ID == uuid.Nil {
		return entitlement{}, errDenied
	}
	orgs, err := s.members.Orgs(ctx, owner.ClerkUserID)
	if err != nil {
		return entitlement{}, fmt.Errorf("refresh SSH key owner's memberships: %w", err)
	}
	if len(orgs) == 0 {
		return entitlement{}, errDenied
	}
	var grant entitlement
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scope, err := s.repositoryPolicy(tx, req, owner.ID)
		if err != nil {
			return err
		}
		applied, err := (budget.Store{DB: tx}).List(ctx, scope.OrgID)
		if err != nil {
			return err
		}
		limits, err := scope.Policy.limits(applied)
		if err != nil {
			return err
		}
		permissions := []string{"workspace:create", "workspace:exec", "cache:read"}
		if scope.Policy.AllowCachePublish && scope.TrustedPublisher {
			permissions = append(permissions, "cache:publish", "template:warm")
		}
		grant = entitlement{Org: scope.OrgID, User: owner.ID, Permissions: permissions, PolicyVersion: scope.Policy.Version, Limits: limits}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return grant, err
}

type repositoryEntitlement struct {
	OrgID            uuid.UUID
	Policy           policy `gorm:"embedded"`
	TrustedPublisher bool
}

func (s store) repositoryPolicy(db *gorm.DB, req request, owner uuid.UUID) (repositoryEntitlement, error) {
	var matches []struct {
		RepoID, OrgID, KeyID uuid.UUID
	}
	if err := db.Raw(`
		SELECT r.id AS repo_id, r.org_id, k.id AS key_id
		FROM user_ssh_keys k
		JOIN org_memberships m ON m.user_id = k.user_id
		JOIN orgs o ON o.id = m.org_id
		JOIN repos r ON r.org_id = o.id
		LEFT JOIN github_installations i ON i.id = r.installation_id AND i.org_id = r.org_id
		WHERE k.user_id = ? AND k.fingerprint = ? AND o.issuer = ? AND (
			(r.source = 'push' AND lower(o.slug || '/' || r.name) = ?)
			OR (r.source = 'github' AND lower(r.name) = ? AND i.id IS NOT NULL AND i.suspended_at IS NULL)
		)
		LIMIT 2`, owner, req.SSHFingerprint, s.issuer, req.Repository, req.Repository).Scan(&matches).Error; err != nil {
		return repositoryEntitlement{}, fmt.Errorf("look up a repository in the SSH key owner's organizations: %w", err)
	}
	if len(matches) != 1 {
		return repositoryEntitlement{}, errDenied
	}
	match := matches[0]
	var scope repositoryEntitlement
	result := db.Raw(`
		SELECT p.org_id, p.version, p.concurrent_jobs, p.concurrent_warms, p.job_timeout_seconds,
			p.max_templates, p.max_template_age_seconds, p.allow_cache_publish,
			EXISTS (SELECT FROM proxy_publisher_keys WHERE repo_id = ? AND key_id = ?) AS trusted_publisher
		FROM org_proxy_policies p WHERE p.org_id = ?`, match.RepoID, match.KeyID, match.OrgID).Scan(&scope)
	if result.Error != nil {
		return repositoryEntitlement{}, fmt.Errorf("read organization proxy policy: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return repositoryEntitlement{}, errDenied
	}
	return scope, nil
}

func (p policy) limits(budgets []budget.Budget) (limits, error) {
	var cap limits
	for _, b := range budgets {
		if b.Kind != budget.Concurrent {
			continue
		}
		var converted float64
		var value *int64
		switch b.Resource {
		case budget.CPU:
			converted = b.Amount * 1000
			value = &cap.CPUMillicores
		case budget.Memory:
			converted = b.Amount * (1 << 30)
			value = &cap.MemoryBytes
		case budget.Storage:
			converted = b.Amount * (1 << 30)
			value = &cap.StorageBytes
		default:
			continue
		}
		if !(converted >= 1 && converted < float64(math.MaxInt64)) {
			return limits{}, fmt.Errorf("concurrent %s budget %v cannot be represented in the proxy grant", b.Resource, b.Amount)
		}
		*value = int64(converted)
	}
	if cap.CPUMillicores == 0 || cap.MemoryBytes == 0 || cap.StorageBytes == 0 {
		return limits{}, errDenied
	}
	if p.Version <= 0 || p.ConcurrentJobs <= 0 || p.ConcurrentWarms <= 0 || p.JobTimeoutSeconds <= 0 ||
		p.MaxTemplates <= 0 || p.MaxTemplateAgeSeconds <= 0 {
		return limits{}, fmt.Errorf("organization proxy policy version %d has nonpositive limits", p.Version)
	}
	cap.ConcurrentJobs, cap.ConcurrentWarms, cap.JobTimeoutSeconds = p.ConcurrentJobs, p.ConcurrentWarms, p.JobTimeoutSeconds
	cap.MaxTemplates, cap.MaxTemplateAgeSeconds = p.MaxTemplates, p.MaxTemplateAgeSeconds
	return cap, nil
}
