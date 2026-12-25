package native

import (
	"context"

	"github.com/flanksource/gavel/todos/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PendingPRLink includes the issue version so a link added during a forge read
// prevents completion against an obsolete set of PRs.
type PendingPRLink struct {
	PRLink  `gorm:"embedded"`
	Version int64
	Merged  bool
}

func (r *Repository) PendingPRLinks(ctx context.Context) ([]PendingPRLink, error) {
	var links []PendingPRLink
	visible, args := visibleIssue(ctx, "issue")
	err := r.db.WithContext(ctx).Raw(`
		SELECT link.*, issue.version, EXISTS (
			SELECT 1 FROM todo_issue_events e WHERE e.issue_id = issue.id
			AND e.kind = 'pr_merged' AND e.payload->>'url' = link.url
		) AS merged
		FROM todo_pr_links link JOIN todo_issues issue ON issue.id = link.issue_id
		WHERE issue.archived_at IS NULL AND issue.status NOT IN ('closed', 'cancelled')
		AND `+inOrgWorkspace("issue.workspace_id")+` AND `+visible,
		append([]any{r.org}, args...)...).Scan(&links).Error
	return links, err
}

// RecordPRMerges commits the newly observed merges and any resulting status
// change together. The last outstanding PR may have closed without merging.
func (r *Repository) RecordPRMerges(ctx context.Context, id uuid.UUID, version int64, merged []types.PRRef, complete bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		issue, err := lockIssue(tx, r.org, id, version)
		if err != nil {
			return err
		}
		for _, ref := range merged {
			if _, err := recordMutation(tx, issue, EventInput{Kind: "pr_merged", Actor: "gavel",
				Body: "Merged " + ref.URL, Payload: prLinkPayload(ref, nil)}); err != nil {
				return err
			}
		}
		if !complete {
			return nil
		}
		if err := tx.Exec(`UPDATE todo_issues SET status = ? WHERE id = ?`, StatusClosed, id).Error; err != nil {
			return err
		}
		_, err = recordMutation(tx, issue, EventInput{Kind: "updated", Actor: "gavel", Payload: map[string]any{"status": StatusClosed}})
		return err
	})
}
