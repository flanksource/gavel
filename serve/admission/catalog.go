package admission

import (
	"context"
	"errors"
	"fmt"

	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"gorm.io/gorm"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// DBCatalog reads repositories and runs from gavel serve's database, named as workspace grants
// name them (sandbox.GrantRepoName).
type DBCatalog struct {
	DB *gorm.DB
}

// Repository leaves out a repository nothing grants any more: its git connection was deleted, or its
// GitHub installation is suspended.
func (c DBCatalog) Repository(ctx context.Context, org uuid.UUID, name string) (Repository, error) {
	var orgs int64
	if err := c.DB.WithContext(ctx).Raw(`SELECT count(*) FROM orgs WHERE id = ?`, org).Scan(&orgs).Error; err != nil {
		return Repository{}, fmt.Errorf("read organization %s: %w", org, err)
	}
	if orgs == 0 {
		return Repository{}, ErrUnknownOrg
	}
	var repos []Repository
	if err := c.DB.WithContext(ctx).Raw(`
		SELECT `+sandbox.GrantRepoName+` AS name, r.default_branch
		FROM repos r JOIN orgs o ON o.id = r.org_id
		LEFT JOIN github_installations i ON i.id = r.installation_id AND i.org_id = r.org_id
		WHERE r.org_id = ? AND `+sandbox.GrantRepoName+` = ?
			AND (r.source = 'push' OR r.connection_id IS NOT NULL OR (r.source = 'github' AND i.suspended_at IS NULL))
		LIMIT 2`, org, name).Scan(&repos).Error; err != nil {
		return Repository{}, fmt.Errorf("read repository %s of organization %s: %w", name, org, err)
	}
	switch len(repos) {
	case 0:
		return Repository{}, ErrUnknownRepository
	case 1:
		return repos[0], nil
	default:
		return Repository{}, fmt.Errorf("organization %s has more than one repository named %s", org, name)
	}
}

func (c DBCatalog) Run(ctx context.Context, org, run uuid.UUID) (RunSource, error) {
	var row struct{ Name, DefaultBranch, Kind, Ref, SHA string }
	result := c.DB.WithContext(ctx).Raw(`
		SELECT COALESCE(`+sandbox.GrantRepoName+`, '') AS name, r.default_branch, sr.kind, sr.ref, sr.sha
		FROM sandbox_runs sr JOIN repos r ON r.id = sr.repo_id AND r.org_id = sr.org_id JOIN orgs o ON o.id = sr.org_id
		WHERE sr.id = ? AND sr.org_id = ?`, run, org).Scan(&row)
	if result.Error != nil {
		return RunSource{}, fmt.Errorf("read run %s of organization %s: %w", run, org, result.Error)
	}
	if result.RowsAffected == 0 {
		return RunSource{}, ErrUnknownRun
	}
	return RunSource{Repository: Repository{Name: row.Name, DefaultBranch: row.DefaultBranch}, Kind: row.Kind, Ref: row.Ref, SHA: row.SHA}, nil
}

// KubeNamespaces reads namespace labels through the Kubernetes API.
type KubeNamespaces struct {
	Client kubernetes.Interface
}

func (n KubeNamespaces) OrgLabel(ctx context.Context, namespace string) (string, error) {
	ns, err := n.Client.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return "", errors.New("namespace not found")
	}
	if err != nil {
		return "", err
	}
	return ns.Labels[NamespaceLabelOrg], nil
}
