package native

import (
	"fmt"

	"github.com/flanksource/gavel/internal/artifacts"
	"github.com/flanksource/gavel/todos"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AttachmentOwnerKind owns the todo attachments an issue's body or history links.
const AttachmentOwnerKind = "todo"

// claimAttachments claims, for the issue, the uploaded attachments body links in org, so they
// no longer expire as orphans. Linked ids org never stored are left alone.
func claimAttachments(tx *gorm.DB, org, issueID uuid.UUID, body string) error {
	if err := artifacts.ClaimExisting(tx, artifacts.ClaimRequest{
		Org: org, Kind: artifacts.KindTodoAttachment, Refs: todos.AttachmentIDs(body),
		OwnerKind: AttachmentOwnerKind, OwnerID: issueID.String(),
	}); err != nil {
		return fmt.Errorf("issue %s: %w", issueID, err)
	}
	return nil
}

// claimEventAttachments is claimAttachments for an event body, in the issue's organization.
func claimEventAttachments(tx *gorm.DB, issue *lockedIssue, body string) error {
	if len(todos.AttachmentIDs(body)) == 0 {
		return nil
	}
	var org uuid.UUID
	if err := tx.Raw(`SELECT org_id FROM todo_workspaces WHERE id = ?`, issue.WorkspaceID).Row().Scan(&org); err != nil {
		return fmt.Errorf("find the organization of issue %s: %w", issue.ID, err)
	}
	return claimAttachments(tx, org, issue.ID, body)
}
