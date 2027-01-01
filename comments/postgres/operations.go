package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/gavel/comments"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ comments.DeliveryStore = (*Store)(nil)

func (s *Store) OperationByRequest(ctx context.Context, tenant, requestID string) (comments.Operation, error) {
	var row struct{ ID string }
	err := s.db.WithContext(ctx).Table("comment_operations").Select("id").Where("tenant_id=? AND request_id=?", tenant, requestID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return comments.Operation{}, comments.ErrNotFound
	}
	if err != nil {
		return comments.Operation{}, err
	}
	return s.Operation(ctx, tenant, row.ID)
}

func (s *Store) Queue(ctx context.Context, op comments.Operation, expected int64) (comments.Operation, error) {
	var out comments.Operation
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		seq, err := sequence(ctx, tx, op.TenantID)
		if err != nil {
			return err
		}
		var previous struct{ Payload json.RawMessage }
		q := tx.Table("comment_operations").Select("payload").Where("tenant_id = ? AND request_id = ?", op.TenantID, op.RequestID).Take(&previous)
		if q.Error == nil {
			if err = json.Unmarshal(previous.Payload, &out); err != nil {
				return err
			}
			if out.CommentID != op.CommentID || out.Kind != op.Kind || out.Principal.Actor.ID != op.Principal.Actor.ID || out.Principal.Actor.Kind != op.Principal.Actor.Kind {
				return comments.ErrConflict
			}
			var a, b any
			leftDecoder := json.NewDecoder(bytes.NewReader(out.Payload))
			leftDecoder.UseNumber()
			if err = leftDecoder.Decode(&a); err != nil {
				return err
			}
			rightDecoder := json.NewDecoder(bytes.NewReader(op.Payload))
			rightDecoder.UseNumber()
			if err = rightDecoder.Decode(&b); err != nil {
				return err
			}
			left, err := json.Marshal(a)
			if err != nil {
				return err
			}
			right, err := json.Marshal(b)
			if err != nil {
				return err
			}
			if string(left) != string(right) {
				return comments.ErrConflict
			}
			out, err = (&Store{db: tx}).Operation(ctx, op.TenantID, out.ID)
			return err
		}
		if !errors.Is(q.Error, gorm.ErrRecordNotFound) {
			return q.Error
		}
		c, err := get(ctx, tx, op.TenantID, op.CommentID, true)
		if err != nil {
			return err
		}
		if c.Version != expected {
			return comments.ErrConflict
		}
		// An operation whose process died must not keep the thread locked.
		if err = expireOperations(ctx, tx, op.TenantID); err != nil {
			return err
		}
		data, err := json.Marshal(op)
		if err != nil {
			return err
		}
		if err = tx.Exec("INSERT INTO comment_operations (id,tenant_id,comment_id,request_id,state,payload) VALUES (?, ?, ?, ?, ?, ?::jsonb)", op.ID, op.TenantID, op.CommentID, op.RequestID, op.State, string(data)).Error; err != nil {
			var conflict *pgconn.PgError
			if errors.As(err, &conflict) && conflict.ConstraintName == "comment_operations_active" {
				return comments.ErrConflict
			}
			return err
		}
		out = op
		return appendEvent(ctx, tx, op.TenantID, seq, comments.Event{CommentID: c.ID, Kind: "queued:" + op.Kind, Actor: op.Principal.Actor, At: op.CreatedAt, Data: data})
	})
	return out, err
}
func (s *Store) Operation(ctx context.Context, tenant, id string) (comments.Operation, error) {
	var row struct {
		Payload    json.RawMessage
		State      string
		Lease      string
		LeaseUntil *time.Time
	}
	err := s.db.WithContext(ctx).Table("comment_operations").Where("tenant_id = ? AND id = ?", tenant, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return comments.Operation{}, comments.ErrNotFound
	}
	if err != nil {
		return comments.Operation{}, err
	}
	var op comments.Operation
	if err = json.Unmarshal(row.Payload, &op); err != nil {
		return op, err
	}
	op.State = row.State
	op.Lease = row.Lease
	if row.LeaseUntil != nil {
		op.LeaseUntil = *row.LeaseUntil
	}
	return op, nil
}

// leaseExpired is why an operation whose lease ran out ended: whether it was
// carried out is not known.
const leaseExpired = "the process carrying this out stopped before its lease ended; it may or may not have been sent"

func expireOperations(ctx context.Context, tx *gorm.DB, tenant string) error {
	return tx.WithContext(ctx).Exec(`UPDATE comment_operations
		SET state = 'unknown', payload = payload || jsonb_build_object('state', 'unknown', 'error', ?::text, 'needsRecording', true)
		WHERE tenant_id = ? AND state = 'inflight' AND lease_until < now()`, leaseExpired, tenant).Error
}

