// A key's session limits: the most one run on an organization's key may spend, how many turns it
// may take and how many tokens each of its model calls may write, which lower a step's own caps.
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

// SessionLimits cap each run on a key: Cost its spend in USD, MaxTurns its agent's turns and
// MaxTokens the output tokens of each model call. Zero leaves one to the step.
type SessionLimits struct {
	Cost      float64 `json:"cost,omitempty"`
	MaxTurns  int     `json:"maxTurns,omitempty"`
	MaxTokens int     `json:"maxTokens,omitempty"`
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
	return step
}

// SetSessionLimits sets the session limits of org's key id, returning the key; zero limits take
// them away.
func (s Store) SetSessionLimits(ctx context.Context, org, id uuid.UUID, limits SessionLimits) (Summary, error) {
	current, err := s.get(ctx, org, id)
	if err != nil {
		return Summary{}, err
	}
	if err := (api.Budget{Cost: limits.Cost, MaxTurns: limits.MaxTurns, MaxTokens: limits.MaxTokens}).Validate(); err != nil {
		return Summary{}, fmt.Errorf("set the session limits of organization %s's %s key %q: %w: %w", org, current.Provider, current.Name, ErrInvalidSessionLimits, err)
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE org_model_keys SET session_limits = ?::jsonb WHERE id = ?`, limits, id).Error; err != nil {
		return Summary{}, fmt.Errorf("set the session limits of organization %s's %s key %q: %w", org, current.Provider, current.Name, err)
	}
	return s.get(ctx, org, id)
}
