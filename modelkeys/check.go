// Checks a model key with its provider before it is saved: gavel sends it as the egress gateway
// would, on a request that makes no model call, and says whether the provider accepted it.
package modelkeys

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

var (
	// ErrCheckFailed means gavel couldn't ask the provider, or the provider couldn't answer.
	ErrCheckFailed = errors.New("couldn't check the key")
)

// providerCheck is how gavel asks a provider whether a key works: a GET of path on the kind's
// host, which makes no model call, with headers beside the key. forbidden says why the provider
// may answer 403 to a key it knows.
type providerCheck struct {
	path      string
	headers   map[string]string
	forbidden string
}

// providerChecks are the providers gavel can ask, by provider.
var providerChecks = map[string]providerCheck{
	"anthropic": {path: "/v1/models?limit=1", headers: map[string]string{"anthropic-version": "2023-06-01"}, forbidden: "it may not list models"},
	"openai":    {path: "/v1/models", forbidden: "it may not list models"},
	// OpenRouter's model list is public. Its current-key endpoint requires authentication.
	"openrouter": {path: "/api/v1/key"},
	"google":     {path: "/v1beta/models?pageSize=1", forbidden: "its project may not call the Gemini API, or the key is restricted from it"},
	"deepseek":   {path: "/models"},
	"jev":        {path: "/v1/models"},
}

// checkTimeout bounds asking the provider.
const checkTimeout = 15 * time.Second

// CheckResult says whether the provider accepted a key, in words for an admin.
type CheckResult struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message"`
}

// Checker asks providers whether keys work. Its zero value asks each kind's host; BaseURL, when
// set, stands in for every provider's.
type Checker struct {
	Client  *http.Client
	BaseURL string
}

// Check validates value as a key of kind, as the store would, and asks the provider whether it
// accepts it. Neither the key nor the provider's answer is repeated.
func (c Checker) Check(ctx context.Context, kind, value string) (CheckResult, error) {
	k, ok := KindNamed(kind)
	if !ok {
		return CheckResult{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidKey, kind)
	}
	value = strings.TrimSpace(value)
	if err := validate(k, value); err != nil {
		return CheckResult{}, err
	}
	check, ok := providerChecks[k.Provider]
	if !ok {
		return CheckResult{}, fmt.Errorf("gavel doesn't know how to ask %s whether %s %s works", k.ProviderLabel, article(k.Label), k.Label)
	}
	base, client := c.BaseURL, c.Client
	if base == "" {
		base = "https://" + k.Host
	}
	if client == nil {
		client = &http.Client{Timeout: checkTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+check.path, nil)
	if err != nil {
		return CheckResult{}, fmt.Errorf("%w: %w", ErrCheckFailed, err)
	}
	req.Header.Set(k.Header, k.Prefix+value)
	for name, header := range check.headers {
		req.Header.Set(name, header)
	}
	provider := k.ProviderLabel
	resp, err := client.Do(req)
	if err != nil {
		return CheckResult{}, fmt.Errorf("%w: %s didn't answer: %w", ErrCheckFailed, provider, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return CheckResult{Accepted: true, Message: provider + " accepted the key."}, nil
	case http.StatusBadRequest:
		var answer struct {
			Error struct {
				Message string
				Details []struct{ Reason string }
			} `json:"error"`
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&answer) != nil {
			break
		}
		if k.Provider == "anthropic" && strings.Contains(answer.Error.Message, "anthropic-workspace-id") {
			return CheckResult{Message: "Anthropic refused the key: it isn't scoped to a workspace, and gavel sends none. Create a key scoped to a single workspace."}, nil
		}
		// Google answers a key it doesn't know with HTTP 400, its reason in the error's details.
		if k.Provider == "google" && slices.ContainsFunc(answer.Error.Details, func(d struct{ Reason string }) bool { return d.Reason == "API_KEY_INVALID" }) {
			return CheckResult{Message: unknownKey(provider)}, nil
		}
	case http.StatusUnauthorized:
		return CheckResult{Message: unknownKey(provider)}, nil
	case http.StatusForbidden:
		if check.forbidden == "" {
			return CheckResult{Message: provider + " refused the key (HTTP 403)."}, nil
		}
		return CheckResult{Message: fmt.Sprintf("%s refused the key: %s (HTTP 403).", provider, check.forbidden)}, nil
	}
	return CheckResult{}, fmt.Errorf("%w: %s answered HTTP %d; try again later", ErrCheckFailed, provider, resp.StatusCode)
}

// unknownKey says provider refused a key it doesn't know.
func unknownKey(provider string) string {
	return fmt.Sprintf("%[1]s refused the key: it isn't a key %[1]s knows, or it was revoked.", provider)
}
