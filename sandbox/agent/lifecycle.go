package agent

import (
	"context"
	"errors"
	"sync"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

type control struct {
	cancel context.CancelFunc
	done   chan struct{}
}

var active sync.Map

// Start admits a dashboard prompt before returning. Execution lives as long as
// the server, not the HTTP request. Settle also covers failures before Captain
// can start the prompt (for example, sandbox admission or checkout).
func Start(request, server context.Context, input promptrun.Input, execute func(context.Context, promptrun.Input) (promptrun.Result, error)) (*captaindb.PromptRun, error) {
	run, err := promptrun.Admit(request, input)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(tenant.WithScope(server, tenant.FromContext(request)))
	c := &control{cancel: cancel, done: make(chan struct{})}
	active.Store(run.ID, c)
	go func() {
		defer cancel()
		defer close(c.done)
		defer active.Delete(run.ID)
		if _, err := execute(ctx, input); err != nil {
			logger.Errorf("prompt run %s: %v", run.ID, err)
			outcome := promptrun.Outcome{State: captaindb.PromptRunStateFailed, Error: err.Error()}
			if ctx.Err() != nil {
				outcome.State = captaindb.PromptRunStateCancelled
			}
			if _, err := promptrun.Settle(context.WithoutCancel(ctx), input.Record.DB, run.ID, outcome); err != nil && !errors.Is(err, promptrun.ErrRunFinished) {
				logger.Errorf("settle prompt run %s: %v", run.ID, err)
			}
		}
	}()
	return run, nil
}

// Stop cancels an already authorized run and waits for its cleanup.
func Stop(ctx context.Context, id uuid.UUID) bool {
	value, ok := active.Load(id)
	if !ok {
		return false
	}
	c := value.(*control)
	c.cancel()
	select {
	case <-c.done:
	case <-ctx.Done():
	}
	return true
}
