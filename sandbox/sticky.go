// Sticky sandboxes: substrate environments an organization keeps running between its test and lint
// runs, so each run finds the Go module and build caches, golangci-lint's cache and the npm and
// pnpm stores where the last one left them. Each runs one run at a time, the rest waiting their
// turn in order; each run starts from an empty checkout, while the caches, kept in the runner's
// home outside it, persist. Before a run, and every interval, gavel brings the environment back to
// running from wherever it is: gone, crashed, suspended, on a template its organization no longer
// uses, or on a worker that is shutting down, which it suspends to durable storage first, since
// substrate kills an actor still running there once its grace period ends.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

var (
	// ErrStickySandboxNotFound reports a sticky sandbox the organization doesn't have, or no longer
	// has.
	ErrStickySandboxNotFound = errors.New("sticky sandbox not found")
	// ErrStickySandboxName refuses a name that isn't one, or that another of the organization's
	// sticky sandboxes has.
	ErrStickySandboxName = errors.New("invalid sticky sandbox name")
	// ErrStickySandboxEvicted stops a run whose sticky sandbox's worker is shutting down, so the
	// sandbox can be suspended with its caches before substrate kills it.
	ErrStickySandboxEvicted = errors.New("its sticky sandbox's worker is shutting down")
)

// stickyPrefix starts the name of every sticky sandbox's environment. It isn't jobPrefix, so the
// sweep of what runs left behind never deletes one.
const stickyPrefix = "gavel-sandbox-"

// StickyEnvironment is the substrate environment of sticky sandbox id.
func StickyEnvironment(id uuid.UUID) string {
	return fmt.Sprintf("%s%x", stickyPrefix, id[:])
}

