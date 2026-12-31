// The todo each comment thread was sent to. A thread has at most one: sending
// it again moves the link. Deleting either side deletes the link.
table "comment_todo_links" {
 schema = schema.public
 column "tenant_id" { type = text }
 column "comment_id" { type = text }
 column "issue_id" { type = uuid }
 column "created_at" {
  type = timestamptz
  default = sql("now()")
 }
 primary_key { columns = [column.tenant_id, column.comment_id] }
 index "comment_todo_links_issue" { columns = [column.issue_id] }
 foreign_key "comment_todo_links_comment" {
  columns = [column.tenant_id, column.comment_id]
  ref_columns = [table.comments.column.tenant_id, table.comments.column.id]
  on_delete = CASCADE
 }
 foreign_key "comment_todo_links_issue" {
  columns = [column.issue_id]
  ref_columns = [table.todo_issues.column.id]
  on_delete = CASCADE
 }
}
