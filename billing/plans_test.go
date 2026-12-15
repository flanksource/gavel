// Tests the budgets each organization's plan holds it to: its compute minutes, in its period or
// ever on a plan whose minutes never reset, its storage and its sticky sandboxes.
package billing_test

import (
	"testing"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const runLifetime = 2 * time.Hour

var catalog = billing.Catalog{Default: "free", Plans: []billing.Plan{
	{Slug: "free", Name: "Free", Minutes: 15, Once: true, Storage: "20Gi", StorageBytes: 20 << 30},
	{Slug: "hobby", Name: "Hobby", Minutes: 200, Storage: "20Gi", StorageBytes: 20 << 30, StickySandboxes: 1},
}}

// addRun adds a finished run of org that ran from started for ran.
func addRun(t *testing.T, db *gorm.DB, org uuid.UUID, started time.Time, ran time.Duration) {
	t.Helper()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, started_at, finished_at) VALUES (?, ?, 'agent', 'succeeded', 'substrate', ?, ?)`,
		uuid.New(), org, started, started.Add(ran)).Error)
}

// addStickySandbox adds org's sticky sandbox holding storage bytes.
func addStickySandbox(t *testing.T, db *gorm.DB, org uuid.UUID, storage int64) {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status, storage_bytes, storage_measured_at)
		VALUES (?, ?, ?, ?, 'ready', ?, now())`, id, org, "sandbox-"+id.String()[:8], "gavel-sandbox-"+id.String(), storage).Error)
}

// byResource is statuses by their resource.
func byResource(statuses []budget.Status) map[budget.Resource]budget.Status {
	got := map[budget.Resource]budget.Status{}
	for _, status := range statuses {
		got[status.Resource] = status
	}
	return got
}

func TestAnOrganizationWithNoSubscriptionIsHeldToTheDefaultPlanEver(t *testing.T) {
	db, org := openDB(t)
	plans := billing.Plans{Catalog: catalog, DB: db}
	addRun(t, db, org, time.Now().Add(-200*24*time.Hour), 4*time.Minute)
	addRun(t, db, org, time.Now().Add(-time.Hour), 5*time.Minute)
	require.NoError(t, db.Exec(`INSERT INTO org_deleted_runs (org_id, run_seconds) VALUES (?, 180)`, org).Error)
	addStickySandbox(t, db, org, 3<<30)

	statuses, err := plans.Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	got := byResource(statuses)
	require.Len(t, got, 3)
	free := &budget.Plan{Name: "Free"}
	minutes := got[budget.Minutes]
	assert.Equal(t, budget.Budget{Resource: budget.Minutes, Kind: budget.Cumulative, Amount: 15}, minutes.Budget)
	assert.InDelta(t, 12, minutes.Used, 0.01, "every run it ran, those retention deleted too")
	assert.Nil(t, minutes.Since, "Free's minutes never reset")
	assert.Equal(t, free, minutes.Plan)
	assert.Equal(t, budget.Status{Budget: budget.Budget{Resource: budget.Storage, Kind: budget.Concurrent, Amount: 20}, Used: 3, Plan: free}, got[budget.Storage])
	assert.Equal(t, budget.Status{Budget: budget.Budget{Resource: budget.StickySandboxes, Kind: budget.Concurrent, Amount: 0}, Used: 1, Plan: free}, got[budget.StickySandboxes])
	assert.True(t, got[budget.StickySandboxes].Reached())
}

func TestASubscribedOrganizationsMinutesCountFromItsPeriodsStart(t *testing.T) {
	db, org := openDB(t)
	plans := billing.Plans{Catalog: catalog, DB: db}
	start := time.Now().Add(-3 * time.Hour).UTC().Truncate(time.Second)
	end := start.AddDate(0, 1, 0)
	require.NoError(t, billing.Store{DB: db}.Save(t.Context(), org, billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: start, PeriodEnd: &end}))
	addRun(t, db, org, start.Add(-time.Hour), 30*time.Minute)
	addRun(t, db, org, start.Add(time.Hour), 20*time.Minute)

	statuses, err := plans.Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	minutes := byResource(statuses)[budget.Minutes]
	assert.Equal(t, float64(200), minutes.Amount)
	assert.InDelta(t, 20, minutes.Used, 0.01, "the run before the period counts in the last one")
	require.NotNil(t, minutes.Since)
	assert.True(t, start.Equal(*minutes.Since))
	require.NotNil(t, minutes.Plan.Resets)
	assert.True(t, end.Equal(*minutes.Plan.Resets))
	assert.Equal(t, "Hobby", minutes.Plan.Name)
	assert.False(t, minutes.Plan.PastDue)
	assert.Equal(t, float64(1), byResource(statuses)[budget.StickySandboxes].Amount)

	require.NoError(t, billing.Store{DB: db}.Save(t.Context(), org, billing.Subscription{Plan: "hobby", Status: "past_due", PeriodStart: start, PeriodEnd: &end}))
	statuses, err = plans.Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	for _, status := range statuses {
		assert.True(t, status.Plan.PastDue, status.Resource)
	}
}

func TestEachSeatAnOrganizationPaysForAddsItsPlansMinutes(t *testing.T) {
	db, org := openDB(t)
	plans := billing.Plans{Catalog: catalog, DB: db}
	start := time.Now().Add(-3 * time.Hour).UTC().Truncate(time.Second)
	end := start.AddDate(0, 1, 0)
	require.NoError(t, billing.Store{DB: db}.Save(t.Context(), org, billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: start, PeriodEnd: &end, Seats: 3}))

	statuses, err := plans.Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	got := byResource(statuses)
	assert.Equal(t, float64(600), got[budget.Minutes].Amount, "three seats of Hobby's 200 minutes")
	assert.Equal(t, float64(20), got[budget.Storage].Amount, "seats add minutes only")
	assert.Equal(t, float64(1), got[budget.StickySandboxes].Amount, "seats add minutes only")
}