func decodeOperations(rows []struct{ Payload json.RawMessage }) ([]comments.Operation, error) {
	operations := make([]comments.Operation, 0, len(rows))
	for _, row := range rows {
		var op comments.Operation
		if err := json.Unmarshal(row.Payload, &op); err != nil {
			return nil, fmt.Errorf("decode operation: %w", err)
		}
		operations = append(operations, op)
	}
	return operations, nil
}

// ExpireOperations marks the tenant's operations whose lease ran out as unknown.
func (s *Store) ExpireOperations(ctx context.Context, tenant string) ([]comments.Operation, error) {
	if err := expireOperations(ctx, s.db, tenant); err != nil {
		return nil, err
	}
	var rows []struct{ Payload json.RawMessage }
	if err := s.db.WithContext(ctx).Raw(`SELECT payload FROM comment_operations
		WHERE tenant_id = ? AND state = 'unknown' AND payload->>'kind' = ? AND payload->>'needsRecording' = 'true'`,
		tenant, comments.DeliverAgent).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return decodeOperations(rows)
}

func (s *Store) MarkDeliveryRecorded(ctx context.Context, tenant, id string) error {
	return s.db.WithContext(ctx).Exec(`UPDATE comment_operations SET payload = payload - 'needsRecording'
		WHERE tenant_id = ? AND id = ? AND state = 'unknown'`, tenant, id).Error
}

// PendingOperations are the tenant's operations of kind still pending since before, oldest first.
func (s *Store) PendingOperations(ctx context.Context, tenant, kind string, before time.Time) ([]comments.Operation, error) {
	var rows []struct{ Payload json.RawMessage }
	err := s.db.WithContext(ctx).Table("comment_operations").Select("payload").
		Where("tenant_id = ? AND state = 'pending' AND payload->>'kind' = ? AND (payload->>'createdAt')::timestamptz < ?", tenant, kind, before).
		Order("payload->>'createdAt'").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return decodeOperations(rows)
}

func (s *Store) Claim(ctx context.Context, req comments.ClaimRequest) (comments.Operation, error) {
	var op comments.Operation
	lease := req.Lease
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := expireOperations(ctx, tx, req.TenantID); err != nil {
			return err
		}
		var row struct {
			ID       string
			TenantID string
		}
		pending := tx.Table("comment_operations").Select("id, tenant_id").Where("tenant_id = ? AND state = 'pending'", req.TenantID)
		if req.OperationID != "" {
			pending = pending.Where("id = ?", req.OperationID)
		}
		if len(req.Kinds) > 0 {
			pending = pending.Where("payload->>'kind' IN ?", req.Kinds)
		}
		q := pending.Order("id").Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Limit(1).Scan(&row)
		if q.Error != nil {
			return q.Error
		}
		if row.ID == "" {
			return nil
		}
		store := &Store{db: tx}
		var err error
		op, err = store.Operation(ctx, row.TenantID, row.ID)
		if err != nil {
			return err
		}
		op.State = "inflight"
		op.Lease = uuid.NewString()
		op.LeaseUntil = time.Now().UTC().Add(lease)
		return tx.Exec("UPDATE comment_operations SET state = 'inflight', lease = ?, lease_until = ? WHERE tenant_id = ? AND id = ?", op.Lease, op.LeaseUntil, op.TenantID, op.ID).Error
	})
	if err == nil && op.ID == "" {
		return op, comments.ErrNotFound
	}
	return op, err
}
func (s *Store) Finish(ctx context.Context, op comments.Operation) (comments.Operation, error) {
	if op.State != "done" && op.State != "unknown" && op.State != "failed" {
		return op, comments.ErrInvalid
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		seq, err := sequence(ctx, tx, op.TenantID)
		if err != nil {
			return err
		}
		data, err := json.Marshal(op)
		if err != nil {
			return err
		}
		q := tx.Exec("UPDATE comment_operations SET state = ?, payload = ?::jsonb WHERE tenant_id = ? AND id = ? AND state = 'inflight' AND lease = ? AND lease_until >= now()", op.State, string(data), op.TenantID, op.ID, op.Lease)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected != 1 {
			return comments.ErrConflict
		}
		return appendEvent(ctx, tx, op.TenantID, seq, comments.Event{CommentID: op.CommentID, Kind: "delivery:" + op.State, Actor: op.Principal.Actor, At: time.Now().UTC(), Data: data})
	})
	return op, err
}
