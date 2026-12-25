package postgres

import (
	"context"

	"github.com/flanksource/gavel/comments"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LinkTodo records that thread id was sent to a todo, replacing any earlier
// link. Call it in the transaction that writes the todo.
func (s *Store) LinkTodo(ctx context.Context, tenant, id string, todo uuid.UUID) error {
	return s.db.WithContext(ctx).Exec(`
		INSERT INTO comment_todo_links (tenant_id, comment_id, issue_id)
		VALUES (?, ?, ?)
		ON CONFLICT (tenant_id, comment_id)
		DO UPDATE SET issue_id = EXCLUDED.issue_id, created_at = now()`,
		tenant, id, todo).Error
}

// TodoLinks maps each of tenant's sent threads to its todo. Threads whose todo
// is archived are left out, so they can be sent again.
func (s *Store) TodoLinks(ctx context.Context, tenant string) (map[string]string, error) {
	return todoLinks(s.db.WithContext(ctx).Where("link.tenant_id = ?", tenant))
}

// withTodoLinks sets the todo of each thread in items.
func withTodoLinks(ctx context.Context, db *gorm.DB, tenant string, items []comments.Comment) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, c := range items {
		ids[i] = c.ID
	}
	links, err := todoLinks(db.WithContext(ctx).Where("link.tenant_id = ? AND link.comment_id IN ?", tenant, ids))
	if err != nil {
		return err
	}
	for i := range items {
		items[i].TodoID = links[items[i].ID]
	}
	return nil
}

func todoLinks(q *gorm.DB) (map[string]string, error) {
	var rows []struct{ CommentID, IssueID string }
	err := q.Table("comment_todo_links link").
		Joins("JOIN todo_issues issue ON issue.id = link.issue_id AND issue.archived_at IS NULL").
		Select("link.comment_id, link.issue_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	links := make(map[string]string, len(rows))
	for _, row := range rows {
		links[row.CommentID] = row.IssueID
	}
	return links, nil
}
