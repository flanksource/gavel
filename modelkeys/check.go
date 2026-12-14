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
	"strings"
	"time"
)

var (
	// ErrCheckFailed means gavel couldn't ask the provider, or the provider couldn't answer.
	ErrCheckFailed = errors.New("couldn't check the key")
	// ErrCheckUnsupported means gavel has no way to check a key of that kind.
	ErrCheckUnsupported = errors.New("gavel can't check this kind of key")
)

// anthropicAPI is where gavel checks Anthropic keys.
const anthropicAPI = "https://api.anthropic.com"

// checkTimeout bounds asking the provider.
const checkTimeout = 15 * time.Second

// CheckResult says whether the provider accepted a key, in words for an admin.
type CheckResult struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message"`
}

// Checker asks providers whether keys work. Its zero value asks Anthropic's API.
type Checker struct {
	Client  *http.Client
	BaseURL string
}

// Check validates value as a key of kind, as the store would, and asks the provider whether it
// accepts it, listing one model. Neither the key nor the provider's answer is repeated.
func (c Checker) Check(ctx context.Context, kind, value string) (CheckResult, error) {
	k, ok := KindNamed(kind)
	if !ok {
		return CheckResult{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidKey, kind)
	}
	value = strings.TrimSpace(value)
	if err := validate(k, value); err != nil {
		return CheckResult{}, err
	}
	if !k.Check {
		return CheckResult{}, fmt.Errorf("%w: it doesn't know how to ask Anthropic about %s %s; save it and start a run to try it", ErrCheckUnsupported, article(k.Label), k.Label)
	}
	base, client := c.BaseURL, c.Client
	if base == "" {
		base = anthropicAPI
	}
	if client == nil {
		client = &http.Client{Timeout: checkTimeout}
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/models?limit=1", nil)
	if err != nil {
		return CheckResult{}, fmt.Errorf("%w: %w", ErrCheckFailed, err)
	}
	req.Header.Set(k.Header, k.Prefix+value)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := client.Do(req)
	if err != nil {
		return CheckResult{}, fmt.Errorf("%w: Anthropic didn't answer: %w", ErrCheckFailed, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return CheckResult{Accepted: true, Message: "Anthropic accepted the key."}, nil
	case http.StatusBadRequest:
		var answer struct {
			Error struct{ Message string } `json:"error"`
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&answer) == nil &&
			strings.Contains(answer.Error.Message, "anthropic-workspace-id") {
			return CheckResult{Message: "Anthropic refused the key: it isn't scoped to a workspace, and gavel sends none. Create a key scoped to a single workspace."}, nil
		}
		return CheckResult{}, fmt.Errorf("%w: Anthropic answered HTTP %d; try again later", ErrCheckFailed, resp.StatusCode)
	case http.StatusUnauthorized:
		return CheckResult{Message: "Anthropic refused the key: it isn't a key Anthropic knows, or it was revoked."}, nil
	case http.StatusForbidden:
		return CheckResult{Message: "Anthropic refused the key: it may not list models (HTTP 403)."}, nil
	default:
		return CheckResult{}, fmt.Errorf("%w: Anthropic answered HTTP %d; try again later", ErrCheckFailed, resp.StatusCode)
	}
}
