// Tests checking a key with its provider before it is saved: the request carries the key as the
// gateway would, the answer says whether the provider accepted it, and never repeats the key or the
// provider's body.
package modelkeys_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flanksource/gavel/modelkeys"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// provider answers /v1/models with status, recording each request's headers.
func provider(t *testing.T, status int) (modelkeys.Checker, *[]http.Header) {
	t.Helper()
	var seen []http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Clone())
		if r.URL.Path != "/v1/models" || r.URL.Query().Get("limit") != "1" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"secret detail"}}`))
	}))
	t.Cleanup(server.Close)
	return modelkeys.Checker{Client: server.Client(), BaseURL: server.URL}, &seen
}

func TestCheckSendsAnAPIKeyAsTheGatewayWouldAndSaysAnthropicAcceptedIt(t *testing.T) {
	checker, seen := provider(t, http.StatusOK)

	result, err := checker.Check(t.Context(), "anthropic-api-key", "  "+apiKey+"\n")
	require.NoError(t, err)
	assert.Equal(t, modelkeys.CheckResult{Accepted: true, Message: "Anthropic accepted the key."}, result)
	require.Len(t, *seen, 1)
	assert.Equal(t, apiKey, (*seen)[0].Get("x-api-key"))
	assert.Equal(t, "2023-06-01", (*seen)[0].Get("anthropic-version"))
}

func TestCheckSaysAnthropicRefusedAKeyWithoutRepeatingItsAnswer(t *testing.T) {
	for status, want := range map[int]string{
		http.StatusUnauthorized: "Anthropic refused the key: it isn't a key Anthropic knows, or it was revoked.",
		http.StatusForbidden:    "Anthropic refused the key: it may not list models (HTTP 403).",
	} {
		checker, _ := provider(t, status)
		result, err := checker.Check(t.Context(), "anthropic-api-key", apiKey)
		require.NoError(t, err)
		assert.Equal(t, modelkeys.CheckResult{Accepted: false, Message: want}, result)
		assert.NotContains(t, result.Message, "secret detail")
	}
}

func TestCheckSaysWhyItCouldNotAsk(t *testing.T) {
	checker, _ := provider(t, http.StatusServiceUnavailable)
	_, err := checker.Check(t.Context(), "anthropic-api-key", apiKey)
	require.ErrorIs(t, err, modelkeys.ErrCheckFailed)
	assert.Equal(t, "couldn't check the key: Anthropic answered HTTP 503; try again later", err.Error())

	unreachable := modelkeys.Checker{Client: http.DefaultClient, BaseURL: "http://127.0.0.1:1"}
	_, err = unreachable.Check(t.Context(), "anthropic-api-key", apiKey)
	require.ErrorIs(t, err, modelkeys.ErrCheckFailed)
	assert.NotContains(t, err.Error(), apiKey)
}

func TestCheckRefusesAKeyTheStoreWouldRefuseWithoutAskingAnthropic(t *testing.T) {
	checker, seen := provider(t, http.StatusOK)
	_, err := checker.Check(t.Context(), "anthropic-api-key", oauthToken)
	require.ErrorIs(t, err, modelkeys.ErrInvalidKey)
	assert.Empty(t, *seen)
}

func TestCheckCantCheckAnOAuthTokenYet(t *testing.T) {
	checker, seen := provider(t, http.StatusOK)
	_, err := checker.Check(t.Context(), "claude-code-oauth-token", oauthToken)
	require.ErrorIs(t, err, modelkeys.ErrCheckUnsupported)
	assert.Equal(t, "gavel can't check this kind of key: it doesn't know how to ask Anthropic about a Claude Code OAuth token; save it and start a run to try it", err.Error())
	assert.Empty(t, *seen)
}
