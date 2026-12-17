// Package budget keeps an organization's budgets for its substrate runs, which its admins set, and
// says how much of each its runs and model calls have used.
package budget

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	captainbudgets "github.com/flanksource/captain/pkg/budgets"
	"github.com/flanksource/commons/collections"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Resource is what a budget caps.
type Resource string

const (
	// CPU is counted in core-hours, or cores at once.
	CPU Resource = "cpu"
	// Memory is counted in GiB-hours, or GiB at once.
	Memory Resource = "memory"
	// Tokens are the model calls' counted tokens: input, cache writes, output and reasoning.
	Tokens Resource = "tokens"
	// USD is the model calls' cost.
	USD Resource = "usd"
	// Storage is the disk the sticky sandboxes hold, in GiB at once, as each was last measured.
	Storage Resource = "storage"
	// Minutes are compute minutes, how long the organization's runs ran; only a plan sets them.
	Minutes Resource = "minutes"
	// StickySandboxes are how many sticky sandboxes the organization keeps; only a plan sets them.
	StickySandboxes Resource = "stickySandboxes"
)

// Kind is how a budget caps its resource.
type Kind string

const (
	// Cumulative caps what the organization uses in a window.
	Cumulative Kind = "cumulative"
	// Concurrent caps what the organization's runs hold at once.
	Concurrent Kind = "concurrent"
)

var (
	resources = []Resource{CPU, Memory, Tokens, USD, Storage}
	kinds     = []Kind{Cumulative, Concurrent}
)

// Budget is one of an organization's budgets: at most one per resource, kind and model.
type Budget struct {
	Resource Resource `json:"resource"`
	Kind     Kind     `json:"kind"`
	// Model, on a token or model cost budget, is the pattern of the models whose calls it counts,
	// matched as collections.MatchItems does, whatever their case: claude* every Claude model,
	// claude-opus-* every Opus, and one without * that model alone. Empty counts every model.
	Model string `json:"model,omitempty"`
	// Amount is in core-hours, GiB-hours, tokens or USD for a cumulative budget, and cores or GiB
	// (of memory or storage) for a concurrent one.
	Amount float64 `json:"amount"`
	// Window is datemath relative to now where a cumulative budget's window starts, such as now/M
	// for this month; empty for a concurrent budget.
	Window    string     `json:"window,omitempty"`
	UpdatedBy *uuid.UUID `json:"updatedBy,omitempty"`
	UpdatedAt time.Time  `json:"updatedAt,omitzero"`
}

var (
	// ErrInvalid refuses what can't be a budget.
	ErrInvalid = errors.New("invalid budget")
	// ErrNotFound reports a budget an organization doesn't have.
	ErrNotFound = errors.New("budget not found")
)

// Validate refuses what can't be a budget, wrapping ErrInvalid.
func (b Budget) Validate() error {
	invalid := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
	}
	switch {
	case !slices.Contains(resources, b.Resource):
		return invalid("resource %q is not one of %s", b.Resource, joined(resources))
	case !slices.Contains(kinds, b.Kind):
		return invalid("kind %q is not one of %s", b.Kind, joined(kinds))
	case !(b.Amount > 0):
		return invalid("amount must be more than 0, got %v", b.Amount)
	case b.Kind == Concurrent && b.Resource != CPU && b.Resource != Memory && b.Resource != Storage:
		return invalid("only cpu, memory and storage have concurrent budgets: %s are spent, not held", b.Resource)
	case b.Kind == Cumulative && b.Resource == Storage:
		return invalid("storage has only a concurrent budget: the GiB the sticky sandboxes hold at once")
	case b.Model != "" && b.Resource != Tokens && b.Resource != USD:
		return invalid("only token and model cost budgets can be per model: model calls don't spend %s", b.Resource)
	case b.Kind == Concurrent && b.Window != "":
		return invalid("a concurrent budget caps what runs hold at once and takes no window, got %q", b.Window)
	case b.Kind == Cumulative && b.Window == "":
		return invalid("a cumulative budget needs a window, such as now/M for this month")
	case b.Kind == Cumulative:
		reach, err := windowReach(b.Window)
		if err != nil {
			return invalid("%v", err)
		}
		if reach > MaxWindow {
			return invalid("budget window %q reaches back up to %d days: a budget counts at most the last %d days, such as now/M or now-30d",
				b.Window, int(math.Ceil(reach.Hours()/24)), int(MaxWindow.Hours()/24))
		}
	}
	return nil
}

