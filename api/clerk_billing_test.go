// Tests reading an organization's Clerk Billing subscription from the Backend API, and verifying the
// webhooks Clerk signs, against the in-process Clerk.
package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/api/clerktest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	svix "github.com/svix/svix-webhooks/go"
)

func TestBillingSubscriptionReadsAnOrganizationsPlans(t *testing.T) {
	clerk := clerktest.New(t, "cli", clerktest.User{ID: "user_123"})
	start := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	clerk.Subscriptions = map[string]clerktest.Subscription{"org_acme": {Status: "active", Items: []clerktest.SubscriptionItem{
		{Status: "ended", Plan: "free", PeriodStart: start.AddDate(0, -2, 0)},
		{Status: "active", Plan: "hobby", PeriodStart: start, PeriodEnd: &end},
		{Status: "upcoming", Plan: "basic", PeriodStart: end, Seats: 3},
	}}}
	backend := ClerkOrganizations{SecretKey: clerktest.SecretKey, HTTPClient: clerk.BackendClient()}

	got, err := backend.BillingSubscription(context.Background(), "org_acme")
	require.NoError(t, err)
	assert.Equal(t, BillingSubscription{Status: "active", Items: []BillingSubscriptionItem{
		{Status: "ended", Plan: "free", PeriodStart: start.AddDate(0, -2, 0)},
		{Status: "active", Plan: "hobby", PeriodStart: start, PeriodEnd: &end},
		{Status: "upcoming", Plan: "basic", PeriodStart: end, Seats: 3},
	}}, got, "a plan priced per seat names the seats paid for")
	assert.True(t, slices.Contains(clerk.BackendRequests(), "GET /v1/organizations/org_acme/billing/subscription"))

	_, err = backend.BillingSubscription(context.Background(), "org_unknown")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read Clerk organization org_unknown's billing subscription: Clerk Backend API returned HTTP 404")
	_, err = backend.BillingSubscription(context.Background(), "org/../users")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Clerk organization ID")
}

// webhookSecret is a Clerk webhook signing secret: whsec_ and a base64 key.
const webhookSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw" // betterleaks:allow (made-up test value)

// signedWebhook is a request delivering payload as Clerk does, signed with secret at sent.
func signedWebhook(t *testing.T, secret string, sent time.Time, payload string) *http.Request {
	t.Helper()
	signer, err := svix.NewWebhook(secret)
	require.NoError(t, err)
	signature, err := signer.Sign("msg_1", sent, []byte(payload))
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, "/api/billing/clerk/webhook", bytes.NewBufferString(payload))
	r.Header.Set("svix-id", "msg_1")
	r.Header.Set("svix-timestamp", strconv.FormatInt(sent.Unix(), 10))
	r.Header.Set("svix-signature", signature)
	return r
}

func TestClerkWebhookVerifiesWhatClerkSigned(t *testing.T) {
	webhook, err := NewClerkWebhook(webhookSecret)
	require.NoError(t, err)
	payload := `{"type":"subscription.updated","object":"event","data":{"payer":{"organization_id":"org_acme"}}}`

	event, err := webhook.Verify(signedWebhook(t, webhookSecret, time.Now(), payload))
	require.NoError(t, err)
	assert.Equal(t, "subscription.updated", event.Type)
	assert.Equal(t, "org_acme", event.PayerOrganization())

	for name, request := range map[string]*http.Request{
		"signed with another secret": signedWebhook(t, "whsec_"+strings.Repeat("A", 32), time.Now(), payload),
		"sent an hour ago":           signedWebhook(t, webhookSecret, time.Now().Add(-time.Hour), payload),
		"unsigned":                   httptest.NewRequest(http.MethodPost, "/api/billing/clerk/webhook", bytes.NewBufferString(payload)),
	} {
		_, err := webhook.Verify(request)
		require.Error(t, err, name)
		assert.Contains(t, err.Error(), "not a webhook Clerk signed for this endpoint: ", name)
	}

	tampered := signedWebhook(t, webhookSecret, time.Now(), payload)
	tampered.Body = httpBody(strings.Replace(payload, "org_acme", "org_other", 1))
	_, err = webhook.Verify(tampered)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no matching signature found")
}

// httpBody is a request body holding s.
func httpBody(s string) io.ReadCloser { return io.NopCloser(strings.NewReader(s)) }

func TestClerkWebhookNeedsAClerkSigningSecret(t *testing.T) {
	for _, secret := range []string{"", "sk_test_abc", "whsec_not base64!"} {
		_, err := NewClerkWebhook(secret)
		require.Error(t, err, secret)
		assert.Contains(t, err.Error(), "the Clerk webhook signing secret must be whsec_ and a base64 key, as the Clerk dashboard shows it", secret)
		assert.NotContains(t, err.Error(), "not base64!", "errors must not echo secrets")
	}
}

func TestAWebhookWithoutAPayingOrganizationNamesNone(t *testing.T) {
	webhook, err := NewClerkWebhook(webhookSecret)
	require.NoError(t, err)
	event, err := webhook.Verify(signedWebhook(t, webhookSecret, time.Now(), `{"type":"subscriptionItem.updated","data":{"payer":{"user_id":"user_1"}}}`))
	require.NoError(t, err)
	assert.Empty(t, event.PayerOrganization(), "a user's subscription is no organization's")
}
