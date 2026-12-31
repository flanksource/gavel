# Internal UUIDs remain independent of Clerk's external IDs. The issuer is part
# of each identity so development/production Clerk instances never collide.
table "users" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
    default = sql("gen_random_uuid()")
  }
  column "issuer" {
    null = false
    type = text
  }
  column "clerk_user_id" {
    null = false
    type = text
  }
  column "name" {
    null = false
    type = text
    default = ""
  }
  column "email" {
    null = false
    type = text
    default = ""
  }
  column "email_verified" {
    null = false
    type = boolean
    default = false
  }
  # The username of the user's GitHub connection in Clerk, for the @me PR filter.
  column "github_login" {
    null = true
    type = text
  }
  # The numeric ID of the user's GitHub connection in Clerk, for their GitHub noreply address,
  # <id>+<login>@users.noreply.github.com, which GitHub links to their profile.
  column "github_id" {
    null = true
    type = bigint
  }
  # The name and email the user's hosted runs commit as, set in their settings; NULL falls back
  # to their GitHub identity, or their gavel account without one (see package commitauthor).
  column "commit_name" {
    null = true
    type = text
  }
  column "commit_email" {
    null = true
    type = text
  }
  # Whether the user's Clerk public_metadata.gavel_role is platform_admin, for the
  # platform dashboard that reads every organization.
  column "platform_admin" {
    null = false
    type = boolean
    default = false
  }
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  # Users are soft-deleted: their row stays so what they created keeps its creator.
  column "deleted_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  index "users_clerk_identity_key" {
    unique = true
    columns = [column.issuer, column.clerk_user_id]
  }
  check "users_identity_nonempty" { expr = "issuer <> '' AND clerk_user_id <> ''" }
}

table "orgs" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
    default = sql("gen_random_uuid()")
  }
  column "issuer" {
    null = false
    type = text
  }
  column "clerk_org_id" {
    null = false
    type = text
  }
  # Slug is metadata, not the tenant's stable identity. OAuth may omit it.
  column "slug" {
    null = true
    type = text
  }
  column "name" {
    null = false
    type = text
    default = ""
  }
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  # The size of the organization's sandbox environments on substrate, set by a platform admin;
  # null is serve's default size.
  column "sandbox_cpu_millicores" {
    null = true
    type = bigint
  }
  column "sandbox_memory_bytes" {
    null = true
    type = bigint
  }
  primary_key { columns = [column.id] }
  index "orgs_clerk_identity_key" {
    unique = true
    columns = [column.issuer, column.clerk_org_id]
  }
  index "orgs_issuer_slug_key" {
    unique = true
    columns = [column.issuer, column.slug]
    where = "slug IS NOT NULL"
  }
  check "orgs_identity_nonempty" { expr = "issuer <> '' AND clerk_org_id <> ''" }
  check "orgs_slug_nonempty" { expr = "slug IS NULL OR (slug <> '' AND slug = btrim(slug))" }
  check "orgs_sandbox_size_whole" { expr = "(sandbox_cpu_millicores IS NULL) = (sandbox_memory_bytes IS NULL) AND (sandbox_cpu_millicores IS NULL OR (sandbox_cpu_millicores > 0 AND sandbox_memory_bytes > 0))" }
}

# Captain owns its schema. These Gavel-owned sidecars attach ownership without
# modifying upstream tables or risking removal by Captain's migrator. Child
# turns, runs, plans, calls, messages, events and artifacts inherit via session.
# They hold Captain IDs without foreign keys (Gavel installs no DDL on Captain's
# tables); every migration deletes rows whose Captain resource is gone.
table "session_owners" {
  schema = schema.public
  column "session_id" {
    null = false
    type = uuid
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
  foreign_key "session_owners_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  # The sandbox run whose transcript the session is, so its calls spend the model keys the run
  # started with; NULL for sessions not of a run.
  column "run_id" {
    null = true
    type = uuid
  }
  primary_key { columns = [column.session_id] }
  foreign_key "session_owners_run_id_fkey" {
    columns = [column.run_id]
    ref_columns = [table.sandbox_runs.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  foreign_key "session_owners_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "session_owners_user_id_idx" { columns = [column.user_id] }
  index "session_owners_org_id_idx" { columns = [column.org_id] }
  index "session_owners_run_id_idx" { columns = [column.run_id] }
}

table "api_token_owners" {
  schema = schema.public
  column "token_id" {
    null = false
    type = uuid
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
  foreign_key "api_token_owners_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  primary_key { columns = [column.token_id] }
  foreign_key "api_token_owners_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "api_token_owners_user_id_idx" { columns = [column.user_id] }
  index "api_token_owners_org_id_idx" { columns = [column.org_id] }
}

table "runtime_profile_owners" {
  schema = schema.public
  column "profile_id" {
    null = false
    type = uuid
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
  foreign_key "runtime_profile_owners_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  primary_key { columns = [column.profile_id] }
  foreign_key "runtime_profile_owners_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "runtime_profile_owners_user_id_idx" { columns = [column.user_id] }
  index "runtime_profile_owners_org_id_idx" { columns = [column.org_id] }
}

table "runtime_preset_owners" {
  schema = schema.public
  column "preset_id" {
    null = false
    type = uuid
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
  foreign_key "runtime_preset_owners_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  primary_key { columns = [column.preset_id] }
  foreign_key "runtime_preset_owners_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "runtime_preset_owners_user_id_idx" { columns = [column.user_id] }
  index "runtime_preset_owners_org_id_idx" { columns = [column.org_id] }
}
