package cache

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/gavel/internal/database"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GetCompletedRunPayload returns the completed run's JSON payload. A cache miss returns nil.
func (s *Store) GetCompletedRunPayload(ctx context.Context, scope, repo string, runID int64) ([]byte, error) {
	if s.Disabled() {
		return nil, nil
	}
	if err := validateWorkflowCacheKey(scope, repo, runID); err != nil {
		return nil, err
	}
	var entry WorkflowRunCache
	err := s.gorm().WithContext(ctx).
		Where("org_id = ? AND read_scope = ? AND repo = ? AND run_id = ? AND status = ?", s.org, scope, strings.ToLower(repo), runID, "completed").
		Take(&entry).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read cached workflow run %s/%d: %w", repo, runID, err)
	}
	return entry.Payload, nil
}

// SaveWorkflowRun keeps the newest observation, with invalidations winning ties.
// A non-completed observation leaves a payload-free row to fence delayed writes.
func (s *Store) SaveWorkflowRun(ctx context.Context, row WorkflowRunCache) error {
	if s.Disabled() {
		return nil
	}
	if err := validateWorkflowCacheKey(row.ReadScope, row.Repo, row.RunID); err != nil {
		return err
	}
	switch {
	case row.FetchedAt.IsZero():
		return fmt.Errorf("cache workflow run %s/%d: observation start time is required", row.Repo, row.RunID)
	case row.Status == "completed" && len(row.Payload) == 0:
		return fmt.Errorf("cache workflow run %s/%d: completed observation requires a payload", row.Repo, row.RunID)
	case row.Status != "completed" && (len(row.Payload) != 0 || row.Conclusion != ""):
		return fmt.Errorf("cache workflow run %s/%d: non-completed observation cannot include a payload or conclusion", row.Repo, row.RunID)
	}
	row.OrgID, row.UserID = s.org, nil
	row.Repo = strings.ToLower(row.Repo)
	if row.Status != "completed" {
		row.Payload = nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	err := s.gorm().WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "org_id"}, {Name: "read_scope"}, {Name: "repo"}, {Name: "run_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "conclusion", "payload", "fetched_at"}),
		Where: clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: `
			workflow_run_caches.fetched_at IS NULL
			OR excluded.fetched_at > workflow_run_caches.fetched_at
			OR (excluded.fetched_at = workflow_run_caches.fetched_at
				AND excluded.status <> 'completed' AND workflow_run_caches.status = 'completed')`}}},
	}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("cache workflow run %s/%d: %w", row.Repo, row.RunID, err)
	}
	return nil
}

// OrgBlobs returns the configured blob store under orgs/<org>/.
func (s *Store) OrgBlobs(org uuid.UUID) blob.Store {
	if s == nil || s.blobs == nil {
		return nil
	}
	return database.OrgBlobs(s.blobs, org)
}

// GetWorkflowDef returns the cached YAML and path at a specific commit SHA.
func (s *Store) GetWorkflowDef(ctx context.Context, scope, repo string, workflowID int64, sha string) (yaml, path string, ok bool, err error) {
	if s.Disabled() {
		return "", "", false, nil
	}
	if err := validateWorkflowCacheKey(scope, repo, workflowID); err != nil {
		return "", "", false, err
	}
	if sha == "" {
		return "", "", false, fmt.Errorf("read cached workflow definition %s/%d: commit SHA is required", repo, workflowID)
	}
	var entry WorkflowDefCache
	err = s.gorm().WithContext(ctx).
		Where("org_id = ? AND read_scope = ? AND repo = ? AND workflow_id = ? AND sha = ?", s.org, scope, strings.ToLower(repo), workflowID, sha).
		Take(&entry).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("read cached workflow definition %s/%d at %s: %w", repo, workflowID, sha, err)
	}
	return entry.YAML, entry.Path, true, nil
}

// PutWorkflowDef stores a workflow definition at a specific commit SHA.
func (s *Store) PutWorkflowDef(ctx context.Context, scope, repo string, workflowID int64, sha, path, yaml string) error {
	if s.Disabled() {
		return nil
	}
	if err := validateWorkflowCacheKey(scope, repo, workflowID); err != nil {
		return err
	}
	if sha == "" {
		return fmt.Errorf("cache workflow definition %s/%d: commit SHA is required", repo, workflowID)
	}
	entry := WorkflowDefCache{
		OrgID: s.org, ReadScope: scope, Repo: strings.ToLower(repo), WorkflowID: workflowID,
		SHA: sha, Path: path, YAML: yaml, FetchedAt: time.Now(),
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	err := s.gorm().WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "org_id"}, {Name: "read_scope"}, {Name: "repo"}, {Name: "workflow_id"}, {Name: "sha"}},
		DoUpdates: clause.AssignmentColumns([]string{"path", "yaml", "fetched_at"}),
	}).Create(&entry).Error
	if err != nil {
		return fmt.Errorf("cache workflow definition %s/%d at %s: %w", repo, workflowID, sha, err)
	}
	return nil
}

func validateWorkflowCacheKey(scope, repo string, id int64) error {
	if scope == "" || repo == "" || id <= 0 {
		return fmt.Errorf("workflow cache key requires a read scope, repository, and positive ID (repository %q, ID %d)", repo, id)
	}
	return nil
}
