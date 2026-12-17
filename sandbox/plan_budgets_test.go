// Tests holding runs and sticky sandboxes to the organization's billing plan: its used-up compute
// minutes refuse and stop runs, its sticky sandbox and storage caps refuse new sticky sandboxes, and
// a past-due payment refuses new runs while those started go on.
package sandbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var planCatalog = billing.Catalog{Default: "free", Plans: []billing.Plan{
	{Slug: "free", Name: "Free", Minutes: 15, Once: true, Storage: "20Gi", StorageBytes: 20 << 30},
	{Slug: "hobby", Name: "Hobby", Minutes: 200, Storage: "20Gi", StorageBytes: 20 << 30, StickySandboxes: 1},
}}

// billed holds a's organizations to planCatalog's plans.
func billed(a *Admission) *Admission {
	a.Budgets.Plans = billing.Plans{Catalog: planCatalog, DB: a.Budgets.DB}
	return a
}

// ran files a finished run of org that ran for minutes, ending now.
func ran(t *testing.T, db *gorm.DB, org uuid.UUID, minutes float64) {
	t.Helper()
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', now() - ? * interval '1 minute', now())`, uuid.New(), org, minutes).Error)
}

// subscribe puts org on plan in status, its period started an hour ago and ending in a month.
func subscribe(t *testing.T, db *gorm.DB, org uuid.UUID, plan, status string) (time.Time, time.Time) {
	t.Helper()
	start := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	end := start.AddDate(0, 1, 0)
	require.NoError(t, billing.Store{DB: db}.Save(context.Background(), org, billing.Subscription{Plan: plan, Status: status, PeriodStart: start, PeriodEnd: &end}))
	return start, end
}

func TestFreeMinutesUsedUpRefuseRunsForGood(t *testing.T) {
	a, db, org := newAdmission(t)
	billed(a)
	ran(t, db, org, 10)
	_, err := a.Enter(context.Background(), org, Demand{Size: cores(2)})
	require.NoError(t, err, "within its minutes")

	ran(t, db, org, 6)
	_, err = a.Enter(context.Background(), org, Demand{Size: cores(2)})
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "this organization has used 16 of the 15 compute minutes its Free plan includes, which never reset; an organization admin can upgrade its plan in Settings → Billing")
	assert.NotContains(t, err.Error(), "can raise it", "no admin can raise a plan's budget")
	require.ErrorIs(t, a.Check(context.Background(), org, Demand{}), ErrBudgetUsedUp, "nor run in a sticky sandbox")
}

func TestAPaidPlansMinutesCountInItsPeriod(t *testing.T) {
	a, db, org := newAdmission(t)
	billed(a)
	start, end := subscribe(t, db, org, "hobby", "active")
	ran(t, db, org, 50)
	_, err := a.Enter(context.Background(), org, Demand{Size: cores(2)})
	require.NoError(t, err, "fifty of its two hundred minutes")

	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', ?, ?)`, uuid.New(), org, start.Add(-30*time.Minute), start.Add(10*time.Minute)).Error)
	_, err = a.Enter(context.Background(), org, Demand{Size: cores(2)})
	require.NoError(t, err, "a run before the period counts only its time in it")
	for range 3 {
		ran(t, db, org, 50)
	}
	_, err = a.Enter(context.Background(), org, Demand{Size: cores(2)})
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "this organization has used 210 of the 200 compute minutes its Hobby plan includes each period, since "+
		start.Format(time.RFC3339)+"; they reset at "+end.Format(time.RFC3339)+"; an organization admin can upgrade its plan in Settings → Billing")
}

func TestAnAdminsBudgetAndThePlansRefuseTogether(t *testing.T) {
	a, db, org := newAdmission(t)
	billed(a)
	ran(t, db, org, 20)
	setBudget(t, a, org, budget.Budget{Resource: budget.Memory, Kind: budget.Concurrent, Amount: 0.5})

	_, err := a.Enter(context.Background(), org, Demand{Size: cores(1)})
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "a run of 1 GiB can never start under this organization's concurrent memory budget of 0.5 GiB; an organization admin can raise it; "+
		"this organization has used 20 of the 15 compute minutes its Free plan includes")
}

func TestAPastDuePaymentRefusesNewRuns(t *testing.T) {
	a, db, org := newAdmission(t)
	billed(a)
	subscribe(t, db, org, "hobby", "past_due")

	for name, err := range map[string]error{
		"a run":                   func() error { _, err := a.Enter(context.Background(), org, Demand{Size: cores(2)}); return err }(),
		"a run in sticky sandbox": a.Check(context.Background(), org, Demand{}),
		"a sticky sandbox":        a.Fits(context.Background(), org, cores(2)),
	} {
		require.ErrorIs(t, err, ErrPaymentPastDue, name)
		assert.Contains(t, err.Error(), "the payment for this organization's Hobby plan is past due, so it can't start anything until an organization admin pays it in Settings → Billing", name)
	}
}

func TestThePlanCapsStickySandboxesNotRuns(t *testing.T) {
	a, db, org := newAdmission(t)
	billed(a)
	err := a.Fits(context.Background(), org, cores(2))
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "its Free plan includes no sticky sandboxes; an organization admin can upgrade its plan in Settings → Billing")

	subscribe(t, db, org, "hobby", "active")
	require.NoError(t, a.Fits(context.Background(), org, cores(2)), "Hobby includes one")
	require.NoError(t, db.Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status, storage_bytes, storage_measured_at)
		VALUES (?, ?, 'cache', 'gavel-sandbox-cache', 'ready', 1073741824, now())`, uuid.New(), org).Error)
	err = a.Fits(context.Background(), org, cores(2))
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "this organization keeps 1 sticky sandbox, as many as its Hobby plan includes; deleting one makes room; an organization admin can upgrade its plan in Settings → Billing")
	_, err = a.Enter(context.Background(), org, Demand{Size: cores(2)})
	require.NoError(t, err, "runs aren't sticky sandboxes")

	require.NoError(t, db.Exec(`UPDATE sticky_sandboxes SET storage_bytes = 21474836480 WHERE org_id = ?`, org).Error)
	err = a.Fits(context.Background(), org, cores(2))
	assert.Contains(t, err.Error(), "this organization's sticky sandboxes hold 20 of the 20 GiB of storage its Hobby plan includes; deleting one frees what it holds")
}

func TestEnforceStopsRunsOnceThePlansMinutesAreUsedUpButNotForAPastDuePayment(t *testing.T) {
	executor := &holdingExecutor{}
	dispatcher, db, org := newBudgetedDispatcher(t, executor)
	billed(dispatcher.Admission)
	ctx := context.Background()
	agent, err := dispatcher.RecordRun(ctx, uuid.New(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent"})
	require.NoError(t, err)

	subscribe(t, db, org, "hobby", "past_due")
	require.NoError(t, dispatcher.Enforce(ctx, org))
	assert.NoError(t, agent.Context().Err(), "a run started before the payment failed goes on")

	require.NoError(t, billing.Store{DB: db}.Remove(ctx, org))
	ran(t, db, org, 16)
	require.NoError(t, dispatcher.Enforce(ctx, org))
	require.Error(t, agent.Context().Err())
	cause := context.Cause(agent.Context())
	require.True(t, errors.Is(cause, ErrBudgetUsedUp), cause)
	assert.Contains(t, cause.Error(), "compute minutes its Free plan includes, which never reset; an organization admin can upgrade its plan in Settings → Billing")
	agent.Finish(nil)
}
