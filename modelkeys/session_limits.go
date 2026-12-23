// A key's session limits: the most one run on an organization's key may spend, how many turns it
// may take, how many tokens each of its model calls may write and how long one request to the
// provider may take, which lower a step's own caps.
package modelkeys

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/flanksource/captain/pkg/api"
	"github.com/google/uuid"
)

// ErrInvalidSessionLimits refuses session limits captain can't hold a run to.
var ErrInvalidSessionLimits = errors.New("invalid session limits")

// SessionLimits cap each run on a key: Cost its spend in USD, MaxTurns its agent's turns,
// MaxTokens the output tokens of each model call and RequestTimeout, a duration such as 2m, how
// long one request to the provider may take before the run gives it up and retries it (Codex runs
// don't apply it, and captain warns so). Zero leaves one to the step.
type SessionLimits struct {
	Cost           float64 `json:"cost,omitempty"`
	MaxTurns       int     `json:"maxTurns,omitempty"`
	MaxTokens      int     `json:"maxTokens,omitempty"`
	RequestTimeout string  `json:"requestTimeout,omitempty"`
}

// Scan reads org_model_keys.session_limits.
func (l *SessionLimits) Scan(value any) error {
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("read a key's session limits from %T", value)
	}
	read := SessionLimits{}
	if err := json.Unmarshal(data, &read); err != nil {
		return fmt.Errorf("read a key's session limits: %w", err)
	}
	*l = read
	return nil
}

// Value writes org_model_keys.session_limits.
func (l SessionLimits) Value() (driver.Value, error) {
	data, err := json.Marshal(l)
	return string(data), err
}

// Lower is step's caps lowered to l: each cap l sets replaces the step's when the step sets none
// or a higher one.
func (l SessionLimits) Lower(step api.Budget) api.Budget {
	if l.Cost > 0 && (step.Cost == 0 || l.Cost < step.Cost) {
		step.Cost = l.Cost
	}
	if l.MaxTurns > 0 && (step.MaxTurns == 0 || l.MaxTurns < step.MaxTurns) {
		step.MaxTurns = l.MaxTurns
	}
	if l.MaxTokens > 0 && (step.MaxTokens == 0 || l.MaxTokens < step.MaxTokens) {
		step.MaxTokens = l.MaxTokens
	}
	// SetSessionLimits refuses a request timeout that doesn't parse; a step's that doesn't gives way.
	if limit, _ := l.budget().ParseRequestTimeout(); limit > 0 {
		if own, err := step.ParseRequestTimeout(); err != nil || own == 0 || limit < own {
			step.RequestTimeout = l.RequestTimeout
		}
	}
	return step
}

// budget is l as the step budget captain validates.
func (l SessionLimits) budget() api.Budget {
	return api.Budget{Cost: l.Cost, MaxTurns: l.MaxTurns, MaxTokens: l.MaxTokens, RequestTimeout: l.RequestTimeout}
}

// SetSessionLimits sets the session limits of org's key id, returning the key; zero limits take
// them away.
func (s Store) SetSessionLimits(ctx context.Context, org, id uuid.UUID, limits SessionLimits) (Summary, error) {
	current, err := s.Key(ctx, org, id)
	if err != nil {
		return Summary{}, err
	}
	if err := limits.budget().Validate(); err != nil {
		return Summary{}, fmt.Errorf("set the session limits of organization %s's %s key %q: %w: %w", org, current.Provider, current.Name, ErrInvalidSessionLimits, err)
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE org_model_keys SET session_limits = ?::jsonb WHERE id = ?`, limits, id).Error; err != nil {
		return Summary{}, fmt.Errorf("set the session limits of organization %s's %s key %q: %w", org, current.Provider, current.Name, err)
	}
	return s.Key(ctx, org, id)
}
