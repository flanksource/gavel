// Tests /api/billing/clerk/webhook: each subscription event Clerk signs makes gavel read the paying
// organization's subscription again and keep the plan it is on now.
package ui

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/api/clerktest"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/internal/logtest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	svix "github.com/svix/svix-webhooks/go"
)

// clerkWebhookSecret is the signing secret Clerk shows for the webhook endpoint.
const clerkWebhookSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw" // betterleaks:allow (made-up test value)

// billingHook is a billing webhook endpoint over a migrated database with one organization, and the
// Clerk it reads subscriptions from.
type billingHook struct {
	url   string
	clerk *clerktest.Server
	store billing.Store
	org   uuid.UUID
}

func serveBillingHook(t *testing.T) billingHook {
	t.Helper()
	db, _, org := openOrgDB(t)
	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	verifier, err := api.NewClerkWebhook(clerkWebhookSecret)
	require.NoError(t, err)
	hook := &BillingWebhook{
		Webhook: verifier, Clerk: api.ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()},
		Store: billing.Store{DB: db}, Issuer: "https://clerk.example",
	}
	server := httptest.NewServer(hook)
	t.Cleanup(server.Close)
	return billingHook{url: server.URL, clerk: clerk, store: billing.Store{DB: db}, org: org}
}

// deliver sends Clerk's event of kind, whose payer is the Clerk organization payer, signed with
// secret, and returns the response's status and body.
func (h billingHook) deliver(t *testing.T, secret, kind, payer string) (int, string) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"type": kind, "object": "event", "data": map[string]any{
		"object": "commerce_subscription", "status": "active", "payer": map[string]any{"organization_id": payer},
	}})
	require.NoError(t, err)
	signer, err := svix.NewWebhook(secret)
	require.NoError(t, err)
	id, sent := "msg_"+uuid.NewString(), time.Now()
	signature, err := signer.Sign(id, sent, payload)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, h.url, bytes.NewReader(payload))
	require.NoError(t, err)
	req.Header.Set("svix-id", id)
	req.Header.Set("svix-timestamp", strconv.FormatInt(sent.Unix(), 10))
	req.Header.Set("svix-signature", signature)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(body)
}

func TestBillingWebhookKeepsThePlanTheOrganizationIsOnNow(t *testing.T) {
	h := serveBillingHook(t)
	start := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)
	end := start.AddDate(0, 1, 0)
	h.clerk.Subscriptions = map[string]clerktest.Subscription{h.org.String(): {Status: "active", Items: []clerktest.SubscriptionItem{
		{Status: "ended", Plan: "free", PeriodStart: start.AddDate(0, -1, 0)},
		{Status: "active", Plan: "hobby", PeriodStart: start, PeriodEnd: &end},
	}}}

	status, body := h.deliver(t, clerkWebhookSecret, "subscription.updated", h.org.String())
	require.Equal(t, http.StatusNoContent, status, body)
	got, found, err := h.store.Get(t.Context(), h.org)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, "hobby", got.Plan)
	assert.Equal(t, "active", got.Status)
	assert.True(t, start.Equal(got.PeriodStart))
	require.NotNil(t, got.PeriodEnd)
	assert.True(t, end.Equal(*got.PeriodEnd))

	// A failed renewal: whatever the event, gavel reads where the subscription is now.
	h.clerk.Subscriptions[h.org.String()] = clerktest.Subscription{Status: "past_due", Items: []clerktest.SubscriptionItem{
		{Status: "past_due", Plan: "hobby", PeriodStart: start, PeriodEnd: &end},
	}}
	status, body = h.deliver(t, clerkWebhookSecret, "subscriptionItem.pastDue", h.org.String())
	require.Equal(t, http.StatusNoContent, status, body)
	got, _, err = h.store.Get(t.Context(), h.org)
	require.NoError(t, err)
	assert.True(t, got.PastDue())

	// Every item ended: the organization is back on the default plan.
	h.clerk.Subscriptions[h.org.String()] = clerktest.Subscription{Status: "ended", Items: []clerktest.SubscriptionItem{
		{Status: "ended", Plan: "hobby", PeriodStart: start.AddDate(0, -1, 0), PeriodEnd: &start},
	}}
	status, body = h.deliver(t, clerkWebhookSecret, "subscription.updated", h.org.String())
	require.Equal(t, http.StatusNoContent, status, body)
	_, found, err = h.store.Get(t.Context(), h.org)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestBillingWebhookRefusesWhatClerkDidNotSign(t *testing.T) {
	h := serveBillingHook(t)
	h.clerk.Subscriptions = map[string]clerktest.Subscription{h.org.String(): {Status: "active", Items: []clerktest.SubscriptionItem{
		{Status: "active", Plan: "team", PeriodStart: time.Now().Add(-time.Hour)},
	}}}

	status, body := h.deliver(t, "whsec_"+"QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE=", "subscription.updated", h.org.String())
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Contains(t, body, "not a webhook Clerk signed for this endpoint")
	_, found, err := h.store.Get(t.Context(), h.org)
	require.NoError(t, err)
	assert.False(t, found, "an unsigned event changes no plan")
	assert.Empty(t, h.clerk.BackendRequests(), "nor does it make gavel call Clerk")
}

func TestBillingWebhookLeavesWhatIsNoOrganizationsSubscription(t *testing.T) {
	h := serveBillingHook(t)
	logged := logtest.Capture(t)

	for _, event := range []struct{ kind, payer, why string }{
		{"paymentAttempt.updated", h.org.String(), "a payment attempt changes no plan; its subscription's own event follows"},
		{"subscription.updated", "", "a user's subscription is no organization's"},
		{"subscription.updated", "org_never_signed_in", "an organization no one has signed in to gavel from has nothing to bill"},
	} {
		status, body := h.deliver(t, clerkWebhookSecret, event.kind, event.payer)
		assert.Equal(t, http.StatusNoContent, status, body, event.why)
	}
	assert.Empty(t, h.clerk.BackendRequests())
	assert.Contains(t, logged.String(), "billing: Clerk organization org_never_signed_in's subscription.updated: no one has signed in to gavel from it, so it has nothing to bill")
}

func TestBillingWebhookAsksClerkToRetryWhenItCantReadTheSubscription(t *testing.T) {
	h := serveBillingHook(t)

	status, body := h.deliver(t, clerkWebhookSecret, "subscription.created", h.org.String())
	assert.Equal(t, http.StatusBadGateway, status)
	assert.Contains(t, body, "read Clerk organization "+h.org.String()+"'s billing subscription: Clerk Backend API returned HTTP 404")
	assert.True(t, slices.Contains(h.clerk.BackendRequests(), "GET /v1/organizations/"+h.org.String()+"/billing/subscription"))
}

func TestBillingWebhookTakesOnlyPOST(t *testing.T) {
	h := serveBillingHook(t)
	resp, err := http.Get(h.url)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	assert.Contains(t, string(body), "webhooks arrive with POST, as Clerk delivers them")
}
