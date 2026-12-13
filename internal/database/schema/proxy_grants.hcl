# The platform operator enables proxy execution and sets the org's job and template limits.
# CPU, memory and storage come from the concurrent limits in org_budgets.
table "org_proxy_policies" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "version" {
    null = false
    type = bigint
  }
  column "concurrent_jobs" {
    null = false
    type = integer
  }
  column "concurrent_warms" {
    null = false
    type = integer
  }
  column "job_timeout_seconds" {
    null = false
    type = integer
  }
  column "max_templates" {
    null = false
    type = integer
  }
  column "max_template_age_seconds" {
    null = false
    type = integer
  }
  column "allow_cache_publish" {
    null    = false
    type    = boolean
    default = false
  }
  primary_key { columns = [column.org_id] }
  foreign_key "org_proxy_policies_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  check "org_proxy_policies_positive_limits" {
    expr = "version > 0 AND concurrent_jobs > 0 AND concurrent_warms > 0 AND job_timeout_seconds > 0 AND max_templates > 0 AND max_template_age_seconds > 0"
  }
}

# A dedicated protected CI key is trusted only for its exact registered repository.
table "proxy_publisher_keys" {
  schema = schema.public
  column "repo_id" {
    null = false
    type = uuid
  }
  column "key_id" {
    null = false
    type = uuid
  }
  primary_key { columns = [column.repo_id, column.key_id] }
  foreign_key "proxy_publisher_keys_repo_id_fkey" {
    columns     = [column.repo_id]
    ref_columns = [table.repos.column.id]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  foreign_key "proxy_publisher_keys_key_id_fkey" {
    columns     = [column.key_id]
    ref_columns = [table.user_ssh_keys.column.id]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  index "proxy_publisher_keys_key_id_idx" { columns = [column.key_id] }
}
