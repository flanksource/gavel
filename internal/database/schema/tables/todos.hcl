table "todo_workspaces" {
  schema = schema.public

  column "user_id" {
    null = true
    type = uuid
  }
  column "org_id" {
    null    = false
    type    = uuid
    default = local.org_default
  }
  foreign_key "todo_workspaces_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  foreign_key "todo_workspaces_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "todo_workspaces_owner_idx" { columns = [column.org_id, column.user_id] }

  column "id" {
    null    = false
    type    = uuid
    default = sql("gen_random_uuid()")
  }
  column "repo_key" {
    null = true
    type = text
  }
  column "display_name" {
    null = true
    type = text
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.id]
  }

  index "todo_workspaces_repo_key_key" {
    unique  = true
    columns = [column.org_id, column.repo_key]
  }

  check "todo_workspaces_repo_key_normalized" {
    expr = "repo_key IS NULL OR (repo_key <> '' AND repo_key = lower(btrim(repo_key)))"
  }
}

table "todo_workspace_paths" {
  schema = schema.public

  column "workspace_id" {
    null = false
    type = uuid
  }
  column "path" {
    null = false
    type = text
  }
  column "is_primary" {
    null    = false
    type    = boolean
    default = false
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.workspace_id, column.path]
  }

  foreign_key "todo_workspace_paths_workspace_id_fkey" {
    columns     = [column.workspace_id]
    ref_columns = [table.todo_workspaces.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "todo_workspace_paths_path_key" {
    unique  = true
    columns = [column.path]
  }
  index "todo_workspace_paths_primary_key" {
    unique  = true
    columns = [column.workspace_id]
    where   = "is_primary"
  }

  check "todo_workspace_paths_path_normalized" {
    expr = "path <> '' AND path = btrim(path)"
  }
}

# todo_labels stores the presentation of a label — its colour, glyph and
# description. A row with a NULL workspace_id is a global definition applying to
# every workspace; a workspace-scoped row of the same name shadows it. Built-in
# defaults are NOT seeded here: they are a lower tier in the resolution chain, so
# this table only ever holds what someone actually edited.
table "todo_labels" {
  schema = schema.public

  # Workspace labels inherit org ownership. Global editable definitions may
  # belong to an org directly; NULL preserves existing local/global definitions.
  column "org_id" {
    null    = false
    type    = uuid
    default = local.org_default
  }
  foreign_key "todo_labels_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = RESTRICT
    on_update   = NO_ACTION
  }
  column "updated_by_user_id" {
    null = true
    type = uuid
  }
  foreign_key "todo_labels_updated_by_user_id_fkey" {
    columns = [column.updated_by_user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "todo_labels_org_id_idx" { columns = [column.org_id] }

  column "id" {
    null    = false
    type    = uuid
    default = sql("gen_random_uuid()")
  }
  column "workspace_id" {
    null = true
    type = uuid
  }
  column "name" {
    null = false
    type = text
  }
  column "color" {
    null = false
    type = text
  }
  column "icon" {
    null    = false
    type    = text
    default = ""
  }
  column "description" {
    null    = false
    type    = text
    default = ""
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "todo_labels_workspace_id_fkey" {
    columns     = [column.workspace_id]
    ref_columns = [table.todo_workspaces.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  # Two partial unique indexes rather than one composite: Postgres treats NULLs
  # as distinct in a unique index, so a plain unique(workspace_id, name) would
  # happily allow two global rows for the same label.
  index "todo_labels_workspace_name_key" {
    unique  = true
    columns = [column.workspace_id, column.name]
    where   = "workspace_id IS NOT NULL"
  }
  index "todo_labels_global_name_key" {
    unique  = true
    columns = [column.org_id, column.name]
    where   = "workspace_id IS NULL"
  }

  # Mirrors labels.Normalize (lowercase + trim), which is also what
  # native.normalizeStrings applies to todo_issues.labels — so a definition
  # written here always matches a label stored there.
  check "todo_labels_name_normalized" {
    expr = "name <> '' AND name = lower(btrim(name))"
  }
  # The palette in todos/labels/palette.go. Colour is a hue token rather than a
  # hex value so one stored value renders in the terminal (clicky resolves the
  # tailwind classes to termenv colours) and in the dashboard.
  check "todo_labels_color_check" {
    expr = "color = ANY (ARRAY['slate'::text, 'red'::text, 'orange'::text, 'amber'::text, 'yellow'::text, 'lime'::text, 'green'::text, 'emerald'::text, 'teal'::text, 'cyan'::text, 'sky'::text, 'blue'::text, 'indigo'::text, 'violet'::text, 'purple'::text, 'fuchsia'::text, 'pink'::text, 'rose'::text])"
  }
}

table "todo_issues" {
  schema = schema.public

  # Rows are updated in place: on every status, label and body edit.
  # The table stays too small for autovacuum's default 20% threshold, and
  # without free room in a page each rewrite moves the row to another one.
  storage_params {
    fillfactor                      = 70
    autovacuum_vacuum_scale_factor  = 0.02
    autovacuum_analyze_scale_factor = 0.02
    autovacuum_vacuum_cost_delay    = 0
  }

  column "create_key" {
    null = true
    type = text
  }
  column "create_hash" {
    null = true
    type = text
  }
  column "create_result" {
    null = true
    type = jsonb
  }
  index "todo_issues_create_key_idx" {
    unique = true
    columns = [column.create_key]
  }

  # Organization ownership is inherited from workspace_id.
  column "created_by_user_id" {
    null = true
    type = uuid
  }
  foreign_key "todo_issues_created_by_user_id_fkey" {
    columns = [column.created_by_user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "todo_issues_created_by_user_id_idx" { columns = [column.created_by_user_id] }

  column "id" {
    null    = false
    type    = uuid
    default = sql("gen_random_uuid()")
  }
  column "workspace_id" {
    null = false
    type = uuid
  }
  column "title" {
    null = false
    type = text
  }
  column "body" {
    null    = false
    type    = text
    default = ""
  }
  column "verification" {
    null    = false
    type    = text
    default = ""
  }
  column "pr" {
    null = true
    type = jsonb
  }
  column "labels" {
    null    = false
    type    = sql("text[]")
    default = sql("'{}'::text[]")
  }
  column "priority" {
    null    = false
    type    = text
    default = "medium"
  }
  # Hosted todos are private to their creator unless made public to the org.
  column "visibility" {
    null    = false
    type    = text
    default = "private"
  }
  column "status" {
    null    = false
    type    = text
    default = "open"
  }
  # When the issue was archived; NULL while it is not. Archiving hides an issue
  # from lists without touching its status, so unarchiving restores it as it was.
  column "archived_at" {
    null = true
    type = timestamptz
  }
  column "active_prompt_run_id" {
    null = true
    type = uuid
  }
  column "selected_plan_id" {
    null = true
    type = uuid
  }
  # The one todo this issue was split out of. The hierarchy is a single level:
  # native.SetIssueParent refuses a parent that is itself a child.
  column "parent_issue_id" {
    null = true
    type = uuid
  }
  column "version" {
    null    = false
    type    = bigint
    default = 0
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  column "updated_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "todo_issues_workspace_id_fkey" {
    columns     = [column.workspace_id]
    ref_columns = [table.todo_workspaces.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
  foreign_key "todo_issues_active_prompt_run_link_fkey" {
    columns     = [column.id, column.active_prompt_run_id]
    ref_columns = [table.todo_issue_prompt_runs.column.issue_id, table.todo_issue_prompt_runs.column.prompt_run_id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }
  foreign_key "todo_issues_selected_plan_link_fkey" {
    columns     = [column.id, column.selected_plan_id]
    ref_columns = [table.todo_issue_plans.column.issue_id, table.todo_issue_plans.column.plan_id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }
  # workspace_id is part of the key so a parent can only be in the same workspace.
  foreign_key "todo_issues_parent_fkey" {
    columns     = [column.parent_issue_id, column.workspace_id]
    ref_columns = [column.id, column.workspace_id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  # A unique constraint, not a unique index: Atlas writes a self-referencing
  # foreign key inside CREATE TABLE and creates indexes after it, so
  # todo_issues_parent_fkey can only name a key that CREATE TABLE itself
  # declares. A database that already has this as a unique index keeps it.
  unique "todo_issues_id_workspace_id_key" {
    columns = [column.id, column.workspace_id]
  }
  index "todo_issues_parent_idx" {
    columns = [column.parent_issue_id]
    where   = "parent_issue_id IS NOT NULL"
  }
  index "todo_issues_workspace_id_idx" {
    columns = [column.workspace_id]
  }
  index "todo_issues_status_idx" {
    columns = [column.workspace_id, column.status]
  }
  index "todo_issues_labels_idx" {
    columns = [column.labels]
    type    = GIN
  }

  check "todo_issues_title_not_empty" {
    expr = "btrim(title) <> ''"
  }
  check "todo_issues_visibility_check" {
    expr = "visibility = ANY (ARRAY['private'::text, 'public'::text])"
  }
  check "todo_issues_priority_check" {
    expr = "priority = ANY (ARRAY['low'::text, 'medium'::text, 'high'::text, 'critical'::text])"
  }
  check "todo_issues_status_check" {
    expr = "status = ANY (ARRAY['draft'::text, 'open'::text, 'verified'::text, 'closed'::text, 'cancelled'::text])"
  }
  check "todo_issues_version_nonnegative" {
    expr = "version >= 0"
  }
  check "todo_issues_parent_not_self" {
    expr = "parent_issue_id IS NULL OR parent_issue_id <> id"
  }
}

table "todo_issue_aliases" {
  schema = schema.public

  column "workspace_id" {
    null = false
    type = uuid
  }
  column "alias" {
    null = false
    type = text
  }
  column "issue_id" {
    null = false
    type = uuid
  }
  column "kind" {
    null = true
    type = text
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.workspace_id, column.alias]
  }

  foreign_key "todo_issue_aliases_issue_workspace_fkey" {
    columns     = [column.issue_id, column.workspace_id]
    ref_columns = [table.todo_issues.column.id, table.todo_issues.column.workspace_id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "todo_issue_aliases_issue_id_idx" {
    columns = [column.issue_id]
  }

  check "todo_issue_aliases_alias_normalized" {
    expr = "alias <> '' AND alias = lower(btrim(alias))"
  }
  check "todo_issue_aliases_kind_not_empty" {
    expr = "kind IS NULL OR (kind <> '' AND kind = lower(btrim(kind)))"
  }
}

table "todo_issue_relationships" {
  schema = schema.public

  column "workspace_id" {
    null = false
    type = uuid
  }
  column "issue_id" {
    null = false
    type = uuid
  }
  column "target_issue_id" {
    null = false
    type = uuid
  }
  column "relation" {
    null = false
    type = text
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.workspace_id, column.issue_id, column.target_issue_id, column.relation]
  }

  foreign_key "todo_issue_relationships_workspace_id_fkey" {
    columns     = [column.workspace_id]
    ref_columns = [table.todo_workspaces.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }
  foreign_key "todo_issue_relationships_issue_workspace_fkey" {
    columns     = [column.issue_id, column.workspace_id]
    ref_columns = [table.todo_issues.column.id, table.todo_issues.column.workspace_id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }
  foreign_key "todo_issue_relationships_target_workspace_fkey" {
    columns     = [column.target_issue_id, column.workspace_id]
    ref_columns = [table.todo_issues.column.id, table.todo_issues.column.workspace_id]
    on_update   = NO_ACTION
    on_delete   = NO_ACTION
  }

  index "todo_issue_relationships_target_idx" {
    columns = [column.workspace_id, column.target_issue_id, column.relation]
  }

  check "todo_issue_relationships_relation_check" {
    expr = "relation = ANY (ARRAY['depends_on'::text, 'related_to'::text, 'duplicates'::text])"
  }
  check "todo_issue_relationships_not_self" {
    expr = "issue_id <> target_issue_id"
  }
  # related_to and duplicates are symmetric, so each pair is stored once with the
  # lower id first; depends_on is directed and keeps its own order.
  check "todo_issue_relationships_related_order" {
    expr = "relation = 'depends_on' OR issue_id < target_issue_id"
  }
}

# Pull requests linked to an issue. The issue's own pr column stays its primary
# (working) PR and is mirrored here as an implements link; triage and manual
# links add more. There is no foreign key to pull_requests: a link may predate
# the poller's first sync of that PR, so title and state are joined at read time.
table "todo_pr_links" {
  schema = schema.public

  column "workspace_id" {
    null = false
    type = uuid
  }
  column "issue_id" {
    null = false
    type = uuid
  }
  column "provider" {
    null = false
    type = text
  }
  # Lower-cased repository key (owner/name, or org[/project]/name for Azure);
  # see types.PRRefFromURL.
  column "repo" {
    null = false
    type = text
  }
  column "number" {
    null = false
    type = bigint
  }
  column "url" {
    null = false
    type = text
  }
  column "relation" {
    null = false
    type = text
  }
  column "source" {
    null = false
    type = text
  }
  # NULL on pre-existing links: the first refresh establishes a baseline.
  column "observed_state" {
    null = true
    type = text
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.workspace_id, column.issue_id, column.provider, column.repo, column.number]
  }

  # ON UPDATE CASCADE follows an issue moved to another workspace.
  foreign_key "todo_pr_links_issue_workspace_fkey" {
    columns     = [column.issue_id, column.workspace_id]
    ref_columns = [table.todo_issues.column.id, table.todo_issues.column.workspace_id]
    on_update   = CASCADE
    on_delete   = CASCADE
  }

  index "todo_pr_links_pr_idx" {
    columns = [column.provider, column.repo, column.number]
  }

  check "todo_pr_links_provider_check" {
    expr = "provider = ANY (ARRAY['github'::text, 'azure'::text, 'gitlab'::text])"
  }
  check "todo_pr_links_repo_normalized" {
    expr = "repo <> '' AND repo = lower(repo)"
  }
  check "todo_pr_links_number_positive" {
    expr = "number > 0"
  }
  check "todo_pr_links_relation_check" {
    expr = "relation = ANY (ARRAY['implements'::text, 'related'::text])"
  }
  check "todo_pr_links_source_check" {
    expr = "source = ANY (ARRAY['triage'::text, 'manual'::text])"
  }
}

table "todo_issue_events" {
  schema = schema.public

  # Keep the existing free-form actor for system/agent events.
  column "actor_user_id" {
    null = true
    type = uuid
  }
  foreign_key "todo_issue_events_actor_user_id_fkey" {
    columns = [column.actor_user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "todo_issue_events_actor_user_id_idx" { columns = [column.actor_user_id] }

  column "id" {
    null    = false
    type    = uuid
    default = sql("gen_random_uuid()")
  }
  column "issue_id" {
    null = false
    type = uuid
  }
  column "sequence" {
    null = false
    type = bigint
  }
  column "kind" {
    null = false
    type = text
  }
  column "actor" {
    null = true
    type = text
  }
  column "body" {
    null = true
    type = text
  }
  column "payload" {
    null    = false
    type    = jsonb
    default = sql("'{}'::jsonb")
  }
  column "source" {
    null    = false
    type    = text
    default = "gavel"
  }
  column "source_id" {
    null = true
    type = text
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "todo_issue_events_issue_id_fkey" {
    columns     = [column.issue_id]
    ref_columns = [table.todo_issues.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "todo_issue_events_issue_sequence_key" {
    unique  = true
    columns = [column.issue_id, column.sequence]
  }
  index "todo_issue_events_source_id_key" {
    unique  = true
    columns = [column.source, column.source_id]
    where   = "source_id IS NOT NULL"
  }
  index "todo_issue_events_created_at_idx" {
    columns = [column.issue_id, column.created_at]
  }

  check "todo_issue_events_sequence_positive" {
    expr = "sequence > 0"
  }
  check "todo_issue_events_kind_not_empty" {
    expr = "kind <> '' AND kind = lower(btrim(kind))"
  }
  check "todo_issue_events_source_not_empty" {
    expr = "source <> '' AND source = lower(btrim(source))"
  }
  check "todo_issue_events_source_id_not_empty" {
    expr = "source_id IS NULL OR btrim(source_id) <> ''"
  }
}

table "todo_issue_prompt_runs" {
  schema = schema.public

  # Rows are updated in place: by every ownership heartbeat while a run is in flight.
  # The table stays too small for autovacuum's default 20% threshold, and
  # without free room in a page each rewrite moves the row to another one.
  storage_params {
    fillfactor                      = 70
    autovacuum_vacuum_scale_factor  = 0.02
    autovacuum_analyze_scale_factor = 0.02
    autovacuum_vacuum_cost_delay    = 0
  }

  column "requested_by_user_id" {
    null = true
    type = uuid
  }
  foreign_key "todo_issue_prompt_runs_requested_by_user_id_fkey" {
    columns = [column.requested_by_user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "todo_issue_prompt_runs_requested_by_user_id_idx" { columns = [column.requested_by_user_id] }

  column "issue_id" {
    null = false
    type = uuid
  }
  column "prompt_run_id" {
    null = false
    type = uuid
  }
  column "step_kind" {
    null = false
    type = text
  }
  column "ordinal" {
    null = false
    type = integer
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  # The process driving this run. A prompt run is finalized in-process, so a
  # dispatcher that exits without finalizing would otherwise leave the run
  # non-terminal forever and Captain's active-run index would block the issue
  # for good. These columns let another process prove the owner is gone and
  # reclaim the run. NULL means unowned: never claimed, already released, or
  # written before ownership existed — all of which read as orphaned.
  column "owner_host_id" {
    null = true
    type = text
  }
  column "owner_pid" {
    null = true
    type = bigint
  }
  column "owner_started_at" {
    null = true
    type = timestamptz
  }
  column "owner_token" {
    null = true
    type = uuid
  }
  column "owner_heartbeat_at" {
    null = true
    type = timestamptz
  }

  primary_key {
    columns = [column.issue_id, column.prompt_run_id]
  }

  foreign_key "todo_issue_prompt_runs_issue_id_fkey" {
    columns     = [column.issue_id]
    ref_columns = [table.todo_issues.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "todo_issue_prompt_runs_prompt_run_id_key" {
    unique  = true
    columns = [column.prompt_run_id]
  }
  index "todo_issue_prompt_runs_step_ordinal_key" {
    unique  = true
    columns = [column.issue_id, column.step_kind, column.ordinal]
  }

  # Lifecycle steps are project-defined data, so only the shape of the name is a
  # database concern. Which names are legal belongs to the lifecycle definition.
  # 140_todo_prompt_run_step_open.sql installs this same check on every new
  # database, after the schema. To change the expression, also add a script that
  # depends on 140 and replaces the check. Editing 140 would run 141 again.
  check "todo_issue_prompt_runs_step_kind_check" {
    expr = "step_kind <> '' AND step_kind = lower(btrim(step_kind))"
  }
  check "todo_issue_prompt_runs_ordinal_nonnegative" {
    expr = "ordinal >= 0"
  }
  check "todo_issue_prompt_runs_owner_complete" {
    expr = "owner_host_id IS NULL OR (owner_pid > 0 AND owner_started_at IS NOT NULL AND owner_token IS NOT NULL)"
  }
}

table "todo_issue_plans" {
  schema = schema.public

  column "created_by_user_id" {
    null = true
    type = uuid
  }
  foreign_key "todo_issue_plans_created_by_user_id_fkey" {
    columns = [column.created_by_user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "todo_issue_plans_created_by_user_id_idx" { columns = [column.created_by_user_id] }

  column "issue_id" {
    null = false
    type = uuid
  }
  column "plan_id" {
    null = false
    type = uuid
  }
  column "ordinal" {
    null = false
    type = integer
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.issue_id, column.plan_id]
  }

  foreign_key "todo_issue_plans_issue_id_fkey" {
    columns     = [column.issue_id]
    ref_columns = [table.todo_issues.column.id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "todo_issue_plans_ordinal_key" {
    unique  = true
    columns = [column.issue_id, column.ordinal]
  }
  # Captain's delete guard (registered in database.go) probes this column on
  # every captain_plans delete; the primary key leads with issue_id.
  index "todo_issue_plans_plan_id_idx" {
    columns = [column.plan_id]
  }

  check "todo_issue_plans_ordinal_nonnegative" {
    expr = "ordinal >= 0"
  }
}

# How a run step's worktree commits reached a branch: cherry-picked onto the
# checkout's branch (merge) or opened as a pull request (pr). One row per run,
# written by `gavel todo land` together with a run_landed event.
table "todo_run_landings" {
  schema = schema.public

  column "prompt_run_id" {
    null = false
    type = uuid
  }
  column "issue_id" {
    null = false
    type = uuid
  }
  column "via" {
    null = false
    type = text
  }
  column "target_branch" {
    null = false
    type = text
  }
  column "landed_sha" {
    null = false
    type = text
  }
  column "pr_number" {
    null = true
    type = integer
  }
  column "pr_url" {
    null = true
    type = text
  }
  column "commit_count" {
    null = false
    type = integer
  }
  column "branch_deleted_at" {
    null = true
    type = timestamptz
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }

  primary_key {
    columns = [column.prompt_run_id]
  }

  # A landing is only ever of a run linked to its issue; unlinking the run or
  # deleting the issue takes the landing with it.
  foreign_key "todo_run_landings_prompt_run_fkey" {
    columns     = [column.issue_id, column.prompt_run_id]
    ref_columns = [table.todo_issue_prompt_runs.column.issue_id, table.todo_issue_prompt_runs.column.prompt_run_id]
    on_update   = NO_ACTION
    on_delete   = CASCADE
  }

  index "todo_run_landings_issue_id_idx" {
    columns = [column.issue_id]
  }

  check "todo_run_landings_via_check" {
    expr = "via IN ('merge', 'pr')"
  }
  check "todo_run_landings_pr_complete" {
    expr = "(via = 'pr') = (pr_number IS NOT NULL AND pr_url IS NOT NULL)"
  }
  check "todo_run_landings_landed_not_empty" {
    expr = "btrim(target_branch) <> '' AND btrim(landed_sha) <> ''"
  }
  check "todo_run_landings_commit_count_positive" {
    expr = "commit_count > 0"
  }
}