// stickyName is what a sticky sandbox may be called: a short name members can tell apart.
var stickyName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// StickySandbox is a sticky sandbox as gavel records it, with what its line holds now.
type StickySandbox struct {
	ID            uuid.UUID  `json:"id"`
	OrgID         uuid.UUID  `json:"-"`
	Name          string     `json:"name"`
	Environment   string     `json:"environment"`
	Template      string     `json:"template"`
	CPUMillicores *int64     `json:"cpuMillicores,omitempty"`
	MemoryBytes   *int64     `json:"memoryBytes,omitempty"`
	Status        string     `json:"status"`
	StatusMessage string     `json:"statusMessage,omitempty"`
	CreatedBy     *uuid.UUID `json:"createdBy,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	SnapshotAt    *time.Time `json:"snapshotAt,omitempty"`
	// StorageBytes is the disk its environment holds, as last measured at StorageMeasuredAt while
	// no run used it; nil until measured since the environment was created.
	StorageBytes      *int64     `json:"storageBytes,omitempty"`
	StorageMeasuredAt *time.Time `json:"storageMeasuredAt,omitempty"`
	// Running is whether its environment runs now, at its size, which usage counts.
	Running bool `json:"running" gorm:"column:running"`
	// Busy is whether a run is using it, and Waiting how many runs wait their turn.
	Busy    bool `json:"busy" gorm:"-"`
	Waiting int  `json:"waiting" gorm:"-"`
}

// StickySandboxes keeps an organization's sticky sandboxes on substrate. A serve has one, as it has
// one Admission: what each sandbox's line holds is kept here.
type StickySandboxes struct {
	Proxy  StickyProxy
	DB     *gorm.DB
	Client *substrate.Client
	// Templates gives each sandbox its organization's template, and tells when it changed.
	Templates *OrgTemplates
	// Admission, when set, refuses a sandbox its organization's budgets have no room for.
	Admission *Admission
	// Egress are hosts a sandbox reaches besides DefaultSubstrateEgress. It holds no model keys,
	// so its policy injects none.
	Egress []string
	// StorageInterval is the least time between two measurements of a sandbox's disk; zero
	// measures it on every idle turn.
	StorageInterval time.Duration
	// SnapshotInterval is how often an idle sandbox is suspended to durable storage and resumed,
	// bounding what a crash loses; zero never.
	SnapshotInterval time.Duration
	// EvictionGrace is how long a run may go on in a sandbox whose worker is shutting down before
	// it is stopped so the sandbox can be suspended: less than the grace substrate gives the
	// worker, leaving time to suspend.
	EvictionGrace time.Duration
	// IdleSuspend is how long a sandbox no run uses keeps running before it is suspended, so it
	// stops holding its size until the next run that wants it resumes it; zero never.
	IdleSuspend time.Duration

	mu    sync.Mutex
	lines map[uuid.UUID]*stickyLine
}

// stickyLine is a sandbox's turn-taking: whether a run holds it, the runs waiting in order, how to
// stop the one holding it, and since when its worker has been shutting down under it.
type stickyLine struct {
	stopped  error
	busy     bool
	waiting  []chan struct{}
	stop     func(reason error)
	draining time.Time
}

// stickyColumns are what StickySandbox reads, running being whether a span is open.
const stickyColumns = `id, org_id, name, environment, template, cpu_millicores, memory_bytes, status, status_message,
	created_by, created_at, snapshot_at, storage_bytes, storage_measured_at,
	EXISTS (SELECT 1 FROM sticky_sandbox_spans spans WHERE spans.sandbox_id = sticky_sandboxes.id AND spans.ended_at IS NULL) AS running`

// List is org's sticky sandboxes, by name, deleted ones left out.
func (s *StickySandboxes) List(ctx context.Context, org uuid.UUID) ([]StickySandbox, error) {
	var sandboxes []StickySandbox
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+stickyColumns+` FROM sticky_sandboxes
		WHERE org_id = ? AND deleted_at IS NULL ORDER BY name`, org).Scan(&sandboxes).Error; err != nil {
		return nil, fmt.Errorf("list the sticky sandboxes of organization %s: %w", org, err)
	}
	for i := range sandboxes {
		s.withLine(&sandboxes[i])
	}
	return sandboxes, nil
}

// Get is org's sticky sandbox id; a deleted one, or another organization's, is not found.
func (s *StickySandboxes) Get(ctx context.Context, org, id uuid.UUID) (StickySandbox, error) {
	var sandboxes []StickySandbox
	if err := s.DB.WithContext(ctx).Raw(`SELECT `+stickyColumns+` FROM sticky_sandboxes
		WHERE id = ? AND org_id = ? AND deleted_at IS NULL`, id, org).Scan(&sandboxes).Error; err != nil {
		return StickySandbox{}, fmt.Errorf("read sticky sandbox %s: %w", id, err)
	}
	if len(sandboxes) == 0 {
		return StickySandbox{}, fmt.Errorf("%w: %s", ErrStickySandboxNotFound, id)
	}
	s.withLine(&sandboxes[0])
	return sandboxes[0], nil
}

// withLine fills in what sandbox's line holds now.
func (s *StickySandboxes) withLine(sandbox *StickySandbox) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if line, ok := s.lines[sandbox.ID]; ok {
		sandbox.Busy, sandbox.Waiting = line.busy, len(line.waiting)
	}
}

// Create makes a sticky sandbox called name for scope's organization and starts its environment
// from the organization's template, at its size, which it holds from then on: one its budgets have
// no room for is refused.
func (s *StickySandboxes) Create(ctx context.Context, scope tenant.Scope, name string) (StickySandbox, error) {
	if !stickyName.MatchString(name) {
		return StickySandbox{}, fmt.Errorf("%w %q: use up to 63 lowercase letters, digits and '-', starting with a letter or digit", ErrStickySandboxName, name)
	}
	template, err := s.Templates.Resolve(ctx, scope.OrgID)
	if err != nil {
		return StickySandbox{}, err
	}
	if s.Proxy == nil && s.Admission != nil {
		if err := s.Admission.Fits(ctx, scope.OrgID, template.Size); err != nil {
			return StickySandbox{}, err
		}
	}
	id := uuid.New()
	sandbox := StickySandbox{ID: id, OrgID: scope.OrgID, Name: name, Environment: StickyEnvironment(id), Status: "creating"}
	var taken int64
	if err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM sticky_sandboxes WHERE org_id = ? AND name = ? AND deleted_at IS NULL`,
		scope.OrgID, name).Scan(&taken).Error; err != nil {
		return StickySandbox{}, fmt.Errorf("create sticky sandbox %s: %w", name, err)
	}
	if taken > 0 {
		return StickySandbox{}, fmt.Errorf("%w: this organization already has a sticky sandbox called %s", ErrStickySandboxName, name)
	}
	if err := s.DB.WithContext(ctx).Exec(`INSERT INTO sticky_sandboxes (id, org_id, name, environment, status, created_by) VALUES (?, ?, ?, ?, 'creating', ?)`,
		id, scope.OrgID, name, sandbox.Environment, scope.UserID).Error; err != nil {
		return StickySandbox{}, fmt.Errorf("create sticky sandbox %s: %w", name, err)
	}
	if s.Proxy != nil {
		err = s.createRemote(ctx, sandbox, template)
	} else {
		err = s.start(ctx, sandbox, template, "created")
	}
	if err != nil {
		s.setStatus(context.WithoutCancel(ctx), id, "deleted", "its environment could not be created: "+err.Error())
		return StickySandbox{}, err
	}
	return s.Get(ctx, scope.OrgID, id)
}

