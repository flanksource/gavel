// Holds each organization to its plan: the compute minutes, storage and sticky sandboxes the plan
// it subscribes to in Clerk Billing includes, as budgets beside those its admins set.
package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Plans are the budgets each organization's plan holds it to: an organization with no
// subscription is on the catalog's default plan.
type Plans struct {
	Catalog Catalog
	DB      *gorm.DB
	// Clerk is read again for a subscription whose period ended with no webhook event moving it.
	Clerk api.ClerkOrganizations
}

// gib is a GiB in bytes.
const gib = 1 << 30

// renew reads org's subscription from Clerk again and keeps the plan it is on now.
func (p Plans) renew(ctx context.Context, org uuid.UUID) (Subscription, bool, error) {
	store := Store{DB: p.DB}
	clerkOrg, err := store.ClerkOrganization(ctx, org)
	if err != nil {
		return Subscription{}, false, err
	}
	subscription, err := p.Clerk.BillingSubscription(ctx, clerkOrg)
	if err != nil {
		return Subscription{}, false, err
	}
	return store.Update(ctx, org, subscription, time.Now())
}

// Budgets are org's plan's compute minutes, storage and sticky sandboxes, with how much of each it
// uses: its minutes since its period started, or ever on a plan whose minutes never reset. Each
// seat it pays for adds the plan's minutes.
func (p Plans) Budgets(ctx context.Context, org uuid.UUID, runLifetime time.Duration) ([]budget.Status, error) {
	subscription, subscribed, err := Store{DB: p.DB}.Get(ctx, org)
	if err != nil {
		return nil, err
	}
	if subscribed && subscription.Ended(time.Now()) {
		renewed, found, err := p.renew(ctx, org)
		if err != nil {
			logger.Warnf("billing: organization %s's %s period ended at %s, and gavel could not read what follows it from Clerk, so its minutes count from %s until it can: %v",
				org, subscription.Plan, subscription.PeriodEnd.UTC().Format(time.RFC3339), subscription.PeriodStart.UTC().Format(time.RFC3339), err)
		} else {
			subscription, subscribed = renewed, found
		}
	}
	plan := p.Catalog.DefaultPlan()
	if subscribed {
		if plan, err = p.Catalog.Plan(subscription.Plan); err != nil {
			return nil, fmt.Errorf("organization %s subscribes to a plan gavel can't hold it to: %w", org, err)
		}
	}
	usage := platform.Store{DB: p.DB}
	info := &budget.Plan{Name: plan.Name, PastDue: subscription.PastDue()}
	// On a plan whose minutes never reset, the window only reads what the organization holds now.
	var since *time.Time
	window := time.Now()
	if !plan.Once {
		since, info.Resets, window = &subscription.PeriodStart, subscription.PeriodEnd, subscription.PeriodStart
	}
	used, err := usage.OrgUsage(ctx, org, window, runLifetime)
	if err != nil {
		return nil, err
	}
	runSeconds := used.Compute.RunSeconds
	if plan.Once {
		if runSeconds, err = usage.RunSecondsEver(ctx, org, runLifetime); err != nil {
			return nil, err
		}
	}
	// A plan not priced per seat counts as one seat.
	seats := max(subscription.Seats, 1)
	return []budget.Status{
		{Budget: budget.Budget{Resource: budget.Minutes, Kind: budget.Cumulative, Amount: float64(plan.Minutes * seats)}, Used: runSeconds / 60, Since: since, Plan: info},
		{Budget: budget.Budget{Resource: budget.Storage, Kind: budget.Concurrent, Amount: float64(plan.StorageBytes) / gib}, Used: float64(used.StorageBytes) / gib, Plan: info},
		{Budget: budget.Budget{Resource: budget.StickySandboxes, Kind: budget.Concurrent, Amount: float64(plan.StickySandboxes)}, Used: float64(used.StickySandboxes), Plan: info},
	}, nil
}
