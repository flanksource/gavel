table "workspace_access" {
  schema = schema.public
  column "id" {
    type = uuid
    null = false
  }
  column "org_id" {
    type = uuid
    null = false
  }
  column "repo_id" {
    type = uuid
    null = false
  }
  column "user_id" {
    type = uuid
    null = false
  }
  column "key_id" {
    type = uuid
    null = true
  }
  column "workspace" {
    type = text
    null = false
  }
  column "policy" {
    type = jsonb
    null = false
  }
  column "expires_at" {
    type = timestamptz
    null = false
  }
  primary_key { columns = [column.id] }
  index "workspace_access_identity" {
    unique = true
    columns = [column.key_id, column.repo_id]
  }
  foreign_key "workspace_access_repo_id_fkey" {
    columns = [column.repo_id]
    ref_columns = [table.repos.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "workspace_access_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "workspace_access_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "workspace_access_key_id_fkey" {
    columns = [column.key_id]
    ref_columns = [table.user_ssh_keys.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
}

table "proxy_budget_versions" {
 schema = schema.public
 column "org_id" { type = uuid }
 column "revision" { type = bigint }
 column "limits" { type = jsonb }
 primary_key { columns = [column.org_id] }
}
table "proxy_usage_history" {
 schema = schema.public
 column "org_id" { type = uuid }
 column "epoch" { type = text }
 column "sequence" { type = bigint }
 column "observed_at" { type = timestamptz }
 column "event" { type = jsonb }
 primary_key { columns = [column.org_id,column.epoch,column.sequence] }
 index "proxy_usage_by_time" { columns = [column.observed_at] }
}
table "proxy_usage_checkpoints" {
 schema = schema.public
 column "org_id" { type = uuid }
 column "epoch" { type = text }
 column "sequence" { type = bigint }
 column "snapshot" { type = jsonb }
 primary_key { columns = [column.org_id] }
}