// Delete deletes org's sticky sandbox id and its environment, caches and all. The run using it is
// stopped, and the runs waiting for it fail.
func (s *StickySandboxes) Delete(ctx context.Context, org, id uuid.UUID) error {
	result := s.DB.WithContext(ctx).Exec(`UPDATE sticky_sandboxes SET status = 'deleting', status_message = 'being deleted'
		WHERE id = ? AND org_id = ? AND deleted_at IS NULL`, id, org)
	if result.Error != nil {
		return fmt.Errorf("delete sticky sandbox %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("%w: %s", ErrStickySandboxNotFound, id)
	}
	s.stopRun(id, errors.New("its sticky sandbox was deleted"))
	lease, err := s.acquire(ctx, id, func(promptrun.EnvironmentEvent) {})
	if err != nil {
		return fmt.Errorf("delete sticky sandbox %s: %w", id, err)
	}
	defer lease.Release()
	if s.Proxy != nil {
		if err := s.Proxy.Sticky(ctx, StickyRequest{Action: "delete", Org: org, ID: id}); err != nil {
			return err
		}
		return s.DB.WithContext(ctx).Exec("UPDATE sticky_sandboxes SET status='deleted',status_message='',deleted_at=now() WHERE id=?", id).Error
	}
	return s.remove(ctx, id)
}

// remove deletes sticky sandbox id's environment, whose line the caller holds, and records it
// deleted. An environment already gone is deleted.
func (s *StickySandboxes) remove(ctx context.Context, id uuid.UUID) error {
	if err := s.deleteEnvironment(ctx, StickyEnvironment(id)); err != nil {
		s.setStatus(context.WithoutCancel(ctx), id, "deleting", "its environment could not be deleted, which gavel retries: "+err.Error())
		return err
	}
	if err := s.endSpan(ctx, id); err != nil {
		return err
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE sticky_sandboxes SET status = 'deleted', status_message = '', deleted_at = now() WHERE id = ?`, id).Error; err != nil {
		return fmt.Errorf("record sticky sandbox %s as deleted: %w", id, err)
	}
	return nil
}

// StickyLease is a run's turn in a sticky sandbox, which Release gives to the next run.
type StickyLease struct {
	closeRemote func()
	// Sandbox is the sandbox as the run finds it, its environment running.
	Sandbox StickySandbox
	s       *StickySandboxes
	once    sync.Once
}

// Release gives the sandbox to the next run waiting for it. A nil lease holds nothing.
func (l *StickyLease) Release() {
	if l == nil {
		return
	}
	l.once.Do(func() {
		if l.closeRemote != nil {
			l.closeRemote()
		}
		l.s.release(l.Sandbox.ID)
	})
}

// OnStop says how to stop the run holding the lease, as when its sandbox's worker is shutting down
// or the sandbox is deleted.
func (l *StickyLease) OnStop(stop func(reason error)) {
	if l == nil {
		return
	}
	l.s.mu.Lock()
	var reason error
	if line, ok := l.s.lines[l.Sandbox.ID]; ok && line.busy {
		reason = line.stopped
		if reason == nil {
			line.stop = stop
		}
	}
	l.s.mu.Unlock()
	if reason != nil {
		stop(reason)
	}
}

// Acquire waits for the turn of a run at place in org's sticky sandbox, saying through report what
// it waits for, as a waiting event, then brings the sandbox's environment to running, reporting what
// that took, such as replacing it, as the run's environment events. The run has the sandbox until it releases the lease.
func (s *StickySandboxes) Acquire(ctx context.Context, org uuid.UUID, place *StickyPlace, report func(promptrun.EnvironmentEvent)) (*StickyLease, error) {
	id := place.id
	lease, err := place.wait(ctx, report)
	if err != nil {
		return nil, err
	}
	sandbox, err := s.Get(ctx, org, id)
	// The sandbox may have been deleted while the run waited.
	if err == nil && sandbox.Status == "deleting" {
		err = fmt.Errorf("%w: sticky sandbox %s was deleted while the run waited for it", ErrStickySandboxNotFound, sandbox.Name)
	}
	if err == nil {
		if s.Proxy != nil {
			err = s.acquireRemote(ctx, sandbox, lease)
		} else {
			err = s.ensure(ctx, sandbox, s.workers(ctx), false, report)
		}
	}
	if err == nil {
		sandbox, err = s.Get(ctx, org, id)
	}
	if err != nil {
		lease.Release()
		return nil, err
	}
	lease.Sandbox = sandbox
	return lease, nil
}

// StickyPlace is a run's place in a sticky sandbox's line, taken when the run starts so runs get
// the sandbox in the order they started.
type StickyPlace struct {
	s     *StickySandboxes
	id    uuid.UUID
	turn  chan struct{} // closed once it is the run's turn; nil when it was at once
	ahead int
}

// Join takes a place in sandbox id's line, first in first out.
func (s *StickySandboxes) Join(id uuid.UUID) *StickyPlace {
	s.mu.Lock()
	defer s.mu.Unlock()
	place := &StickyPlace{s: s, id: id}
	line := s.line(id)
	if !line.busy && len(line.waiting) == 0 {
		line.busy = true
		return place
	}
	place.turn = make(chan struct{})
	line.waiting = append(line.waiting, place.turn)
	place.ahead = len(line.waiting) // the run using it, and those waiting before this one
	return place
}

// wait waits for the place's turn, reporting that it waits and what for.
func (p *StickyPlace) wait(ctx context.Context, report func(promptrun.EnvironmentEvent)) (*StickyLease, error) {
	s, id := p.s, p.id
	lease := &StickyLease{Sandbox: StickySandbox{ID: id}, s: s}
	if p.turn == nil {
		return lease, nil
	}
	report(promptrun.EnvironmentEvent{Kind: "waiting",
		Message: fmt.Sprintf("queued: waiting for its sticky sandbox, which runs one run at a time; %d %s ahead of this one", p.ahead, plural(float64(p.ahead), "run")),
		Data:    map[string]any{"ahead": p.ahead}})
	select {
	case <-p.turn:
		report(promptrun.EnvironmentEvent{Kind: "sandbox", Message: "started after waiting for its sticky sandbox"})
		return lease, nil
	case <-ctx.Done():
		s.mu.Lock()
		defer s.mu.Unlock()
		line := s.line(id)
		if i := slices.Index(line.waiting, p.turn); i >= 0 {
			line.waiting = slices.Delete(line.waiting, i, i+1)
			return nil, ctx.Err()
		}
		// The turn came as the caller gave up: it goes to the next run.
		s.releaseLocked(id)
		return nil, ctx.Err()
	}
}

// acquire waits for sandbox id's line to come to the caller, first in first out.
func (s *StickySandboxes) acquire(ctx context.Context, id uuid.UUID, report func(promptrun.EnvironmentEvent)) (*StickyLease, error) {
	return s.Join(id).wait(ctx, report)
}

// tryAcquire takes sandbox id's line when no run holds it or waits for it.
func (s *StickySandboxes) tryAcquire(id uuid.UUID) (*StickyLease, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	line := s.line(id)
	if line.busy || len(line.waiting) > 0 {
		return nil, false
	}
	line.busy = true
	return &StickyLease{Sandbox: StickySandbox{ID: id}, s: s}, true
}

func (s *StickySandboxes) release(id uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releaseLocked(id)
}

// releaseLocked gives sandbox id to the next run waiting, or frees it. s.mu is held.
func (s *StickySandboxes) releaseLocked(id uuid.UUID) {
	line := s.line(id)
	line.stop, line.stopped, line.draining = nil, nil, time.Time{}
	if len(line.waiting) > 0 {
		next := line.waiting[0]
		line.waiting = line.waiting[1:]
		close(next)
		return
	}
	line.busy = false
	delete(s.lines, id)
}

// line is sandbox id's line. s.mu is held.
func (s *StickySandboxes) line(id uuid.UUID) *stickyLine {
	if s.lines == nil {
		s.lines = map[uuid.UUID]*stickyLine{}
	}
	line, ok := s.lines[id]
	if !ok {
		line = &stickyLine{}
		s.lines[id] = line
	}
	return line
}

// stopRun stops the run holding sandbox id, if one does, with reason.
func (s *StickySandboxes) stopRun(id uuid.UUID, reason error) {
	s.mu.Lock()
	var stop func(error)
	if line, ok := s.lines[id]; ok && line.busy && line.stopped == nil {
		line.stopped = reason
		stop = line.stop
		line.stop = nil
	}
	s.mu.Unlock()
	if stop != nil {
		stop(reason)
	}
}

// ensure brings sandbox's environment, whose line the caller holds, to running on a worker that
// isn't shutting down, from its organization's current template, reporting what it took:
// creating it again when it is gone, replacing it when its organization's template changed,
// reverting it to its durable snapshot when it crashed, resuming it when suspended, and moving it
// off a worker in workers that is draining by suspending it to durable storage first. With
// periodic, it also suspends and resumes it when its last durable snapshot is older than
// SnapshotInterval.
func (s *StickySandboxes) ensure(ctx context.Context, sandbox StickySandbox, workers map[string]string, periodic bool, report func(promptrun.EnvironmentEvent)) error {
	template, err := s.Templates.Resolve(ctx, sandbox.OrgID)
	if err != nil {
		return err
	}
	actor, err := s.settle(ctx, sandbox.Environment)
	switch {
	case status.Code(errors.Unwrap(err)) == codes.NotFound || status.Code(err) == codes.NotFound:
		if err := s.endSpan(ctx, sandbox.ID); err != nil {
			return err
		}
		report(promptrun.EnvironmentEvent{Kind: "created",
			Message: fmt.Sprintf("sticky sandbox %s's environment was gone, so gavel created it again; its caches start empty", sandbox.Name),
			Data:    map[string]any{"environment": sandbox.Environment, "template": template.Name, "reason": "its environment was gone"}})
		return s.start(ctx, sandbox, template, "its environment was gone and was created again")
	case err != nil:
		return err
	}
	if actor.Template != template.Name {
		report(promptrun.EnvironmentEvent{Kind: "replaced",
			Message: fmt.Sprintf("sticky sandbox %s ran template %s, but its organization's is now %s (a new size or runner image), so gavel replaced its environment; its caches start empty",
				sandbox.Name, actor.Template, template.Name),
			Data: map[string]any{"environment": sandbox.Environment, "from": actor.Template, "to": template.Name}})
		return s.replace(ctx, sandbox, template, "replaced: its organization's template changed from "+actor.Template+" to "+template.Name)
	}
	switch actor.State {
	case "crashed":
		since := "its creation"
		if sandbox.SnapshotAt != nil {
			since = sandbox.SnapshotAt.UTC().Format(time.RFC3339)
		}
		crash := "crashed"
		if actor.Crash != "" {
			crash += " (" + actor.Crash + ")"
		}
		message := fmt.Sprintf("%s and was reverted to its last durable snapshot, from %s", crash, since)
		err := s.Client.Revert(ctx, sandbox.Environment)
		if err == nil {
			err = s.resume(ctx, sandbox.Environment)
		}
		if err != nil {
			report(promptrun.EnvironmentEvent{Kind: "crashed",
				Message: fmt.Sprintf("sticky sandbox %s %s and couldn't be reverted to its last durable snapshot (%v), so gavel replaced its environment; its caches start empty",
					sandbox.Name, crash, err),
				Data: map[string]any{"environment": sandbox.Environment, "reason": actor.Crash, "reverted": false, "error": err.Error()}})
			return s.replace(ctx, sandbox, template, "replaced after it crashed and couldn't be reverted: "+err.Error())
		}
		report(promptrun.EnvironmentEvent{Kind: "crashed", Message: fmt.Sprintf("sticky sandbox %s %s; what its caches gained since then is lost", sandbox.Name, message),
			Data: map[string]any{"environment": sandbox.Environment, "reason": actor.Crash, "reverted": true, "snapshotFrom": since}})
		s.setStatus(ctx, sandbox.ID, "ready", message)
		return nil
	case "suspended":
		report(promptrun.EnvironmentEvent{Kind: "resumed", Message: fmt.Sprintf("resuming sticky sandbox %s, which was suspended", sandbox.Name),
			Data: map[string]any{"environment": sandbox.Environment}})
		if err := s.resume(ctx, sandbox.Environment); err != nil {
			return err
		}
		if err := s.openSpan(ctx, sandbox, template); err != nil {
			return err
		}
		actor.Worker = ""
	}
	evict := actor.Worker != "" && workers[actor.Worker] == "draining"
	due := periodic && s.SnapshotInterval > 0 && (sandbox.SnapshotAt == nil && time.Since(sandbox.CreatedAt) > s.SnapshotInterval ||
		sandbox.SnapshotAt != nil && time.Since(*sandbox.SnapshotAt) > s.SnapshotInterval)
	if !evict && !due {
		if sandbox.Status != "ready" {
			s.setStatus(ctx, sandbox.ID, "ready", "")
		}
		return nil
	}
	why := "its last durable snapshot is older than " + s.SnapshotInterval.String()
	if evict {
		why = "its worker " + actor.Worker + " is shutting down"
		report(promptrun.EnvironmentEvent{Kind: "suspended",
			Message: fmt.Sprintf("sticky sandbox %s's worker %s is shutting down, so gavel is suspending it with its caches to move it to another worker", sandbox.Name, actor.Worker),
			Data:    map[string]any{"environment": sandbox.Environment, "worker": actor.Worker, "reason": "its worker is shutting down"}})
	}
	return s.snapshot(ctx, sandbox, why)
}

// snapshot suspends sandbox's environment to durable storage and resumes it, recording when.
func (s *StickySandboxes) snapshot(ctx context.Context, sandbox StickySandbox, why string) error {
	if err := s.Client.Suspend(ctx, sandbox.Environment); err != nil {
		return err
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE sticky_sandboxes SET snapshot_at = now(), status = 'ready', status_message = ? WHERE id = ?`,
		"suspended to durable storage and resumed: "+why, sandbox.ID).Error; err != nil {
		logger.Warnf("record sticky sandbox %s's snapshot: %v", sandbox.ID, err)
	}
	return s.resume(ctx, sandbox.Environment)
}

// resume resumes environment and waits for it to run.
func (s *StickySandboxes) resume(ctx context.Context, environment string) error {
	if err := s.Client.Resume(ctx, environment); err != nil {
		return err
	}
	_, err := s.settle(ctx, environment)
	return err
}

// settleTimeout is the longest an actor is waited for to finish resuming, suspending or reverting.
const settleTimeout = 5 * time.Minute

// settle reads environment's actor once it is no longer between states.
func (s *StickySandboxes) settle(ctx context.Context, environment string) (substrate.Actor, error) {
	deadline := time.Now().Add(settleTimeout)
	for {
		actor, err := s.Client.GetActor(ctx, environment)
		if err != nil {
			return actor, err
		}
		switch actor.State {
		case "resuming", "suspending", "reverting", "deleting":
		default:
			return actor, nil
		}
		if time.Now().After(deadline) {
			return actor, fmt.Errorf("substrate environment %s is still %s after %s", environment, actor.State, settleTimeout)
		}
		select {
		case <-ctx.Done():
			return actor, ctx.Err()
		case <-time.After(actorPollStarting):
		}
	}
}

// replace deletes sandbox's environment and creates it again from template, its caches lost.
func (s *StickySandboxes) replace(ctx context.Context, sandbox StickySandbox, template OrgTemplate, message string) error {
	if err := s.deleteEnvironment(ctx, sandbox.Environment); err != nil {
		return err
	}
	if err := s.endSpan(ctx, sandbox.ID); err != nil {
		return err
	}
	return s.start(ctx, sandbox, template, message)
}

// start creates sandbox's environment from template, with an egress policy that reaches the
// registries and GitHub and injects no credentials, and records it running at template's size,
// its disk unmeasured until Maintain next finds it idle.
func (s *StickySandboxes) start(ctx context.Context, sandbox StickySandbox, template OrgTemplate, message string) error {
	if _, err := s.Client.Create(ctx, substrate.Environment{ID: sandbox.Environment, Egress: stickyEgress(s.Egress), Template: template.Name}); err != nil {
		s.setStatus(context.WithoutCancel(ctx), sandbox.ID, "failed", "its environment could not be created, which its next run tries again: "+err.Error())
		return err
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE sticky_sandbox_spans SET ended_at = now() WHERE sandbox_id = ? AND ended_at IS NULL`, sandbox.ID).Error; err != nil {
			return fmt.Errorf("record sticky sandbox %s's environment: %w", sandbox.ID, err)
		}
		if err := tx.Exec(`INSERT INTO sticky_sandbox_spans (sandbox_id, org_id, template, cpu_millicores, memory_bytes) VALUES (?, ?, ?, ?, ?)`,
			sandbox.ID, sandbox.OrgID, template.Name, template.Size.CPUMillicores, template.Size.MemoryBytes).Error; err != nil {
			return fmt.Errorf("record sticky sandbox %s's environment: %w", sandbox.ID, err)
		}
		if err := tx.Exec(`UPDATE sticky_sandboxes SET template = ?, cpu_millicores = ?, memory_bytes = ?, status = 'ready', status_message = ?, snapshot_at = NULL,
			storage_bytes = NULL, storage_measured_at = NULL WHERE id = ?`,
			template.Name, template.Size.CPUMillicores, template.Size.MemoryBytes, message, sandbox.ID).Error; err != nil {
			return fmt.Errorf("record sticky sandbox %s's environment: %w", sandbox.ID, err)
		}
		return nil
	})
}

// stickyEgress is a sticky sandbox's egress: DefaultSubstrateEgress and hosts, over TLS on 443,
// passed through. It names no credentials: a run's would name the run, and test and lint runs need
// no model keys.
func stickyEgress(hosts []string) substrate.Egress {
	var egress substrate.Egress
	for _, host := range EgressHosts(hosts) {
		egress.Passthrough = append(egress.Passthrough, substrate.HostPort{Host: host, Port: 443})
	}
	return egress
}

// deleteEnvironment deletes environment; one already gone is deleted.
func (s *StickySandboxes) deleteEnvironment(ctx context.Context, environment string) error {
	env, err := s.Client.Open(ctx, substrate.Environment{ID: environment})
	if status.Code(errors.Unwrap(err)) == codes.NotFound {
		return nil
	}
	if err == nil {
		err = env.Delete(ctx)
	}
	if status.Code(errors.Unwrap(err)) == codes.NotFound {
		return nil
	}
	return err
}

// openSpan records sandbox's environment running again at template's size, unless it still is.
func (s *StickySandboxes) openSpan(ctx context.Context, sandbox StickySandbox, template OrgTemplate) error {
	if err := s.DB.WithContext(ctx).Exec(`INSERT INTO sticky_sandbox_spans (sandbox_id, org_id, template, cpu_millicores, memory_bytes)
		SELECT ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM sticky_sandbox_spans WHERE sandbox_id = ? AND ended_at IS NULL)`,
		sandbox.ID, sandbox.OrgID, template.Name, template.Size.CPUMillicores, template.Size.MemoryBytes, sandbox.ID).Error; err != nil {
		return fmt.Errorf("record sticky sandbox %s's environment as running: %w", sandbox.ID, err)
	}
	return nil
}

// suspendWhenIdle suspends sandbox once no run has used it for IdleSuspend, since it was created,
// last ran a run or last resumed, so it stops holding its size until a run wants it again.
func (s *StickySandboxes) suspendWhenIdle(ctx context.Context, sandbox StickySandbox) error {
	if s.IdleSuspend <= 0 {
		return nil
	}
	var used time.Time
	if err := s.DB.WithContext(ctx).Raw(`SELECT GREATEST(s.created_at,
			(SELECT max(runs.finished_at) FROM sandbox_runs runs WHERE runs.sticky_sandbox_id = s.id),
			(SELECT max(spans.started_at) FROM sticky_sandbox_spans spans WHERE spans.sandbox_id = s.id))
		FROM sticky_sandboxes s WHERE s.id = ?`, sandbox.ID).Row().Scan(&used); err != nil {
		return fmt.Errorf("read when sticky sandbox %s was last used: %w", sandbox.ID, err)
	}
	if time.Since(used) < s.IdleSuspend {
		return nil
	}
	if err := s.Client.Suspend(ctx, sandbox.Environment); err != nil {
		return err
	}
	if _, err := s.settle(ctx, sandbox.Environment); err != nil {
		return err
	}
	if err := s.endSpan(ctx, sandbox.ID); err != nil {
		return err
	}
	s.setStatus(ctx, sandbox.ID, "suspended", fmt.Sprintf("suspended: no run used it for %s; the next run that does resumes it", s.IdleSuspend))
	return nil
}

// endSpan records that sandbox id's environment stopped running now, if it ran.
func (s *StickySandboxes) endSpan(ctx context.Context, id uuid.UUID) error {
	if err := s.DB.WithContext(ctx).Exec(`UPDATE sticky_sandbox_spans SET ended_at = now() WHERE sandbox_id = ? AND ended_at IS NULL`, id).Error; err != nil {
		return fmt.Errorf("record sticky sandbox %s's environment as stopped: %w", id, err)
	}
	return nil
}

// setStatus records sticky sandbox id's status and what happened to it.
func (s *StickySandboxes) setStatus(ctx context.Context, id uuid.UUID, status, message string) {
	deleted := ""
	if status == "deleted" {
		deleted = ", deleted_at = now()"
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE sticky_sandboxes SET status = ?, status_message = ?`+deleted+` WHERE id = ?`, status, message, id).Error; err != nil {
		logger.Warnf("record sticky sandbox %s as %s: %v", id, status, err)
	}
}

