// Admits sandbox runs against their organization's budgets: a run is refused when a cumulative
// budget is used up or it can never fit a concurrent one, and otherwise waits its turn, first in
// first out, while the organization's runs hold all its concurrent budget allows.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/budget"
	"github.com/google/uuid"
)

var (
	// ErrBudgetUsedUp refuses a run its organization's budgets don't leave room for.
	ErrBudgetUsedUp = errors.New("budget used up")
	// ErrQueueTimeout fails a run that waited longer than Admission.Wait for room.
	ErrQueueTimeout = errors.New("no room for the run")
	// ErrPaymentPastDue refuses what an organization whose plan's payment failed would start.
	ErrPaymentPastDue = errors.New("payment past due")
)

// Admission admits an organization's runs within its budgets. What its runs hold at once is
// counted here, from a run's admission to its release, so a serve has one Admission for every
// run it starts: gavel serve runs as one replica.
type Admission struct {
	Budgets budget.Store
	// RunLifetime is the longest a run can last.
	RunLifetime time.Duration
	// Wait is the longest a run waits for room; then it fails.
	Wait time.Duration
	// Recheck is how often a waiting run reads its organization's budgets again, so it starts
	// when an admin raises one.
	Recheck time.Duration

	mu      sync.Mutex
	held    map[uuid.UUID]substrate.Size
	lines   map[uuid.UUID][]*Ticket
	changed map[uuid.UUID]chan struct{}
}

// Demand is what a run asks of its organization's budgets: its size, and whether it makes model
// calls, which only agent runs do and only token and model cost budgets count.
type Demand struct {
	Size       substrate.Size
	ModelCalls bool
	// StickySandbox is a new sticky sandbox, which a used-up storage budget refuses; no run is.
	StickySandbox bool
	// Models are the models a run making model calls asks for, which a used-up budget for any of
	// them refuses; empty when they aren't known before it runs.
	Models []string
}

// Ticket is a run's place in its organization's budgets: it holds room once admitted, which
// Release gives back. A nil Ticket is a run admitted without budgets, holding nothing.
type Ticket struct {
	admission *Admission
	org       uuid.UUID
	demand    Demand
	admitted  bool
	reason    string
}

// limits are an organization's concurrent budgets, nil being no cap, and what its sticky
// sandboxes hold for as long as they run, beside its runs.
type limits struct {
	cores, gib *float64
	standing   substrate.Size
}

// Enter refuses a run demanding what org's budgets leave no room for, and otherwise gives it a
// ticket: admitted at once when the organization holds little enough and no run is waiting, or
// in line behind the runs waiting.
func (a *Admission) Enter(ctx context.Context, org uuid.UUID, demand Demand) (*Ticket, error) {
	caps, err := a.limits(ctx, org, demand)
	if err != nil {
		return nil, err
	}
	size := demand.Size
	a.mu.Lock()
	defer a.mu.Unlock()
	a.init()
	ticket := &Ticket{admission: a, org: org, demand: demand}
	line := a.lines[org]
	if len(line) == 0 && caps.fit(a.held[org], size) {
		a.hold(ticket)
		return ticket, nil
	}
	ticket.reason = "queued: " + a.waitingFor(org, size, caps, len(line))
	a.lines[org] = append(line, ticket)
	return ticket, nil
}

// Hold gives a run that already runs, one taken over from the serve before this one, the room it
// takes, whatever org's budgets leave: it can't wait for it. A nil Admission holds nothing.
func (a *Admission) Hold(org uuid.UUID, demand Demand) *Ticket {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.init()
	ticket := &Ticket{admission: a, org: org, demand: demand}
	a.hold(ticket)
	return ticket
}

// Fits refuses what a sticky sandbox of size would take org over: a used-up cumulative CPU or
// memory budget, or a concurrent one, beside what its runs and sticky sandboxes hold now. A sticky
// sandbox holds its room for as long as it runs, so it doesn't wait for room.
func (a *Admission) Fits(ctx context.Context, org uuid.UUID, size substrate.Size) error {
	caps, err := a.limits(ctx, org, Demand{Size: size, StickySandbox: true})
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.init()
	if !caps.fit(a.held[org], size) {
		return fmt.Errorf("%w: a sticky sandbox of %s cores and %s GiB doesn't fit: %s; an organization admin can raise its concurrent budget, or delete a sticky sandbox",
			ErrBudgetUsedUp, figure(float64(size.CPUMillicores)/1000), figure(float64(size.MemoryBytes)/(1<<30)), a.waitingFor(org, size, caps, 0))
	}
	return nil
}

