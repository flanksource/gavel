package native

import (
	"context"

	"github.com/flanksource/gavel/todos/types"
	"gorm.io/gorm"
)

// PendingPRLink includes the issue version so a link added during a forge read
// prevents completion against an obsolete set of PRs.
type PendingPRLink struct {
	PRLink        `gorm:"embedded"`
	Version       int64
	ObservedState string
}

func (r *Repository) PendingPRLinks(ctx context.Context, target *types.PRRef) ([]PendingPRLink, error) {
	var links []PendingPRLink
	filter, args := visibleIssue(ctx, "issue")
	if target != nil {
		filter += ` AND link.provider = ? AND link.repo = ? AND link.number = ?`
		args = append(args, target.Provider, target.Repo, target.Number)
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT link.*, issue.version
		FROM todo_pr_links link JOIN todo_issues issue ON issue.id = link.issue_id
		JOIN todo_issue_runtime runtime ON runtime.issue_id = issue.id
		WHERE link.relation = 'implements' AND COALESCE(link.observed_state, '') NOT IN ('SETTLED','MERGED')
		AND runtime.execution_state NOT IN ('planning','running','waiting','verifying','stalled')
		AND issue.archived_at IS NULL AND issue.status NOT IN ('closed', 'cancelled')
		AND `+inOrgWorkspace("issue.workspace_id")+` AND `+filter,
		append([]any{r.org}, args...)...).Scan(&links).Error
	return links, err
}

type PRStateChange struct {
	PendingPRLink
	State string
}

// RecordPRStates applies the changes for one issue. A merge stays pending until
// the last implementing PR finishes. Settled merges cannot close a reopened TODO.
func (r *Repository) RecordPRStates(ctx context.Context, changes []PRStateChange, direct bool) error {
	if len(changes) == 0 {
		return nil
	}
	id, version := changes[0].IssueID, changes[0].Version
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		issue, err := lockIssue(tx, r.org, id, version)
		if err != nil {
			return err
		}
		for _, link := range changes {
			state := link.State
			if link.IssueID != id || (state != "OPEN" && state != "CLOSED" && state != "MERGED") {
				return ErrInvalidInput
			}
			if state == "MERGED" && link.ObservedState == "" && !direct {
				// The link predates tracking. Do not replay historical merges on upgrade.
				state = "SETTLED"
			}
			result := tx.Exec(`UPDATE todo_pr_links SET observed_state = ?
				WHERE issue_id = ? AND provider = ? AND repo = ? AND number = ?
				AND relation = 'implements' AND COALESCE(observed_state, '') = ?`,
				state, id, link.Provider, link.Repo, link.Number, link.ObservedState)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return ErrVersionConflict
			}
			if state == "MERGED" {
				if _, err := recordMutation(tx, issue, EventInput{Kind: "pr_merged", Actor: "gavel",
					Body: "Merged " + link.URL, Payload: prLinkPayload(link.Ref(), nil)}); err != nil {
					return err
				}
			}
		}
		settled := tx.Exec(`UPDATE todo_pr_links SET observed_state = 'SETTLED'
			WHERE issue_id = ? AND relation = 'implements' AND observed_state = 'MERGED'
			AND NOT EXISTS (SELECT 1 FROM todo_pr_links WHERE issue_id = ? AND relation = 'implements'
				AND COALESCE(observed_state, '') NOT IN ('MERGED','CLOSED','SETTLED'))`, id, id)
		if settled.Error != nil {
			return settled.Error
		}
		if settled.RowsAffected == 0 {
			return nil
		}
		if err := tx.Exec(`UPDATE todo_issues SET status = ? WHERE id = ?`, StatusClosed, id).Error; err != nil {
			return err
		}
		_, err = recordMutation(tx, issue, EventInput{Kind: "updated", Actor: "gavel", Payload: map[string]any{"status": StatusClosed}})
		return err
	})
}
