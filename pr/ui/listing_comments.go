package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/collection"
	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/postgres"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/tenant"
)

const (
	// commentEventPoll is how often an organization's follower reads new
	// comment events: comment_events has no NOTIFY.
	commentEventPoll = time.Second
	// commentBatch is how many threads, or events, one read takes.
	commentBatch = 200
)

// commentListingActor is who the comments listing reads as. The cache is
// shared by the organization, so it reads what the organization may see, not
// what one user may.
var commentListingActor = comments.Actor{Kind: "system", ID: "gavel-listings"}

func openCommentListing(ctx context.Context, store *listcache.Store, l *Listings) (*listcache.Listing[CommentRow], error) {
	return listcache.Open(ctx, store, listcache.Spec[CommentRow]{
		Name:    "comments",
		Prewarm: collection.Prewarm{All: true},
		ID:      func(r CommentRow) string { return r.ID },
		Org:     func(r CommentRow) uuid.UUID { return r.Org },
		Source: func(ctx context.Context, org uuid.UUID, id string) (CommentRow, error) {
			s, err := l.server(org)
			if err != nil {
				return CommentRow{}, err
			}
			return s.commentRow(ctx, id)
		},
		Indexes: commentIndexes,
		View: func(ctx context.Context) (func(CommentRow) CommentRow, error) {
			s, err := l.server(tenant.FromContext(ctx).OrgID)
			if err != nil {
				return nil, err
			}
			return s.commentReadView(ctx)
		},
	})
}

func commentIndex(name string, value func(CommentRow) string) collection.Index[CommentRow] {
	return collection.Index[CommentRow]{Name: name, Version: "1", Values: func(r CommentRow) []string {
		if v := value(r); v != "" {
			return []string{v}
		}
		return nil
	}}
}

var commentIndexes = []collection.Index[CommentRow]{
	commentIndex("scopeUri", func(r CommentRow) string { return r.ScopeURI }),
	commentIndex("targetUri", func(r CommentRow) string { return r.TargetURI }),
	commentIndex("path", func(r CommentRow) string { return r.Path }),
	commentIndex("phase", func(r CommentRow) string { return string(r.Phase) }),
	commentIndex("status", func(r CommentRow) string { return r.Status }),
	commentIndex("authorId", func(r CommentRow) string { return r.AuthorID }),
	commentIndex("kind", func(r CommentRow) string { return r.Kind }),
	{Name: "updatedAt", Version: "1", Sort: func(r CommentRow) float64 { return float64(r.UpdatedAt.UnixMilli()) }},
}

// commentPath is the project file a gavel://project file target names, or ""
// for any other target.
func commentPath(r CommentRow) string {
	if path, ok := strings.CutPrefix(r.Target.URI, r.Target.ScopeURI+"/files/"); ok {
		return path
	}
	return ""
}

// commentContext is ctx acting for s's organization, as its comment requests do.
func (s *Server) commentContext(ctx context.Context) context.Context {
	return withEntityServer(tenant.WithScope(ctx, tenant.Scope{OrgID: s.orgID()}), s)
}

// commentStore is the comments store of s's organization, where OpenComments reads.
func (s *Server) commentStore(ctx context.Context) (*postgres.Store, error) {
	db, err := s.commentDB(ctx)
	if err != nil {
		return nil, err
	}
	return postgres.New(db)
}

func (s *Server) commentDB(ctx context.Context) (*gorm.DB, error) {
	if s.orgDB != nil {
		return s.orgDB, nil
	}
	return database.Require(ctx, "Gavel comments")
}

