// Hands a test, lint or push-check job from a stopping serve to the next: the serve that stops lets
// go of its jobs, which run on in their environments, and the next takes each over there.
package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// takeableJob is the condition on sandbox_runs r of a job a serve can take over: a test, lint or
// push-check run still provisioning or running, in an environment of its own that said where it
// runs. A sticky sandbox's run is not one: which run holds the sandbox is this serve's alone to know.
const takeableJob = `r.kind <> 'agent' AND r.status IN ('provisioning', 'running') AND r.sticky_sandbox_id IS NULL
	AND EXISTS (SELECT 1 FROM sandbox_run_events e WHERE e.run_id = r.id AND e.kind = 'attached')`

// letGoBy records that run id's job is let go by letGo, which leaves it running.
func (d *Dispatcher) letGoBy(id uuid.UUID, letGo func(context.Context) error) {
	d.activeMu.Lock()
	defer d.activeMu.Unlock()
	if run, ok := d.active[id]; ok {
		run.letGo = letGo
	}
}

var errShuttingDown = errors.New("cannot start a sandbox job while serve is shutting down")

// StopAdmission prevents new submissions, including jobs waking up in the queue.
func (d *Dispatcher) StopAdmission() {
	d.activeMu.Lock()
	defer d.activeMu.Unlock()
	d.stopping = true
}

// DetachJobs lets go of every job this serve follows that runs on when let go, which the serve
// after this one takes over, and waits until each has, or ctx ends.
func (d *Dispatcher) DetachJobs(ctx context.Context) error {
	d.StopAdmission()
	ready := make(chan struct{})
	go func() {
		d.launching.Wait()
		close(ready)
	}()
	select {
	case <-ready:
	case <-ctx.Done():
		return fmt.Errorf("wait for sandbox submissions before detaching: %w", ctx.Err())
	}
	d.activeMu.Lock()
	var letGo []func(context.Context) error
	for _, run := range d.active {
		if run.letGo != nil {
			letGo = append(letGo, run.letGo)
		}
	}
	d.activeMu.Unlock()
	errs := make([]error, len(letGo))
	var wg sync.WaitGroup
	for i, detach := range letGo {
		wg.Go(func() { errs[i] = detach(ctx) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("let go of the jobs this serve follows: %w", err)
	}
	return nil
}

// DetachedJob is a job a serve before this one left running: its sandbox run, and the
// organization whose it is.
type DetachedJob struct {
	Run, Org uuid.UUID
}

// DetachedJobs are the jobs a serve before this one left running, which this serve takes over:
// detached from, or left behind by a serve that stopped without letting go. A job this serve
// starts is one too, so it is read as serve starts, before it starts any.
func DetachedJobs(ctx context.Context, db *gorm.DB) ([]DetachedJob, error) {
	var jobs []DetachedJob
	if err := db.WithContext(ctx).Raw(`SELECT r.id AS run, r.org_id AS org FROM sandbox_runs r WHERE ` + takeableJob + ` ORDER BY r.created_at`).
		Scan(&jobs).Error; err != nil {
		return nil, fmt.Errorf("find the jobs a serve before this one left running: %w", err)
	}
	return jobs, nil
}

// ResumeJob takes over test, lint or push-check run id of scope's organization, which a serve
// before this one left running, in the environment it said it runs in, and follows it to its end
// as a job it submitted: its log comes back from its start, and its replayed calls are answered as
// they were.
func (d *Dispatcher) ResumeJob(ctx context.Context, id uuid.UUID, scope tenant.Scope) (*Run, error) {
	executor, ok := d.Executor.(TakesOver)
	if !ok {
		return nil, fmt.Errorf("take over sandbox run %s: %s can't take a job over", id, d.Executor.Name())
	}
	record, err := LoadRun(ctx, d.DB, id)
	if err != nil {
		return nil, fmt.Errorf("take over sandbox run %s: %w", id, err)
	}
	if record.Org != scope.OrgID {
		return nil, fmt.Errorf("take over sandbox run %s: it is another organization's", id)
	}
	var placed jobPlacement
	if err := d.DB.WithContext(ctx).Raw(`SELECT r.started_at, r.cpu_millicores, r.memory_bytes,
		(SELECT data::text FROM sandbox_run_events WHERE run_id = r.id AND kind = 'attached' ORDER BY id DESC LIMIT 1) AS attachment
		FROM sandbox_runs r WHERE r.id = ? AND `+takeableJob, id).Scan(&placed).Error; err != nil {
		return nil, fmt.Errorf("take over sandbox run %s: %w", id, err)
	}
	if placed.Attachment == nil {
		return nil, fmt.Errorf("take over sandbox run %s: it is a %s run that is %s, which no serve takes over", id, record.Spec.Kind, record.Status)
	}
	scope.UserID = record.User
	ticket := d.Admission.Hold(scope.OrgID, Demand{Size: placed.Size, Models: record.Spec.Models})
	handle, err := d.takeOverJob(ctx, executor, record, placed)
	if err != nil {
		ticket.Release()
		// Nothing follows the job any more, nor will: it fails, and what is left of its environment goes.
		failed := d.finish(context.WithoutCancel(ctx), id, "failed", nil, "serve could not take the job over after a deploy: "+err.Error())
		return nil, errors.Join(fmt.Errorf("take over sandbox run %s: %w", id, err), failed, d.deleteEnvironment(context.WithoutCancel(ctx), id))
	}
	run := &Run{ID: id, done: make(chan struct{})}
	d.followJob(ctx, run, scope, record.Spec, nil, nil, handle, ticket.Release, nil, false)
	return run, nil
}

type jobPlacement struct {
	Attachment *string
	StartedAt  *time.Time
	Size       substrate.Size `gorm:"embedded"`
}

func (d *Dispatcher) takeOverJob(ctx context.Context, executor TakesOver, record RunRecord, placed jobPlacement) (Handle, error) {
	id, spec := record.ID, record.Spec
	scope := tenant.Scope{OrgID: record.Org, UserID: record.User}
	credentials, _, err := d.credentials(ctx, scope.OrgID, scope.UserID, id, spec)
	if err != nil {
		return nil, err
	}
	token, err := d.runToken(id, scope.OrgID)
	if err != nil {
		return nil, err
	}
	job := d.newJob(ctx, id, scope, recordedRun{credentials: credentials}, token)
	if d.Sources != nil {
		if job.Source, err = d.jobSource(ctx, scope, spec); err != nil {
			return nil, fmt.Errorf("find its commit: %w", err)
		}
	}
	timeout := d.RunTimeout()
	job.Limits.Timeout = timeout
	if placed.StartedAt != nil {
		job.Limits.Timeout = time.Until(placed.StartedAt.Add(timeout))
		if job.Limits.Timeout <= 0 {
			return nil, fmt.Errorf("it ran out of its %s", timeout)
		}
	}
	handle, err := executor.TakeOver(ctx, job, json.RawMessage(*placed.Attachment), 0)
	if err != nil {
		return nil, err
	}
	if err := d.Adopted(ctx, id); err != nil {
		return nil, errors.Join(err, handle.Cancel(context.WithoutCancel(ctx)))
	}
	return handle, nil
}
