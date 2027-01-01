package comments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/commons/logger"
)

const (
	// reconcileInterval is how often a host settles its deliveries.
	reconcileInterval = time.Minute
	// pendingGrace is how long a queued delivery is left to the request that
	// queued it, which normally runs it at once.
	pendingGrace = time.Minute
	// pendingExpiry is how old a queued delivery may be and still be sent: an
	// agent starting on a comment long after it was written would surprise its author.
	pendingExpiry = 15 * time.Minute
)

// DeliveryStore finds the operations a process left behind.
type DeliveryStore interface {
	OperationStore
	// ExpireOperations marks the tenant's operations whose lease ran out as
	// unknown and returns deliveries still awaiting a thread record.
	ExpireOperations(ctx context.Context, tenant string) ([]Operation, error)
	MarkDeliveryRecorded(ctx context.Context, tenant, id string) error
	// PendingOperations are the tenant's operations of kind still pending since before.
	PendingOperations(ctx context.Context, tenant, kind string, before time.Time) ([]Operation, error)
}

// StartDeliveryReconciler settles the deliveries of the service open answers
// now and every reconcileInterval, until ctx ends.
func StartDeliveryReconciler(ctx context.Context, open func(context.Context) (*Service, error)) {
	go func() {
		ticker := time.NewTicker(reconcileInterval)
		defer ticker.Stop()
		for {
			service, err := open(ctx)
			if err == nil {
				err = service.ReconcileDeliveries(ctx)
			}
			if err != nil && ctx.Err() == nil {
				logger.Errorf("reconciling comment deliveries: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

// ReconcileDeliveries finishes what an interrupted process left of the
// principal's tenant's deliveries: it records the ones whose lease ran out,
// runs or expires the ones never started, and has the host settle the runs
// nothing reports on any more and retry those that are due.
func (s *Service) ReconcileDeliveries(ctx context.Context) error {
	if err := s.requireDelivery(); err != nil {
		return err
	}
	store, ok := s.store.(DeliveryStore)
	if !ok {
		return fmt.Errorf("%w: this comment store cannot reconcile deliveries", ErrUnsupported)
	}
	p, err := s.principal(ctx)
	if err != nil {
		return err
	}
	return errors.Join(s.recordExpired(ctx, store, p.TenantID), s.runPending(ctx, store, p.TenantID), s.delivery.Settle(ctx, p.TenantID))
}

func (s *Service) recordExpired(ctx context.Context, store DeliveryStore, tenant string) error {
	expired, err := store.ExpireOperations(ctx, tenant)
	if err != nil {
		return fmt.Errorf("expiring operations: %w", err)
	}
	var failures error
	for _, op := range expired {
		if err := s.recordAbandoned(ctx, op, errors.New(op.Error)); err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		failures = errors.Join(failures, store.MarkDeliveryRecorded(ctx, tenant, op.ID))
	}
	return failures
}

func (s *Service) runPending(ctx context.Context, store DeliveryStore, tenant string) error {
	pending, err := store.PendingOperations(ctx, tenant, DeliverAgent, time.Now().Add(-pendingGrace))
	if err != nil {
		return fmt.Errorf("listing pending deliveries: %w", err)
	}
	var failures error
	for _, op := range pending {
		executor := Executor(s.delivery)
		if time.Since(op.CreatedAt) > pendingExpiry {
			executor = expiredDelivery{s}
		}
		_, err := s.Process(ctx, ProcessRequest{Executor: executor, Lease: deliveryLease, OperationID: op.ID})
		// Another process claimed it first.
		if err != nil && !errors.Is(err, ErrNotFound) {
			failures = errors.Join(failures, fmt.Errorf("running pending delivery %s: %w", op.ID, err))
		}
	}
	return failures
}

// expiredDelivery fails a delivery that waited too long to still be sent.
type expiredDelivery struct{ service *Service }

func (e expiredDelivery) Execute(ctx context.Context, op Operation) (json.RawMessage, error) {
	cause := fmt.Errorf("%w: the delivery queued at %s was not started within %s", ErrNotSent, op.CreatedAt.Format(time.RFC3339), pendingExpiry)
	return nil, errors.Join(cause, e.service.recordAbandoned(ctx, op, cause))
}

// recordAbandoned records cause on op's threads, except those that already
// carry this delivery's own agentRun, or a later one.
func (s *Service) recordAbandoned(ctx context.Context, op Operation, cause error) error {
	var payload DeliverOperation
	if err := json.Unmarshal(op.Payload, &payload); err != nil {
		return fmt.Errorf("decode delivery %s: %w", op.ID, err)
	}
	var failures error
	for _, id := range payload.threads(op.CommentID) {
		c, err := s.Get(ctx, id)
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrForbidden) {
			continue
		}
		run := threadAgentRun{}
		if err == nil {
			_, err = contentValue(c.Content, "agentRun", &run)
		}
		if err == nil && run.RequestedAt.Before(op.CreatedAt) {
			err = s.delivery.RecordFailure(ctx, DeliveryFailure{CommentID: id, Target: payload.DeliverTarget, Cause: cause, RequestedAt: op.CreatedAt})
		}
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("recording the abandoned delivery of comment %s: %w", id, err))
		}
	}
	return failures
}

// RetryDelivery runs the failed delivery operationID again as attempt, for
// those of its threads whose agentRun is still that failure: a thread since
// sent elsewhere, resolved or deleted is left alone. Its outcome, like the
// first one's, is recorded on the threads.
func (s *Service) RetryDelivery(ctx context.Context, operationID string, attempt int) error {
	store, ok := s.store.(OperationStore)
	if !ok {
		return fmt.Errorf("comment store does not support operations")
	}
	p, err := s.principal(ctx)
	if err != nil {
		return err
	}
	op, err := store.Operation(ctx, p.TenantID, operationID)
	if err != nil {
		return fmt.Errorf("read delivery %s to retry: %w", operationID, err)
	}
	var payload DeliverOperation
	if err = json.Unmarshal(op.Payload, &payload); err != nil {
		return fmt.Errorf("decode delivery %s: %w", operationID, err)
	}
	var failed []Comment
	for _, id := range payload.threads(op.CommentID) {
		c, err := s.Get(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		var run threadAgentRun
		if _, err = contentValue(c.Content, "agentRun", &run); err != nil {
			return fmt.Errorf("comment %s agentRun: %w", id, err)
		}
		if c.Phase == Active && run.State == "error" && run.OperationID == operationID {
			failed = append(failed, c)
		}
	}
	if len(failed) == 0 {
		return nil
	}
	payload.Attempt, payload.Takeover = attempt, false
	if len(payload.Threads) > 0 {
		payload.Threads = nil
		for _, c := range failed {
			payload.Threads = append(payload.Threads, c.ID)
		}
	}
	_, err = s.runDelivery(ctx, deliveryRun{CommentID: failed[0].ID, ExpectedVersion: failed[0].Version, RequestID: fmt.Sprintf("retry:%s:%d", operationID, attempt), Operation: payload})
	if errors.Is(err, ErrDelivery) {
		return nil
	}
	return err
}
