variable "hosted" {
  type = bool
  default = false
}

# Omit the default in SaaS even on upgrades that retain the old local row.
locals {
  org_default = var.hosted ? null : sql("'00000000-0000-0000-0000-000000000001'::uuid")
}

# Organization-scoped tables for hosted mode: memberships, SSH keys, repositories,
# GitHub App installations, per-org settings and sandboxed runs.
table "org_memberships" {
  schema = schema.public
  column "user_id" {
    null = false
    type = uuid
  }
  column "org_id" {
    null = false
    type = uuid
  }
  column "role" {
    null = false
    type = text
  }
  column "synced_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.user_id, column.org_id] }
  foreign_key "org_memberships_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "org_memberships_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_memberships_org_id_idx" { columns = [column.org_id] }
}

# SSH keys belong to users, not orgs: one key authenticates its user for every org they're in.
table "user_ssh_keys" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
    default = sql("gen_random_uuid()")
  }
  column "user_id" {
    null = false
    type = uuid
  }
  column "name" {
    null = false
    type = text
    default = ""
  }
  # SHA256 form, as produced by gossh.FingerprintSHA256.
  column "fingerprint" {
    null = false
    type = text
  }
  # The authorized_keys line.
  column "public_key" {
    null = false
    type = text
  }
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "last_used_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  foreign_key "user_ssh_keys_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "user_ssh_keys_fingerprint_key" {
    unique = true
    columns = [column.fingerprint]
  }
  index "user_ssh_keys_user_id_idx" { columns = [column.user_id] }
}

# Each user's own model keys, such as a Claude subscription's token: at most one per provider,
# used only by the agent runs that user starts, never by an organization's other members or its
# system jobs (package modelkeys).
table "user_model_keys" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
    default = sql("gen_random_uuid()")
  }
  column "user_id" {
    null = false
    type = uuid
  }
  column "provider" {
    null = false
    type = text
  }
  # A modelkeys.PersonalKinds name, e.g. claude-code-oauth-token.
  column "kind" {
    null = false
    type = text
  }
  column "ciphertext" {
    null = false
    type = bytea
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.id] }
  index "user_model_keys_user_provider_idx" {
    unique = true
    columns = [column.user_id, column.provider]
  }
  foreign_key "user_model_keys_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
}

# Apps that ask to run agent sessions as a user, one per user and OAuth client. The app makes the row
# with its access token; only the user, in the browser, approves it and picks where its agents run
# (pr/ui/agent_links.go).
table "agent_links" {
  schema = schema.public
  column "user_id" {
    null = false
    type = uuid
  }
  # The app's OAuth client ID, from its access token.
  column "client_id" {
    null = false
    type = text
  }
  # What the app calls itself; nothing verifies it.
  column "name" {
    null = false
    type = text
  }
  # The app's MCP server, whose tools its agents get.
  column "mcp_url" {
    null = false
    type = text
  }
  # How turns are let in to it: token, one the app sends with each turn, or oauth, the user's own
  # sign-in in agent_link_sign_ins.
  column "mcp_auth" {
    null = false
    type = text
    default = "token"
  }
  column "status" {
    null = false
    type = text
    default = "pending"
  }
  column "org_id" {
    null = true
    type = uuid
  }
  # repo:<id> of a repository of org_id.
  column "workspace" {
    null = true
    type = text
  }
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "approved_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.user_id, column.client_id] }
  foreign_key "agent_links_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "agent_links_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "agent_links_org_id_idx" { columns = [column.org_id] }
  check "agent_links_mcp_auth_check" { expr = "mcp_auth IN ('token', 'oauth')" }
  check "agent_links_status_check" {
    expr = "((status = 'pending' AND org_id IS NULL AND workspace IS NULL AND approved_at IS NULL) OR (status = 'approved' AND org_id IS NOT NULL AND workspace IS NOT NULL AND approved_at IS NOT NULL))"
  }
}

