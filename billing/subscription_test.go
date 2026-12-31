// Tests which plan an organization is on now, from its Clerk Billing subscription's items, and
// keeping that per organization.
package billing_test

import (
	"testing"
	"time"

	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var (
	now      = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	started  = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	renews   = time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC)
	lastFree = time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
)

func TestCurrentIsThePlanWhosePeriodHoldsNow(t *testing.T) {
	for _, test := range []struct {
		name         string
		subscription api.BillingSubscription
		want         billing.Subscription
		found        bool
	}{
		{"on the free plan", api.BillingSubscription{Status: "active", Items: []api.BillingSubscriptionItem{
			{Status: "active", Plan: "free", PeriodStart: lastFree},
		}}, billing.Subscription{Plan: "free", Status: "active", PeriodStart: lastFree}, true},
		{"upgraded from free", api.BillingSubscription{Status: "active", Items: []api.BillingSubscriptionItem{
			{Status: "ended", Plan: "free", PeriodStart: lastFree},
			{Status: "active", Plan: "hobby", PeriodStart: started, PeriodEnd: &renews},
		}}, billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: started, PeriodEnd: &renews}, true},
		{"canceled, keeping the plan to its period's end", api.BillingSubscription{Status: "active", Items: []api.BillingSubscriptionItem{
			{Status: "canceled", Plan: "pro", PeriodStart: started, PeriodEnd: &renews},
			{Status: "upcoming", Plan: "free", PeriodStart: renews},
		}}, billing.Subscription{Plan: "pro", Status: "canceled", PeriodStart: started, PeriodEnd: &renews}, true},
		{"paying for seats", api.BillingSubscription{Status: "active", Items: []api.BillingSubscriptionItem{
			{Status: "active", Plan: "basic", PeriodStart: started, PeriodEnd: &renews, Seats: 3},
		}}, billing.Subscription{Plan: "basic", Status: "active", PeriodStart: started, PeriodEnd: &renews, Seats: 3}, true},
		{"a renewal that failed", api.BillingSubscription{Status: "past_due", Items: []api.BillingSubscriptionItem{
			{Status: "past_due", Plan: "basic", PeriodStart: started, PeriodEnd: &renews},
		}}, billing.Subscription{Plan: "basic", Status: "past_due", PeriodStart: started, PeriodEnd: &renews}, true},
		{"past due on the subscription only", api.BillingSubscription{Status: "past_due", Items: []api.BillingSubscriptionItem{
			{Status: "active", Plan: "basic", PeriodStart: started, PeriodEnd: &renews},
		}}, billing.Subscription{Plan: "basic", Status: "past_due", PeriodStart: started, PeriodEnd: &renews}, true},
		{"a period that ended", api.BillingSubscription{Status: "active", Items: []api.BillingSubscriptionItem{
			{Status: "active", Plan: "hobby", PeriodStart: started.AddDate(0, -1, 0), PeriodEnd: &started},
		}}, billing.Subscription{}, false},
		{"no items", api.BillingSubscription{Status: "ended"}, billing.Subscription{}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, found := billing.Current(test.subscription, now)
			assert.Equal(t, test.found, found)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestPastDueIsAFailedPayment(t *testing.T) {
	assert.True(t, billing.Subscription{Status: "past_due"}.PastDue())
	assert.False(t, billing.Subscription{Status: "active"}.PastDue())
	assert.False(t, billing.Subscription{Status: "canceled"}.PastDue())
}

func openDB(t *testing.T) (*gorm.DB, uuid.UUID) {
	t.Helper()
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, databasetest.Migrated("gavel_billing")).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', 'org_acme', 'Acme')`, org).Error)
	return db, org
}

func TestStoreKeepsEachOrganizationsSubscription(t *testing.T) {
	db, org := openDB(t)
	store := billing.Store{DB: db}
	ctx := t.Context()

	_, found, err := store.Get(ctx, org)
	require.NoError(t, err)
	assert.False(t, found, "an organization Clerk never told gavel about has no subscription")

	hobby := billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: started, PeriodEnd: &renews, Seats: 3}
	require.NoError(t, store.Save(ctx, org, hobby))
	got, found, err := store.Get(ctx, org)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, hobby, utc(got))

	free := billing.Subscription{Plan: "free", Status: "active", PeriodStart: lastFree}
	require.NoError(t, store.Save(ctx, org, free), "saving again replaces it")
	got, _, err = store.Get(ctx, org)
	require.NoError(t, err)
	assert.Equal(t, free, utc(got))

	require.NoError(t, store.Remove(ctx, org))
	_, found, err = store.Get(ctx, org)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestOrganizationIsTheOneClerkKnowsByItsID(t *testing.T) {
	db, org := openDB(t)
	store := billing.Store{DB: db}

	got, found, err := store.Organization(t.Context(), "https://clerk.example", "org_acme")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, org, got)
	_, found, err = store.Organization(t.Context(), "https://clerk.example", "org_never_signed_in")
	require.NoError(t, err)
	assert.False(t, found)
	_, found, err = store.Organization(t.Context(), "https://other-clerk.example", "org_acme")
	require.NoError(t, err)
	assert.False(t, found, "another Clerk instance's organization with the same ID is another organization")
}

