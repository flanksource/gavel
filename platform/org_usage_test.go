// Tests one organization's usage in a window against a migrated database: the CPU and memory its
// runs were sized at for as long as they ran in it, and its model calls' tokens and cost.
package platform_test

import (
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// sizedRun is a run of an organization at a size, started and finished when set.
type sizedRun struct {
	status                string
	cpuMillicores, memory *int64
	started, finished     *time.Time
}

func addSizedRun(t *testing.T, db *gorm.DB, org uuid.UUID, run sizedRun) {
	t.Helper()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, started_at, finished_at)
		VALUES (?, ?, 'agent', ?, 'substrate', 'gavel-org-x', ?, ?, ?, ?)`, uuid.New(), org, run.status, run.cpuMillicores, run.memory, run.started, run.finished).Error)
}

func at(t time.Time) *time.Time { return &t }
func n(v int64) *int64          { return &v }

func TestOrgUsageCountsTheSizeOfEachRunForAsLongAsItRanInTheWindow(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	now := time.Now()
	since := now.Add(-6 * time.Hour)
	lifetime := 75 * time.Minute
	gib := int64(1 << 30)

	// An hour at 1 core and 2 GiB, inside the window.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(2 * gib), started: at(now.Add(-2 * time.Hour)), finished: at(now.Add(-time.Hour))})
	// Half an hour of it in the window, at 2 cores and 4 GiB.
	addSizedRun(t, db, alpha, sizedRun{status: "failed", cpuMillicores: n(2000), memory: n(4 * gib), started: at(since.Add(-30 * time.Minute)), finished: at(since.Add(30 * time.Minute))})
	// Still running for ten minutes, at half a core and 1 GiB.
	addSizedRun(t, db, alpha, sizedRun{status: "running", cpuMillicores: n(500), memory: n(gib), started: at(now.Add(-10 * time.Minute))})
	// Left running when serve stopped three hours ago: it counts only as long as a run can live.
	addSizedRun(t, db, alpha, sizedRun{status: "running", cpuMillicores: n(1000), memory: n(gib), started: at(now.Add(-3 * time.Hour))})
	// Not counted: queued, unsized (another backend), before the window, and another organization's.
	addSizedRun(t, db, alpha, sizedRun{status: "queued", cpuMillicores: n(1000), memory: n(gib)})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(now.Add(-time.Hour)), finished: at(now)})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(gib), started: at(since.Add(-2 * time.Hour)), finished: at(since.Add(-time.Hour))})
	addSizedRun(t, db, beta, sizedRun{status: "running", cpuMillicores: n(8000), memory: n(8 * gib), started: at(now.Add(-time.Hour))})

	usage, err := platform.Store{DB: db, Issuer: issuer}.OrgUsage(t.Context(), alpha, since, lifetime)
	require.NoError(t, err)

	running := 10 * time.Minute.Seconds()
	stuck := lifetime.Seconds()
	assert.InDelta(t, 3600*1+1800*2+running*0.5+stuck*1, usage.Compute.CoreSeconds, 5)
	assert.InDelta(t, 3600*2+1800*4+running*1+stuck*1, usage.Compute.GiBSeconds, 10)
	assert.Equal(t, 4, usage.Compute.Runs)
	assert.Equal(t, platform.Running{Runs: 1, CPUMillicores: 500, MemoryBytes: gib}, usage.Compute.Running,
		"only the run still within a run's lifetime is running")
}

func TestOrgUsageCountsHowLongEveryRunRanAsRunSeconds(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	now := time.Now()
	since := now.Add(-6 * time.Hour)
	lifetime := 75 * time.Minute
	gib := int64(1 << 30)

	// An hour at a size, inside the window.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", cpuMillicores: n(1000), memory: n(2 * gib), started: at(now.Add(-2 * time.Hour)), finished: at(now.Add(-time.Hour))})
	// Twenty minutes with no size of its own, as a run in a sticky sandbox has.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(now.Add(-4 * time.Hour)), finished: at(now.Add(-4*time.Hour + 20*time.Minute))})
	// Half an hour of it in the window.
	addSizedRun(t, db, alpha, sizedRun{status: "failed", started: at(since.Add(-30 * time.Minute)), finished: at(since.Add(30 * time.Minute))})
	// Still running for ten minutes; and left running when serve stopped, counting a run's lifetime.
	addSizedRun(t, db, alpha, sizedRun{status: "running", started: at(now.Add(-10 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", cpuMillicores: n(1000), memory: n(gib), started: at(now.Add(-3 * time.Hour))})
	// Not counted: queued, before the window, and another organization's.
	addSizedRun(t, db, alpha, sizedRun{status: "queued"})
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(since.Add(-2 * time.Hour)), finished: at(since.Add(-time.Hour))})
	addSizedRun(t, db, beta, sizedRun{status: "running", started: at(now.Add(-time.Hour))})

	usage, err := platform.Store{DB: db, Issuer: issuer}.OrgUsage(t.Context(), alpha, since, lifetime)
	require.NoError(t, err)

	assert.InDelta(t, 3600+1200+1800+600+lifetime.Seconds(), usage.Compute.RunSeconds, 5)
	assert.Equal(t, 2, usage.Compute.Runs, "runs are still the sized runs, whose size the totals count")
}

func TestOrgUsageCountsTheTokensAndCostOfItsModelCalls(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	now := time.Now()
	since := now.Add(-24 * time.Hour)

	owned := addSession(t, db, nil, &alpha)
	child := addSession(t, db, &owned, nil)
	other := addSession(t, db, nil, &beta)
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, output: 20, cacheRead: 5000, cacheW: 300, listCost: 0.5, at: now.Add(-time.Hour)})
	addCall(t, db, child, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 10, output: 5, listCost: 9, providerCostUSD: 0.25, at: now.Add(-time.Hour)})
	addCall(t, db, owned, modelCall{model: "gpt-5", provider: "openai", currency: "EUR", input: 7, reasoning: 3, listCost: 4, at: now})
	addCall(t, db, owned, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 1000, listCost: 100, at: since.Add(-time.Hour)})
	addCall(t, db, other, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 2, listCost: 2, at: now})

	usage, err := platform.Store{DB: db, Issuer: issuer}.OrgUsage(t.Context(), alpha, since, time.Hour)
	require.NoError(t, err)

	assert.Equal(t, platform.Tokens{Input: 117, Output: 25, Reasoning: 3, CacheRead: 5000, CacheWrite: 300, Counted: 117 + 25 + 3 + 300}, usage.Tokens,
		"counted tokens leave out cache reads, as providers' input limits do")
	assert.InDelta(t, 0.75, usage.CostUSD, 1e-9, "a provider-reported cost wins over the list price; the euro call adds none")
	assert.Equal(t, 3, usage.Calls)
	assert.Equal(t, 1, usage.OtherCurrencyCalls)
	assert.WithinDuration(t, since, usage.Since, time.Second)
	require.Len(t, usage.Models, 2)
	assert.Equal(t, "claude-sonnet", usage.Models[0].Model)
	assert.Equal(t, int64(100+20+300+10+5), usage.Models[0].Counted)
	assert.InDelta(t, 0.75, usage.Models[0].CostUSD, 1e-9)
	assert.Equal(t, platform.ModelSpend{Model: "gpt-5", Counted: 10}, usage.Models[1], "a euro call's tokens count, its cost doesn't")
}

// runKey is a model key a run started with: the organization's key, or its member's own.
type runKey struct {
	provider string
	key      *uuid.UUID
	personal bool
}

// addRunSession files a Captain session of a run of org, owned by org, which started with keys;
// it returns the session.
func addRunSession(t *testing.T, db *gorm.DB, org uuid.UUID, keys ...runKey) uuid.UUID {
	t.Helper()
	run, session := uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, 'agent', 'running', 'substrate')`, run, org).Error)
	for _, key := range keys {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_run_model_keys (run_id, provider, key_id, personal) VALUES (?, ?, ?, ?)`, run, key.provider, key.key, key.personal).Error)
	}
	require.NoError(t, db.Exec(`INSERT INTO captain_sessions (id, source, root_session_id, parent_session_id) VALUES (?, 'test', NULL, NULL)`, session).Error)
	require.NoError(t, db.Exec(`INSERT INTO session_owners (session_id, org_id, run_id) VALUES (?, ?, ?)`, session, org, run).Error)
	return session
}

func TestOrgUsageLeavesOutTheCallsARunMadeOnAMembersOwnKey(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	now := time.Now()

	run := addRunSession(t, db, alpha, runKey{provider: "anthropic", personal: true}, runKey{provider: "openai"})
	child := addSession(t, db, &run, nil)
	addCall(t, db, run, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, listCost: 1, at: now})
	addCall(t, db, child, modelCall{model: "claude-haiku", provider: "anthropic", currency: "USD", input: 50, listCost: 0.5, at: now})
	addCall(t, db, run, modelCall{model: "gpt-5", provider: "openai", currency: "USD", input: 7, listCost: 0.25, at: now})

	usage, err := platform.Store{DB: db, Issuer: issuer}.OrgUsage(t.Context(), alpha, now.Add(-time.Hour), time.Hour)
	require.NoError(t, err)
	assert.Equal(t, int64(7), usage.Tokens.Counted, "the member pays for the calls on their own Anthropic key, the organization for its OpenAI key's")
	assert.InDelta(t, 0.25, usage.CostUSD, 1e-9)
	assert.Equal(t, []platform.ModelSpend{{Model: "gpt-5", Counted: 7, CostUSD: 0.25}}, usage.Models)
	models, err := platform.Store{DB: db, Issuer: issuer}.UsedModels(t.Context(), alpha)
	require.NoError(t, err)
	assert.Equal(t, []string{"gpt-5"}, models)
}

// addModelKey adds org a stored key of provider named name, returning its ID.
func addModelKey(t *testing.T, db *gorm.DB, org uuid.UUID, provider, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO org_model_keys (id, org_id, provider, kind, ciphertext, name) VALUES (?, ?, ?, ?, '\x00', ?)`,
		id, org, provider, provider+"-api-key", name).Error)
	return id
}

