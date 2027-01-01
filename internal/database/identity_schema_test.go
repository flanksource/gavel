package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIdentitySchemaBundle(t *testing.T) {
	identity := readEmbeddedSchemaFile(t, "schema/tables/identity.hcl")
	for _, name := range []string{"users", "orgs", "session_owners", "api_token_owners", "runtime_profile_owners", "runtime_preset_owners"} {
		assert.Contains(t, identity, `table "`+name+`"`)
	}
	assert.Contains(t, identity, "users_clerk_identity_key")
	assert.Contains(t, identity, "orgs_clerk_identity_key")
	assert.Contains(t, identity, `column "slug"`)
	// Gavel installs no DDL on Captain's tables: ownership sidecars hold Captain
	// IDs without foreign keys, and every migration sweeps rows whose Captain
	// resource is gone.
	for _, file := range []string{"schema/tables/identity.hcl", "schema/tables/git_agent_ownership.hcl"} {
		assert.NotContains(t, readEmbeddedSchemaFile(t, file), "table.captain_", file)
	}
	for _, exclusion := range schemaExclusions {
		assert.NotContains(t, exclusion, "_captain_", "no SQL-installed constraint references Captain")
	}
	swept := map[string]string{}
	for _, sweep := range ownershipSweeps {
		swept[sweep.Sidecar] = sweep.Resource
	}
	assert.Equal(t, map[string]string{
		"session_owners": "captain_sessions", "api_token_owners": "captain_api_tokens", "git_agent_task_owners": "captain_git_agent_tasks",
		"runtime_profile_owners": "captain_runtime_profiles", "runtime_preset_owners": "captain_runtime_presets",
	}, swept)
	// Public favicon data has no authentication identity and remains shared.
	cache := readEmbeddedSchemaFile(t, "schema/tables/github_cache.hcl")
	assert.NotContains(t, cache, "http_cache_entries")
	assert.Contains(t, cache, "workflow_run_caches_user_id_fkey")
}

func TestTenancySchemaBundle(t *testing.T) {
	seed := readEmbeddedSchemaFile(t, "schema/scripts/150_local/150_seed_local_org.sql")
	assert.Contains(t, seed, "-- phase: post")
	assert.Contains(t, seed, "'00000000-0000-0000-0000-000000000001', 'local', 'local', 'local', 'Local'")

	tenancy := readEmbeddedSchemaFile(t, "schema/tables/tenancy.hcl")
	for _, name := range []string{"org_memberships", "user_ssh_keys", "agent_links", "agent_link_sign_ins", "repos", "github_installations", "org_settings", "org_model_keys", "org_budgets", "sandbox_runs"} {
		assert.Contains(t, tenancy, `table "`+name+`"`)
	}
}
