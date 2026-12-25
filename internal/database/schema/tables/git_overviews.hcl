// The volatile half of the git state in git_state.hcl. A status scan of an
// unchanged worktree used to read git_worktrees' fingerprint and then rewrite
// its status_scanned_at: measured on a developer database, 2.2M of each over
// nine days against 186 rows, every rewrite a new WAL-logged tuple. That pair
// lives here instead, in UNLOGGED tables: confirming an unchanged scan is one
// UPDATE that writes no WAL, and the logged row is rewritten only when the
// status changed. The same holds for git_repos' refs_scanned_at.
//
// Everything here is derivable from the logged tables. Crash recovery truncates
// an UNLOGGED table; gavel_git_overview_ensure() rebuilds both when the tracker
// starts, and a row that is missing simply runs one full scan, whose write
// refills it by trigger.

table "git_worktree_overview" {
  schema   = schema.public
  unlogged = true

  column "repo_id" {
    null = false
    type = uuid
  }
  column "path" {
    null = false
    type = text
  }
  // NULL while the worktree's last scan failed, so the next scan is a full one.
  column "status_fingerprint" {
    null = true
    type = text
  }
  column "status_scanned_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.repo_id, column.path]
  }
  foreign_key "git_worktree_overview_repo_id_path_fkey" {
    columns     = [column.repo_id, column.path]
    ref_columns = [table.git_worktrees.column.repo_id, table.git_worktrees.column.path]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
}

// The repo-level counterpart, and the one place a repository's change is
// announced: the triggers in definitions/triggers_git.sql advance generation
// and notify whenever a column a reader renders actually changes, whoever wrote it.
table "git_repo_overview" {
  schema   = schema.public
  unlogged = true

  column "repo_id" {
    null = false
    type = uuid
  }
  // NULL while the repo's last ref scan failed, so the next scan is a full one.
  column "refs_fingerprint" {
    null = true
    type = text
  }
  column "refs_scanned_at" {
    null = true
    type = timestamptz
  }
  // From git_repo_generation_seq (171), a logged sequence rather than a counter
  // on the row: crash recovery truncates this table, and the rebuild must never
  // hand a UI client a generation lower than one it has already seen.
  column "generation" {
    null = false
    type = bigint
  }

  primary_key {
    columns = [column.repo_id]
  }
  foreign_key "git_repo_overview_repo_id_fkey" {
    columns     = [column.repo_id]
    ref_columns = [table.git_repos.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
}
