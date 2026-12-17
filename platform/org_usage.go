// Measures what one organization used in a window, for its usage page and its budgets: the CPU and
// memory its substrate runs and sticky sandboxes were sized at for as long as they ran, its model
// calls' tokens and cost, and the disk its sticky sandboxes hold.
package platform

import (
	"context"
	"fmt"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OrgUsage is what an organization used from Since until now.
type OrgUsage struct {
	Since   time.Time `json:"since"`
	Compute Compute   `json:"compute"`
	Tokens  Tokens    `json:"tokens"`
	// CostUSD is its model calls' cost: what the provider reported, else the list price.
	CostUSD float64 `json:"costUSD"`
	Calls   int     `json:"calls"`
	// OtherCurrencyCalls are priced in another currency: their tokens count, their cost doesn't,
	// since there's no rate to convert it to USD.
	OtherCurrencyCalls int `json:"otherCurrencyCalls"`
	// StorageBytes is the disk its sticky sandboxes hold now, as each was last measured: unlike the
	// rest, what it holds at the end of the window rather than what it used in it.
	StorageBytes int64 `json:"storageBytes"`
	// StickySandboxes are how many sticky sandboxes it keeps now, running or not.
	StickySandboxes int `json:"stickySandboxes"`
	// Models are its model calls by model, which Tokens and CostUSD total.
	Models []ModelSpend `json:"models"`
}

// ModelSpend is what an organization's calls to one model spent: their counted tokens, and their
// cost in USD, calls priced in another currency left out.
type ModelSpend struct {
	Model   string  `json:"model"`
	Counted int64   `json:"counted"`
	CostUSD float64 `json:"costUSD"`
}

// Compute is the CPU and memory an organization's runs were sized at, times how long each ran in
// the window: what substrate held for them, whatever they used of it. A run left running when serve
// stopped counts only as long as a run can live.
type Compute struct {
	// CoreSeconds and GiBSeconds count its runs and its sticky sandboxes together.
	CoreSeconds float64 `json:"coreSeconds"`
	GiBSeconds  float64 `json:"gibSeconds"`
	// RunSeconds is how long its runs ran in the window, whatever their size and wherever they
	// ran, a sticky sandbox included: what plans count in compute minutes. A sticky sandbox's own
	// time counts nothing here.
	RunSeconds float64 `json:"runSeconds"`
	// Runs are the sized runs that ran in the window.
	Runs int `json:"runs"`
	// Running are its runs running now, and their size together.
	Running Running `json:"running"`
	// Sandboxes are its sticky sandboxes, which count at their size for as long as they run,
	// whether or not a run uses them; a run in one counts nothing of its own.
	Sandboxes Sandboxes `json:"sandboxes"`
}

// Sandboxes is what an organization's sticky sandboxes used in the window, which Compute's totals
// include, and those running now, whose size a concurrent budget counts beside its runs'.
type Sandboxes struct {
	CoreSeconds float64 `json:"coreSeconds"`
	GiBSeconds  float64 `json:"gibSeconds"`
	Running     Running `json:"running"`
}

// Running is the organization's runs running now and their size together.
type Running struct {
	Runs          int   `json:"runs"`
	CPUMillicores int64 `json:"cpuMillicores"`
	MemoryBytes   int64 `json:"memoryBytes"`
}

// Tokens are an organization's model calls' tokens by bucket; the buckets don't overlap. Counted
// is what a token budget counts: input, cache writes, output and reasoning, leaving out cache
// reads, as the providers' input limits do.
type Tokens struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	Reasoning  int64 `json:"reasoning"`
	CacheRead  int64 `json:"cacheRead"`
	CacheWrite int64 `json:"cacheWrite"`
	Counted    int64 `json:"counted"`
}

// modelCallOwners joins each of Captain's model calls, aliased calls, to the organizations that
// own its session (own) and its root session (root), and to the model key (call_key) the session's
// run started with for the call's provider: OpenRouter's stands in for Anthropic's, as a run on it
// has no Anthropic key. modelCallOwner is the organization the call belongs to: none for a call on
// a member's own key, which the member pays for.
const (
	modelCallOwners = `captain_model_calls calls
		JOIN captain_turns turns ON turns.id = calls.turn_id
		JOIN captain_sessions sessions ON sessions.id = turns.session_id
		LEFT JOIN session_owners own ON own.session_id = sessions.id
		LEFT JOIN session_owners root ON root.session_id = sessions.root_session_id
		LEFT JOIN LATERAL (SELECT keys.key_id, keys.personal FROM sandbox_run_model_keys keys
			WHERE keys.run_id = COALESCE(own.run_id, root.run_id)
				AND (keys.provider = calls.provider OR (keys.provider = 'openrouter' AND calls.provider = 'anthropic'))
			ORDER BY keys.provider = calls.provider DESC LIMIT 1) call_key ON true`
	modelCallOwner = `CASE WHEN call_key.personal THEN NULL ELSE COALESCE(own.org_id, root.org_id) END`
)