func TestReconcileKeepsThePlanEachOrganizationIsOnInClerk(t *testing.T) {
	db, acme := openDB(t)
	store := billing.Store{DB: db}
	addOrg := func(issuer, clerkOrg string) uuid.UUID {
		org := uuid.New()
		require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, ?, ?, ?)`, org, issuer, clerkOrg, clerkOrg).Error)
		return org
	}
	bolt := addOrg("https://clerk.example", "org_bolt")
	addOrg("https://clerk.example", "org_gone")
	other := addOrg("https://other-clerk.example", "org_other")
	hobby := billing.Subscription{Plan: "hobby", Status: "active", PeriodStart: started, PeriodEnd: &renews}
	require.NoError(t, store.Save(t.Context(), bolt, hobby))
	require.NoError(t, store.Save(t.Context(), other, hobby))
	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	periodEnd := time.Now().AddDate(0, 1, 0).UTC().Truncate(time.Millisecond)
	periodStart := time.Now().Add(-time.Hour).UTC().Truncate(time.Millisecond)
	clerk.Subscriptions = map[string]clerktest.Subscription{
		"org_acme": {Status: "active", Items: []clerktest.SubscriptionItem{
			{Status: "ended", Plan: "free_org", PeriodStart: lastFree},
			{Status: "active", Plan: "basic", PeriodStart: periodStart, PeriodEnd: &periodEnd, Seats: 3},
		}},
		"org_bolt": {Status: "active", Items: []clerktest.SubscriptionItem{{Status: "active", Plan: "hobby", PeriodStart: started, PeriodEnd: &renews}}},
	}

	changed, err := store.Reconcile(t.Context(), api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}, "https://clerk.example")
	assert.Equal(t, []string{"org_acme"}, changed, "only the organization whose plan gavel had wrong")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read Clerk organization org_gone's billing subscription: Clerk Backend API returned HTTP 404")

	got, found, err := store.Get(t.Context(), acme)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, billing.Subscription{Plan: "basic", Status: "active", PeriodStart: periodStart, PeriodEnd: &periodEnd, Seats: 3}, utc(got))
	got, _, err = store.Get(t.Context(), bolt)
	require.NoError(t, err)
	assert.Equal(t, hobby, utc(got))
	assert.NotContains(t, clerk.BackendRequests(), "GET /v1/organizations/org_other/billing/subscription", "another Clerk instance's organization")
}

// utc is s with its times in UTC, as the test wrote them.
func utc(s billing.Subscription) billing.Subscription {
	s.PeriodStart = s.PeriodStart.UTC()
	if s.PeriodEnd != nil {
		end := s.PeriodEnd.UTC()
		s.PeriodEnd = &end
	}
	return s
}