// MaxWindow is the furthest back a cumulative budget's window can start. The usage rollups keep
// what they need to stay exact for that long, so a longer window would count figures frozen in
// the past.
const MaxWindow = 31 * 24 * time.Hour

// windowReach is the furthest back window starts on any day: evaluated at the last second of every
// day of a leap year, which covers each weekday, month end and year end it can round to.
func windowReach(window string) (time.Duration, error) {
	var reach time.Duration
	for day := time.Date(2024, 1, 1, 23, 59, 59, 0, time.UTC); day.Year() == 2024; day = day.AddDate(0, 0, 1) {
		start, err := captainbudgets.WindowStart(window, day)
		if err != nil {
			return 0, err
		}
		reach = max(reach, day.Sub(start))
	}
	return reach, nil
}

// name names b by its kind, resource and model, as "cumulative tokens budget for claude-opus-*".
func (b Budget) name() string {
	name := fmt.Sprintf("%s %s budget", b.Kind, b.Resource)
	if b.Model != "" {
		name += " for " + b.Model
	}
	return name
}

// Matches reports whether b counts the calls to model: every model's, or those its pattern matches.
func (b Budget) Matches(model string) bool {
	return b.Model == "" || collections.MatchItems(model, b.Model)
}

func joined[T ~string](values []T) string {
	names := make([]string, len(values))
	for i, value := range values {
		names[i] = string(value)
	}
	return strings.Join(names, ", ")
}

// Store keeps the organizations' budgets.
type Store struct {
	DB *gorm.DB
	// Plans, when set, add the budgets of each organization's billing plan to those its admins set.
	Plans Plans
}

// Set sets org's budget for b's resource, kind and model, replacing the one it had, as set by
// user, and returns it as stored.
func (s Store) Set(ctx context.Context, org uuid.UUID, user *uuid.UUID, b Budget) (Budget, error) {
	b.Window, b.Model = strings.TrimSpace(b.Window), strings.TrimSpace(b.Model)
	if err := b.Validate(); err != nil {
		return Budget{}, fmt.Errorf("set organization %s's %s: %w", org, b.name(), err)
	}
	var stored Budget
	if err := s.DB.WithContext(ctx).Raw(`INSERT INTO org_budgets (org_id, resource, kind, model, amount, "window", updated_by, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, now())
		ON CONFLICT (org_id, resource, kind, model) DO UPDATE SET amount = EXCLUDED.amount, "window" = EXCLUDED."window",
			updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at
		RETURNING resource, kind, model, amount, "window", updated_by, updated_at`,
		org, b.Resource, b.Kind, b.Model, b.Amount, b.Window, user).Scan(&stored).Error; err != nil {
		return Budget{}, fmt.Errorf("set organization %s's %s: %w", org, b.name(), err)
	}
	return stored, nil
}

