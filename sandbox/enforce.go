// Stops an organization's running runs once a cumulative budget covering them is used up, saying
// why: CPU, memory and its plan's compute minutes stop every run, tokens and model cost the agent
// runs of the models they count, and an LLM token's the runs that started with it.
package sandbox

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/google/uuid"
)

// activeRun is a running run the dispatcher can stop.
type activeRun struct {
	org        uuid.UUID
	modelCalls bool
	// models are those its step asked for and those its transcripts show it called, which a
	// used-up budget for any of them stops it for.
	models []string
	// keys are the model keys it started with, whose used-up budgets stop it.
	keys []modelkeys.Summary
	stop func(reason error)
	// stopped is why the run was stopped; nil while it runs.
	stopped error
	// letGo, for a job that runs on when let go, leaves it running for the serve after this one.
	letGo func(context.Context) error
}

// track keeps run id of org, which makes model calls when modelCalls is set, of models as far as
// known, on keys, until it finishes, stopping it with stop.
func (d *Dispatcher) track(id, org uuid.UUID, modelCalls bool, models []string, keys []modelkeys.Summary, stop func(reason error)) {
	d.activeMu.Lock()
	defer d.activeMu.Unlock()
	if d.active == nil {
		d.active = map[uuid.UUID]*activeRun{}
	}
	d.active[id] = &activeRun{org: org, modelCalls: modelCalls, models: slices.Clone(models), keys: keys, stop: stop}
}

// Called records that running run id called models, as its transcripts show, so a used-up budget
// for one of them stops it.
func (d *Dispatcher) Called(id uuid.UUID, models []string) {
	d.activeMu.Lock()
	defer d.activeMu.Unlock()
	run, ok := d.active[id]
	if !ok {
		return
	}
	for _, model := range models {
		if !slices.Contains(run.models, model) {
			run.models = append(run.models, model)
		}
	}
}

// untrack forgets run id as it finishes, returning why it was stopped: nil when it wasn't.
func (d *Dispatcher) untrack(id uuid.UUID) error {
	d.activeMu.Lock()
	defer d.activeMu.Unlock()
	run, ok := d.active[id]
	delete(d.active, id)
	if !ok {
		return nil
	}
	return run.stopped
}

// stop stops running run id with reason, which its record keeps.
func (d *Dispatcher) stop(id uuid.UUID, reason error) {
	d.activeMu.Lock()
	run, ok := d.active[id]
	if !ok || run.stopped != nil {
		d.activeMu.Unlock()
		return
	}
	run.stopped = reason
	d.activeMu.Unlock()
	run.stop(reason)
}

// Enforce stops org's running runs that one of its used-up cumulative budgets covers, recording
// why on each: a budget for some models covers the runs that asked for or called one of them, and
// an LLM token's the runs that started with it.
func (d *Dispatcher) Enforce(ctx context.Context, org uuid.UUID) error {
	var every, modelCalls, plan []string
	var perModel []budget.Status
	if d.Admission != nil {
		statuses, err := d.Admission.Budgets.Status(ctx, org, d.RunLifetime())
		if err != nil {
			return fmt.Errorf("enforce the budgets of organization %s: %w", org, err)
		}
		every, modelCalls, perModel = usedUpBudgets(statuses)
		for _, status := range statuses {
			if status.Plan != nil && status.Resource == budget.Minutes && status.Reached() {
				plan = append(plan, planUsedUp(status))
			}
		}
	}
	tokens, err := d.usedUpTokens(ctx, org)
	if err != nil {
		return err
	}
	if len(every) == 0 && len(modelCalls) == 0 && len(perModel) == 0 && len(plan) == 0 && len(tokens) == 0 {
		return nil
	}
	var stops []func()
	d.activeMu.Lock()
	for _, run := range d.active {
		reasons := every
		if run.modelCalls {
			reasons = append(append([]string{}, every...), modelCalls...)
			for _, status := range perModel {
				if model := firstMatch(status.Budget, run.models); model != "" {
					reasons = append(reasons, usedUp(status)+", which counts "+model)
				}
			}
		}
		for _, key := range run.keys {
			if usedUp, ok := tokens[key.ID]; ok {
				reasons = append(slices.Clone(reasons), usedUp)
			}
		}
		reason := usedUpError(reasons, plan)
		if run.org != org || run.stopped != nil || reason == nil {
			continue
		}
		run.stopped = reason
		stops = append(stops, func() { run.stop(reason) })
	}
	d.activeMu.Unlock()
	for _, stop := range stops {
		stop()
	}
	return nil
}

// usedUpBudgets say which of statuses are used-up cumulative budgets its admins set: those that
// stop every run, those that stop the runs making model calls, and those for some models, which
// stop the runs of those models.
func usedUpBudgets(statuses []budget.Status) (every, modelCalls []string, perModel []budget.Status) {
	for _, status := range statuses {
		switch {
		case status.Plan != nil, status.Kind != budget.Cumulative || !status.Reached():
		case status.Model != "":
			perModel = append(perModel, status)
		case isModelBudget(status.Resource):
			modelCalls = append(modelCalls, usedUp(status))
		default:
			every = append(every, usedUp(status))
		}
	}
	return every, modelCalls, perModel
}

// UsedUpModelBudgets says which of an organization's token and model cost budgets for every model
// are used up, and how far; none when its model calls may go on. A key serves every model, so a
// budget for some models never refuses it.
func UsedUpModelBudgets(statuses []budget.Status) []string {
	_, modelCalls, _ := usedUpBudgets(statuses)
	return modelCalls
}

// WatchBudgets enforces the budgets of every organization with a running run, every interval
// until ctx ends.
func (d *Dispatcher) WatchBudgets(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		d.activeMu.Lock()
		orgs := map[uuid.UUID]bool{}
		for _, run := range d.active {
			orgs[run.org] = true
		}
		d.activeMu.Unlock()
		for org := range orgs {
			if err := d.Enforce(ctx, org); err != nil && ctx.Err() == nil {
				logger.Warnf("%v", err)
			}
		}
	}
}

// RemainingModelCost is how much a run of models may spend, in USD: the least that org's model
// cost budgets for every model, or for one of models, leave. capped is false when none does.
func (d *Dispatcher) RemainingModelCost(ctx context.Context, org uuid.UUID, models []string) (remaining float64, capped bool, err error) {
	if d.Admission == nil {
		return 0, false, nil
	}
	statuses, err := d.Admission.Budgets.Status(ctx, org, d.RunLifetime())
	if err != nil {
		return 0, false, fmt.Errorf("read the model cost budget of organization %s: %w", org, err)
	}
	for _, status := range statuses {
		if status.Resource != budget.USD || status.Kind != budget.Cumulative || status.Model != "" && firstMatch(status.Budget, models) == "" {
			continue
		}
		left := max(0, status.Amount-status.Used)
		if !capped || left < remaining {
			remaining, capped = left, true
		}
	}
	return remaining, capped, nil
}