# The user's sign-in to the MCP server of an app they linked, and one under way
# (pr/ui/agent_link_grants.go). Its secrets are encrypted as user_model_keys are.
table "agent_link_sign_ins" {
  schema = schema.public
  column "user_id" {
    null = false
    type = uuid
  }
  column "client_id" {
    null = false
    type = text
  }
  # required, signed_in, or not_needed for a server that asks for none.
  column "status" {
    null = false
    type = text
    default = "required"
  }
  # The tokens and gavel's registration with the sign-in service; without tokens once it ended.
  column "grant_ciphertext" {
    null = true
    type = bytea
  }
  # The sign-in under way, taken once, by the SHA-256 of its state.
  column "flow_ciphertext" {
    null = true
    type = bytea
  }
  column "flow_state_hash" {
    null = true
    type = text
  }
  column "flow_expires_at" {
    null = true
    type = timestamptz
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.user_id, column.client_id] }
  foreign_key "agent_link_sign_ins_link_fkey" {
    columns = [column.user_id, column.client_id]
    ref_columns = [table.agent_links.column.user_id, table.agent_links.column.client_id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  check "agent_link_sign_ins_status_check" { expr = "status IN ('required', 'signed_in', 'not_needed')" }
}

# A GitHub App installation is linked to exactly one gavel org.
table "github_installations" {
  schema = schema.public
  # GitHub's installation id.
  column "id" {
    null = false
    type = bigint
  }
  column "org_id" {
    null = false
    type = uuid
  }
  column "account_login" {
    null = false
    type = text
  }
  column "account_type" {
    null = false
    type = text
  }
  column "created_by_user_id" {
    null = true
    type = uuid
  }
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "suspended_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  foreign_key "github_installations_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = RESTRICT
    on_update = NO_ACTION
  }
  foreign_key "github_installations_created_by_user_id_fkey" {
    columns = [column.created_by_user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "github_installations_org_id_idx" { columns = [column.org_id] }
}

# Repositories an org can run against: pushed over SSH, or reached through a GitHub App installation.
table "repos" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
    default = sql("gen_random_uuid()")
  }
  column "org_id" {
    null = false
    type = uuid
  }
  # <repo> for pushed repositories, <owner>/<repo> for GitHub, the provider's full name
  # (group/project, Project/repo) for a connection's.
  column "name" {
    null = false
    type = text
  }
  column "source" {
    null = false
    type = text
  }
  column "github_repo_id" {
    null = true
    type = bigint
  }
  column "installation_id" {
    null = true
    type = bigint
  }
  # The git connection the repository comes from. A GitHub repository its installation also
  # grants keeps both; deleting the connection keeps a repository sandbox runs refer to.
  column "connection_id" {
    null = true
    type = uuid
  }
  # Where a connection's repository is cloned from.
  column "remote_url" {
    null = true
    type = text
  }
  # The provider's stable id for a connection's repository (git.RepositoryInfo.ID), or its
  # remote URL for a plain git connection.
  column "provider_repo_id" {
    null = true
    type = text
  }
  column "default_branch" {
    null = false
    type = text
    default = "main"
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
  primary_key { columns = [column.id] }
  foreign_key "repos_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = RESTRICT
    on_update = NO_ACTION
  }
  foreign_key "repos_installation_id_fkey" {
    columns = [column.installation_id]
    ref_columns = [table.github_installations.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  foreign_key "repos_connection_id_fkey" {
    columns = [column.connection_id]
    ref_columns = [table.connections.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  # A repository comes only from its own organization's connection. NO ACTION is checked after
  # repos_connection_id_fkey has nulled connection_id, so deleting a connection still works.
  foreign_key "repos_org_connection_fkey" {
    columns = [column.org_id, column.connection_id]
    ref_columns = [table.connections.column.org_id, table.connections.column.id]
    on_delete = NO_ACTION
    on_update = NO_ACTION
  }
  index "repos_org_source_name_key" {
    unique = true
    columns = [column.org_id, column.source, column.name]
  }
  index "repos_org_github_repo_id_key" {
    unique = true
    columns = [column.org_id, column.github_repo_id]
    where = "github_repo_id IS NOT NULL"
  }
  index "repos_org_connection_repo_key" {
    unique = true
    columns = [column.org_id, column.connection_id, column.provider_repo_id]
    where = "connection_id IS NOT NULL"
  }
  check "repos_source_valid" { expr = "source IN ('push', 'github', 'gitlab', 'azure_devops', 'git')" }
}

# Per-org dashboard settings; replaces ~/.config/gavel/ui.settings.json in hosted mode.
table "org_settings" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  # The ui.SearchConfig JSON.
  column "search_config" {
    null = false
    type = jsonb
    default = sql("'{}'::jsonb")
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.org_id] }
  foreign_key "org_settings_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
}

# Each org's model API keys, one per provider, encrypted by commons-db's secret keeper (package
# modelkeys).
table "org_model_keys" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
    default = sql("gen_random_uuid()")
  }
  column "org_id" {
    null = false
    type = uuid
  }
  # The kind's provider, e.g. anthropic.
  column "provider" {
    null = false
    type = text
  }
  # A modelkeys.Kinds name, e.g. claude-code-oauth-token.
  column "kind" {
    null = false
    type = text
  }
  column "ciphertext" {
    null = false
    type = bytea
  }
  # The key's last characters, so admins can tell keys apart.
  column "hint" {
    null = false
    type = text
    default = ""
  }
  # When the key was added: the earliest added of the organization's keys stands in for a provider
  # it has none of.
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "updated_by" {
    null = true
    type = uuid
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  # What admins call the key, to tell it from the organization's others.
  column "name" {
    null = false
    type = text
  }
  # Whether the organization's runs use the key: one of each provider's keys, the others spares.
  column "in_use" {
    null = false
    type = boolean
    default = false
  }
  # The models, each with its efforts, the key's runs may call ([{"model", "efforts"}], as
  # modelkeys.EnabledModel); none enables every model of its provider.
  column "models" {
    null = false
    type = jsonb
    default = sql("'[]'::jsonb")
  }
  # The model and effort the key's runs use in place of a model or effort it doesn't enable, and
  # for a step naming none; empty leaves them to the step.
  column "default_model" {
    null = false
    type = text
    default = ""
  }
  column "default_effort" {
    null = false
    type = text
    default = ""
  }
  # What the calls of the runs on the key may spend in a window ({"resource", "amount", "window"},
  # as modelkeys.Budget); {} caps nothing.
  column "budget" {
    null = false
    type = jsonb
    default = sql("'{}'::jsonb")
  }
  # What each run on the key may spend, how many turns it may take and how many tokens each of its
  # calls may write ({"cost", "maxTurns", "maxTokens"}, as modelkeys.SessionLimits); a step's own
  # lower caps stay.
  column "session_limits" {
    null = false
    type = jsonb
    default = sql("'{}'::jsonb")
  }
  primary_key { columns = [column.id] }
  index "org_model_keys_org_name_idx" {
    unique = true
    columns = [column.org_id, column.name]
  }
  index "org_model_keys_in_use_idx" {
    unique = true
    columns = [column.org_id, column.provider]
    where = "in_use"
  }
  foreign_key "org_model_keys_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "org_model_keys_updated_by_fkey" {
    columns = [column.updated_by]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
}

# The LLM token each of an organization's runtime presets names for a provider: a run under the
# preset uses it for that provider in place of the one its runs use.
table "org_preset_keys" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  # The preset's id in captain's runtime catalog, such as preset:db:<id>.
  column "preset_id" {
    null = false
    type = text
  }
  column "provider" {
    null = false
    type = text
  }
  column "key_id" {
    null = false
    type = uuid
  }
  primary_key { columns = [column.org_id, column.preset_id, column.provider] }
  index "org_preset_keys_key_id_idx" { columns = [column.key_id] }
  foreign_key "org_preset_keys_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "org_preset_keys_key_id_fkey" {
    columns = [column.key_id]
    ref_columns = [table.org_model_keys.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
}

# The model key each run started with, of each provider: its credential fetch returns that key, or,
# once an organization key is deleted (key_id NULL), the key its organization's runs use then. A run
# that started with its user's personal key (personal, user_key_id) gets no key once it's deleted.
table "sandbox_run_model_keys" {
  schema = schema.public
  column "run_id" {
    null = false
    type = uuid
  }
  column "provider" {
    null = false
    type = text
  }
  column "key_id" {
    null = true
    type = uuid
  }
  column "user_key_id" {
    null = true
    type = uuid
  }
  column "personal" {
    null = false
    type = boolean
    default = false
  }
  # When the run was recorded, which a key's runs this month and last use count from.
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.run_id, column.provider] }
  index "sandbox_run_model_keys_key_created_idx" {
    columns = [column.key_id, column.created_at]
  }
  foreign_key "sandbox_run_model_keys_run_id_fkey" {
    columns = [column.run_id]
    ref_columns = [table.sandbox_runs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "sandbox_run_model_keys_key_id_fkey" {
    columns = [column.key_id]
    ref_columns = [table.org_model_keys.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  foreign_key "sandbox_run_model_keys_user_key_id_fkey" {
    columns = [column.user_key_id]
    ref_columns = [table.user_model_keys.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "sandbox_run_model_keys_user_key_created_idx" {
    columns = [column.user_key_id, column.created_at]
  }
}

# Each org's budgets for its substrate runs, set by its admins (package budget): at most one per
# resource, kind and model. A cumulative budget caps what the org uses in a window (datemath relative to
# now, such as now/M); a concurrent one caps what its runs hold at once. Storage has only a
# concurrent budget, the disk its sticky sandboxes hold, which refuses new ones. Amounts are in
# core-hours, GiB-hours, tokens or USD for cumulative budgets, cores or GiB for concurrent ones.
table "org_budgets" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "resource" {
    null = false
    type = text
  }
  column "kind" {
    null = false
    type = text
  }
  # The models a token or model cost budget counts the calls of, as a pattern (claude-opus-*); empty
  # counts every model.
  column "model" {
    null    = false
    type    = text
    default = ""
  }
  column "amount" {
    null = false
    type = double_precision
  }
  column "window" {
    null    = false
    type    = text
    default = ""
  }
  column "updated_by" {
    null = true
    type = uuid
  }
  column "updated_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  primary_key { columns = [column.org_id, column.resource, column.kind, column.model] }
  foreign_key "org_budgets_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "org_budgets_updated_by_fkey" {
    columns = [column.updated_by]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  check "org_budgets_resource_valid" { expr = "resource IN ('cpu', 'memory', 'tokens', 'usd', 'storage')" }
  check "org_budgets_kind_valid" { expr = "kind IN ('cumulative', 'concurrent')" }
  check "org_budgets_amount_positive" { expr = "amount > 0" }
  check "org_budgets_model_spends" { expr = "model = '' OR resource IN ('tokens', 'usd')" }
  check "org_budgets_window_matches_kind" { expr = "(kind = 'cumulative') = (\"window\" <> '') AND (kind = 'cumulative' OR resource IN ('cpu', 'memory', 'storage')) AND (kind = 'concurrent' OR resource <> 'storage')" }
}

# Runs executed in a Kubernetes Job or container. The run reports back through the run API.
table "sandbox_runs" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
  }
  column "org_id" {
    null = false
    type = uuid
  }
  column "user_id" {
    null = true
    type = uuid
  }
  column "repo_id" {
    null = true
    type = uuid
  }
  column "kind" {
    null = false
    type = text
  }
  column "ref" {
    null = false
    type = text
    default = ""
  }
  column "sha" {
    null = false
    type = text
    default = ""
  }
  column "todo_id" {
    null = true
    type = uuid
  }
  # provisioning: its job was submitted and waits for its sandbox to start; running: the job runs.
  column "status" {
    null = false
    type = text
  }
  # Why the run is queued, or why it was refused or failed; empty otherwise.
  column "status_message" {
    null    = false
    type    = text
    default = ""
  }
  column "exit_code" {
    null = true
    type = integer
  }
  column "backend" {
    null = false
    type = text
  }
  # Job name or container id.
  column "backend_ref" {
    null = false
    type = text
    default = ""
  }
  # Blob key of the run log.
  column "log_key" {
    null = false
    type = text
    default = ""
  }
  # The substrate template the run's environment was created from, and the size it ran at; empty
  # and null on other backends.
  column "template" {
    null    = false
    type    = text
    default = ""
  }
  column "cpu_millicores" {
    null = true
    type = bigint
  }
  column "memory_bytes" {
    null = true
    type = bigint
  }
  # The sticky sandbox the run ran in, whose size its usage counts instead of the run's own, which
  # is then null.
  column "sticky_sandbox_id" {
    null = true
    type = uuid
  }
  # The RunSpec the run API serves to the job (sandbox.RunSpec).
  column "spec" {
    null    = false
    type    = jsonb
    default = sql("'{}'::jsonb")
  }
  column "created_at" {
    null = false
    type = timestamptz
    default = sql("now()")
  }
  column "started_at" {
    null = true
    type = timestamptz
  }
  column "finished_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  foreign_key "sandbox_runs_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = RESTRICT
    on_update = NO_ACTION
  }
  foreign_key "sandbox_runs_user_id_fkey" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  foreign_key "sandbox_runs_sticky_sandbox_id_fkey" {
    columns = [column.sticky_sandbox_id]
    ref_columns = [table.sticky_sandboxes.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  foreign_key "sandbox_runs_repo_id_fkey" {
    columns = [column.repo_id]
    ref_columns = [table.repos.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "sandbox_runs_org_created_idx" {
    on {
      column = column.org_id
    }
    on {
      column = column.created_at
      desc   = true
    }
  }
  index "sandbox_runs_org_started_idx" {
    columns = [column.org_id, column.started_at]
  }
  # The compute rollups read every organization's runs that started in or just before an hour.
  index "sandbox_runs_started_idx" {
    columns = [column.started_at]
  }
  check "sandbox_runs_kind_valid" { expr = "kind IN ('test', 'lint', 'push-check', 'agent')" }
  check "sandbox_runs_status_valid" { expr = "status IN ('queued', 'provisioning', 'running', 'succeeded', 'failed', 'cancelled')" }
}

# What happened to a sandbox run, one row per event: gavel's own, such as queued or failed, and
# substrate's, such as its actor's state changes. A run's events go with it.
table "sandbox_run_events" {
  schema = schema.public
  column "id" {
    null = false
    type = bigserial
  }
  column "run_id" {
    null = false
    type = uuid
  }
  column "at" {
    null    = false
    type    = timestamptz
    default = sql("clock_timestamp()")
  }
  # gavel for the dispatcher's own events, substrate for what substrate reported of the run's
  # environment.
  column "source" {
    null = false
    type = text
  }
  # gavel: the status the run moved to (queued, provisioning, running, succeeded, failed,
  # cancelled), waiting or stopping, or what captain reported of the run's environment (created,
  # opened, workspace, commits, exited, stopped, deleted, kept, delete-failed).
  column "kind" {
    null = false
    type = text
  }
  column "message" {
    null    = false
    type    = text
    default = ""
  }
  # The event's details, such as the environment's name or the worker it was placed on; NULL for
  # an event that has none. Never a secret.
  column "data" {
    null = true
    type = jsonb
  }
  primary_key { columns = [column.id] }
  foreign_key "sandbox_run_events_run_id_fkey" {
    columns     = [column.run_id]
    ref_columns = [table.sandbox_runs.column.id]
    on_delete   = CASCADE
    on_update   = NO_ACTION
  }
  index "sandbox_run_events_run_at_idx" {
    columns = [column.run_id, column.at]
  }
  check "sandbox_run_events_source_valid" { expr = "source IN ('gavel', 'substrate')" }
}

# A sticky sandbox: a substrate environment an organization keeps running, outside the per-run
# sweep, so its test and lint runs reuse it, one at a time, with their caches warm. A deleted one
# stays, with deleted_at set, for its runs and usage to name.
table "sticky_sandboxes" {
  schema = schema.public
  column "id" {
    null = false
    type = uuid
  }
  column "org_id" {
    null = false
    type = uuid
  }
  # What members pick it by.
  column "name" {
    null = false
    type = text
  }
  # Its substrate environment, gavel-sandbox-<id>, which outlives each run.
  column "environment" {
    null = false
    type = text
  }
  # The template its environment runs, its organization's when it was last created, and that
  # template's size.
  column "template" {
    null    = false
    type    = text
    default = ""
  }
  column "cpu_millicores" {
    null = true
    type = bigint
  }
  column "memory_bytes" {
    null = true
    type = bigint
  }
  # creating, ready, suspended (no run used it for a while; the next run resumes it), failed (its
  # environment can't be created; the next run tries again), deleting or deleted.
  column "status" {
    null = false
    type = text
  }
  # What last happened to it, such as why it was replaced or recovered.
  column "status_message" {
    null    = false
    type    = text
    default = ""
  }
  column "created_by" {
    null = true
    type = uuid
  }
  column "created_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  # When its environment was last suspended to durable storage, which a crash goes back to.
  column "snapshot_at" {
    null = true
    type = timestamptz
  }
  # The disk its environment holds, what df reported used on its root filesystem when last
  # measured while no run used it, and when; null until measured since the environment was created.
  column "storage_bytes" {
    null = true
    type = bigint
  }
  column "storage_measured_at" {
    null = true
    type = timestamptz
  }
  column "deleted_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  foreign_key "sticky_sandboxes_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = RESTRICT
    on_update = NO_ACTION
  }
  foreign_key "sticky_sandboxes_created_by_fkey" {
    columns = [column.created_by]
    ref_columns = [table.users.column.id]
    on_delete = SET_NULL
    on_update = NO_ACTION
  }
  index "sticky_sandboxes_org_name_key" {
    unique = true
    columns = [column.org_id, column.name]
    where = "deleted_at IS NULL"
  }
  index "sticky_sandboxes_environment_key" {
    unique = true
    columns = [column.environment]
  }
  check "sticky_sandboxes_status_valid" { expr = "status IN ('creating', 'ready', 'suspended', 'failed', 'deleting', 'deleted')" }
}

# The spans a sticky sandbox's environment ran, each at its template's size: what usage and budgets
# count for it, whether or not a run used it. A span ends when its environment is deleted, replaced,
# found gone or crashed; one with no end still runs.
table "sticky_sandbox_spans" {
  schema = schema.public
  column "id" {
    null = false
    type = bigserial
  }
  column "sandbox_id" {
    null = false
    type = uuid
  }
  column "org_id" {
    null = false
    type = uuid
  }
  column "template" {
    null    = false
    type    = text
    default = ""
  }
  column "cpu_millicores" {
    null = false
    type = bigint
  }
  column "memory_bytes" {
    null = false
    type = bigint
  }
  column "started_at" {
    null    = false
    type    = timestamptz
    default = sql("now()")
  }
  column "ended_at" {
    null = true
    type = timestamptz
  }
  primary_key { columns = [column.id] }
  foreign_key "sticky_sandbox_spans_sandbox_id_fkey" {
    columns = [column.sandbox_id]
    ref_columns = [table.sticky_sandboxes.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  foreign_key "sticky_sandbox_spans_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = RESTRICT
    on_update = NO_ACTION
  }
  index "sticky_sandbox_spans_org_idx" {
    columns = [column.org_id, column.started_at]
  }
  index "sticky_sandbox_spans_open_key" {
    unique = true
    columns = [column.sandbox_id]
    where = "ended_at IS NULL"
  }
  # The compute rollups read every organization's spans that ended in or after an hour, and the
  # open ones, which the key above finds.
  index "sticky_sandbox_spans_ended_idx" {
    columns = [column.ended_at]
  }
}

# The most disk an organization's sticky sandboxes held together in each UTC hour (start),
# as measured: the storage chart's history for windows of up to two days, kept 3 days.
table "org_storage_hours" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "max_bytes" {
    null = false
    type = bigint
  }
  primary_key { columns = [column.org_id, column.start] }
  foreign_key "org_storage_hours_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_storage_hours_start_idx" {
    columns = [column.start]
  }
}

# The same per UTC day, kept 400 days for longer windows.
table "org_storage_days" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "max_bytes" {
    null = false
    type = bigint
  }
  primary_key { columns = [column.org_id, column.start] }
  foreign_key "org_storage_days_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_storage_days_start_idx" {
    columns = [column.start]
  }
}

# What each of Captain's turns' model calls spent, by UTC hour (start) and model, and the organization
# it was counted for: when a turn's calls change, its rows are replaced and the difference applied to
# org_model_usage_hours and _days, so a turn rewritten is never counted twice. No foreign key to
# captain_turns, as deleting a turn must not drop what was counted without taking it off the hours.
# Kept as long as a budget reaches back; calls older than that are no longer recounted.
table "org_model_turn_usage" {
  schema = schema.public
  column "turn_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "model" {
    null = false
    type = text
  }
  column "org_id" {
    null = false
    type = uuid
  }
  column "input" {
    null = false
    type = bigint
    default = 0
  }
  column "output" {
    null = false
    type = bigint
    default = 0
  }
  column "reasoning" {
    null = false
    type = bigint
    default = 0
  }
  column "cache_read" {
    null = false
    type = bigint
    default = 0
  }
  column "cache_write" {
    null = false
    type = bigint
    default = 0
  }
  column "cost_usd" {
    null = false
    type = numeric(24, 8)
    default = 0
  }
  column "calls" {
    null = false
    type = integer
    default = 0
  }
  column "other_currency_calls" {
    null = false
    type = integer
    default = 0
  }
  primary_key { columns = [column.turn_id, column.start, column.model] }
  foreign_key "org_model_turn_usage_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_model_turn_usage_start_idx" {
    columns = [column.start]
  }
}

# An organization's model calls by UTC hour (start) and model: the sum of org_model_turn_usage,
# kept as long as a budget reaches back.
table "org_model_usage_hours" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "model" {
    null = false
    type = text
  }
  column "input" {
    null = false
    type = bigint
    default = 0
  }
  column "output" {
    null = false
    type = bigint
    default = 0
  }
  column "reasoning" {
    null = false
    type = bigint
    default = 0
  }
  column "cache_read" {
    null = false
    type = bigint
    default = 0
  }
  column "cache_write" {
    null = false
    type = bigint
    default = 0
  }
  column "cost_usd" {
    null = false
    type = numeric(24, 8)
    default = 0
  }
  column "calls" {
    null = false
    type = integer
    default = 0
  }
  column "other_currency_calls" {
    null = false
    type = integer
    default = 0
  }
  primary_key { columns = [column.org_id, column.start, column.model] }
  foreign_key "org_model_usage_hours_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_model_usage_hours_start_idx" {
    columns = [column.start]
  }
}

# The same per UTC day, kept 400 days for the chart's longer windows.
table "org_model_usage_days" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "model" {
    null = false
    type = text
  }
  column "input" {
    null = false
    type = bigint
    default = 0
  }
  column "output" {
    null = false
    type = bigint
    default = 0
  }
  column "reasoning" {
    null = false
    type = bigint
    default = 0
  }
  column "cache_read" {
    null = false
    type = bigint
    default = 0
  }
  column "cache_write" {
    null = false
    type = bigint
    default = 0
  }
  column "cost_usd" {
    null = false
    type = numeric(24, 8)
    default = 0
  }
  column "calls" {
    null = false
    type = integer
    default = 0
  }
  column "other_currency_calls" {
    null = false
    type = integer
    default = 0
  }
  primary_key { columns = [column.org_id, column.start, column.model] }
  foreign_key "org_model_usage_days_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_model_usage_days_start_idx" {
    columns = [column.start]
  }
}