// List is org's budgets by resource, kind and model, the organization-wide one first.
func (s Store) List(ctx context.Context, org uuid.UUID) ([]Budget, error) {
	budgets := []Budget{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT resource, kind, model, amount, "window", updated_by, updated_at FROM org_budgets
		WHERE org_id = ? ORDER BY resource, kind, model`, org).Scan(&budgets).Error; err != nil {
		return nil, fmt.Errorf("list organization %s's budgets: %w", org, err)
	}
	return budgets, nil
}

// Remove removes org's budget for resource, kind and model; an empty model is the
// organization-wide one.
func (s Store) Remove(ctx context.Context, org uuid.UUID, resource Resource, kind Kind, model string) error {
	b := Budget{Resource: resource, Kind: kind, Model: strings.TrimSpace(model)}
	result := s.DB.WithContext(ctx).Exec(`DELETE FROM org_budgets WHERE org_id = ? AND resource = ? AND kind = ? AND model = ?`, org, b.Resource, b.Kind, b.Model)
	if result.Error != nil {
		return fmt.Errorf("remove organization %s's %s: %w", org, b.name(), result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("%w: organization %s has no %s", ErrNotFound, org, b.name())
	}
	return nil
}

// Status is a budget and how much of it is used: in its window, from Since until now, for a
// cumulative budget, and held by running runs now for a concurrent one. Used is in the amount's
// unit. A plan's cumulative budget whose use never resets has no Since.
type Status struct {
	Budget
	Used  float64    `json:"used"`
	Since *time.Time `json:"since,omitempty"`
	// Plan is the billing plan that sets the budget, which the organization's admins can't change;
	// nil on a budget they set.
	Plan *Plan `json:"plan,omitempty"`
}

// Plan is the billing plan behind a budget.
type Plan struct {
	Name string `json:"name"`
	// Resets is when its period ends and the use of its cumulative budgets starts again; nil when
	// it never does.
	Resets *time.Time `json:"resets,omitempty"`
	// PastDue reports a renewal the plan's payment failed, which refuses every new run.
	PastDue bool `json:"pastDue,omitempty"`
}

// Plans are the budgets organizations' billing plans hold them to.
type Plans interface {
	// Budgets are org's plan's budgets with how much of each is used. runLifetime is the longest a
	// run can last.
	Budgets(ctx context.Context, org uuid.UUID, runLifetime time.Duration) ([]Status, error)
}

// Reached reports whether the budget is used up.
func (s Status) Reached() bool { return s.Used >= s.Amount }

// Status is each of org's budgets with how much of it is used, its plan's after its admins'.
// runLifetime is the longest a run can last. Each window's use is read from the raw tables and from the usage rollups too, and a
// budget the two disagree on is logged, so the rollups can be checked before budgets rely on them.
func (s Store) Status(ctx context.Context, org uuid.UUID, runLifetime time.Duration) ([]Status, error) {
	budgets, err := s.List(ctx, org)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	usages := map[string]platform.OrgUsage{}
	rolledUp := map[string]*platform.OrgUsage{}
	statuses := make([]Status, 0, len(budgets))
	for _, b := range budgets {
		since := now
		if b.Kind == Cumulative {
			if since, err = captainbudgets.WindowStart(b.Window, now); err != nil {
				return nil, fmt.Errorf("organization %s's %s: %w", org, b.name(), err)
			}
		}
		usage, ok := usages[b.Window]
		if !ok {
			if usage, err = (platform.Store{DB: s.DB}).OrgUsage(ctx, org, since, runLifetime); err != nil {
				return nil, err
			}
			usages[b.Window] = usage
			if read, err := (platform.Store{DB: s.DB}).RolledUpOrgUsage(ctx, org, since, runLifetime); err != nil {
				logger.Warnf("budgets: %v", err)
			} else {
				rolledUp[b.Window] = &read
			}
		}
		status := Status{Budget: b, Used: used(b, usage)}
		if read := rolledUp[b.Window]; read != nil {
			if byRollups := used(b, *read); math.Abs(byRollups-status.Used) > b.Amount/1000 {
				logger.Warnf("organization %s's %s uses %g since %s by the raw tables, but %g by the usage rollups",
					org, b.name(), status.Used, since.UTC().Format(time.RFC3339), byRollups)
			}
		}
		if b.Kind == Cumulative {
			status.Since = &since
		}
		statuses = append(statuses, status)
	}
	if s.Plans != nil {
		plan, err := s.Plans.Budgets(ctx, org, runLifetime)
		if err != nil {
			return nil, err
		}
		statuses = append(statuses, plan...)
	}
	return statuses, nil
}

// gib is a GiB in bytes.
const gib = 1 << 30

// used is how much of b usage holds, in b's unit.
func used(b Budget, usage platform.OrgUsage) float64 {
	switch {
	// What runs hold at once, its sticky sandboxes hold too, for as long as they run.
	case b.Kind == Concurrent && b.Resource == CPU:
		return float64(usage.Compute.Running.CPUMillicores+usage.Compute.Sandboxes.Running.CPUMillicores) / 1000
	case b.Kind == Concurrent && b.Resource == Memory:
		return float64(usage.Compute.Running.MemoryBytes+usage.Compute.Sandboxes.Running.MemoryBytes) / gib
	case b.Resource == Storage:
		return float64(usage.StorageBytes) / gib
	case b.Resource == CPU:
		return usage.Compute.CoreSeconds / 3600
	case b.Resource == Memory:
		return usage.Compute.GiBSeconds / 3600
	case b.Model != "":
		var spent float64
		for _, model := range usage.Models {
			switch {
			case !b.Matches(model.Model):
			case b.Resource == Tokens:
				spent += float64(model.Counted)
			default:
				spent += model.CostUSD
			}
		}
		return spent
	case b.Resource == Tokens:
		return float64(usage.Tokens.Counted)
	default:
		return usage.CostUSD
	}
}
