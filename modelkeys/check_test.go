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

// provider answers Anthropic's /v1/models?limit=1 with status, recording each request's headers.
func provider(t *testing.T, status int) (modelkeys.Checker, *[]http.Header) {
	t.Helper()
	return answering(t, status, "/v1/models?limit=1")
}

// openAI answers OpenAI's /v1/models with status, recording each request's headers.
func openAI(t *testing.T, status int) (modelkeys.Checker, *[]http.Header) {
	t.Helper()
	return answering(t, status, "/v1/models")
}

// openRouter answers OpenRouter's /api/v1/key with status, recording each request's headers.
func openRouter(t *testing.T, status int) (modelkeys.Checker, *[]http.Header) {
	t.Helper()
	return answering(t, status, "/api/v1/key")
}

// answering answers a GET of target with status, recording each request's headers.
func answering(t *testing.T, status int, target string) (modelkeys.Checker, *[]http.Header) {
	t.Helper()
	var seen []http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Clone())
		if r.Method != http.MethodGet || r.URL.RequestURI() != target {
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

func TestCheckRejectsSubscriptionTokens(t *testing.T) {
	checker, seen := provider(t, http.StatusOK)
	_, err := checker.Check(t.Context(), "claude-code-oauth-token", oauthToken)
	require.ErrorIs(t, err, modelkeys.ErrInvalidKey)
	assert.Empty(t, *seen)
}

func TestCheckSendsAnOpenAIKeyAsTheGatewayWouldAndSaysOpenAIAcceptedIt(t *testing.T) {
	checker, seen := openAI(t, http.StatusOK)

	result, err := checker.Check(t.Context(), "openai-api-key", openAIAPIKey)
	require.NoError(t, err)
	assert.Equal(t, modelkeys.CheckResult{Accepted: true, Message: "OpenAI accepted the key."}, result)
	require.Len(t, *seen, 1)
	assert.Equal(t, "Bearer "+openAIAPIKey, (*seen)[0].Get("Authorization"))
	assert.Empty(t, (*seen)[0].Get("anthropic-version"))
}

func TestCheckSaysOpenAIRefusedAKeyWithoutRepeatingItsAnswer(t *testing.T) {
	for status, want := range map[int]string{
		http.StatusUnauthorized: "OpenAI refused the key: it isn't a key OpenAI knows, or it was revoked.",
		http.StatusForbidden:    "OpenAI refused the key: it may not list models (HTTP 403).",
	} {
		checker, _ := openAI(t, status)
		result, err := checker.Check(t.Context(), "openai-api-key", openAIAPIKey)
		require.NoError(t, err)
		assert.Equal(t, modelkeys.CheckResult{Accepted: false, Message: want}, result)
		assert.NotContains(t, result.Message, "secret detail")
	}

	checker, _ := openAI(t, http.StatusTooManyRequests)
	_, err := checker.Check(t.Context(), "openai-api-key", openAIAPIKey)
	require.ErrorIs(t, err, modelkeys.ErrCheckFailed)
	assert.Equal(t, "couldn't check the key: OpenAI answered HTTP 429; try again later", err.Error())
}

func TestCheckSendsAnOpenRouterKeyAsTheGatewayWouldAndSaysOpenRouterAcceptedIt(t *testing.T) {
	checker, seen := openRouter(t, http.StatusOK)

	result, err := checker.Check(t.Context(), "openrouter-api-key", openRouterAPIKey)
	require.NoError(t, err)
	assert.Equal(t, modelkeys.CheckResult{Accepted: true, Message: "OpenRouter accepted the key."}, result)
	require.Len(t, *seen, 1)
	assert.Equal(t, "Bearer "+openRouterAPIKey, (*seen)[0].Get("Authorization"))
	assert.Empty(t, (*seen)[0].Get("anthropic-version"))
}

func TestCheckSaysOpenRouterRefusedAKeyWithoutRepeatingItsAnswer(t *testing.T) {
	for status, want := range map[int]string{
		http.StatusUnauthorized: "OpenRouter refused the key: it isn't a key OpenRouter knows, or it was revoked.",
		http.StatusForbidden:    "OpenRouter refused the key (HTTP 403).",
	} {
		checker, _ := openRouter(t, status)
		result, err := checker.Check(t.Context(), "openrouter-api-key", openRouterAPIKey)
		require.NoError(t, err)
		assert.Equal(t, modelkeys.CheckResult{Accepted: false, Message: want}, result)
		assert.NotContains(t, result.Message, "secret detail")
	}
}
