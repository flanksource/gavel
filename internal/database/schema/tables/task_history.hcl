table "task_run_history" {
  schema = schema.public

  # An update-in-place ring: a few dozen live rows whose run and snapshots
  # documents are rewritten continuously as a run progresses. Measured before
  # these settings: 475,081 updates against one insert and 40 live rows, leaving
  # 1,734 dead tuples over 387 heap pages and driving 109 autovacuum cycles.
  # Room in each page keeps a rewrite HOT, and the low scale factors make
  # autovacuum start on a table too small for the default 20% threshold.
  storage_params {
    fillfactor                      = 70
    autovacuum_vacuum_scale_factor  = 0.01
    autovacuum_analyze_scale_factor = 0.01
    autovacuum_vacuum_cost_delay    = 0
  }

  column "user_id" {
    null = true
    type = uuid
  }
  column "org_id" {
    null    = false
    type    = uuid
    default = local.org_default
  }
  foreign_key "task_run_history_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  foreign_key "task_run_history_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "task_run_history_owner_idx" { columns = [column.org_id, column.user_id] }

  column "id" {
    null = false
    type = text
  }
  column "started_at" {
    null = false
    type = timestamptz
  }
  column "run" {
    null = false
    type = jsonb
  }
  column "snapshots" {
    null = false
    type = jsonb
  }
  column "archived_at" {
    null = false
    type = timestamptz
  }
  column "expires_at" {
    null = false
    type = timestamptz
  }

  primary_key { columns = [column.id] }
  # There is no started_at index. List sorts by started_at, but it does so after
  # an expires_at filter over a table that holds a few dozen live rows, so the
  # planner sorts the whole set instead -- 0 scans measured against 147,915 on
  # the expires_at index it does use.
  index "idx_task_run_history_expires_at" { columns = [column.expires_at] }
}