func TestAPlanTheCatalogLacksIsAnError(t *testing.T) {
	db, org := openDB(t)
	require.NoError(t, billing.Store{DB: db}.Save(t.Context(), org, billing.Subscription{Plan: "enterprise", Status: "active", PeriodStart: time.Now()}))

	_, err := billing.Plans{Catalog: catalog, DB: db}.Budgets(t.Context(), org, runLifetime)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `organization `+org.String()+` subscribes to a plan gavel can't hold it to: unknown plan: "enterprise" is not in the plan catalog, which has free, hobby`)
}

func TestBudgetStatusesHoldThePlansBesideTheAdminsOwn(t *testing.T) {
	db, org := openDB(t)
	store := budget.Store{DB: db, Plans: billing.Plans{Catalog: catalog, DB: db}}
	_, err := store.Set(t.Context(), org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 4})
	require.NoError(t, err)

	statuses, err := store.Status(t.Context(), org, runLifetime)
	require.NoError(t, err)
	got := byResource(statuses)
	require.Len(t, statuses, 4)
	assert.Nil(t, got[budget.CPU].Plan, "an admin's budget")
	assert.Equal(t, "Free", got[budget.Minutes].Plan.Name)
}

// ended saves org's Hobby subscription, whose period ended an hour ago, and returns that period.
func ended(t *testing.T, db *gorm.DB, org uuid.UUID) (start, end time.Time) {
	t.Helper()
	end = time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	start = end.AddDate(0, -1, 0)
	require.NoError(t, billing.Store{DB: db}.Save(t.Context(), org, billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: start, PeriodEnd: &end}))
	return start, end
}

// billedBy is plans over db that read subscriptions from clerk.
func billedBy(db *gorm.DB, clerk *clerktest.Server) billing.Plans {
	return billing.Plans{Catalog: catalog, DB: db, Clerk: api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}}
}

func TestAPeriodThatEndedIsReadAgainFromClerk(t *testing.T) {
	db, org := openDB(t)
	ended(t, db, org)
	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	renewed := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	renews := renewed.AddDate(0, 1, 0)
	clerk.Subscriptions = map[string]clerktest.Subscription{"org_acme": {Status: "active", Items: []clerktest.SubscriptionItem{
		{Status: "active", Plan: "hobby", PeriodStart: renewed, PeriodEnd: &renews},
	}}}
	addRun(t, db, org, renewed.Add(-2*time.Hour), 30*time.Minute)
	addRun(t, db, org, renewed.Add(10*time.Minute), 20*time.Minute)
	plans := billedBy(db, clerk)

	statuses, err := plans.Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	minutes := byResource(statuses)[budget.Minutes]
	assert.InDelta(t, 20, minutes.Used, 0.01, "only the run in the period Clerk renewed it to")
	require.NotNil(t, minutes.Since)
	assert.True(t, renewed.Equal(*minutes.Since))
	require.NotNil(t, minutes.Plan.Resets)
	assert.True(t, renews.Equal(*minutes.Plan.Resets))
	kept, found, err := billing.Store{DB: db}.Get(t.Context(), org)
	require.NoError(t, err)
	require.True(t, found)
	assert.True(t, renewed.Equal(kept.PeriodStart), "the renewed period is kept")

	_, err = plans.Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	assert.Equal(t, []string{"GET /v1/organizations/org_acme/billing/subscription"}, clerk.BackendRequests(),
		"a period that has not ended is not read again")
}

func TestAPeriodThatEndedWithNoneAfterItPutsTheOrganizationOnTheDefaultPlan(t *testing.T) {
	db, org := openDB(t)
	start, end := ended(t, db, org)
	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	clerk.Subscriptions = map[string]clerktest.Subscription{"org_acme": {Status: "ended", Items: []clerktest.SubscriptionItem{
		{Status: "canceled", Plan: "hobby", PeriodStart: start, PeriodEnd: &end},
	}}}

	statuses, err := billedBy(db, clerk).Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	assert.Equal(t, "Free", byResource(statuses)[budget.Minutes].Plan.Name)
	_, found, err := billing.Store{DB: db}.Get(t.Context(), org)
	require.NoError(t, err)
	assert.False(t, found, "the ended subscription is forgotten")
}

func TestAPeriodThatEndedIsKeptWhileClerkCannotSayWhatFollows(t *testing.T) {
	db, org := openDB(t)
	start, end := ended(t, db, org)
	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	logs := logtest.Capture(t)

	statuses, err := billedBy(db, clerk).Budgets(t.Context(), org, runLifetime)
	require.NoError(t, err)
	minutes := byResource(statuses)[budget.Minutes]
	assert.Equal(t, "Hobby", minutes.Plan.Name)
	require.NotNil(t, minutes.Since)
	assert.True(t, start.Equal(*minutes.Since), "minutes count from the ended period's start until Clerk answers")
	assert.Contains(t, logs.String(), "billing: organization "+org.String()+"'s hobby period ended at "+end.Format(time.RFC3339)+
		", and gavel could not read what follows it from Clerk, so its minutes count from "+start.Format(time.RFC3339)+" until it can: "+
		"read Clerk organization org_acme's billing subscription: Clerk Backend API returned HTTP 404")
}
