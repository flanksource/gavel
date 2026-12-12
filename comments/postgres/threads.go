package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/flanksource/gavel/comments"
	"gorm.io/gorm"
)

// Threads reads up to limit live threads of tenant whose id sorts after after,
// by id, with their replies and attachments: one batch of a whole-tenant read.
func (s *Store) Threads(ctx context.Context, tenant, after string, limit int) ([]comments.Comment, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: thread batch limit must be positive, got %d", comments.ErrInvalid, limit)
	}
	var rows []struct{ Payload json.RawMessage }
	err := s.db.WithContext(ctx).Table("comments c").Select("c.payload").Where("c.tenant_id = ? AND c.id > ? AND c.payload->>'deletedAt' IS NULL", tenant, after).Order("c.id").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	threads, err := decodeThreads(rows)
	if err != nil {
		return nil, err
	}
	return threads, withReplies(ctx, s.db, tenant, threads)
}

func decodeThreads(rows []struct{ Payload json.RawMessage }) ([]comments.Comment, error) {
	out := make([]comments.Comment, 0, len(rows))
	for _, row := range rows {
		var c comments.Comment
		if err := json.Unmarshal(row.Payload, &c); err != nil {
			return nil, fmt.Errorf("decode comment: %w", err)
		}
		out = append(out, c)
	}
	return out, nil
}

// withReplies fills every thread's messages and attachments, in one query each.
func withReplies(ctx context.Context, db *gorm.DB, tenant string, threads []comments.Comment) error {
	if len(threads) == 0 {
		return nil
	}
	at := make(map[string]int, len(threads))
	ids := make([]string, 0, len(threads))
	for i, c := range threads {
		at[c.ID] = i
		ids = append(ids, c.ID)
	}
	var messages []struct {
		CommentID string
		Payload   json.RawMessage
	}
	if err := db.WithContext(ctx).Table("comment_messages").Select("comment_id, payload").Where("tenant_id = ? AND comment_id IN ?", tenant, ids).Order("comment_id, sequence").Find(&messages).Error; err != nil {
		return err
	}
	for _, row := range messages {
		var m comments.Message
		if err := json.Unmarshal(row.Payload, &m); err != nil {
			return fmt.Errorf("decode message of comment %s: %w", row.CommentID, err)
		}
		threads[at[row.CommentID]].Messages = append(threads[at[row.CommentID]].Messages, m)
	}
	var attachments []struct {
		CommentID string
		Payload   json.RawMessage
	}
	if err := db.WithContext(ctx).Table("comment_attachments").Select("comment_id, payload").Where("tenant_id = ? AND comment_id IN ?", tenant, ids).Order("comment_id, id").Find(&attachments).Error; err != nil {
		return err
	}
	for _, row := range attachments {
		var a comments.Attachment
		if err := json.Unmarshal(row.Payload, &a); err != nil {
			return fmt.Errorf("decode attachment of comment %s: %w", row.CommentID, err)
		}
		threads[at[row.CommentID]].Attachments = append(threads[at[row.CommentID]].Attachments, a)
	}
	return nil
}

// Sequence is tenant's latest event sequence, 0 before its first event: the
// cursor a follower starts from.
func (s *Store) Sequence(ctx context.Context, tenant string) (int64, error) {
	var seq []int64
	if err := s.db.WithContext(ctx).Table("comment_sequences").Where("tenant_id = ?", tenant).Pluck("sequence", &seq).Error; err != nil {
		return 0, err
	}
	if len(seq) == 0 {
		return 0, nil
	}
	return seq[0], nil
}

// TenantEvents are up to limit of tenant's events after the sequence after,
// in every scope, oldest first.
func (s *Store) TenantEvents(ctx context.Context, tenant string, after int64, limit int) ([]comments.Event, error) {
	var rows []struct{ Payload json.RawMessage }
	if err := s.db.WithContext(ctx).Table("comment_events").Select("payload").Where("tenant_id = ? AND sequence > ?", tenant, after).Order("sequence").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]comments.Event, 0, len(rows))
	for _, row := range rows {
		var e comments.Event
		if err := json.Unmarshal(row.Payload, &e); err != nil {
			return nil, fmt.Errorf("decode comment event: %w", err)
		}
		out = append(out, e)
	}
	return out, nil
}

// ReadVersions is every thread version p has read in its tenant, by thread id.
func (s *Store) ReadVersions(ctx context.Context, p comments.Principal) (map[string]int64, error) {
	var rows []struct {
		CommentID string
		Version   int64
	}
	if err := s.db.WithContext(ctx).Table("comment_reads").Select("comment_id, version").Where("tenant_id = ? AND actor_kind = ? AND actor_id = ?", p.TenantID, p.Actor.Kind, p.Actor.ID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.CommentID] = row.Version
	}
	return out, nil
}
