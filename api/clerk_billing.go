// Reads an organization's Clerk Billing subscription from the Backend API, and verifies the
// webhooks Clerk signs for an endpoint through Svix.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	svix "github.com/svix/svix-webhooks/go"
)

// BillingSubscription is an organization's subscription in Clerk Billing: its status, such as
// active or past_due, and its items, one for each plan it was, is or will be on.
type BillingSubscription struct {
	Status string
	Items  []BillingSubscriptionItem
}

// BillingSubscriptionItem is one plan of a subscription for a period. Status is one of Clerk's
// item statuses: active, past_due, canceled, upcoming, ended, abandoned, incomplete or expired.
// PeriodEnd is nil for a free plan, which has no end. Seats are the seats the organization pays
// for on a plan priced per seat, 0 on a plan that isn't.
type BillingSubscriptionItem struct {
	Status      string
	Plan        string
	PeriodStart time.Time
	PeriodEnd   *time.Time
	Seats       int
}

// BillingSubscription reads Clerk organization id's subscription.
func (c ClerkOrganizations) BillingSubscription(ctx context.Context, id string) (BillingSubscription, error) {
	if id == "" || strings.ContainsAny(id, "/?#") {
		return BillingSubscription{}, errors.New("invalid Clerk organization ID")
	}
	var read struct {
		Status string `json:"status"`
		Items  []struct {
			Status      string `json:"status"`
			PeriodStart int64  `json:"period_start"`
			PeriodEnd   *int64 `json:"period_end"`
			Plan        *struct {
				Slug string `json:"slug"`
			} `json:"plan"`
			Seats *struct {
				Quantity *int `json:"quantity"`
			} `json:"seats"`
		} `json:"subscription_items"`
	}
	if err := c.call(ctx, http.MethodGet, "/organizations/"+url.PathEscape(id)+"/billing/subscription", nil, &read); err != nil {
		return BillingSubscription{}, fmt.Errorf("read Clerk organization %s's billing subscription: %w", id, err)
	}
	subscription := BillingSubscription{Status: read.Status, Items: []BillingSubscriptionItem{}}
	for _, item := range read.Items {
		got := BillingSubscriptionItem{Status: item.Status, PeriodStart: time.UnixMilli(item.PeriodStart).UTC()}
		if item.Plan != nil {
			got.Plan = item.Plan.Slug
		}
		if item.Seats != nil && item.Seats.Quantity != nil {
			got.Seats = *item.Seats.Quantity
		}
		if item.PeriodEnd != nil {
			end := time.UnixMilli(*item.PeriodEnd).UTC()
			got.PeriodEnd = &end
		}
		subscription.Items = append(subscription.Items, got)
	}
	return subscription, nil
}

// ClerkWebhook verifies the webhooks Clerk sends one endpoint, which Svix signs with the
// endpoint's signing secret.
type ClerkWebhook struct {
	signer *svix.Webhook
}

// errWebhookSecret refuses a signing secret that isn't one; it never repeats the secret.
var errWebhookSecret = errors.New("the Clerk webhook signing secret must be whsec_ and a base64 key, as the Clerk dashboard shows it")

// NewClerkWebhook verifies webhooks signed with secret, whsec_ and a base64 key.
func NewClerkWebhook(secret string) (*ClerkWebhook, error) {
	if !strings.HasPrefix(secret, "whsec_") {
		return nil, errWebhookSecret
	}
	signer, err := svix.NewWebhook(secret)
	if err != nil {
		return nil, errWebhookSecret
	}
	return &ClerkWebhook{signer: signer}, nil
}

// ErrUnverifiedWebhook refuses a request Clerk didn't sign for this endpoint, or not lately.
var ErrUnverifiedWebhook = errors.New("not a webhook Clerk signed for this endpoint")

// maxWebhookBytes is the largest webhook body read.
const maxWebhookBytes = 1 << 20

// ClerkEvent is a webhook's event: its type, such as subscription.updated, and its object.
type ClerkEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// Verify reads r's body and returns its event when Clerk signed it for this endpoint within the
// last five minutes.
func (c *ClerkWebhook) Verify(r *http.Request) (ClerkEvent, error) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBytes+1))
	if err != nil {
		return ClerkEvent{}, fmt.Errorf("read the webhook: %w", err)
	}
	if len(payload) > maxWebhookBytes {
		return ClerkEvent{}, fmt.Errorf("%w: its body is over %d bytes", ErrUnverifiedWebhook, maxWebhookBytes)
	}
	if err := c.signer.Verify(payload, r.Header); err != nil {
		return ClerkEvent{}, fmt.Errorf("%w: %v", ErrUnverifiedWebhook, err)
	}
	var event ClerkEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return ClerkEvent{}, fmt.Errorf("decode Clerk's webhook: %w", err)
	}
	return event, nil
}

// PayerOrganization is the Clerk organization that pays in a billing event, or empty when a user
// pays or the event names no payer.
func (e ClerkEvent) PayerOrganization() string {
	var data struct {
		Payer *struct {
			OrganizationID string `json:"organization_id"`
		} `json:"payer"`
	}
	if json.Unmarshal(e.Data, &data) != nil || data.Payer == nil {
		return ""
	}
	return data.Payer.OrganizationID
}