// workspaceSpans combines local sticky spans with settled proxy slices. Open proxy holds only count toward current capacity.
const workspaceSpans = `(
 SELECT org_id,cpu_millicores,memory_bytes,started_at,ended_at FROM sticky_sandbox_spans
 UNION ALL
 SELECT org_id,(event->'amounts'->>'millicores')::bigint,(event->'amounts'->>'memory_bytes')::bigint,
 observed_at - (event->'amounts'->>'seconds')::bigint * interval '1 second',observed_at
 FROM proxy_usage_history WHERE event->>'operation' IN ('extend','settle') AND event->'amounts'->>'seconds' IS NOT NULL
 ) workspace_spans`

// orgRunsQuery totals the CPU and memory organization @org's sized runs held from @since until
// now, and how long all its runs ran, a run left running counting at most @lifetime seconds. A run
// lasts at most that long, so only runs started after @since less it can reach the window, which an
// index finds.
const orgRunsQuery = `
		WITH spans AS (
			SELECT cpu_millicores IS NOT NULL AND memory_bytes IS NOT NULL AS sized, cpu_millicores, memory_bytes,
				GREATEST(started_at, @since) AS span_start,
				LEAST(COALESCE(finished_at, now()), started_at + @lifetime * interval '1 second') AS span_end
			FROM sandbox_runs
			WHERE org_id = @org AND started_at > CAST(@since AS timestamptz) - @lifetime * interval '1 second'
		)
		SELECT COALESCE(sum(cpu_millicores / 1000.0 * EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE sized), 0) AS core_seconds,
			COALESCE(sum(memory_bytes / 1073741824.0 * EXTRACT(EPOCH FROM span_end - span_start)) FILTER (WHERE sized), 0) AS gib_seconds,
			COALESCE(sum(EXTRACT(EPOCH FROM span_end - span_start)), 0) AS run_seconds,
			count(*) FILTER (WHERE sized) AS runs
		FROM spans WHERE span_end > span_start`

// orgRunsArgs are orgRunsQuery's arguments.
func orgRunsArgs(org uuid.UUID, since time.Time, runLifetime time.Duration) map[string]any {
	return map[string]any{"org": org, "since": since, "lifetime": runLifetime.Seconds()}
}

// RunSecondsEver is how long org's runs ever ran: those still kept, by orgRunsQuery from the
// beginning, and those retention deleted. runLifetime is the longest a run can last.
func (s Store) RunSecondsEver(ctx context.Context, org uuid.UUID, runLifetime time.Duration) (float64, error) {
	var ever float64
	if err := s.DB.WithContext(ctx).Raw(`SELECT (SELECT run_seconds FROM (`+orgRunsQuery+`) kept)
			+ COALESCE((SELECT run_seconds FROM org_deleted_runs WHERE org_id = @org), 0)`,
		orgRunsArgs(org, time.Time{}, runLifetime)).Scan(&ever).Error; err != nil {
		return 0, fmt.Errorf("read how long organization %s's runs ever ran: %w", org, err)
	}
	return ever, nil
}