func TestKeyUsageIsWhatTheCallsOfTheRunsThatStartedWithAKeySpentOnIt(t *testing.T) {
	db := openDB(t)
	store := platform.Store{DB: db, Issuer: issuer}
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	now := time.Now()
	since := now.Add(-24 * time.Hour)
	team, router, openAI := addModelKey(t, db, alpha, "anthropic", "Team"), addModelKey(t, db, alpha, "openrouter", "Router"), addModelKey(t, db, alpha, "openai", "OpenAI")

	run := addRunSession(t, db, alpha, runKey{provider: "anthropic", key: &team}, runKey{provider: "openai", key: &openAI})
	child := addSession(t, db, &run, nil)
	addCall(t, db, run, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 100, output: 20, cacheRead: 5000, listCost: 1, at: now})
	addCall(t, db, child, modelCall{model: "claude-haiku", provider: "anthropic", currency: "USD", input: 10, listCost: 0.25, at: now})
	addCall(t, db, run, modelCall{model: "claude-sonnet", provider: "anthropic", currency: "USD", input: 1000, listCost: 10, at: since.Add(-time.Hour)})
	addCall(t, db, run, modelCall{model: "gpt-5", provider: "openai", currency: "USD", input: 7, listCost: 0.5, at: now})
	routed := addRunSession(t, db, alpha, runKey{provider: "openrouter", key: &router})
	addCall(t, db, routed, modelCall{model: "qwen/qwen3-coder", provider: "anthropic", currency: "USD", input: 40, listCost: 2, at: now})

	spent, err := store.KeyUsage(t.Context(), team, since)
	require.NoError(t, err)
	assert.Equal(t, platform.KeySpend{Counted: 130, CostUSD: 1.25}, spent, "its run's Anthropic calls in the window, a child session's included")
	spent, err = store.KeyUsage(t.Context(), openAI, since)
	require.NoError(t, err)
	assert.Equal(t, platform.KeySpend{Counted: 7, CostUSD: 0.5}, spent)
	spent, err = store.KeyUsage(t.Context(), router, since)
	require.NoError(t, err)
	assert.Equal(t, platform.KeySpend{Counted: 40, CostUSD: 2}, spent, "Claude's calls through OpenRouter are on OpenRouter's key")
}

