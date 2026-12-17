// A key's budget: what the calls of the runs that started with an organization's key may spend in a
// window, in counted tokens or USD, and how much of it they used.
package modelkeys

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	captainbudgets "github.com/flanksource/captain/pkg/budgets"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
)

// Budget caps what the calls on a key spend in Window, datemath relative to now where it starts,
// such as now/M for this month: their counted tokens (budget.Tokens) or their cost (budget.USD).
type Budget struct {
	Resource budget.Resource `json:"resource"`
	Amount   float64         `json:"amount"`
	Window   string          `json:"window"`
}

// Scan reads org_model_keys.budget.
func (b *Budget) Scan(value any) error {
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("read a key's budget from %T", value)
	}
	read := Budget{}
	if err := json.Unmarshal(data, &read); err != nil {
		return fmt.Errorf("read a key's budget: %w", err)
	}
	*b = read
	return nil
}

// Value writes org_model_keys.budget: {} for no budget.
func (b Budget) Value() (driver.Value, error) {
	if b == (Budget{}) {
		return "{}", nil
	}
	data, err := json.Marshal(b)
	return string(data), err
}

// validate refuses what can't be a key's budget, wrapping budget.ErrInvalid: an organization's
// cumulative token or model cost budget, without a model.
func (b Budget) validate() error {
	if b.Resource != budget.Tokens && b.Resource != budget.USD {
		return fmt.Errorf("%w: a model key's budget counts %s or %s, got %s", budget.ErrInvalid, budget.Tokens, budget.USD, b.Resource)
	}
	return budget.Budget{Resource: b.Resource, Kind: budget.Cumulative, Amount: b.Amount, Window: b.Window}.Validate()
}

// BudgetUse is how much of a key's budget the calls on it used in its window, from Since on, in
// the budget's unit.
type BudgetUse struct {
	Used  float64   `json:"used"`
	Since time.Time `json:"since"`
}

// Reached reports whether b is used up.
func (u BudgetUse) Reached(b Budget) bool { return u.Used >= b.Amount }

// SetBudget sets the budget of org's key id, or takes it away when b is nil, returning the key.
func (s Store) SetBudget(ctx context.Context, org, id uuid.UUID, b *Budget) (Summary, error) {
	current, err := s.get(ctx, org, id)
	if err != nil {
		return Summary{}, err
	}
	set := Budget{}
	if b != nil {
		set = *b
		set.Window = strings.TrimSpace(set.Window)
		if err := set.validate(); err != nil {
			return Summary{}, fmt.Errorf("set the budget of organization %s's %s key %q: %w", org, current.Provider, current.Name, err)
		}
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE org_model_keys SET budget = ?::jsonb WHERE id = ?`, set, id).Error; err != nil {
		return Summary{}, fmt.Errorf("set the budget of organization %s's %s key %q: %w", org, current.Provider, current.Name, err)
	}
	return s.get(ctx, org, id)
}

// BudgetUse is how much of key's budget the calls on it used in its window as of now; nil when it
// has none.
func (s Store) BudgetUse(ctx context.Context, key Summary) (*BudgetUse, error) {
	if key.Budget == (Budget{}) {
		return nil, nil
	}
	since, err := captainbudgets.WindowStart(key.Budget.Window, time.Now())
	if err != nil {
		return nil, fmt.Errorf("read the window of the budget of %s key %q: %w", key.Provider, key.Name, err)
	}
	spent, err := platform.Store{DB: s.DB}.KeyUsage(ctx, key.ID, since)
	if err != nil {
		return nil, err
	}
	use := BudgetUse{Used: spent.CostUSD, Since: since}
	if key.Budget.Resource == budget.Tokens {
		use.Used = float64(spent.Counted)
	}
	return &use, nil
}