// commentRow reads thread id of s's organization; a deleted thread, or one
// the organization may no longer read, is not found.
func (s *Server) commentRow(ctx context.Context, id string) (CommentRow, error) {
	ctx = s.commentContext(ctx)
	store, err := s.commentStore(ctx)
	if err != nil {
		return CommentRow{}, err
	}
	c, err := store.Get(ctx, s.orgID().String(), id)
	if errors.Is(err, comments.ErrNotFound) || (err == nil && c.DeletedAt != nil) {
		return CommentRow{}, fmt.Errorf("%w: comment %s", collection.ErrNotFound, id)
	}
	if err != nil {
		return CommentRow{}, err
	}
	rows, err := s.commentRows(ctx, []comments.Comment{c})
	if err != nil {
		return CommentRow{}, err
	}
	if len(rows) == 0 {
		return CommentRow{}, fmt.Errorf("%w: comment %s is not readable by organization %s", collection.ErrNotFound, id, s.orgID())
	}
	return rows[0], nil
}

// commentRows are the threads s's organization may read, with their anchors
// resolved against their targets now. ctx acts for the organization.
func (s *Server) commentRows(ctx context.Context, threads []comments.Comment) ([]CommentRow, error) {
	p := comments.Principal{TenantID: s.orgID().String(), Actor: commentListingActor}
	readable := make([]comments.Comment, 0, len(threads))
	for _, c := range threads {
		err := CommentAccess{}.Authorize(ctx, p, "read", c.Target)
		if errors.Is(err, comments.ErrForbidden) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("authorize comment %s: %w", c.ID, err)
		}
		readable = append(readable, c)
	}
	service, err := OpenComments(ctx)
	if err != nil {
		return nil, err
	}
	anchors, err := service.Anchors(ctx, readable)
	if err != nil {
		return nil, err
	}
	rows := make([]CommentRow, 0, len(readable))
	for _, c := range readable {
		row := CommentRow{Org: s.orgID(), Comment: c, ScopeURI: c.Target.ScopeURI, TargetURI: c.Target.URI, Kind: c.Target.Kind, AuthorID: c.Author.ID}
		row.Path = commentPath(row)
		if anchor, ok := anchors[c.ID]; ok {
			row.Anchor = &anchor
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// commentReadView adds the caller's read state and current organization member names.
func (s *Server) commentReadView(ctx context.Context) (func(CommentRow) CommentRow, error) {
	p, err := CommentAccess{}.Principal(ctx)
	if errors.Is(err, comments.ErrForbidden) {
		return nil, fmt.Errorf("comments listing: %w: %w", fs.ErrPermission, err)
	}
	if err != nil {
		return nil, err
	}
	db, err := s.commentDB(ctx)
	if err != nil {
		return nil, err
	}
	store, err := postgres.New(db)
	if err != nil {
		return nil, err
	}
	reads, err := store.ReadVersions(ctx, p)
	if err != nil {
		return nil, err
	}
	// A private todo is still linked. Check only existence within the org,
	// independently of the caller's permission to open its contents.
	var stale []string
	if err := db.WithContext(ctx).Raw(`SELECT DISTINCT c.payload->>'todoId' FROM comments c
		WHERE c.tenant_id = ? AND c.payload->>'todoId' IS NOT NULL AND NOT EXISTS (
			SELECT 1 FROM todo_issues i JOIN todo_workspaces w ON w.id = i.workspace_id
			WHERE w.org_id = ? AND i.id = (c.payload->>'todoId')::uuid AND i.archived_at IS NULL
		)`, p.TenantID, s.orgID()).Scan(&stale).Error; err != nil {
		return nil, err
	}
	var names map[string]string
	if s.hosted && s.orgDB != nil {
		var members []struct{ ID, Name string }
		err := s.orgDB.WithContext(ctx).Raw(`SELECT u.id, COALESCE(NULLIF(trim(u.name), ''), u.github_login, '') AS name
			FROM org_memberships m JOIN users u ON u.id = m.user_id WHERE m.org_id = ?`, s.orgID()).Scan(&members).Error
		if err != nil {
			return nil, err
		}
		names = make(map[string]string, len(members))
		for _, member := range members {
			names[member.ID] = member.Name
		}
	}
	label := func(author *comments.Actor) {
		// Provider authors also have kind user, but carry their own labels.
		if name := names[author.ID]; author.Kind == "user" && author.Label == "" && name != "" {
			author.Label = name
		}
	}
	return func(row CommentRow) CommentRow {
		if row.TodoID != "" && slices.Contains(stale, row.TodoID) {
			row.TodoID = ""
		}
		if len(names) > 0 {
			label(&row.Author)
			// The pointers and message backing array belong to the shared listing.
			if row.Assignee != nil {
				assignee := *row.Assignee
				label(&assignee)
				row.Assignee = &assignee
			}
			if row.Outcome != nil {
				outcome := *row.Outcome
				label(&outcome.Actor)
				row.Outcome = &outcome
			}
			row.Messages = slices.Clone(row.Messages)
			for i := range row.Messages {
				label(&row.Messages[i].Author)
			}
		}
		row.ReadVersion = reads[row.ID]
		row.Unread = row.ReadVersion < row.Version
		return row
	}, nil
}

// warmComments stores every thread s's organization may read in l.
func (s *Server) warmComments(ctx context.Context, store *postgres.Store, l *listcache.Listing[CommentRow]) error {
	ctx = s.commentContext(ctx)
	org := s.orgID()
	held, err := l.Held(ctx, org, nil)
	if err != nil {
		return err
	}
	// Events before the startup cursor include threads deleted while offline.
	missing := make(map[string]bool, len(held))
	for _, row := range held {
		missing[row.ID] = true
	}
	err = l.Warm(ctx, func(yield func(CommentRow, error) bool) {
		for after := ""; ; {
			threads, err := store.Threads(ctx, org.String(), after, commentBatch)
			if err != nil {
				yield(CommentRow{}, err)
				return
			}
			rows, err := s.commentRows(ctx, threads)
			if err != nil {
				yield(CommentRow{}, err)
				return
			}
			for _, row := range rows {
				delete(missing, row.ID)
				if !yield(row, nil) {
					return
				}
			}
			if len(threads) < commentBatch {
				return
			}
			after = threads[len(threads)-1].ID
		}
	})
	if err != nil {
		return err
	}
	keys := make([]collection.Key, 0, len(missing))
	for id := range missing {
		keys = append(keys, listcache.Key(org, id))
	}
	return l.Refresh(ctx, keys...)
}

// refreshCommentEvents refreshes in l each thread an event after the sequence
// after names, and returns the sequence it read to.
func (s *Server) refreshCommentEvents(ctx context.Context, store *postgres.Store, l *listcache.Listing[CommentRow], after int64) (int64, error) {
	for {
		events, err := store.TenantEvents(ctx, s.orgID().String(), after, commentBatch)
		if err != nil || len(events) == 0 {
			return after, err
		}
		keys, seen := []collection.Key{}, map[string]bool{}
		for _, e := range events {
			if !seen[e.CommentID] {
				seen[e.CommentID] = true
				keys = append(keys, listcache.Key(s.orgID(), e.CommentID))
			}
		}
		if err := l.Refresh(ctx, keys...); err != nil {
			return after, err
		}
		after = events[len(events)-1].Sequence
		if len(events) < commentBatch {
			return after, nil
		}
	}
}

// followComments keeps l's threads of s's organization current until ctx ends:
// it warms them, then refreshes each thread a later comment event names. A
// failed warm or poll is logged and retried on the next tick.
func (s *Server) followComments(ctx context.Context, l *listcache.Listing[CommentRow]) {
	store, err := s.commentStore(ctx)
	if err != nil {
		logger.Errorf("comments listing for organization %s is not kept: %v", s.orgID(), err)
		return
	}
	ticker := time.NewTicker(commentEventPoll)
	defer ticker.Stop()
	after, warmed := int64(0), false
	for {
		if !warmed {
			if after, err = store.Sequence(ctx, s.orgID().String()); err == nil {
				err = s.warmComments(ctx, store, l)
			}
			warmed = err == nil
		} else {
			after, err = s.refreshCommentEvents(ctx, store, l, after)
		}
		if err != nil && ctx.Err() == nil {
			logger.Warnf("comments listing for organization %s: %v", s.orgID(), err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
