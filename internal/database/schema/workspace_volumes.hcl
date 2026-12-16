# What each agent-substrate actor's workspace volumes serve, registered under the actor's UID
# before it first resumes, when Substrate asks serve's CSI controller to create its volumes.
table "workspace_actors" {
  schema = schema.public
  column "actor_uid" {
    null = false
    type = uuid
  }
  column "org_id" {
    null = false
    type = uuid
  }
  column "repo_id" {
    null = false
    type = uuid
  }
  # The ref checked out, or, with run_id, the ref the run is of.
  column "ref" {
    null = true
    type = text
  }
  column "run_id" {
    null = true
    type = uuid
  }
  column "links" {
    null    = false
    type    = jsonb
    default = sql("'[]'::jsonb")
  }
  # Runs of any ref share the actor, a sticky sandbox's, so its caches never publish back.
  column "interactive" {
    null = false
    type = boolean
    default = false
  }
  column "shared" {
    null    = false
    type    = boolean
    default = false
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.actor_uid] }
  foreign_key "workspace_actors_org_id_fkey" {
    columns     = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  foreign_key "workspace_actors_repo_id_fkey" {
    columns     = [column.repo_id]
    ref_columns = [table.repos.column.id]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  check "workspace_actors_source" {
    expr = "run_id IS NOT NULL OR ref IS NOT NULL"
  }
}

# The CSI volumes Substrate created for registered actors, the node each is published to, and
# when it was deleted, which gavel-proxy's reaper asks before dropping a volume's data.
table "workspace_volumes" {
  schema = schema.public
  column "id" {
    null = false
    type = text
  }
  column "actor_uid" {
    null = false
    type = uuid
  }
  column "name" {
    null = false
    type = text
  }
  column "profile" {
    null = false
    type = text
  }
  column "shell" {
    null = true
    type = text
  }
  column "node" {
    null = true
    type = text
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  column "deleted_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  foreign_key "workspace_volumes_actor_uid_fkey" {
    columns     = [column.actor_uid]
    ref_columns = [table.workspace_actors.column.actor_uid]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  check "workspace_volumes_profile" {
    expr = "profile IN ('workspace', 'cache')"
  }
}