// OrgUsage is what org used from since until now. runLifetime is the longest a run can last.
func (s Store) OrgUsage(ctx context.Context, org uuid.UUID, since time.Time, runLifetime time.Duration) (OrgUsage, error) {
	usage := OrgUsage{Since: since}
	db := s.DB.WithContext(ctx)
	if err := heldNow(db, org, runLifetime, &usage); err != nil {
		return OrgUsage{}, err
	}
	var compute struct {
		CoreSeconds float64 `gorm:"column:core_seconds"`
		GiBSeconds  float64 `gorm:"column:gib_seconds"`
		RunSeconds  float64 `gorm:"column:run_seconds"`
		Runs        int     `gorm:"column:runs"`
	}
	if err := db.Raw(orgRunsQuery, orgRunsArgs(org, since, runLifetime)).Scan(&compute).Error; err != nil {
		return OrgUsage{}, fmt.Errorf("read the CPU and memory organization %s's runs used: %w", org, err)
	}
	usage.Compute.CoreSeconds, usage.Compute.GiBSeconds, usage.Compute.Runs = compute.CoreSeconds, compute.GiBSeconds, compute.Runs
	usage.Compute.RunSeconds = compute.RunSeconds
	sandboxes := &usage.Compute.Sandboxes
	var spent struct {
		CoreSeconds float64 `gorm:"column:core_seconds"`
		GiBSeconds  float64 `gorm:"column:gib_seconds"`
	}
	if err := db.Raw(`
		WITH spans AS (
			SELECT cpu_millicores, memory_bytes, GREATEST(started_at, ?) AS span_start, COALESCE(ended_at, now()) AS span_end
			FROM `+workspaceSpans+` WHERE org_id = ? AND (ended_at IS NULL OR ended_at>?)
		)
		SELECT COALESCE(sum(cpu_millicores / 1000.0 * EXTRACT(EPOCH FROM span_end - span_start)), 0) AS core_seconds,
			COALESCE(sum(memory_bytes / 1073741824.0 * EXTRACT(EPOCH FROM span_end - span_start)), 0) AS gib_seconds
		FROM spans WHERE span_end > span_start`, since, org, since).Scan(&spent).Error; err != nil {
		return OrgUsage{}, fmt.Errorf("read the CPU and memory organization %s's sticky sandboxes used: %w", org, err)
	}
	sandboxes.CoreSeconds, sandboxes.GiBSeconds = spent.CoreSeconds, spent.GiBSeconds
	usage.Compute.CoreSeconds += sandboxes.CoreSeconds
	usage.Compute.GiBSeconds += sandboxes.GiBSeconds
	var calls struct {
		Tokens
		CostUSD            float64
		Calls              int
		OtherCurrencyCalls int
	}
	if err := db.Raw(`
		SELECT COALESCE(sum(calls.input_tokens), 0) AS input, COALESCE(sum(calls.output_tokens), 0) AS output,
			COALESCE(sum(calls.reasoning_tokens), 0) AS reasoning, COALESCE(sum(calls.cache_read_tokens), 0) AS cache_read,
			COALESCE(sum(calls.cache_write_tokens), 0) AS cache_write,
			COALESCE(sum(`+captaindb.ModelCallCostUSD+`), 0) AS cost_usd, count(*) AS calls,
			count(*) FILTER (WHERE upper(calls.currency) <> 'USD') AS other_currency_calls
		FROM `+modelCallOwners+`
		WHERE `+modelCallOwner+` = ? AND calls.created_at >= ?`, org, since).Scan(&calls).Error; err != nil {
		return OrgUsage{}, fmt.Errorf("read organization %s's model calls: %w", org, err)
	}
	usage.Tokens = calls.Tokens
	usage.Tokens.Counted = calls.Input + calls.CacheWrite + calls.Output + calls.Reasoning
	usage.CostUSD, usage.Calls, usage.OtherCurrencyCalls = calls.CostUSD, calls.Calls, calls.OtherCurrencyCalls
	usage.Models = []ModelSpend{}
	if err := db.Raw(`
		SELECT calls.model,
			COALESCE(sum(calls.input_tokens), 0) + COALESCE(sum(calls.cache_write_tokens), 0) + COALESCE(sum(calls.output_tokens), 0)
				+ COALESCE(sum(calls.reasoning_tokens), 0) AS counted,
			COALESCE(sum(`+captaindb.ModelCallCostUSD+`), 0) AS cost_usd
		FROM `+modelCallOwners+`
		WHERE `+modelCallOwner+` = ? AND calls.created_at >= ?
		GROUP BY calls.model ORDER BY calls.model`, org, since).Scan(&usage.Models).Error; err != nil {
		return OrgUsage{}, fmt.Errorf("read organization %s's model calls by model: %w", org, err)
	}
	return usage, nil
}

// KeySpend is what the calls on one model key spent: their counted tokens, as a token budget
// counts them, and their cost in USD.
type KeySpend struct {
	Counted int64   `json:"counted"`
	CostUSD float64 `json:"costUSD"`
}