// Check evaluates the requested budgets without reserving capacity or joining the
// queue. Runs in an existing sticky sandbox leave Size zero.
func (a *Admission) Check(ctx context.Context, org uuid.UUID, demand Demand) error {
	_, err := a.limits(ctx, org, demand)
	return err
}

// Queued reports whether the ticket's run waits for room, and what for.
func (t *Ticket) Queued() (bool, string) {
	if t == nil {
		return false, ""
	}
	t.admission.mu.Lock()
	defer t.admission.mu.Unlock()
	return !t.admitted, t.reason
}

// Wait waits until the run has room: when it is first in line and fits beside what the
// organization holds. It reports what it waits for, and that it started. It fails after the
// Admission's Wait, when a cumulative budget is used up meanwhile, or when ctx ends, leaving the
// line.
func (t *Ticket) Wait(ctx context.Context, report func(string)) error {
	queued, reason := t.Queued()
	if !queued {
		return nil
	}
	a := t.admission
	report(reason)
	deadline := time.NewTimer(a.Wait)
	defer deadline.Stop()
	recheck := time.NewTicker(a.Recheck)
	defer recheck.Stop()
	for {
		caps, err := a.limits(ctx, t.org, t.demand)
		if err != nil {
			a.leave(t)
			return err
		}
		a.mu.Lock()
		line := a.lines[t.org]
		if len(line) > 0 && line[0] == t && caps.fit(a.held[t.org], t.demand.Size) {
			a.lines[t.org] = line[1:]
			a.hold(t)
			a.mu.Unlock()
			report("started after waiting for room")
			return nil
		}
		reason := a.waitingFor(t.org, t.demand.Size, caps, slices.Index(line, t))
		changed := a.changed[t.org]
		a.mu.Unlock()
		select {
		case <-changed:
		case <-recheck.C:
		case <-deadline.C:
			a.leave(t)
			return fmt.Errorf("%w: waited %s for room and gave up: %s", ErrQueueTimeout, a.Wait, reason)
		case <-ctx.Done():
			a.leave(t)
			return ctx.Err()
		}
	}
}

// Release gives back the room the ticket's run held, so the runs waiting can start.
func (t *Ticket) Release() {
	if t == nil {
		return
	}
	a := t.admission
	a.mu.Lock()
	defer a.mu.Unlock()
	if !t.admitted {
		return
	}
	t.admitted = false
	held, size := a.held[t.org], t.demand.Size
	a.held[t.org] = substrate.Size{CPUMillicores: held.CPUMillicores - size.CPUMillicores, MemoryBytes: held.MemoryBytes - size.MemoryBytes}
	a.changeLocked(t.org)
}

func (a *Admission) init() {
	if a.held == nil {
		a.held, a.lines, a.changed = map[uuid.UUID]substrate.Size{}, map[uuid.UUID][]*Ticket{}, map[uuid.UUID]chan struct{}{}
	}
}

// hold admits ticket, adding its size to what its organization holds. a.mu is held.
func (a *Admission) hold(ticket *Ticket) {
	ticket.admitted = true
	held, size := a.held[ticket.org], ticket.demand.Size
	a.held[ticket.org] = substrate.Size{CPUMillicores: held.CPUMillicores + size.CPUMillicores, MemoryBytes: held.MemoryBytes + size.MemoryBytes}
	a.changeLocked(ticket.org)
}

// leave takes ticket out of its organization's line.
func (a *Admission) leave(ticket *Ticket) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lines[ticket.org] = slices.DeleteFunc(a.lines[ticket.org], func(t *Ticket) bool { return t == ticket })
	a.changeLocked(ticket.org)
}

// changeLocked wakes the runs waiting in org's line. a.mu is held.
func (a *Admission) changeLocked(org uuid.UUID) {
	if changed, ok := a.changed[org]; ok {
		close(changed)
	}
	a.changed[org] = make(chan struct{})
}