// workers are substrate's workers' states by name; nil when they can't be listed, which leaves
// a sandbox on its worker.
func (s *StickySandboxes) workers(ctx context.Context) map[string]string {
	listed, err := s.Client.ListWorkers(ctx)
	if err != nil {
		logger.Warnf("list substrate's workers to find the sticky sandboxes on one shutting down: %v", err)
		return nil
	}
	states := make(map[string]string, len(listed))
	for _, worker := range listed {
		states[worker.Name] = worker.State
	}
	return states
}

// Watch keeps every organization's sticky sandboxes running, every interval until ctx ends: see
// Maintain.
func (s *StickySandboxes) Watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		s.Maintain(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Maintain looks after every sticky sandbox once. One no run uses is brought back to running as a
// run would find it, snapshotted when its last snapshot is old, has its disk measured, and is
// suspended once no run has used it for IdleSuspend, staying so until a run wants it; one a
// run uses whose worker is shutting down has its run stopped once EvictionGrace has passed, so it
// can be suspended in time; one being deleted whose environment couldn't be is deleted again.
func (s *StickySandboxes) Maintain(ctx context.Context) {
	var sandboxes []StickySandbox
	query := "SELECT " + stickyColumns + " FROM sticky_sandboxes WHERE deleted_at IS NULL"
	if s.Proxy != nil {
		query += " AND status='deleting'"
	}
	if err := s.DB.WithContext(ctx).Raw(query).Scan(&sandboxes).Error; err != nil {
		if ctx.Err() == nil {
			logger.Warnf("list the sticky sandboxes to look after: %v", err)
		}
		return
	}
	if len(sandboxes) == 0 {
		return
	}
	if s.Proxy != nil {
		for _, b := range sandboxes {
			if err := s.Delete(ctx, b.OrgID, b.ID); err != nil && !errors.Is(err, ErrStickySandboxNotFound) && ctx.Err() == nil {
				logger.Warnf("retry proxy deletion %s: %v", b.ID, err)
			}
		}
		return
	}
	workers := s.workers(ctx)
	for _, sandbox := range sandboxes {
		lease, idle := s.tryAcquire(sandbox.ID)
		if !idle {
			s.evictWhenDraining(ctx, sandbox, workers)
			continue
		}
		var err error
		switch sandbox.Status {
		case "creating":
			// Its Create is still making it, or serve stopped mid-way and its next run finishes.
		case "deleting":
			err = s.remove(ctx, sandbox.ID)
		case "suspended":
			// Suspended while idle, it stays so until a run wants it.
		default:
			err = s.ensure(ctx, sandbox, workers, true, func(event promptrun.EnvironmentEvent) { logger.Infof("%s", event.Message) })
			if err == nil {
				s.measureStorage(ctx, sandbox)
				err = s.suspendWhenIdle(ctx, sandbox)
			}
		}
		lease.Release()
		if err != nil && ctx.Err() == nil {
			logger.Warnf("look after sticky sandbox %s (%s) of organization %s: %v", sandbox.Name, sandbox.ID, sandbox.OrgID, err)
		}
	}
}

// evictWhenDraining stops the run using sandbox once its worker has been shutting down for
// EvictionGrace, so the sandbox's next turn suspends it before substrate kills it.
func (s *StickySandboxes) evictWhenDraining(ctx context.Context, sandbox StickySandbox, workers map[string]string) {
	actor, err := s.Client.GetActor(ctx, sandbox.Environment)
	draining := err == nil && actor.Worker != "" && workers[actor.Worker] == "draining"
	s.mu.Lock()
	line, ok := s.lines[sandbox.ID]
	if !ok {
		s.mu.Unlock()
		return
	}
	if !draining {
		line.draining = time.Time{}
		s.mu.Unlock()
		return
	}
	if line.draining.IsZero() {
		line.draining = time.Now()
	}
	overdue := time.Since(line.draining) >= s.EvictionGrace
	s.mu.Unlock()
	if overdue {
		s.stopRun(sandbox.ID, fmt.Errorf("%w: worker %s has been shutting down for %s, so the run was stopped to save the sandbox's caches",
			ErrStickySandboxEvicted, actor.Worker, s.EvictionGrace))
	}
}

// StickySize is what org's sticky sandboxes running now hold, together.
func StickySize(ctx context.Context, db *gorm.DB, org uuid.UUID) (substrate.Size, error) {
	var size substrate.Size
	if err := db.WithContext(ctx).Raw(`SELECT COALESCE(sum(cpu_millicores), 0) AS cpu_millicores, COALESCE(sum(memory_bytes), 0) AS memory_bytes
		FROM sticky_sandbox_spans WHERE org_id = ? AND ended_at IS NULL`, org).Scan(&size).Error; err != nil {
		return substrate.Size{}, fmt.Errorf("read what organization %s's sticky sandboxes hold: %w", org, err)
	}
	return size, nil
}