// addStickySandbox adds org's sticky sandbox name in status, holding storage bytes as last measured;
// one in status deleted is deleted.
func addStickySandbox(t *testing.T, db *gorm.DB, org uuid.UUID, name string, storage *int64, status string) {
	t.Helper()
	id := uuid.New()
	var deleted *time.Time
	if status == "deleted" {
		deleted = at(time.Now())
	}
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status, storage_bytes, storage_measured_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, now(), ?)`, id, org, name, "gavel-sandbox-"+id.String(), status, storage, deleted).Error)
}

func TestOrgUsageCountsTheDiskItsStickySandboxesHoldNow(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	gib := int64(1 << 30)
	sandbox := func(org uuid.UUID, name string, storage *int64, status string) {
		addStickySandbox(t, db, org, name, storage, status)
	}
	sandbox(alpha, "cache", n(3*gib), "ready")
	sandbox(alpha, "builds", n(gib), "ready")
	// Not counted: one not measured yet, one deleted, and another organization's.
	sandbox(alpha, "fresh", nil, "creating")
	sandbox(alpha, "gone", n(5*gib), "deleted")
	sandbox(beta, "cache", n(7*gib), "ready")

	usage, err := platform.Store{DB: db, Issuer: issuer}.OrgUsage(t.Context(), alpha, time.Now().Add(-time.Hour), time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 4*gib, usage.StorageBytes)
}

func TestOrgUsageCountsTheStickySandboxesItKeeps(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	addStickySandbox(t, db, alpha, "cache", n(1<<30), "ready")
	addStickySandbox(t, db, alpha, "fresh", nil, "creating")
	addStickySandbox(t, db, alpha, "gone", n(1<<30), "deleted")
	addStickySandbox(t, db, beta, "cache", n(1<<30), "ready")

	usage, err := platform.Store{DB: db, Issuer: issuer}.OrgUsage(t.Context(), alpha, time.Now().Add(-time.Hour), time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 2, usage.StickySandboxes, "one being created is kept; a deleted one and another organization's aren't")
}

func TestRunSecondsEverCountsEveryRunTheOrganizationRanDeletedOrNot(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	now := time.Now()
	lifetime := 75 * time.Minute
	store := platform.Store{DB: db, Issuer: issuer}

	ever, err := store.RunSecondsEver(t.Context(), alpha, lifetime)
	require.NoError(t, err)
	assert.Zero(t, ever, "an organization that never ran anything")

	// A year ago, still kept; ten minutes running now; left running when serve stopped, counting a
	// run's lifetime; and fifteen minutes of runs retention deleted.
	addSizedRun(t, db, alpha, sizedRun{status: "succeeded", started: at(now.Add(-365 * 24 * time.Hour)), finished: at(now.Add(-365*24*time.Hour + 5*time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", started: at(now.Add(-10 * time.Minute))})
	addSizedRun(t, db, alpha, sizedRun{status: "running", started: at(now.Add(-3 * time.Hour))})
	require.NoError(t, db.Exec(`INSERT INTO org_deleted_runs (org_id, run_seconds) VALUES (?, 900)`, alpha).Error)
	// Not counted: queued, and another organization's.
	addSizedRun(t, db, alpha, sizedRun{status: "queued"})
	addSizedRun(t, db, beta, sizedRun{status: "succeeded", started: at(now.Add(-time.Hour)), finished: at(now)})

	ever, err = store.RunSecondsEver(t.Context(), alpha, lifetime)
	require.NoError(t, err)
	assert.InDelta(t, 300+600+lifetime.Seconds()+900, ever, 5)
}

func TestUsedModelsAreEveryModelTheOrganizationCalled(t *testing.T) {
	db := openDB(t)
	alpha := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	beta := addOrg(t, db, issuer, "org_beta", "beta", "Beta")
	owned := addSession(t, db, nil, &alpha)
	other := addSession(t, db, nil, &beta)
	addCall(t, db, owned, modelCall{model: "claude-sonnet-5", provider: "anthropic", currency: "USD", input: 1, at: time.Now()})
	addCall(t, db, owned, modelCall{model: "claude-sonnet-5", provider: "anthropic", currency: "USD", input: 1, at: time.Now().Add(-400 * 24 * time.Hour)})
	addCall(t, db, owned, modelCall{model: "acme/fine-tune", provider: "openai", currency: "USD", input: 1, at: time.Now()})
	addCall(t, db, other, modelCall{model: "gpt-5", provider: "openai", currency: "USD", input: 1, at: time.Now()})

	models, err := platform.Store{DB: db, Issuer: issuer}.UsedModels(t.Context(), alpha)
	require.NoError(t, err)
	assert.Equal(t, []string{"acme/fine-tune", "claude-sonnet-5"}, models, "by name, once each, another organization's left out")
}

func TestOrgUsageReadsOnlyTheRunsThatCanReachItsWindow(t *testing.T) {
	db := openDB(t)
	org := addOrg(t, db, issuer, "org_alpha", "alpha", "Alpha")
	// A long history: 5000 runs over the last 50 days, of which the window can reach a handful.
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, created_at, started_at, finished_at)
		SELECT gen_random_uuid(), ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 1000, 1073741824,
			now() - i * interval '15 minutes', now() - i * interval '15 minutes', now() - i * interval '15 minutes' + interval '5 minutes'
		FROM generate_series(1, 5000) AS i`, org).Error)
	// And a busier organization's in the same window, which another organization's usage must not read.
	busy := addOrg(t, db, issuer, "org_busy", "busy", "Busy")
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, created_at, started_at, finished_at)
		SELECT gen_random_uuid(), ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 1000, 1073741824,
			now() - i * interval '10 seconds', now() - i * interval '10 seconds', now() - i * interval '10 seconds' + interval '5 minutes'
		FROM generate_series(1, 20000) AS i`, busy).Error)
	require.NoError(t, db.Exec(`ANALYZE sandbox_runs`).Error)
	var plan []string
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return tx.Raw(`EXPLAIN `+platform.OrgRunsQuery, platform.OrgRunsArgs(org, time.Now().Add(-time.Hour), time.Hour)).Scan(&plan).Error
	}))
	joined := strings.Join(plan, "\n")
	assert.Contains(t, joined, "sandbox_runs_org_started_idx", "a run lasts at most the run lifetime, so only runs started since the window's start less it can count:\n%s", joined)
	assert.Contains(t, joined, "started_at >", joined)
}