// limits are org's concurrent budgets, refusing a run demanding what its cumulative budgets have
// no room for, or bigger than a concurrent budget on its own. Token and model cost budgets hold
// back only runs that make model calls; storage and sticky sandbox budgets only new sticky
// sandboxes. A plan whose payment is past due refuses everything.
func (a *Admission) limits(ctx context.Context, org uuid.UUID, demand Demand) (limits, error) {
	size := demand.Size
	statuses, err := a.Budgets.Status(ctx, org, a.RunLifetime)
	if err != nil {
		return limits{}, fmt.Errorf("check the budgets of organization %s: %w", org, err)
	}
	var caps limits
	var refusals, planRefusals []string
	for _, status := range statuses {
		switch {
		case status.Plan != nil && status.Plan.PastDue:
			return limits{}, fmt.Errorf("%w: the payment for this organization's %s plan is past due, so it can't start anything until an organization admin pays it in Settings → Billing",
				ErrPaymentPastDue, status.Plan.Name)
		case status.Plan != nil:
			if refusal := planRefusal(status, demand); refusal != "" {
				planRefusals = append(planRefusals, refusal)
			}
		case isModelBudget(status.Resource) && !demand.ModelCalls:
		case status.Model != "":
			if model := firstMatch(status.Budget, demand.Models); model != "" && status.Reached() {
				refusals = append(refusals, usedUp(status)+", which counts "+model)
			}
		case status.Resource == budget.Storage:
			if demand.StickySandbox && status.Reached() {
				refusals = append(refusals, fmt.Sprintf("this organization's sticky sandboxes hold %s of its %s storage budget, so it can't have another; deleting one frees what it holds",
					amount(status.Budget, status.Used), amount(status.Budget, status.Amount)))
			}
		case status.Kind == budget.Cumulative && status.Reached():
			refusals = append(refusals, usedUp(status))
		case status.Kind == budget.Concurrent:
			want := float64(size.CPUMillicores) / 1000
			if status.Resource == budget.Memory {
				want = float64(size.MemoryBytes) / (1 << 30)
				caps.gib = &status.Amount
			} else {
				caps.cores = &status.Amount
			}
			if want > status.Amount {
				refusals = append(refusals, fmt.Sprintf("a run of %s can never start under this organization's concurrent %s budget of %s",
					amount(status.Budget, want), status.Resource, amount(status.Budget, status.Amount)))
			}
		}
	}
	if err := usedUpError(refusals, planRefusals); err != nil {
		return limits{}, err
	}
	if caps.cores != nil || caps.gib != nil {
		if caps.standing, err = StickySize(ctx, a.Budgets.DB, org); err != nil {
			return limits{}, err
		}
	}
	return caps, nil
}

// planRefusal says why a budget of the organization's plan refuses demand; empty when it doesn't.
// Its minutes refuse every run, its storage and sticky sandboxes only new sticky sandboxes.
func planRefusal(status budget.Status, demand Demand) string {
	switch {
	case !status.Reached():
		return ""
	case status.Resource == budget.Minutes:
		return planUsedUp(status)
	case !demand.StickySandbox:
		return ""
	case status.Resource == budget.StickySandboxes && status.Amount == 0:
		return fmt.Sprintf("its %s plan includes no sticky sandboxes", status.Plan.Name)
	case status.Resource == budget.StickySandboxes:
		kept := "sticky sandboxes"
		if status.Used == 1 {
			kept = "sticky sandbox"
		}
		return fmt.Sprintf("this organization keeps %s %s, as many as its %s plan includes; deleting one makes room", figure(status.Used), kept, status.Plan.Name)
	case status.Resource == budget.Storage:
		return fmt.Sprintf("this organization's sticky sandboxes hold %s of the %s GiB of storage its %s plan includes; deleting one frees what it holds",
			figure(status.Used), figure(status.Amount), status.Plan.Name)
	}
	return ""
}

// planUsedUp says how many of its plan's compute minutes the organization used, and when they
// reset, if ever.
func planUsedUp(status budget.Status) string {
	used := fmt.Sprintf("this organization has used %s of the %s compute minutes its %s plan includes", figure(status.Used), figure(status.Amount), status.Plan.Name)
	switch {
	case status.Since == nil:
		return used + ", which never reset"
	case status.Plan.Resets == nil:
		return used + " each period, since " + status.Since.UTC().Format(time.RFC3339)
	}
	return used + " each period, since " + status.Since.UTC().Format(time.RFC3339) + "; they reset at " + status.Plan.Resets.UTC().Format(time.RFC3339)
}

// usedUpError refuses for the used-up budgets its admins set, refusals, and its plan's,
// planRefusals, each saying who can lift it; nil when there are none.
func usedUpError(refusals, planRefusals []string) error {
	var reasons []string
	if len(refusals) > 0 {
		reasons = append(reasons, strings.Join(refusals, "; ")+"; an organization admin can raise it")
	}
	if len(planRefusals) > 0 {
		reasons = append(reasons, strings.Join(planRefusals, "; ")+"; an organization admin can upgrade its plan in Settings → Billing")
	}
	if len(reasons) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrBudgetUsedUp, strings.Join(reasons, "; "))
}

