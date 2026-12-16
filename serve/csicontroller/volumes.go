package csicontroller

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrVolumeNotFound is a volume id the controller never created.
	ErrVolumeNotFound = errors.New("workspace volume not found")
	// ErrVolumeDeleted is a volume Substrate already deleted.
	ErrVolumeDeleted = errors.New("workspace volume is deleted")
	// ErrPublishedElsewhere refuses publishing a volume to a node other than the one its data is on.
	ErrPublishedElsewhere = errors.New("workspace volume lives on another node")
)

// Volume is a CSI volume created for a registered actor: its workspace or its cache.
type Volume struct {
	ID       string
	ActorUID uuid.UUID
	Name     string
	Profile  string
}

type volumeRow struct {
	ActorUID  uuid.UUID
	Name      string
	Profile   string
	Node      *string
	DeletedAt *time.Time
}

// CreateVolume records volume. Recording it again is a no-op; another volume under its id, or one
// already deleted, is refused.
func (r Registry) CreateVolume(ctx context.Context, volume Volume) error {
	result := r.DB.WithContext(ctx).Exec(`INSERT INTO workspace_volumes (id, actor_uid, name, profile) VALUES (?, ?, ?, ?)
		ON CONFLICT (id) DO NOTHING`, volume.ID, volume.ActorUID, volume.Name, volume.Profile)
	if result.Error != nil {
		return fmt.Errorf("record workspace volume %s: %w", volume.ID, result.Error)
	}
	if result.RowsAffected == 1 {
		return nil
	}
	row, err := r.volume(ctx, volume.ID)
	if err != nil {
		return err
	}
	switch {
	case row.DeletedAt != nil:
		return fmt.Errorf("%w: %s was deleted at %s", ErrVolumeDeleted, volume.ID, row.DeletedAt.UTC().Format(time.RFC3339))
	case row.ActorUID != volume.ActorUID || row.Name != volume.Name || row.Profile != volume.Profile:
		return fmt.Errorf("workspace volume %s already exists as volume %s of actor %s with profile %s", volume.ID, row.Name, row.ActorUID, row.Profile)
	}
	return nil
}

// Publish records that volume id is on node: its first publish places it there, and a publish to
// any other node is refused with ErrPublishedElsewhere, naming both.
func (r Registry) Publish(ctx context.Context, id, node string) error {
	result := r.DB.WithContext(ctx).Exec(`UPDATE workspace_volumes SET node = ?
		WHERE id = ? AND deleted_at IS NULL AND (node IS NULL OR node = ?)`, node, id, node)
	if result.Error != nil {
		return fmt.Errorf("publish workspace volume %s to node %s: %w", id, node, result.Error)
	}
	if result.RowsAffected == 1 {
		return nil
	}
	row, err := r.volume(ctx, id)
	if err != nil {
		return err
	}
	if row.DeletedAt != nil {
		return fmt.Errorf("publish workspace volume %s to node %s: %w", id, node, ErrVolumeDeleted)
	}
	if row.Node == nil {
		return fmt.Errorf("publish workspace volume %s to node %s: it changed while it was published; retry", id, node)
	}
	return fmt.Errorf("publish workspace volume %s to node %s: %w: its data is on node %s", id, node, ErrPublishedElsewhere, *row.Node)
}

// DeleteVolume records volume id deleted, keeping when it first was. An id never created is
// already deleted.
func (r Registry) DeleteVolume(ctx context.Context, id string) error {
	if err := r.DB.WithContext(ctx).Exec(`UPDATE workspace_volumes SET deleted_at = COALESCE(deleted_at, now()) WHERE id = ?`, id).Error; err != nil {
		return fmt.Errorf("delete workspace volume %s: %w", id, err)
	}
	return nil
}

// Deleted is which of ids node may drop: those deleted, never created, or placed on another node.
func (r Registry) Deleted(ctx context.Context, node string, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	var live []string
	if err := r.DB.WithContext(ctx).Raw(`SELECT id FROM workspace_volumes
		WHERE id IN ? AND deleted_at IS NULL AND (node IS NULL OR node = ?)`, ids, node).Scan(&live).Error; err != nil {
		return nil, fmt.Errorf("read the status of node %s's workspace volumes: %w", node, err)
	}
	deleted := []string{}
	for _, id := range ids {
		if !slices.Contains(live, id) && !slices.Contains(deleted, id) {
			deleted = append(deleted, id)
		}
	}
	return deleted, nil
}

func (r Registry) volume(ctx context.Context, id string) (volumeRow, error) {
	var row volumeRow
	result := r.DB.WithContext(ctx).Raw(`SELECT actor_uid, name, profile, node, deleted_at FROM workspace_volumes WHERE id = ?`, id).Scan(&row)
	if result.Error != nil {
		return volumeRow{}, fmt.Errorf("read workspace volume %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return volumeRow{}, fmt.Errorf("%w: %s", ErrVolumeNotFound, id)
	}
	return row, nil
}
