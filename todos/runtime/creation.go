package runtime

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/flanksource/gavel/tenant"
)

// Creation records admission separately from mutable issue details. An empty
// result means creation committed but admission has not been confirmed.
type Creation struct {
	ID     string
	Hash   string
	Result string
}

// CreationKey scopes a caller's key to this workspace and the requesting user.
func (p *Provider) CreationKey(ctx context.Context, key string) (string, error) {
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return "", err
	}
	scoped := fmt.Sprintf("%s/%s/%s", p.workspace.ID, scope.UserID, key)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(scoped))), nil
}

func (p *Provider) FindCreation(ctx context.Context, key string) (Creation, error) {
	var created Creation
	err := p.db.WithContext(ctx).Raw(`
        SELECT id::text, create_hash AS hash, COALESCE(create_result::text, '') AS result
        FROM todo_issues WHERE workspace_id = ? AND create_key = ?`, p.workspace.ID, key).Scan(&created).Error
	return created, err
}

func (p *Provider) CompleteCreation(ctx context.Context, key, id string, result []byte) error {
	tx := p.db.WithContext(ctx).Exec(`UPDATE todo_issues SET create_result = ?::jsonb
        WHERE workspace_id = ? AND create_key = ? AND id = ? AND create_result IS NULL`, string(result), p.workspace.ID, key, id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected != 1 {
		return fmt.Errorf("missing or completed creation for TODO %s", id)
	}
	return nil
}
