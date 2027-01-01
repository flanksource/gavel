// Holds an organization's agent runs to the budgets of its LLM tokens: a used-up token refuses the
// runs that would use it and stops the running runs that started with it.
package sandbox

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/google/uuid"
)

// tokenUsedUp says how much of its budget key, an organization's token, used, and since when.
func tokenUsedUp(key modelkeys.Summary, use modelkeys.BudgetUse) string {
	b := budget.Budget{Resource: key.Budget.Resource, Kind: budget.Cumulative, Amount: key.Budget.Amount}
	return fmt.Sprintf("this organization's %s LLM token %q has used %s of its %s budget since %s",
		modelkeys.ProviderLabel(key.Provider), key.Name, amount(b, use.Used), budgetOf(b), use.Since.UTC().Format(time.RFC3339))
}

// UsedUpTokens refuses keys when the budget of one of them is used up, saying how far; nil when
// none is. A member's own key has no budget.
func UsedUpTokens(ctx context.Context, store modelkeys.Store, keys []modelkeys.Summary) error {
	var refusals []string
	for _, key := range keys {
		use, err := store.BudgetUse(ctx, key)
		if err != nil {
			return err
		}
		if use != nil && use.Reached(key.Budget) {
			refusals = append(refusals, tokenUsedUp(key, *use))
		}
	}
	if len(refusals) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s; an organization admin can raise it under LLM tokens in the organization's Connections settings",
		ErrBudgetUsedUp, strings.Join(refusals, "; "))
}

func (d *Dispatcher) resumeKeys(ctx context.Context, run RunRecord) ([]modelkeys.Summary, error) {
	var pins []struct {
		Provider  string
		Personal  bool
		UserKeyID *uuid.UUID
	}
	if err := d.DB.WithContext(ctx).Raw("SELECT provider, personal, user_key_id FROM sandbox_run_model_keys WHERE run_id = ?", run.ID).Scan(&pins).Error; err != nil {
		return nil, fmt.Errorf("read pinned model keys: %w", err)
	}
	var keys []modelkeys.Summary
	for _, pin := range pins {
		if pin.Personal {
			if run.User == nil || pin.UserKeyID == nil {
				return nil, fmt.Errorf("%w: personal %s key was removed", ErrNoModelKey, pin.Provider)
			}
			key, err := d.Keys.PersonalInUse(ctx, *run.User, pin.Provider)
			if err != nil {
				return nil, err
			}
			if key == nil || key.ID != *pin.UserKeyID {
				return nil, fmt.Errorf("%w: personal %s key was removed", ErrNoModelKey, pin.Provider)
			}
			keys = append(keys, *key)
			continue
		}
		key, ok, err := d.Keys.RunOrgKey(ctx, run.Org, run.ID, pin.Provider)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%w: no remaining %s key", ErrNoModelKey, pin.Provider)
		}
		keys = append(keys, key)
	}
	return keys, UsedUpTokens(ctx, d.Keys, keys)
}

// usedUpTokens says, by key, which of org's tokens its running runs started with have used up
// their budgets, and how far.
func (d *Dispatcher) usedUpTokens(ctx context.Context, org uuid.UUID) (map[uuid.UUID]string, error) {
	d.activeMu.Lock()
	onKeys := false
	for _, run := range d.active {
		onKeys = onKeys || run.org == org && len(run.keys) > 0
	}
	d.activeMu.Unlock()
	if !onKeys || d.CredentialURI == nil {
		return nil, nil
	}
	keys, err := d.Keys.List(ctx, org)
	if err != nil {
		return nil, fmt.Errorf("enforce the budgets of organization %s's LLM tokens: %w", org, err)
	}
	usedUp := map[uuid.UUID]string{}
	for _, key := range keys {
		if key.BudgetUse != nil && key.BudgetUse.Reached(key.Budget) {
			usedUp[key.ID] = tokenUsedUp(key, *key.BudgetUse)
		}
	}
	return usedUp, nil
}
