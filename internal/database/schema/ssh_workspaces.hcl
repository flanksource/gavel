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
  column "digest" {
    type = text
    null = true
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

table "ssh_workspaces" {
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
  column "name" {
    type = text
    null = false
  }
  column "ref" {
    type = text
    null = false
  }
  column "sha" {
    type = text
    null = false
  }
  column "actor_uid" {
    type = uuid
    null = true
  }
  column "lease" {
    type = uuid
    null = true
  }
  column "expires_at" {
    type = timestamptz
    null = true
  }
  column "state" {
    type = text
    null = false
  }
  primary_key { columns = [column.id] }
  index "ssh_workspaces_identity" {
    unique = true
    columns = [column.repo_id, column.user_id, column.name]
  }
  foreign_key "ssh_workspaces_repo_id_fkey" {
    columns = [column.repo_id]
    ref_columns = [table.repos.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "ssh_workspaces_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "ssh_workspaces_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
}
