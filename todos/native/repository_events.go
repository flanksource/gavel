package native

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/flanksource/gavel/internal/jsonb"
	"github.com/flanksource/gavel/todos/types"
)

func (r *Repository) SetAliases(ctx context.Context, issueID uuid.UUID, expectedVersion int64, aliases []AliasInput, actor string) (*Issue, error) {
	normalized, err := normalizeAliases(aliases)
	if err != nil {
		return nil, err
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, err := lockIssue(tx, r.org, issueID, expectedVersion)
		if err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM todo_issue_aliases WHERE issue_id = ?`, issueID).Error; err != nil {
			return err
		}
		if err := insertAliases(tx, locked.WorkspaceID, issueID, normalized); err != nil {
			return err
		}
		_, err = recordMutation(tx, locked, EventInput{
			Kind:  "aliases_updated",
			Actor: actor,
			Payload: map[string]any{
				"aliases": normalized,
			},
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetIssue(ctx, issueID)
}

func (r *Repository) ListAliases(ctx context.Context, issueID uuid.UUID) ([]Alias, error) {
	var aliases []Alias
	result := r.db.WithContext(ctx).Raw(`
		SELECT workspace_id, alias, issue_id, COALESCE(kind, '') AS kind, created_at
		FROM todo_issue_aliases WHERE issue_id = ? AND `+inOrgWorkspace("workspace_id")+` ORDER BY alias`, issueID, r.org,
	).Scan(&aliases)
	return aliases, result.Error
}

// ListAliasesByKind reads one kind of alias for a whole workspace in a single
// query, keyed by issue. Listing decorates every issue with its external links,
// so the per-issue ListAliases would be an N+1 across the entire backlog.
func (r *Repository) ListAliasesByKind(ctx context.Context, workspaceIDs []uuid.UUID, kind string) (map[uuid.UUID][]Alias, error) {
	var aliases []Alias
	result := r.db.WithContext(ctx).Raw(`
		SELECT workspace_id, alias, issue_id, COALESCE(kind, '') AS kind, created_at
		FROM todo_issue_aliases
		WHERE workspace_id IN ? AND lower(COALESCE(kind, '')) = lower(?) AND `+inOrgWorkspace("workspace_id")+`
		ORDER BY alias`, workspaceIDs, kind, r.org,
	).Scan(&aliases)
	if result.Error != nil {
		return nil, result.Error
	}
	byIssue := make(map[uuid.UUID][]Alias, len(aliases))
	for _, alias := range aliases {
		byIssue[alias.IssueID] = append(byIssue[alias.IssueID], alias)
	}
	return byIssue, nil
}

func (r *Repository) AppendEvent(ctx context.Context, issueID uuid.UUID, expectedVersion int64, input EventInput) (*Event, error) {
	var event *Event
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, err := lockIssue(tx, r.org, issueID, expectedVersion)
		if err != nil {
			return err
		}
		event, err = recordMutation(tx, locked, input)
		return err
	})
	return event, err
}

// CommentInput is one comment appended to an issue's history. Payload carries
// its structured detail — a line comment's anchor — and is empty for a
// free-form comment.
type CommentInput struct {
	Actor   string
	Body    string
	Payload any
}

func (r *Repository) AddComment(ctx context.Context, issueID uuid.UUID, expectedVersion int64, input CommentInput) (*Event, error) {
	if strings.TrimSpace(input.Body) == "" {
		return nil, fmt.Errorf("%w: comment body is required", ErrInvalidInput)
	}
	return r.AppendEvent(ctx, issueID, expectedVersion, EventInput{
		Kind:    types.EventKindComment,
		Actor:   input.Actor,
		Body:    input.Body,
		Payload: input.Payload,
	})
}

// ResolveComment records a comment of the issue being resolved, or reopened when
// resolved is false. The comment must be a comment event of this issue.
func (r *Repository) ResolveComment(ctx context.Context, issueID uuid.UUID, expectedVersion int64, actor string, commentID uuid.UUID, resolved bool) (*Event, error) {
	var event *Event
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, err := lockIssue(tx, r.org, issueID, expectedVersion)
		if err != nil {
			return err
		}
		var kinds []string
		if err := tx.Raw(`SELECT kind FROM todo_issue_events WHERE id = ? AND issue_id = ?`, commentID, issueID).
			Scan(&kinds).Error; err != nil {
			return err
		}
		if len(kinds) == 0 {
			return fmt.Errorf("%w: issue %s has no comment %s", ErrNotFound, issueID, commentID)
		}
		if kinds[0] != types.EventKindComment {
			return fmt.Errorf("%w: event %s of issue %s is a %s event, not a comment", ErrInvalidInput, commentID, issueID, kinds[0])
		}
		event, err = recordMutation(tx, locked, EventInput{
			Kind:    types.EventKindCommentResolved,
			Actor:   actor,
			Payload: types.CommentResolution{CommentID: commentID.String(), Resolved: resolved},
		})
		return err
	})
	return event, err
}

func (r *Repository) ListEvents(ctx context.Context, issueID uuid.UUID) ([]Event, error) {
	type eventRecord struct {
		ID        uuid.UUID
		IssueID   uuid.UUID
		Sequence  int64
		Kind      string
		Actor     sql.NullString
		Body      sql.NullString
		Payload   []byte
		Source    string
		SourceID  sql.NullString
		CreatedAt time.Time
	}
	var records []eventRecord
	result := r.db.WithContext(ctx).Raw(`
		SELECT id, issue_id, sequence, kind, actor, body, payload, source, source_id, created_at
		FROM todo_issue_events WHERE issue_id = ? AND `+inOrgIssue("issue_id")+` ORDER BY sequence`, issueID, r.org,
	).Scan(&records)
	if result.Error != nil {
		return nil, result.Error
	}
	events := make([]Event, 0, len(records))
	for _, record := range records {
		payload := append(json.RawMessage(nil), record.Payload...)
		if len(payload) == 0 {
			payload = json.RawMessage(`{}`)
		}
		events = append(events, Event{
			ID:        record.ID,
			IssueID:   record.IssueID,
			Sequence:  record.Sequence,
			Kind:      record.Kind,
			Actor:     record.Actor.String,
			Body:      record.Body.String,
			Payload:   payload,
			Source:    record.Source,
			SourceID:  record.SourceID.String,
			CreatedAt: record.CreatedAt,
		})
	}
	return events, nil
}

func insertAliases(tx *gorm.DB, workspaceID, issueID uuid.UUID, aliases []AliasInput) error {
	for _, alias := range aliases {
		result := tx.Exec(`
			INSERT INTO todo_issue_aliases (workspace_id, alias, issue_id, kind, created_at)
			VALUES (?, ?, ?, NULLIF(?, ''), now())
			ON CONFLICT DO NOTHING`,
			workspaceID, alias.Alias, issueID, alias.Kind,
		)
		if err := insertedOrConflict(result, ErrAliasConflict, "workspace %s alias %q", workspaceID, alias.Alias); err != nil {
			return err
		}
	}
	return nil
}

func recordMutation(tx *gorm.DB, issue *lockedIssue, input EventInput) (*Event, error) {
	kind := normalizeToken(input.Kind)
	if kind == "" {
		return nil, fmt.Errorf("%w: event kind is required", ErrInvalidInput)
	}
	var sequence int64
	if err := tx.Raw(`
		SELECT COALESCE(MAX(sequence), 0) + 1
		FROM todo_issue_events WHERE issue_id = ?`, issue.ID,
	).Scan(&sequence).Error; err != nil {
		return nil, err
	}
	nextVersion := issue.Version + 1
	result := tx.Exec(`
		UPDATE todo_issues SET version = ?, updated_at = now()
		WHERE id = ? AND version = ?`, nextVersion, issue.ID, issue.Version,
	)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected != 1 {
		return nil, fmt.Errorf("%w: issue %s expected version %d", ErrVersionConflict, issue.ID, issue.Version)
	}
	event, err := insertEvent(tx, issue.ID, sequence, input)
	if err != nil {
		return nil, err
	}
	if err := claimEventAttachments(tx, issue, input.Body); err != nil {
		return nil, err
	}
	issue.Version = nextVersion
	return event, nil
}

func insertEvent(tx *gorm.DB, issueID uuid.UUID, sequence int64, input EventInput) (*Event, error) {
	kind := normalizeToken(input.Kind)
	if kind == "" {
		return nil, fmt.Errorf("%w: event kind is required", ErrInvalidInput)
	}
	payload, err := marshalPayload(input.Payload)
	if err != nil {
		return nil, err
	}
	source := normalizeToken(input.Source)
	if source == "" {
		source = "gavel"
	}

	type eventRecord struct {
		ID        uuid.UUID
		IssueID   uuid.UUID
		Sequence  int64
		Kind      string
		Actor     sql.NullString
		Body      sql.NullString
		Payload   []byte
		Source    string
		SourceID  sql.NullString
		CreatedAt time.Time
	}
	var record eventRecord
	result := tx.Raw(`
		INSERT INTO todo_issue_events
			(id, issue_id, sequence, kind, actor, actor_user_id, body, payload, source, source_id, created_at)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''), CAST(? AS jsonb), ?, NULLIF(?, ''), now())
		ON CONFLICT DO NOTHING
		RETURNING id, issue_id, sequence, kind, actor, body, payload, source, source_id, created_at`,
		uuid.New(), issueID, sequence, kind, strings.TrimSpace(input.Actor), requestUser(tx), input.Body,
		string(payload), source, strings.TrimSpace(input.SourceID),
	).Scan(&record)
	if err := insertedOrConflict(result, ErrEventConflict, "event source %q/%q", source, input.SourceID); err != nil {
		return nil, err
	}
	return &Event{
		ID:        record.ID,
		IssueID:   record.IssueID,
		Sequence:  record.Sequence,
		Kind:      record.Kind,
		Actor:     record.Actor.String,
		Body:      record.Body.String,
		Payload:   append(json.RawMessage(nil), record.Payload...),
		Source:    record.Source,
		SourceID:  record.SourceID.String,
		CreatedAt: record.CreatedAt,
	}, nil
}

func marshalPayload(value any) ([]byte, error) {
	var encoded []byte
	switch payload := value.(type) {
	case nil:
		encoded = []byte(`{}`)
	case json.RawMessage:
		if !json.Valid(payload) {
			return nil, fmt.Errorf("%w: event payload is not valid JSON", ErrInvalidInput)
		}
		encoded = payload
	case []byte:
		if !json.Valid(payload) {
			return nil, fmt.Errorf("%w: event payload is not valid JSON", ErrInvalidInput)
		}
		encoded = payload
	default:
		marshalled, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("encode native todo event payload: %w", err)
		}
		encoded = marshalled
	}
	// Every branch ends up in a jsonb column, which cannot hold U+0000 — an
	// event payload quoting captured command output can carry one.
	return jsonb.StripNullEscapes(encoded), nil
}

func normalizeAliases(inputs []AliasInput) ([]AliasInput, error) {
	byAlias := make(map[string]AliasInput, len(inputs))
	for _, input := range inputs {
		alias := normalizeToken(input.Alias)
		if alias == "" {
			return nil, fmt.Errorf("%w: alias cannot be empty", ErrInvalidInput)
		}
		kind := normalizeToken(input.Kind)
		if existing, ok := byAlias[alias]; ok && existing.Kind != kind {
			return nil, fmt.Errorf("%w: alias %q has conflicting kinds", ErrInvalidInput, alias)
		}
		byAlias[alias] = AliasInput{Alias: alias, Kind: kind}
	}
	aliases := make([]AliasInput, 0, len(byAlias))
	for _, alias := range byAlias {
		aliases = append(aliases, alias)
	}
	sort.Slice(aliases, func(i, j int) bool { return aliases[i].Alias < aliases[j].Alias })
	return aliases, nil
}
