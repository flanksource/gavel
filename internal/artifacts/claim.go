package artifacts

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ClaimRequest names an organization's artifacts by their refs, and the owner that claims them.
type ClaimRequest struct {
	Org       uuid.UUID
	Kind      string
	Refs      []string
	OwnerKind string
	OwnerID   string
}

// ClaimExisting gives the refs that exist in the organization an owner and stops them
// expiring. Unlike artifact.Store.Claim it skips refs the organization never stored, as a link
// pasted from another gavel names, and runs in tx, so a save that rolls back claims nothing.
func ClaimExisting(tx *gorm.DB, req ClaimRequest) error {
	if len(req.Refs) == 0 {
		return nil
	}
	if err := tx.Exec(`UPDATE artifacts SET expires_at = NULL, owner_kind = ?, owner_id = ?, updated_at = now()
		WHERE tenant_id = ? AND kind = ? AND ref IN ?`,
		req.OwnerKind, req.OwnerID, req.Org, req.Kind, req.Refs).Error; err != nil {
		return fmt.Errorf("claim %s %v for %s %s: %w", req.Kind, req.Refs, req.OwnerKind, req.OwnerID, err)
	}
	return nil
}
