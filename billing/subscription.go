// Works out the plan an organization is on now from its Clerk Billing subscription, and keeps it
// per organization.
package billing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Subscription is the plan an organization is on now: its slug, its status (active, canceled but
// running to its period's end, or past_due), the period its minutes count from, which has no end
// on a free plan, and the seats it pays for, 0 on a plan not priced per seat.
type Subscription struct {
	Plan        string
	Status      string
	PeriodStart time.Time
	PeriodEnd   *time.Time
	Seats       int
}

// PastDue reports a renewal Clerk could not charge.
func (s Subscription) PastDue() bool { return s.Status == "past_due" }

// Ended reports a period that ended by now.
func (s Subscription) Ended(now time.Time) bool {
	return s.PeriodEnd != nil && !now.Before(*s.PeriodEnd)
}

// Current is the plan subscription has the organization on at now: the item whose period holds
// now, latest first, that runs (active, past due, or canceled but running to its period's end).
// A subscription past due is past due whichever item runs. Found is false when no item runs.
func Current(subscription api.BillingSubscription, now time.Time) (Subscription, bool) {
	var current *api.BillingSubscriptionItem
	for i, item := range subscription.Items {
		switch {
		case item.Status != "active" && item.Status != "past_due" && item.Status != "canceled":
		case item.PeriodStart.After(now), item.PeriodEnd != nil && !now.Before(*item.PeriodEnd):
		case current == nil || item.PeriodStart.After(current.PeriodStart):
			current = &subscription.Items[i]
		}
	}
	if current == nil {
		return Subscription{}, false
	}
	status := current.Status
	if subscription.Status == "past_due" {
		status = "past_due"
	}
	return Subscription{Plan: current.Plan, Status: status, PeriodStart: current.PeriodStart, PeriodEnd: current.PeriodEnd, Seats: current.Seats}, true
}

// Store keeps each organization's subscription.
type Store struct {
	DB *gorm.DB
}

// Save keeps s as org's subscription, replacing the one it had.
func (st Store) Save(ctx context.Context, org uuid.UUID, s Subscription) error {
	if err := st.DB.WithContext(ctx).Exec(`INSERT INTO org_billing (org_id, plan, status, period_start, period_end, seats, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, now())
		ON CONFLICT (org_id) DO UPDATE SET plan = EXCLUDED.plan, status = EXCLUDED.status, period_start = EXCLUDED.period_start,
			period_end = EXCLUDED.period_end, seats = EXCLUDED.seats, updated_at = EXCLUDED.updated_at`,
		org, s.Plan, s.Status, s.PeriodStart, s.PeriodEnd, s.Seats).Error; err != nil {
		return fmt.Errorf("save organization %s's %s subscription: %w", org, s.Plan, err)
	}
	return nil
}

// Update keeps the plan subscription has org on at now, or forgets org's subscription when none
// runs, which puts it on the default plan. Found is false then.
func (st Store) Update(ctx context.Context, org uuid.UUID, subscription api.BillingSubscription, now time.Time) (Subscription, bool, error) {
	current, found := Current(subscription, now)
	if !found {
		return Subscription{}, false, st.Remove(ctx, org)
	}
	return current, true, st.Save(ctx, org, current)
}

// Get is org's subscription; found is false when it has none, which puts it on the default plan.
func (st Store) Get(ctx context.Context, org uuid.UUID) (s Subscription, found bool, err error) {
	err = st.DB.WithContext(ctx).Raw(`SELECT plan, status, period_start, period_end, seats FROM org_billing WHERE org_id = ?`, org).
		Row().Scan(&s.Plan, &s.Status, &s.PeriodStart, &s.PeriodEnd, &s.Seats)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return Subscription{}, false, nil
	case err != nil:
		return Subscription{}, false, fmt.Errorf("read organization %s's subscription: %w", org, err)
	}
	return s, true, nil
}

// Remove forgets org's subscription, which puts it on the default plan.
func (st Store) Remove(ctx context.Context, org uuid.UUID) error {
	if err := st.DB.WithContext(ctx).Exec(`DELETE FROM org_billing WHERE org_id = ?`, org).Error; err != nil {
		return fmt.Errorf("forget organization %s's subscription: %w", org, err)
	}
	return nil
}

// ClerkOrganization is the ID Clerk knows org by.
func (st Store) ClerkOrganization(ctx context.Context, org uuid.UUID) (string, error) {
	var clerkOrg string
	if err := st.DB.WithContext(ctx).Raw(`SELECT clerk_org_id FROM orgs WHERE id = ?`, org).Row().Scan(&clerkOrg); err != nil {
		return "", fmt.Errorf("read organization %s's Clerk organization ID: %w", org, err)
	}
	return clerkOrg, nil
}

// Organization is the organization Clerk instance issuer knows as clerkOrg; found is false when
// none of its members has signed in to gavel yet.
func (st Store) Organization(ctx context.Context, issuer, clerkOrg string) (org uuid.UUID, found bool, err error) {
	err = st.DB.WithContext(ctx).Raw(`SELECT id FROM orgs WHERE issuer = ? AND clerk_org_id = ?`, issuer, clerkOrg).Row().Scan(&org)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return uuid.Nil, false, nil
	case err != nil:
		return uuid.Nil, false, fmt.Errorf("find Clerk organization %s: %w", clerkOrg, err)
	}
	return org, true, nil
}