// usedUp says how much of a used-up cumulative budget, and of which models, the organization used,
// and since when.
func usedUp(status budget.Status) string {
	models := ""
	if status.Model != "" {
		models = " for " + status.Model
	}
	return fmt.Sprintf("this organization has used %s of its %s budget%s since %s",
		amount(status.Budget, status.Used), budgetOf(status.Budget), models, status.Since.UTC().Format(time.RFC3339))
}

// budgetOf names b by its amount and what it counts, which a token budget's amount already says.
func budgetOf(b budget.Budget) string {
	if b.Resource == budget.Tokens {
		return amount(b, b.Amount)
	}
	return amount(b, b.Amount) + " " + resourceName(b.Resource)
}

// firstMatch is the first of models b counts the calls of; empty when it counts none of them.
func firstMatch(b budget.Budget, models []string) string {
	for _, model := range models {
		if b.Matches(model) {
			return model
		}
	}
	return ""
}

// isModelBudget reports whether a budget counts model calls, which only agent runs make.
func isModelBudget(resource budget.Resource) bool {
	return resource == budget.Tokens || resource == budget.USD
}

// fit reports whether a run of size fits beside held and the organization's sticky sandboxes.
func (l limits) fit(held, size substrate.Size) bool {
	cores := float64(held.CPUMillicores+l.standing.CPUMillicores+size.CPUMillicores) / 1000
	gib := float64(held.MemoryBytes+l.standing.MemoryBytes+size.MemoryBytes) / (1 << 30)
	return (l.cores == nil || cores <= *l.cores) && (l.gib == nil || gib <= *l.gib)
}

// waitingFor says what a run of size waits for with ahead runs in line before it. a.mu is held.
func (a *Admission) waitingFor(org uuid.UUID, size substrate.Size, caps limits, ahead int) string {
	held := a.held[org]
	held.CPUMillicores += caps.standing.CPUMillicores
	held.MemoryBytes += caps.standing.MemoryBytes
	var full []string
	if caps.cores != nil && float64(held.CPUMillicores+size.CPUMillicores)/1000 > *caps.cores {
		full = append(full, fmt.Sprintf("%s of its %s concurrent %s", figure(float64(held.CPUMillicores)/1000), figure(*caps.cores), plural(*caps.cores, "core")))
	}
	if caps.gib != nil && float64(held.MemoryBytes+size.MemoryBytes)/(1<<30) > *caps.gib {
		full = append(full, fmt.Sprintf("%s of its %s concurrent GiB", figure(float64(held.MemoryBytes)/(1<<30)), figure(*caps.gib)))
	}
	line := "no run is ahead of this one"
	if ahead == 1 {
		line = "1 run is ahead of this one"
	} else if ahead > 1 {
		line = fmt.Sprintf("%d runs are ahead of this one", ahead)
	}
	if len(full) == 0 {
		return line
	}
	holders := "runs"
	if caps.standing != (substrate.Size{}) {
		holders = "runs and sticky sandboxes"
	}
	return "this organization's " + holders + " hold " + strings.Join(full, " and ") + ", and " + line
}

// amount is v in b's unit.
func amount(b budget.Budget, v float64) string {
	switch {
	case b.Resource == budget.USD:
		return fmt.Sprintf("$%.2f", v)
	case b.Resource == budget.Tokens:
		return strconv.FormatFloat(v, 'f', 0, 64) + " tokens"
	case b.Resource == budget.CPU && b.Kind == budget.Concurrent:
		return figure(v) + " " + plural(v, "core")
	case b.Resource == budget.CPU:
		return figure(v) + " core-hours"
	case b.Kind == budget.Concurrent:
		return figure(v) + " GiB"
	default:
		return figure(v) + " GiB-hours"
	}
}

func resourceName(resource budget.Resource) string {
	switch resource {
	case budget.USD:
		return "model cost"
	}
	return string(resource)
}

// figure is n rounded to two decimals, without trailing zeros.
func figure(n float64) string {
	return strconv.FormatFloat(math.Round(n*100)/100, 'f', -1, 64)
}

func plural(n float64, unit string) string {
	if n == 1 {
		return unit
	}
	return unit + "s"
}
