// Serves /api/billing/clerk/webhook: Clerk Billing's subscription events, each of which makes gavel
// read the paying organization's subscription again and keep the plan it is on now.
package ui

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/billing"
)

// BillingWebhook keeps each organization's plan as Clerk Billing changes it. It reads the
// subscription from Clerk on every event rather than taking the event's word, so events that
// arrive late, twice or out of order still leave the plan the organization is on now.
type BillingWebhook struct {
	Webhook *api.ClerkWebhook
	Clerk   api.ClerkOrganizations
	Store   billing.Store
	// Issuer is the Clerk instance whose organizations the webhook's events name.
	Issuer string
}

func (b *BillingWebhook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, errors.New("Clerk delivers webhooks with POST"))
		return
	}
	event, err := b.Webhook.Verify(r)
	switch {
	case errors.Is(err, api.ErrUnverifiedWebhook):
		writeJSONError(w, http.StatusUnauthorized, err)
		return
	case err != nil:
		writeJSONError(w, http.StatusBadRequest, err)
		return
	}
	clerkOrg := event.PayerOrganization()
	if !strings.HasPrefix(event.Type, "subscription") || clerkOrg == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	ctx := r.Context()
	org, found, err := b.Store.Organization(ctx, b.Issuer, clerkOrg)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	if !found {
		logger.Infof("billing: Clerk organization %s's %s: no one has signed in to gavel from it, so it has nothing to bill", clerkOrg, event.Type)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	subscription, err := b.Clerk.BillingSubscription(ctx, clerkOrg)
	if err != nil {
		// Clerk retries a webhook that fails, so the plan is read again later.
		writeJSONError(w, http.StatusBadGateway, err)
		return
	}
	current, runs := billing.Current(subscription, time.Now())
	if runs {
		err = b.Store.Save(ctx, org, current)
	} else {
		err = b.Store.Remove(ctx, org)
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