# The CPU and memory an organization's runs and sticky sandboxes held in each closed UTC hour (start),
# how long its runs ran in it, and the runs that started in it; kept as long as a budget reaches back.
table "org_usage_hours" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "core_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "gib_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "sandbox_core_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "sandbox_gib_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  # How long its runs ran, whatever their size and wherever they ran: what plans count in minutes.
  column "run_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "runs_started" {
    null = false
    type = integer
    default = 0
  }
  primary_key { columns = [column.org_id, column.start] }
  foreign_key "org_usage_hours_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_usage_hours_start_idx" {
    columns = [column.start]
  }
}

# The same per UTC day, kept 400 days for the chart's longer windows.
table "org_usage_days" {
  schema = schema.public
  column "org_id" {
    null = false
    type = uuid
  }
  column "start" {
    null = false
    type = timestamptz
  }
  column "core_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "gib_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "sandbox_core_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "sandbox_gib_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  # How long its runs ran, whatever their size and wherever they ran: what plans count in minutes.
  column "run_seconds" {
    null = false
    type = double_precision
    default = 0
  }
  column "runs_started" {
    null = false
    type = integer
    default = 0
  }
  primary_key { columns = [column.org_id, column.start] }
  foreign_key "org_usage_days_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
    on_update = NO_ACTION
  }
  index "org_usage_days_start_idx" {
    columns = [column.start]
  }
}

# How far the usage rollups have read: the end of the last UTC hour rolled into org_usage_hours, and
# the updated_at of Captain's model calls read so far.
table "usage_rollup_progress" {
  schema = schema.public
  column "name" {
    null = false
    type = text
  }
  column "at" {
    null = false
    type = timestamptz
  }
  primary_key { columns = [column.name] }
}

# How long an organization's sandbox runs ran that retention has deleted, so what it ran ever
# outlives its runs: plans whose minutes never reset count them.
table "org_deleted_runs" {
  schema = schema.public
  column "org_id" { type = uuid }
  column "run_seconds" {
    type = double_precision
    default = 0
  }
  primary_key { columns = [column.org_id] }
  foreign_key "org_deleted_runs_org_id_fkey" {
    columns = [column.org_id]
    ref_columns = [table.orgs.column.id]
    on_delete = CASCADE
  }
}