// KeyUsage is what the calls on organization model key key spent from since on: the calls of the
// runs that started with it, to its provider's models.
func (s Store) KeyUsage(ctx context.Context, key uuid.UUID, since time.Time) (KeySpend, error) {
	var spent KeySpend
	if err := s.DB.WithContext(ctx).Raw(`
		SELECT COALESCE(sum(calls.input_tokens), 0) + COALESCE(sum(calls.cache_write_tokens), 0) + COALESCE(sum(calls.output_tokens), 0)
				+ COALESCE(sum(calls.reasoning_tokens), 0) AS counted,
			COALESCE(sum(`+captaindb.ModelCallCostUSD+`), 0) AS cost_usd
		FROM `+modelCallOwners+`
		WHERE call_key.key_id = ? AND calls.created_at >= ?`, key, since).Scan(&spent).Error; err != nil {
		return KeySpend{}, fmt.Errorf("read what the calls on model key %s spent: %w", key, err)
	}
	return spent, nil
}

// UsedModels are the models org's calls ever went to, by name, once each.
func (s Store) UsedModels(ctx context.Context, org uuid.UUID) ([]string, error) {
	models := []string{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT DISTINCT calls.model FROM `+modelCallOwners+`
		WHERE `+modelCallOwner+` = ? AND calls.model <> '' ORDER BY calls.model`, org).Scan(&models).Error; err != nil {
		return nil, fmt.Errorf("read the models organization %s called: %w", org, err)
	}
	return models, nil
}

// heldNow fills in what org holds now rather than used in a window: its runs and sticky sandboxes
// running now, its sticky sandboxes and the disk they hold. runLifetime is the longest a run can
// last.
func heldNow(db *gorm.DB, org uuid.UUID, runLifetime time.Duration, usage *OrgUsage) error {
	var kept struct {
		StorageBytes    int64 `gorm:"column:storage_bytes"`
		StickySandboxes int   `gorm:"column:sticky_sandboxes"`
	}
	if err := db.Raw(`SELECT COALESCE(sum(storage_bytes), 0) AS storage_bytes, count(*) AS sticky_sandboxes
		FROM sticky_sandboxes WHERE org_id = ? AND deleted_at IS NULL`, org).Scan(&kept).Error; err != nil {
		return fmt.Errorf("read the disk organization %s's sticky sandboxes hold: %w", org, err)
	}
	usage.StorageBytes, usage.StickySandboxes = kept.StorageBytes, kept.StickySandboxes
	var proxy int64
	if err := db.Raw("SELECT (event->>'storageBytes')::bigint FROM proxy_usage_history WHERE org_id=? ORDER BY sequence DESC LIMIT 1", org).Scan(&proxy).Error; err != nil {
		return fmt.Errorf("proxy storage: %w", err)
	}
	usage.StorageBytes += proxy
	if err := db.Raw(`
		SELECT count(*) AS runs, COALESCE(sum(cpu_millicores), 0) AS cpu_millicores, COALESCE(sum(memory_bytes), 0) AS memory_bytes
		FROM sandbox_runs
		WHERE org_id = ? AND status IN ('provisioning', 'running') AND finished_at IS NULL AND cpu_millicores IS NOT NULL
			AND started_at > now() - ? * interval '1 second'`, org, runLifetime.Seconds()).Scan(&usage.Compute.Running).Error; err != nil {
		return fmt.Errorf("read organization %s's running runs: %w", org, err)
	}
	if err := db.Raw(`
		SELECT count(*) AS runs, COALESCE(sum(cpu_millicores), 0) AS cpu_millicores, COALESCE(sum(memory_bytes), 0) AS memory_bytes
		FROM (
 SELECT cpu_millicores,memory_bytes FROM sticky_sandbox_spans WHERE org_id=? AND ended_at IS NULL
 UNION ALL
 SELECT (h.value->'amounts'->>'millicores')::bigint,(h.value->'amounts'->>'memory_bytes')::bigint
 FROM proxy_usage_checkpoints c CROSS JOIN LATERAL jsonb_each(c.snapshot->'Holds') h
 WHERE c.org_id=? AND h.value->'amounts'->>'millicores' IS NOT NULL
 ) active`, org, org).Scan(&usage.Compute.Sandboxes.Running).Error; err != nil {
		return fmt.Errorf("read organization %s's running sticky sandboxes: %w", org, err)
	}
	return nil
}
